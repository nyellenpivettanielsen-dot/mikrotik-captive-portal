package main

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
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
	limiter *rateLimiter
	pollLimiter *rateLimiter
	createMu sync.Mutex
}

func main() {
	token:=strings.TrimSpace(os.Getenv("MP_ACCESS_TOKEN"))
	if token=="" { log.Fatal("MP_ACCESS_TOKEN is required") }
	portalOrigin:=strings.TrimRight(strings.TrimSpace(os.Getenv("PORTAL_ORIGIN")),"/")
	if !strings.HasPrefix(portalOrigin,"https://") { log.Fatal("PORTAL_ORIGIN must use HTTPS with a trusted certificate") }
	certFile:=strings.TrimSpace(os.Getenv("TLS_CERT_FILE"))
	keyFile:=strings.TrimSpace(os.Getenv("TLS_KEY_FILE"))
	if certFile=="" || keyFile=="" { log.Fatal("TLS_CERT_FILE and TLS_KEY_FILE are required; plaintext checkout is disabled") }
	vault,err:=newPasswordVault(strings.TrimSpace(os.Getenv("DATA_ENCRYPTION_KEY")))
	if err!=nil { log.Fatal(err) }
	router,err:=newRouterOSClient(
		os.Getenv("ROUTEROS_REST_URL"),
		os.Getenv("ROUTEROS_USERNAME"),
		os.Getenv("ROUTEROS_PASSWORD"),
		os.Getenv("ROUTEROS_CA_FILE"),
	)
	if err!=nil { log.Fatal(err) }
	storePath:=envOr("DATA_FILE","/var/lib/hotspot/orders.json")
	store,err:=newFileStore(storePath)
	if err!=nil { log.Fatalf("open payment store: %v",err) }
	client:=&http.Client{Timeout:12*time.Second}
	a:=&app{
		payments:&paymentClient{token:token,http:client,priceCents:envOr("PRICE_CENTS","1500")},
		router:router,vault:vault,store:store,origin:portalOrigin,
		profile:envOr("HOTSPOT_PROFILE","plano-24h"),
		limiter:newRateLimiter(10,time.Minute),pollLimiter:newRateLimiter(30,time.Minute),
	}
	go a.runWorker()
	mux:=http.NewServeMux()
	mux.HandleFunc("GET /healthz",a.health)
	mux.HandleFunc("POST /api/v1/payments",a.createPayment)
	mux.HandleFunc("GET /api/v1/payments/{id}",a.getPayment)
	server:=&http.Server{Addr:envOr("LISTEN_ADDR",":8443"),Handler:a.cors(mux),
		ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,
		WriteTimeout:15*time.Second,IdleTimeout:60*time.Second,
		TLSConfig:&tls.Config{MinVersion:tls.VersionTLS12}}
	log.Printf("local payment API listening with HTTPS")
	log.Fatal(server.ListenAndServeTLS(certFile,keyFile))
}

func envOr(key,fallback string) string {
	if v:=strings.TrimSpace(os.Getenv(key)); v!="" { return v }
	return fallback
}

func (a *app) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
		origin:=r.Header.Get("Origin")
		if origin!="" && origin==a.origin {
			w.Header().Set("Access-Control-Allow-Origin",a.origin)
			w.Header().Set("Vary","Origin")
			w.Header().Set("Access-Control-Allow-Methods","GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers","Content-Type")
		}
		if r.Method==http.MethodOptions {
			if origin=="" || origin!=a.origin { http.Error(w,"origin not allowed",http.StatusForbidden); return }
			w.WriteHeader(http.StatusNoContent); return
		}
		if origin!="" && origin!=a.origin { http.Error(w,"origin not allowed",http.StatusForbidden); return }
		next.ServeHTTP(w,r)
	})
}

func (a *app) health(w http.ResponseWriter,r *http.Request) {
	writeJSON(w,http.StatusOK,map[string]string{"status":"ok"})
}

type createPaymentRequest struct {
	Email string `json:"email"`
	Phone string `json:"phone"`
	CPF string `json:"cpf"`
	Password string `json:"password"`
}

func (a *app) createPayment(w http.ResponseWriter,r *http.Request) {
	ip,_,_:=net.SplitHostPort(r.RemoteAddr)
	if ip=="" { ip=r.RemoteAddr }
	if !a.limiter.allow(ip) { writeJSON(w,http.StatusTooManyRequests,map[string]string{"error":"rate limit exceeded"}); return }
	r.Body=http.MaxBytesReader(w,r.Body,8*1024)
	var req createPaymentRequest
	dec:=json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err:=dec.Decode(&req); err!=nil { writeJSON(w,http.StatusBadRequest,map[string]string{"error":"invalid request"}); return }
	req.Email=strings.TrimSpace(req.Email)
	req.Phone=normalizePhone(req.Phone)
	req.CPF=normalizePhone(req.CPF)
	if !validEmail(req.Email) || !validPhone(req.Phone) || !validCPF(req.CPF) || len(req.Password)<8 || len(req.Password)>72 {
		writeJSON(w,http.StatusBadRequest,map[string]string{"error":"valid email, CPF, Brazilian phone and password (8–72 characters) are required"}); return
	}
	a.createMu.Lock()
	defer a.createMu.Unlock()
	if a.store.hasPendingPhone(req.Phone) {
		writeJSON(w,http.StatusConflict,map[string]string{"error":"there is already a pending payment for this phone"}); return
	}
	account,exists:=a.store.getAccount(req.Phone)
	if exists {
		oldPassword,err:=a.vault.open(account.PasswordCipher)
		if err!=nil || subtle.ConstantTimeCompare([]byte(oldPassword),[]byte(req.Password))!=1 {
			writeJSON(w,http.StatusUnauthorized,map[string]string{"error":"phone or password is incorrect"}); return
		}
	} else {
		id,err:=a.router.findUser(r.Context(),req.Phone)
		if err!=nil { writeJSON(w,http.StatusServiceUnavailable,map[string]string{"error":"Hotspot service temporarily unavailable"}); return }
		if id!="" {
			writeJSON(w,http.StatusConflict,map[string]string{"error":"this phone is already registered; contact the administrator to migrate the account"}); return
		}
	}
	ciphertext,err:=a.vault.seal(req.Password)
	if err!=nil { writeJSON(w,http.StatusInternalServerError,map[string]string{"error":"could not secure account data"}); return }
	order,err:=a.payments.create(r.Context(),req)
	if err!=nil {
		log.Printf("payment creation failed: %v",err)
		writeJSON(w,http.StatusBadGateway,map[string]string{"error":"payment provider unavailable"}); return
	}
	order.PasswordCipher=ciphertext
	if err:=a.store.put(order); err!=nil {
		log.Printf("payment persistence failed")
		writeJSON(w,http.StatusInternalServerError,map[string]string{"error":"could not persist payment"}); return
	}
	writeJSON(w,http.StatusCreated,publicPayment(order))
}

func (a *app) getPayment(w http.ResponseWriter,r *http.Request) {
	ip,_,_:=net.SplitHostPort(r.RemoteAddr)
	if ip=="" { ip=r.RemoteAddr }
	if !a.pollLimiter.allow(ip) { writeJSON(w,http.StatusTooManyRequests,map[string]string{"error":"rate limit exceeded"}); return }
	order,err:=a.store.get(r.PathValue("id"))
	if err!=nil {
		if errors.Is(err,errNotFound) { writeJSON(w,http.StatusNotFound,map[string]string{"error":"payment not found"}); return }
		writeJSON(w,http.StatusInternalServerError,map[string]string{"error":"payment lookup failed"}); return
	}
	if order.Status=="pending" {
		status,err:=a.payments.status(r.Context(),order.ProviderID)
		if err!=nil { writeJSON(w,http.StatusServiceUnavailable,map[string]string{"error":"payment status temporarily unavailable"}); return }
		if status!=order.Status || order.LastProviderCheckAt.IsZero() {
			order.Status=status
			order.LastProviderCheckAt=time.Now().UTC()
			if err:=a.store.put(order); err!=nil { writeJSON(w,http.StatusInternalServerError,map[string]string{"error":"could not persist payment status"}); return }
		}
	}
	if order.Status=="approved" && !order.Provisioned {
		if err:=a.provisionOrder(r.Context(),order); err!=nil { log.Printf("Hotspot provisioning pending for payment %s",order.PublicID) }
		order,_=a.store.get(order.PublicID)
	}
	writeJSON(w,http.StatusOK,publicPayment(order))
}

func (a *app) provisionOrder(ctx context.Context,o order) error {
	current,err:=a.store.get(o.PublicID)
	if err!=nil { return err }
	if current.Status!="approved" || current.Provisioned { return nil }
	acct,exists:=a.store.getAccount(current.Phone)
	now:=time.Now().UTC()
	if current.AccessExpiresAt.IsZero() {
		if exists && acct.ExpiresAt.After(now) { current.AccessExpiresAt=acct.ExpiresAt.Add(24*time.Hour) } else { current.AccessExpiresAt=now.Add(24*time.Hour) }
		if err:=a.store.put(current); err!=nil { return err }
	}
	password,err:=a.vault.open(current.PasswordCipher)
	if err!=nil { return err }
	if exists {
		oldPassword,err:=a.vault.open(acct.PasswordCipher)
		if err!=nil || subtle.ConstantTimeCompare([]byte(oldPassword),[]byte(password))!=1 {
			return errors.New("account password mismatch; manual review required")
		}
	}
	comment:="hotspot-pix expires="+current.AccessExpiresAt.Format(time.RFC3339)+" payment="+current.PublicID
	userID,err:=a.router.upsertUser(ctx,current.Phone,password,a.profile,comment,acct.RouterOSUserID)
	if err!=nil { return err }
	if !exists {
		acct=account{Phone:current.Phone,PasswordCipher:current.PasswordCipher}
	}
	acct.RouterOSUserID=userID
	acct.ExpiresAt=current.AccessExpiresAt
	acct.LastPaymentID=current.PublicID
	acct.Disabled=false
	if err:=a.store.putAccount(acct); err!=nil { return err }
	current.Provisioned=true
	current.ProvisioningError=""
	return a.store.put(current)
}

func (a *app) runWorker() {
	ticker:=time.NewTicker(15*time.Second)
	defer ticker.Stop()
	for range ticker.C {
		ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second)
		a.reconcile(ctx)
		cancel()
	}
}

func (a *app) reconcile(ctx context.Context) {
	for _,o:=range a.store.listOrders() {
		shouldCheck:=o.Status=="pending" || (o.Status=="approved" && (o.LastProviderCheckAt.IsZero() || time.Since(o.LastProviderCheckAt)>=5*time.Minute))
		if shouldCheck && o.ProviderID!="" {
			status,err:=a.payments.status(ctx,o.ProviderID)
			if err==nil {
				o.LastProviderCheckAt=time.Now().UTC()
				if status!=o.Status { o.Status=status }
				if err:=a.store.put(o); err!=nil { log.Printf("could not persist payment status") }
			}
		}
		latest,err:=a.store.get(o.PublicID)
		if err!=nil { continue }
		if latest.Status=="approved" && !latest.Provisioned {
			if err:=a.provisionOrder(ctx,latest); err!=nil { log.Printf("provisioning retry pending for order %s",latest.PublicID) }
			continue
		}
		if (latest.Status=="refunded" || latest.Status=="rejected") && latest.Provisioned {
			acct,ok:=a.store.getAccount(latest.Phone)
			if ok && acct.LastPaymentID==latest.PublicID && !acct.Disabled {
				if err:=a.router.disableAndDisconnect(ctx,acct.Phone,acct.RouterOSUserID); err!=nil {
					log.Printf("payment reversal enforcement retry pending")
				} else {
					acct.Disabled=true
					acct.ExpiresAt=time.Now().UTC()
					if err:=a.store.putAccount(acct); err!=nil { log.Printf("could not persist payment reversal state") }
				}
			}
		}
	}
	for _,acct:=range a.store.listAccounts() {
		if !acct.Disabled && !acct.ExpiresAt.IsZero() && !time.Now().UTC().Before(acct.ExpiresAt) {
			if err:=a.router.disableAndDisconnect(ctx,acct.Phone,acct.RouterOSUserID); err!=nil {
				log.Printf("expiry enforcement retry pending for account")
				continue
			}
			acct.Disabled=true
			if err:=a.store.putAccount(acct); err!=nil { log.Printf("could not persist account expiry state") }
		}
	}
}

func normalizePhone(s string) string {
	var b strings.Builder
	for _,r:=range s { if r>='0' && r<='9' { b.WriteRune(r) } }
	return b.String()
}

func validPhone(s string) bool { return len(s)>=10 && len(s)<=13 }

func validCPF(s string) bool {
	if len(s)!=11 { return false }
	allSame:=true
	for i:=1;i<len(s);i++ { if s[i]!=s[0] { allSame=false; break } }
	if allSame { return false }
	sum:=0
	for i:=0;i<9;i++ { sum+=int(s[i]-'0')*(10-i) }
	rem:=sum%11
	d1:=0
	if rem>=2 { d1=11-rem }
	if int(s[9]-'0')!=d1 { return false }
	sum=0
	for i:=0;i<10;i++ { sum+=int(s[i]-'0')*(11-i) }
	rem=sum%11
	d2:=0
	if rem>=2 { d2=11-rem }
	return int(s[10]-'0')==d2
}

func validEmail(s string) bool {
	if len(s)<5 || len(s)>254 { return false }
	at:=strings.LastIndexByte(s,'@')
	return at>0 && at<len(s)-3 && strings.Contains(s[at+1:],".")
}

func writeJSON(w http.ResponseWriter,code int,v any) {
	w.Header().Set("Content-Type","application/json; charset=utf-8")
	w.Header().Set("Cache-Control","no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
