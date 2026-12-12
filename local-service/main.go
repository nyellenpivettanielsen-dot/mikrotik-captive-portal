package main

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type app struct {
	payments *paymentClient
	router *routerOSClient
	vault *passwordVault
	store *fileStore
	origin string
	profile string
	adminUsername string
	adminPasswordHash []byte
	adminPasswordSalt []byte
	adminCIDRs []*net.IPNet
	limiter *rateLimiter
	pollLimiter *rateLimiter
	recoverLimiter *rateLimiter
	recoverPhoneLimiter *rateLimiter
	adminLimiter *rateLimiter
	deviceLimiter *rateLimiter
	webhookLimiter *rateLimiter
	createMu sync.Mutex
	billingMu sync.Mutex
	lastPrune time.Time
	providerChecks map[string]time.Time
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		conn, err := net.DialTimeout("tcp", "127.0.0.1:8443", 2*time.Second)
		if err != nil { log.Fatal("healthcheck failed") }
		_ = conn.Close()
		return
	}
	portalOrigin := strings.TrimRight(strings.TrimSpace(os.Getenv("PORTAL_ORIGIN")), "/")
	if !strings.HasPrefix(portalOrigin, "https://") {
		log.Fatal("PORTAL_ORIGIN must use HTTPS with a trusted certificate")
	}
	certFile := strings.TrimSpace(os.Getenv("TLS_CERT_FILE"))
	keyFile := strings.TrimSpace(os.Getenv("TLS_KEY_FILE"))
	if certFile == "" || keyFile == "" { log.Fatal("TLS_CERT_FILE and TLS_KEY_FILE are required") }

	vault, err := newPasswordVault(strings.TrimSpace(os.Getenv("DATA_ENCRYPTION_KEY")))
	if err != nil { log.Fatal(err) }
	router, err := newRouterOSClient(
		os.Getenv("ROUTEROS_REST_URL"),
		os.Getenv("ROUTEROS_USERNAME"),
		os.Getenv("ROUTEROS_PASSWORD"),
		os.Getenv("ROUTEROS_CA_FILE"),
	)
	if err != nil { log.Fatal(err) }
	store, err := newFileStore(envOr("DATA_FILE", "/var/lib/hotspot/state.json"))
	if err != nil { log.Fatalf("open payment store: %v", err) }

	token := ""
	if encrypted := store.getMPTokenCipher(); encrypted != "" {
		token, err = vault.open(encrypted)
		if err != nil { log.Fatalf("decrypt stored Mercado Pago credential: %v", err) }
	} else {
		// The service starts without Mercado Pago credentials. The first token
		// must be entered through the protected HTTPS /admin panel.
	}

	adminPassword := os.Getenv("ADMIN_PASSWORD")
	if len(adminPassword) < 11 { log.Fatal("ADMIN_PASSWORD must contain at least 11 characters") }
	adminPasswordSalt, adminPasswordHash, err := newAdminPasswordHash(adminPassword)
	if err != nil { log.Fatal("could not initialize admin password protection") }
	adminPassword = ""
	_ = os.Unsetenv("ADMIN_PASSWORD")
	adminUsername := envOr("ADMIN_USERNAME", "ernestomasterbo")
	if strings.TrimSpace(adminUsername) == "" { log.Fatal("ADMIN_USERNAME cannot be empty") }
	adminCIDRs, err := parseAdminCIDRs(os.Getenv("ADMIN_ALLOWED_CIDRS"))
	if err != nil || len(adminCIDRs) == 0 { log.Fatal("ADMIN_ALLOWED_CIDRS must contain one or more trusted management CIDRs") }

	priceCents, err := strconv.ParseInt(envOr("PRICE_CENTS", "1500"), 10, 64)
	if err != nil || priceCents < 100 { log.Fatal("PRICE_CENTS must be an integer of at least 100") }
	paymentHTTP := &http.Client{Timeout: 12 * time.Second}
	infiniteHandle, infiniteKeyCipher := store.getInfinitePayConfig()
	infiniteKey := ""
	if infiniteKeyCipher != "" {
		infiniteKey, err = vault.open(infiniteKeyCipher)
		if err != nil { log.Fatalf("decrypt stored InfinitePay credential: %v", err) }
	}
	webhookURL := envOr("INFINITEPAY_WEBHOOK_URL", strings.TrimRight(portalOrigin, "/") + ":8444/api/v1/webhooks/infinitepay")
	if !strings.HasPrefix(webhookURL, "https://") { log.Fatal("INFINITEPAY_WEBHOOK_URL must use HTTPS") }
	payments := &paymentClient{
		token:token, provider:store.getPaymentProvider(), http:paymentHTTP, priceCents:priceCents,
		infiniteHandle:infiniteHandle, infiniteAPIKey:infiniteKey,
		infiniteRedirectURL:portalOrigin + "/login.html",
		infiniteWebhookURL:webhookURL,
	}
	a := &app{
		payments: payments,
		router: router, vault: vault, store: store,
		origin: portalOrigin, profile: envOr("HOTSPOT_PROFILE", "plano-24h"),
		adminUsername: adminUsername, adminPasswordHash: adminPasswordHash, adminPasswordSalt: adminPasswordSalt, adminCIDRs: adminCIDRs,
		limiter: newRateLimiter(10, time.Minute),
		pollLimiter: newRateLimiter(30, time.Minute),
		recoverLimiter: newRateLimiter(5, time.Minute),
		recoverPhoneLimiter: newRateLimiter(5, 15*time.Minute),
		adminLimiter: newRateLimiter(10, time.Minute),
		deviceLimiter: newRateLimiter(20, time.Minute),
		webhookLimiter: newRateLimiter(120, time.Minute),
		providerChecks: make(map[string]time.Time),
	}
	go a.runWorker()

	// InfinitePay receives a dedicated public listener that exposes only its
	// confirmation webhook, never the customer or admin API surface.
	webhookServer := &http.Server{
		Addr:":8444", Handler:http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/v1/webhooks/infinitepay" || r.Method != http.MethodPost { http.NotFound(w, r); return }
			a.infinitePayWebhook(w, r)
		}),
		ReadHeaderTimeout:5*time.Second, ReadTimeout:10*time.Second,
		WriteTimeout:15*time.Second, IdleTimeout:30*time.Second,
		TLSConfig:&tls.Config{MinVersion:tls.VersionTLS12},
	}
	go func() {
		if err := webhookServer.ListenAndServeTLS(certFile, keyFile); err != nil && err != http.ErrServerClosed {
			log.Printf("InfinitePay webhook listener unavailable: %v", err)
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.health)
	mux.HandleFunc("GET /api/v1/config", a.publicConfig)
	mux.HandleFunc("POST /api/v1/accounts/register", a.registerAccount)
	mux.HandleFunc("POST /api/v1/accounts/dashboard", a.accountDashboard)
	mux.HandleFunc("POST /api/v1/dashboard/session", a.customerDashboard)
	mux.HandleFunc("POST /api/v1/devices/register-session", a.registerSessionDevice)
	mux.HandleFunc("POST /api/v1/devices/list", a.listDevices)
	mux.HandleFunc("PATCH /api/v1/devices", a.renameDevice)
	mux.HandleFunc("DELETE /api/v1/devices", a.deleteDevice)
	mux.HandleFunc("POST /api/v1/payments", a.createPayment)
	mux.HandleFunc("POST /api/v1/payments/recover", a.recoverPayment)
	mux.HandleFunc("GET /api/v1/payments/{id}", a.getPayment)
	mux.HandleFunc("POST /api/v1/webhooks/infinitepay", a.infinitePayWebhook)
	mux.HandleFunc("POST /api/v1/payments/infinitepay/confirm", a.infinitePayReturn)
	mux.Handle("GET /admin", a.adminOnly(http.HandlerFunc(a.adminPage)))
	mux.Handle("GET /admin/api/status", a.adminOnly(http.HandlerFunc(a.adminStatus)))
	mux.Handle("GET /admin/api/overview", a.adminOnly(http.HandlerFunc(a.adminOverview)))
	mux.Handle("POST /admin/api/accounts/block", a.adminOnly(http.HandlerFunc(a.adminBlockAccount)))
	mux.Handle("POST /admin/api/accounts/release", a.adminOnly(http.HandlerFunc(a.adminReleaseAccount)))
	mux.Handle("POST /admin/api/token", a.adminOnly(http.HandlerFunc(a.adminSetToken)))
	mux.Handle("POST /admin/api/infinitepay", a.adminOnly(http.HandlerFunc(a.adminSetInfinitePay)))
	mux.Handle("GET /admin/api/payment-config", a.adminOnly(http.HandlerFunc(a.adminPaymentConfig)))

	server := &http.Server{
		Addr: envOr("LISTEN_ADDR", ":8443"),
		Handler: a.cors(mux),
		ReadHeaderTimeout: 5*time.Second,
		ReadTimeout: 10*time.Second,
		WriteTimeout: 30*time.Second,
		IdleTimeout: 60*time.Second,
		TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	}
	log.Printf("local payment and admin API listening with HTTPS")
	log.Fatal(server.ListenAndServeTLS(certFile, keyFile))
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" { return v }
	return fallback
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil { return r.RemoteAddr }
	return host
}

func parseAdminCIDRs(raw string) ([]*net.IPNet, error) {
	var out []*net.IPNet
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if item == "" { continue }
		_, network, err := net.ParseCIDR(item)
		if err != nil { return nil, fmt.Errorf("invalid ADMIN_ALLOWED_CIDRS entry %q", item) }
		if network.String() == "0.0.0.0/0" || network.String() == "::/0" {
			return nil, fmt.Errorf("administrative access cannot be allowed from every address")
		}
		out = append(out, network)
	}
	return out, nil
}

func (a *app) adminIPAllowed(remote string) bool {
	host, _, err := net.SplitHostPort(remote)
	if err != nil { host = remote }
	ip := net.ParseIP(host)
	if ip == nil { return false }
	for _, network := range a.adminCIDRs { if network.Contains(ip) { return true } }
	return false
}

func (a *app) adminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.adminIPAllowed(r.RemoteAddr) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		if ip == "" { ip = r.RemoteAddr }
		if !a.adminLimiter.allow(ip) {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error":"too many attempts"})
			return
		}
		user, password, ok := r.BasicAuth()
		if !ok || user != a.adminUsername || !verifyAdminPassword(password, a.adminPasswordSalt, a.adminPasswordHash) {
			w.Header().Set("WWW-Authenticate", `Basic realm="Hotspot Pix Admin", charset="UTF-8"`)
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *app) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && origin == a.origin {
			w.Header().Set("Access-Control-Allow-Origin", a.origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		}
		if r.Method == http.MethodOptions {
			if origin == "" || origin != a.origin { http.Error(w, "origin not allowed", http.StatusForbidden); return }
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if origin != "" && origin != a.origin && !strings.HasPrefix(r.URL.Path, "/admin") {
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *app) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status":"ok"})
}



type deviceSessionRequest struct {
	Phone string `json:"phone"`
	IP string `json:"ip"`
}

type deviceCredentialsRequest struct {
	Phone string `json:"phone"`
	Password string `json:"password"`
	MAC string `json:"mac"`
	Name string `json:"name"`
}

func decodeDeviceCredentials(w http.ResponseWriter, r *http.Request) (deviceCredentialsRequest, bool) {
	var req deviceCredentialsRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8*1024))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"dados inválidos"})
		return req, false
	}
	req.Phone = normalizePhone(req.Phone)
	if !validPhone(req.Phone) || len(req.Password) < 8 || len(req.Password) > 72 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"telefone ou senha inválidos"})
		return req, false
	}
	return req, true
}

func (a *app) authenticatedDeviceAccount(w http.ResponseWriter, r *http.Request) (account, deviceCredentialsRequest, bool) {
	if !a.deviceLimiter.allow(clientIP(r)) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "muitas tentativas; aguarde um pouco"})
		return account{}, deviceCredentialsRequest{}, false
	}
	req, ok := decodeDeviceCredentials(w, r)
	if !ok { return account{}, deviceCredentialsRequest{}, false }
	acct, exists := a.store.getAccount(req.Phone)
	if !exists {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error":"conta não encontrada"})
		return account{}, deviceCredentialsRequest{}, false
	}
	password, err := a.vault.open(acct.PasswordCipher)
	if err != nil || subtle.ConstantTimeCompare([]byte(password), []byte(req.Password)) != 1 {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error":"telefone ou senha não conferem"})
		return account{}, deviceCredentialsRequest{}, false
	}
	return acct, req, true
}

// registerSessionDevice is called after a successful Hotspot login. The client
// sends only its account name; MAC and IP are verified against RouterOS Active.
func (a *app) registerSessionDevice(w http.ResponseWriter, r *http.Request) {
	if !a.deviceLimiter.allow(clientIP(r)) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error":"muitas tentativas; aguarde um pouco"})
		return
	}
	var req deviceSessionRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"dados inválidos"})
		return
	}
	req.Phone = normalizePhone(req.Phone)
	if !validPhone(req.Phone) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"usuário inválido"})
		return
	}
	ip := strings.TrimSpace(req.IP)
	if net.ParseIP(ip) == nil { ip = clientIP(r) }
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	device, err := a.router.findHotspotDevice(ctx, req.Phone, ip)
	if err != nil {
		writeJSON(w, http.StatusForbidden, map[string]string{"error":"não foi possível verificar a sessão no MikroTik; tente conectar novamente"})
		return
	}
	acct, exists := a.store.getAccount(req.Phone)
	if !exists || acct.Disabled || !acct.ExpiresAt.After(time.Now().UTC()) {
		_ = a.router.disconnectHotspotSession(ctx, req.Phone, ip)
		writeJSON(w, http.StatusForbidden, map[string]string{"error":"plano não ativo; acesso desconectado"})
		return
	}
	updated, err := a.store.upsertDevice(req.Phone, device.MAC, device.HostName, time.Now().UTC())
	if err != nil {
		if strings.Contains(err.Error(), "limite de 3 dispositivos") {
			_ = a.router.disconnectHotspotSession(ctx, req.Phone, ip)
			writeJSON(w, http.StatusConflict, map[string]string{"error":"sua conta já possui três aparelhos cadastrados. Remova um aparelho antigo para liberar este."})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"não foi possível registrar o aparelho"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"registered":true,"device":device,"used":len(updated.Devices),"limit":3})
}

func (a *app) listDevices(w http.ResponseWriter, r *http.Request) {
	acct, _, ok := a.authenticatedDeviceAccount(w, r)
	if !ok { return }
	writeJSON(w, http.StatusOK, map[string]any{"devices":acct.Devices,"used":len(acct.Devices),"limit":3})
}

func (a *app) renameDevice(w http.ResponseWriter, r *http.Request) {
	acct, req, ok := a.authenticatedDeviceAccount(w, r)
	if !ok { return }
	updated, err := a.store.renameDevice(acct.Phone, req.MAC, req.Name, time.Now().UTC())
	if err != nil { writeJSON(w, http.StatusBadRequest, map[string]string{"error":err.Error()}); return }
	writeJSON(w, http.StatusOK, map[string]any{"devices":updated.Devices,"used":len(updated.Devices),"limit":3})
}

func (a *app) deleteDevice(w http.ResponseWriter, r *http.Request) {
	acct, req, ok := a.authenticatedDeviceAccount(w, r)
	if !ok { return }
	updated, err := a.store.deleteDevice(acct.Phone, req.MAC)
	if err != nil { writeJSON(w, http.StatusNotFound, map[string]string{"error":"dispositivo não encontrado"}); return }
	writeJSON(w, http.StatusOK, map[string]any{"devices":updated.Devices,"used":len(updated.Devices),"limit":3})
}

type recoverPaymentRequest struct {
	Phone string `json:"phone"`
	Password string `json:"password"`
}

type createPaymentRequest struct {
	Name string `json:"name,omitempty"`
	Email string `json:"email"`
	Phone string `json:"phone"`
	CPF string `json:"cpf"`
	Password string `json:"password"`
}


func (a *app) publicConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"pix_enabled": a.paymentGatewayConfigured(),
		"payment_provider":a.payments.currentProvider(),
		"price_cents": a.payments.priceCents,
	})
}

func (a *app) createPayment(w http.ResponseWriter, r *http.Request) {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip == "" { ip = r.RemoteAddr }
	if !a.limiter.allow(ip) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error":"rate limit exceeded"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	var req createPaymentRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invalid request"})
		return
	}
	req.Email = strings.TrimSpace(req.Email)
	req.Phone = normalizePhone(req.Phone)
	req.CPF = normalizePhone(req.CPF)
	provider := a.payments.currentProvider()
	cpfRequired := provider == "mercadopago"
	if !validPhone(req.Phone) || (cpfRequired && !validCPF(req.CPF)) || len(req.Password) < 8 || len(req.Password) > 72 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"Brazilian phone and password (8–72 characters) are required; a valid CPF is required for Mercado Pago"})
		return
	}

	a.createMu.Lock()
	defer a.createMu.Unlock()
	if a.store.hasPendingPhone(req.Phone) {
		writeJSON(w, http.StatusConflict, map[string]string{"error":"there is already a pending payment for this phone"})
		return
	}
	account, exists := a.store.getAccount(req.Phone)
	if !exists {
		writeJSON(w, http.StatusConflict, map[string]string{"error":"crie seu cadastro com nome, telefone, e-mail e senha antes de comprar um plano"})
		return
	}
	oldPassword, err := a.vault.open(account.PasswordCipher)
	if err != nil || subtle.ConstantTimeCompare([]byte(oldPassword), []byte(req.Password)) != 1 {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error":"phone or password is incorrect"})
		return
	}
	req.Name = account.Name
	req.Email = strings.TrimSpace(account.Email)
	if !validEmail(req.Email) {
		writeJSON(w, http.StatusConflict, map[string]string{"error":"o cadastro precisa ter um e-mail válido; atualize os dados com o administrador"})
		return
	}

	publicID, err := randomID()
	if err != nil { writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"could not create payment"}); return }
	passwordCipher, err := a.vault.seal(req.Password)
	if err != nil { writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"could not secure account data"}); return }
	provider = a.payments.currentProvider()
	if provider == "mercadopago" && !validCPF(req.CPF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"CPF válido é obrigatório para pagamento pelo Mercado Pago"})
		return
	}
	token := ""
	tokenCipher := ""
	providerCredentialCipher := ""
	providerHandle := ""
	mpAccountID := int64(0)
	if provider == "mercadopago" {
		token = a.payments.currentToken()
		if token == "" {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error":"Mercado Pago ainda não foi configurado pelo administrador"})
			return
		}
		tokenCipher, err = a.vault.seal(token)
		if err != nil { writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"could not secure payment credential"}); return }
		mpAccountID = a.store.getMPAccountID()
		if mpAccountID == 0 {
			ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
			accountInfo, validationErr := a.payments.validateToken(ctx, token)
			cancel()
			if validationErr != nil {
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error":"Mercado Pago credential could not be validated"})
				return
			}
			mpAccountID = accountInfo.ID
			if err := a.store.setMPAccountID(mpAccountID); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"could not save Mercado Pago account identity"})
				return
			}
		}
	} else if provider == "infinitepay" {
		providerHandle, token = a.payments.infinitePayConfig()
		if providerHandle == "" || token == "" {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error":"InfinitePay ainda não foi configurada pelo administrador"})
			return
		}
		providerCredentialCipher, err = a.vault.seal(token)
		if err != nil { writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"não foi possível proteger a credencial InfinitePay"}); return }
	} else {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error":"provedor de pagamento não suportado"})
		return
	}
	now := time.Now().UTC()
	intent := order{
		PublicID:publicID, Name:req.Name, Phone:req.Phone, Email:req.Email,
		PasswordCipher:passwordCipher, MPTokenCipher:tokenCipher, MPAccountID:mpAccountID,
		Provider:provider, ProviderCredentialCipher:providerCredentialCipher, ProviderHandle:providerHandle,
		Status:"creating", AmountCents:a.payments.priceCents,
		CreatedAt:now, UpdatedAt:now,
	}
	if err := a.store.put(intent); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"could not reserve payment request"})
		return
	}
	created, err := a.payments.create(r.Context(), req, publicID, token)
	if err != nil {
		log.Printf("payment creation pending recovery for reference %s", publicID)
		writeJSON(w, http.StatusAccepted, publicPayment(intent))
		return
	}
	created.Name = req.Name
	created.PasswordCipher = passwordCipher
	created.MPTokenCipher = tokenCipher
	created.MPAccountID = mpAccountID
	created.Provider = provider
	created.ProviderCredentialCipher = providerCredentialCipher
	created.ProviderHandle = providerHandle
	if err := a.store.put(created); err != nil {
		log.Printf("payment persistence failed for reference %s", publicID)
		writeJSON(w, http.StatusAccepted, publicPayment(intent))
		return
	}
	writeJSON(w, http.StatusCreated, publicPayment(created))
}

func (a *app) tokenForOrder(o order) (string, error) {
	if o.Provider == "infinitepay" {
		if o.ProviderCredentialCipher != "" { return a.vault.open(o.ProviderCredentialCipher) }
		_, cipher := a.store.getInfinitePayConfig()
		if cipher == "" { return "", errors.New("InfinitePay credential unavailable") }
		return a.vault.open(cipher)
	}
	if o.MPTokenCipher == "" { return a.payments.currentToken(), nil }
	return a.vault.open(o.MPTokenCipher)
}

func (a *app) paymentGatewayConfigured() bool {
	switch a.payments.currentProvider() {
	case "mercadopago": return a.payments.currentToken() != ""
	case "infinitepay":
		handle, key := a.payments.infinitePayConfig()
		return handle != "" && key != ""
	default: return false
	}
}

func (a *app) providerStatus(ctx context.Context, o order) (string, time.Time, error) {
	if o.Provider == "infinitepay" {
		if o.ProviderSlug == "" || o.TransactionNSU == "" { return "pending", time.Time{}, nil }
		handle, key, err := a.infinitePayCredentialsForOrder(o)
		if err != nil { return "", time.Time{}, err }
		paid, err := a.payments.checkInfinitePay(ctx, handle, key, o.PublicID, o.TransactionNSU, o.ProviderSlug, o.AmountCents)
		if err != nil { return "", time.Time{}, err }
		if paid { return "approved", time.Now().UTC(), nil }
		return "pending", time.Time{}, nil
	}
	token, err := a.tokenForOrder(o)
	if err != nil { return "", time.Time{}, err }
	return a.payments.status(ctx, o.ProviderID, token, o.PublicID, o.AmountCents)
}

func (a *app) recoverCreating(ctx context.Context, o order) (order, error) {
	if o.Status != "creating" || o.ProviderID != "" { return o, nil }
	if o.Provider == "infinitepay" { return o, nil }
	token, err := a.tokenForOrder(o)
	if err != nil { return o, err }
	found, ok, err := a.payments.findByExternalReference(ctx, o.PublicID, token)
	if err != nil || !ok { return o, err }
	found.Phone = o.Phone
	found.Name = o.Name
	found.CreatedAt = o.CreatedAt
	found.Email = o.Email
	found.PasswordCipher = o.PasswordCipher
	found.MPTokenCipher = o.MPTokenCipher
	found.MPAccountID = o.MPAccountID
	found.AmountCents = o.AmountCents
	if err := a.store.put(found); err != nil { return o, err }
	return found, nil
}


func (a *app) recoverPayment(w http.ResponseWriter, r *http.Request) {
	if !a.recoverLimiter.allow(clientIP(r)) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error":"muitas tentativas; aguarde antes de tentar novamente"})
		return
	}
	var req recoverPaymentRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"dados inválidos"})
		return
	}
	phone := normalizePhone(req.Phone)
	if len(phone) < 10 || len(phone) > 13 || len(req.Password) < 8 || len(req.Password) > 72 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"telefone ou senha inválidos"})
		return
	}
	if !a.recoverPhoneLimiter.allow(phone) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error":"muitas tentativas para este telefone; aguarde 15 minutos"})
		return
	}
	a.billingMu.Lock()
	defer a.billingMu.Unlock()
	o, err := a.store.latestRecoverableOrder(phone)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error":"não encontramos uma cobrança ativa para esse telefone"})
		return
	}
	passwordCipher := o.PasswordCipher
	if acct, ok := a.store.getAccount(phone); ok && acct.PasswordCipher != "" {
		passwordCipher = acct.PasswordCipher
		if o.Status == "approved" && o.Provisioned && !acct.ExpiresAt.After(time.Now().UTC()) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error":"não há cobrança ativa para esse telefone; faça uma nova compra se o acesso venceu"})
			return
		}
	}
	if passwordCipher == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error":"telefone ou senha não conferem"})
		return
	}
	storedPassword, err := a.vault.open(passwordCipher)
	if err != nil || subtle.ConstantTimeCompare([]byte(storedPassword), []byte(req.Password)) != 1 {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error":"telefone ou senha não conferem"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	if o.Status == "creating" && a.providerCheckDue(o, time.Now().UTC()) {
		recovered, recoverErr := a.recoverCreating(ctx, o)
		a.markProviderChecked(o.PublicID, time.Now().UTC())
		if recoverErr == nil {
			o = recovered
			if o.Status == "creating" && o.ProviderID == "" && time.Since(o.CreatedAt) > 5*time.Minute {
				o.Status = "creation_failed"
				_ = a.store.put(o)
			}
		}
		o, _ = a.store.get(o.PublicID)
	}
	if (o.Status == "pending" || o.Status == "approved") && a.providerCheckDue(o, time.Now().UTC()) && o.ProviderID != "" {
		status, approvedAt, statusErr := a.providerStatus(ctx, o)
		if statusErr == nil {
			if status == "pending" && o.Provider == "mercadopago" && time.Since(o.CreatedAt) > 40*time.Minute { status = "expired" }
			_ = a.applyProviderStatus(ctx, o, status, approvedAt)
		} else { a.markProviderChecked(o.PublicID, time.Now().UTC()) }
		o, _ = a.store.get(o.PublicID)
	}
	if o.Status == "creation_failed" || o.Status == "expired" || o.Status == "rejected" || o.Status == "refunded" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error":"essa cobrança não está mais ativa; se houve débito, procure o administrador antes de pagar novamente"})
		return
	}
	writeJSON(w, http.StatusOK, publicPayment(o))
}


func (a *app) getPayment(w http.ResponseWriter, r *http.Request) {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip == "" { ip = r.RemoteAddr }
	if !a.pollLimiter.allow(ip) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error":"rate limit exceeded"})
		return
	}
	a.billingMu.Lock()
	defer a.billingMu.Unlock()
	o, err := a.store.get(r.PathValue("id"))
	if err != nil {
		if errors.Is(err, errNotFound) { writeJSON(w, http.StatusNotFound, map[string]string{"error":"payment not found"}); return }
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"payment lookup failed"})
		return
	}
	if o.Status == "creating" && a.providerCheckDue(o, time.Now().UTC()) {
		recovered, recoverErr := a.recoverCreating(r.Context(), o)
		a.markProviderChecked(o.PublicID, time.Now().UTC())
		if recoverErr == nil {
			o = recovered
			if o.Status == "creating" && o.ProviderID == "" && time.Since(o.CreatedAt) > 5*time.Minute {
				o.Status = "creation_failed"
				_ = a.store.put(o)
			}
		}
	}
	if (o.Status == "pending" || o.Status == "approved") && a.providerCheckDue(o, time.Now().UTC()) && o.ProviderID != "" {
		status, approvedAt, statusErr := a.providerStatus(r.Context(), o)
		if statusErr == nil {
			if status == "pending" && o.Provider == "mercadopago" && time.Since(o.CreatedAt) > 40*time.Minute { status = "expired" }
			_ = a.applyProviderStatus(r.Context(), o, status, approvedAt)
			o, _ = a.store.get(o.PublicID)
		} else { a.markProviderChecked(o.PublicID, time.Now().UTC()) }
	}
	if o.Status == "approved" && !o.Provisioned {
		if err := a.provisionOrder(r.Context(), o); err != nil { log.Printf("Hotspot provisioning retry pending for payment %s", o.PublicID) }
		o, _ = a.store.get(o.PublicID)
	}
	writeJSON(w, http.StatusOK, publicPayment(o))
}

func (a *app) applyProviderStatus(ctx context.Context, o order, status string, approvedAt time.Time) error {
	if status == "" { return nil }
	if status == o.Status {
		now := time.Now().UTC()
		a.markProviderChecked(o.PublicID, now)
		if status == "approved" && !approvedAt.IsZero() && !o.ApprovedAt.Equal(approvedAt) {
			o.ApprovedAt = approvedAt
			o.LastProviderCheckAt = now
			return a.store.put(o)
		}
		return nil
	}
	if o.Status == "refunded" || o.Status == "rejected" || o.Status == "expired" { return nil }
	if o.Status == "approved" && status == "pending" { return nil }
	o.Status = status
	now := time.Now().UTC()
	o.LastProviderCheckAt = now
	a.markProviderChecked(o.PublicID, now)
	if status == "approved" {
		if !approvedAt.IsZero() { o.ApprovedAt = approvedAt } else if o.ApprovedAt.IsZero() { o.ApprovedAt = now }
	}
	if status == "refunded" && o.ReversedAt.IsZero() { o.ReversedAt = now }
	if err := a.store.put(o); err != nil { return err }
	if (status == "refunded" || status == "rejected") && o.Provisioned {
		return a.reverseGrant(ctx, o)
	}
	return nil
}

func (a *app) provisionOrder(ctx context.Context, o order) error {
	current, err := a.store.get(o.PublicID)
	if err != nil { return err }
	if current.Status != "approved" || current.Provisioned { return nil }
	if current.ApprovedAt.IsZero() { current.ApprovedAt = time.Now().UTC() }
	password, err := a.vault.open(current.PasswordCipher)
	if err != nil { return err }
	acct, exists := a.store.getAccount(current.Phone)
	if exists {
		oldPassword, err := a.vault.open(acct.PasswordCipher)
		if err != nil || subtle.ConstantTimeCompare([]byte(oldPassword), []byte(password)) != 1 {
			return errors.New("account password mismatch; manual review required")
		}
		if len(acct.Grants) == 0 && acct.LegacyUntil.IsZero() && !acct.ExpiresAt.IsZero() {
			acct.LegacyUntil = acct.ExpiresAt
		}
	} else {
		acct = account{Phone:current.Phone, PasswordCipher:current.PasswordCipher}
	}
	if acct.Email == "" { acct.Email = current.Email }
	if !hasGrant(acct.Grants, current.PublicID) {
		acct.Grants = append(acct.Grants, paymentGrant{PaymentID:current.PublicID, ApprovedAt:current.ApprovedAt})
	}
	acct.ExpiresAt, acct.LastPaymentID = recomputeExpiry(acct)
	if acct.ExpiresAt.IsZero() || !acct.ExpiresAt.After(time.Now().UTC()) {
		return errors.New("approved payment did not produce an active entitlement")
	}
	comment := "hotspot-pix expires=" + acct.ExpiresAt.Format(time.RFC3339) + " payment=" + acct.LastPaymentID
	userID, err := a.router.upsertUser(ctx, current.Phone, password, a.profile, comment, acct.RouterOSUserID)
	if err != nil { return err }
	acct.RouterOSUserID = userID
	acct.Disabled = false
	if err := a.store.putAccountWithPaymentExpiry(acct); err != nil { return err }
	current.AccessExpiresAt = acct.ExpiresAt
	current.Provisioned = true
	current.ProvisioningError = ""
	if err := a.store.put(current); err != nil { return err }
	return nil
}

func hasGrant(grants []paymentGrant, paymentID string) bool {
	for _, grant := range grants { if grant.PaymentID == paymentID { return true } }
	return false
}

func recomputeExpiry(acct account) (time.Time, string) {
	expiry := acct.LegacyUntil
	lastID := ""
	grants := append([]paymentGrant(nil), acct.Grants...)
	sort.Slice(grants, func(i, j int) bool { return grants[i].ApprovedAt.Before(grants[j].ApprovedAt) })
	for _, grant := range grants {
		if grant.Reversed || grant.ApprovedAt.IsZero() { continue }
		if expiry.Before(grant.ApprovedAt) { expiry = grant.ApprovedAt }
		expiry = expiry.Add(24*time.Hour)
		lastID = grant.PaymentID
	}
	return expiry, lastID
}

func (a *app) reverseGrant(ctx context.Context, o order) error {
	acct, ok := a.store.getAccount(o.Phone)
	if !ok { return nil }
	for i := range acct.Grants {
		if acct.Grants[i].PaymentID == o.PublicID { acct.Grants[i].Reversed = true }
	}
	acct.ExpiresAt, acct.LastPaymentID = recomputeExpiry(acct)
	now := time.Now().UTC()
	if acct.ExpiresAt.After(now) {
		password, err := a.vault.open(acct.PasswordCipher)
		if err != nil { return err }
		comment := "hotspot-pix expires=" + acct.ExpiresAt.Format(time.RFC3339) + " payment=" + acct.LastPaymentID
		id, err := a.router.upsertUser(ctx, acct.Phone, password, a.profile, comment, acct.RouterOSUserID)
		if err != nil { return err }
		acct.RouterOSUserID = id
		acct.Disabled = false
	} else {
		if err := a.router.disableAndDisconnect(ctx, acct.Phone, acct.RouterOSUserID); err != nil { return err }
		acct.Disabled = true
	}
	if err := a.store.putAccount(acct); err != nil { return err }
	o.ReversalApplied = true
	return a.store.put(o)
}

func (a *app) runWorker() {
	ticker := time.NewTicker(30*time.Second)
	defer ticker.Stop()
	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		a.reconcile(ctx)
		cancel()
	}
}

func (a *app) reconcile(ctx context.Context) {
	a.billingMu.Lock()
	defer a.billingMu.Unlock()
	now := time.Now().UTC()
	for _, o := range a.store.listOrders() {
		if o.Status == "creating" && a.providerCheckDue(o, now) {
			recovered, err := a.recoverCreating(ctx, o)
			a.markProviderChecked(o.PublicID, now)
			if err == nil {
				o = recovered
				if o.Status == "creating" && now.Sub(o.CreatedAt) > 5*time.Minute && o.ProviderID == "" {
					o.Status = "creation_failed"
					_ = a.store.put(o)
				}
			}
		}
		if (o.Status == "pending" || o.Status == "approved") && a.providerCheckDue(o, now) && o.ProviderID != "" {
			status, approvedAt, statusErr := a.providerStatus(ctx, o)
			if statusErr == nil {
				if status == "pending" && o.Provider == "mercadopago" && o.Status == "pending" && now.Sub(o.CreatedAt) > 40*time.Minute { status = "expired" }
				_ = a.applyProviderStatus(ctx, o, status, approvedAt)
			} else { a.markProviderChecked(o.PublicID, now) }
		}
		latest, err := a.store.get(o.PublicID)
		if err != nil { continue }
		if latest.Status == "approved" && !latest.Provisioned {
			if err := a.provisionOrder(ctx, latest); err != nil { log.Printf("provisioning retry pending for order %s", latest.PublicID) }
		}
		if (latest.Status == "refunded" || latest.Status == "rejected") && latest.Provisioned && !latest.ReversalApplied {
			_ = a.reverseGrant(ctx, latest)
		}
	}
	for _, acct := range a.store.listAccounts() {
		if !acct.Disabled && !acct.ExpiresAt.IsZero() && !now.Before(acct.ExpiresAt) {
			if err := a.router.disableAndDisconnect(ctx, acct.Phone, acct.RouterOSUserID); err != nil {
				log.Printf("expiry enforcement retry pending for account")
				continue
			}
			acct.Disabled = true
			if err := a.store.putAccount(acct); err != nil { log.Printf("could not persist account expiry state") }
		}
	}
	if a.lastPrune.IsZero() || now.Sub(a.lastPrune) >= 24*time.Hour {
		if err := a.store.pruneSensitive(now); err != nil { log.Printf("sensitive data cleanup failed") } else { a.lastPrune = now }
	}
}


func (a *app) providerCheckDue(o order, now time.Time) bool {
	if o.Status == "approved" {
		reconciliationEnd := o.AccessExpiresAt
		if reconciliationEnd.IsZero() { reconciliationEnd = o.CreatedAt }
		if now.After(reconciliationEnd.Add(180*24*time.Hour)) { return false }
	}
	interval := 30*time.Second
	if o.Status == "approved" {
		interval = time.Hour
		currentExpiry := o.AccessExpiresAt
		if a.store != nil {
			if acct, ok := a.store.getAccount(o.Phone); ok { currentExpiry = acct.ExpiresAt }
		}
		if !currentExpiry.IsZero() && now.After(currentExpiry) { interval = 6*time.Hour }
	}
	last := a.providerChecks[o.PublicID]
	if last.IsZero() { last = o.LastProviderCheckAt }
	return last.IsZero() || now.Sub(last) >= interval
}

func (a *app) markProviderChecked(id string, at time.Time) {
	if a.providerChecks == nil { a.providerChecks = make(map[string]time.Time) }
	a.providerChecks[id] = at
	if len(a.providerChecks) > 10000 {
		for key, checkedAt := range a.providerChecks {
			if at.Sub(checkedAt) > 30*24*time.Hour { delete(a.providerChecks, key) }
		}
	}
}

func normalizePhone(s string) string {
	var b strings.Builder
	for _, r := range s { if r >= '0' && r <= '9' { b.WriteRune(r) } }
	return b.String()
}

func validPhone(s string) bool { return len(s) >= 10 && len(s) <= 13 }

func validCPF(s string) bool {
	if len(s) != 11 { return false }
	allSame := true
	for i := 1; i < len(s); i++ { if s[i] != s[0] { allSame = false; break } }
	if allSame { return false }
	sum := 0
	for i := 0; i < 9; i++ { sum += int(s[i]-'0')*(10-i) }
	rem := sum%11
	d1 := 0
	if rem >= 2 { d1 = 11-rem }
	if int(s[9]-'0') != d1 { return false }
	sum = 0
	for i := 0; i < 10; i++ { sum += int(s[i]-'0')*(11-i) }
	rem = sum%11
	d2 := 0
	if rem >= 2 { d2 = 11-rem }
	return int(s[10]-'0') == d2
}

func validEmail(s string) bool {
	if len(s) < 5 || len(s) > 254 { return false }
	at := strings.LastIndexByte(s, '@')
	return at > 0 && at < len(s)-3 && strings.Contains(s[at+1:], ".")
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
