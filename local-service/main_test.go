package main

import (
	"bytes"
	"encoding/json"
	"encoding/base64"
	"strings"
	"context"
	"time"
	"encoding/pem"
	"net/http"
	"net"
	"net/http/httptest"
	"path/filepath"
	"os"
	"testing"
)

func TestPasswordVaultEncryptsAndDecrypts(t *testing.T) {
	key := "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
	vault, err := newPasswordVault(key)
	if err != nil { t.Fatal(err) }
	encrypted, err := vault.seal("correct horse battery staple")
	if err != nil { t.Fatal(err) }
	if encrypted == "correct horse battery staple" { t.Fatal("password was not encrypted") }
	decrypted, err := vault.open(encrypted)
	if err != nil { t.Fatal(err) }
	if decrypted != "correct horse battery staple" { t.Fatal("password round trip failed") }
}

func TestValidCPF(t *testing.T) {
	if !validCPF("52998224725") { t.Fatal("known valid CPF rejected") }
	if validCPF("11111111111") || validCPF("12345678900") { t.Fatal("invalid CPF accepted") }
}

func TestNormalizePhone(t *testing.T) {
	if got := normalizePhone("(51) 99999-8888"); got != "51999998888" { t.Fatalf("unexpected normalized phone: %s", got) }
	if !validPhone("51999998888") { t.Fatal("valid Brazilian phone rejected") }
	if validPhone("123") { t.Fatal("short phone accepted") }
}

func TestNormalizeStatus(t *testing.T) {
	cases := map[string]string{
		"approved":"approved",
		"cancelled":"rejected",
		"rejected":"rejected",
		"refunded":"refunded",
		"charged_back":"refunded",
		"partially_refunded":"refunded",
		"expired":"expired",
		"in_process":"pending",
		"unknown":"pending",
	}
	for input, want := range cases {
		if got := normalizeStatus(input); got != want {
			t.Errorf("normalizeStatus(%q)=%q, want %q", input, got, want)
		}
	}
}

func TestValidEmail(t *testing.T) {
	for _, email := range []string{"a@b.com", "customer@example.com"} {
		if !validEmail(email) { t.Errorf("validEmail(%q) should be true", email) }
	}
	for _, email := range []string{"", "x", "a@", "@b.com", "a@b"} {
		if validEmail(email) { t.Errorf("validEmail(%q) should be false", email) }
	}
}

func TestFileStorePersistsOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db", "orders.json")
	s, err := newFileStore(path)
	if err != nil { t.Fatal(err) }
	o := order{PublicID:"opaque-test-id", ProviderID:"123", Status:"pending"}
	if err := s.put(o); err != nil { t.Fatal(err) }
	s2, err := newFileStore(path)
	if err != nil { t.Fatal(err) }
	got, err := s2.get(o.PublicID)
	if err != nil { t.Fatal(err) }
	if got.ProviderID != o.ProviderID || got.Status != o.Status { t.Fatalf("unexpected persisted order: %+v", got) }
}

func TestFileStorePersistsAccountAndSettings(t *testing.T) {
	path:=filepath.Join(t.TempDir(),"db","state.json")
	s,err:=newFileStore(path)
	if err!=nil { t.Fatal(err) }
	expiry:=time.Now().UTC().Add(24*time.Hour).Truncate(time.Second)
	if err:=s.putAccount(account{Phone:"51999998888",PasswordCipher:"cipher",ExpiresAt:expiry}); err!=nil { t.Fatal(err) }
		s2,err:=newFileStore(path)
	if err!=nil { t.Fatal(err) }
	a,ok:=s2.getAccount("51999998888")
	if !ok || a.PasswordCipher!="cipher" || !a.ExpiresAt.Equal(expiry) { t.Fatalf("unexpected account: %+v",a) }
	}

func TestRouterOSRESTUpsertAndExpiryCalls(t *testing.T) {
	var deleted bool
	server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
		user,pass,ok:=r.BasicAuth()
		if !ok || user!="svc" || pass!="secret" { http.Error(w,"unauthorized",http.StatusUnauthorized); return }
		switch {
		case r.Method==http.MethodGet && strings.HasPrefix(r.URL.Path,"/ip/hotspot/user"):
			w.Header().Set("Content-Type","application/json")
			_,_=w.Write([]byte("[]"))
		case r.Method==http.MethodPut && r.URL.Path=="/ip/hotspot/user":
			w.Header().Set("Content-Type","application/json")
			_,_=w.Write([]byte("{\".id\":\"*A1\"}"))
		case r.Method==http.MethodPatch && r.URL.Path=="/ip/hotspot/user/*A1":
			w.WriteHeader(http.StatusOK)
		case r.Method==http.MethodGet && strings.HasPrefix(r.URL.Path,"/ip/hotspot/active"):
			w.Header().Set("Content-Type","application/json")
			_,_=w.Write([]byte("[{\".id\":\"*B2\"}]"))
		case r.Method==http.MethodDelete && r.URL.Path=="/ip/hotspot/active/*B2":
			deleted=true
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w,"unexpected route",http.StatusNotFound)
		}
	}))
	defer server.Close()
	cert:=pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:server.Certificate().Raw})
	caPath:=filepath.Join(t.TempDir(),"router-ca.pem")
	if err:=os.WriteFile(caPath,cert,0600); err!=nil { t.Fatal(err) }
	client,err:=newRouterOSClient(server.URL,"svc","secret",caPath)
	if err!=nil { t.Fatal(err) }
	id,err:=client.upsertUser(context.Background(),"51999998888","pass","plano-24h","test", "")
	if err!=nil { t.Fatal(err) }
	if id!="*A1" { t.Fatalf("unexpected RouterOS user ID: %s",id) }
	if err:=client.disableAndDisconnect(context.Background(),"51999998888",id); err!=nil { t.Fatal(err) }
	if !deleted { t.Fatal("active session was not deleted") }
}

func TestCORSAllowsOnlyConfiguredOrigin(t *testing.T) {
	a := &app{origin:"https://hotspot.test"}
	h := a.cors(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	allowed := httptest.NewRequest(http.MethodOptions, "/api/v1/payments", nil)
	allowed.Header.Set("Origin", "https://hotspot.test")
	allowed.Header.Set("Access-Control-Request-Method", "POST")
	allowedResult := httptest.NewRecorder()
	h.ServeHTTP(allowedResult, allowed)
	if allowedResult.Code != http.StatusNoContent { t.Fatalf("allowed origin got %d", allowedResult.Code) }
	if allowedResult.Header().Get("Access-Control-Allow-Origin") != "https://hotspot.test" { t.Fatal("missing CORS allow origin") }

	blocked := httptest.NewRequest(http.MethodOptions, "/api/v1/payments", nil)
	blocked.Header.Set("Origin", "https://evil.example")
	blockedResult := httptest.NewRecorder()
	h.ServeHTTP(blockedResult, blocked)
	if blockedResult.Code != http.StatusForbidden { t.Fatalf("foreign origin got %d", blockedResult.Code) }
}

func TestPublicPaymentDoesNotExposeProviderOrContact(t *testing.T) {
	o := order{PublicID:"opaque", ProviderID:"provider-secret-id", Email:"person@example.com", Phone:"5551234567", Status:"pending", AmountCents:1500}
	raw, err := json.Marshal(publicPayment(o))
	if err != nil { t.Fatal(err) }
	for _, forbidden := range []string{"provider-secret-id", "person@example.com", "5551234567"} {
		if contains(string(raw), forbidden) { t.Fatalf("public response exposed %q", forbidden) }
	}
}

func contains(s, sub string) bool {
	for i:=0; i+len(sub)<=len(s); i++ { if s[i:i+len(sub)]==sub { return true } }
	return false
}


func TestFileStoreRollsBackMemoryWhenOrderWriteFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db", "orders.json")
	s, err := newFileStore(path)
	if err != nil { t.Fatal(err) }
	s.path = filepath.Join(t.TempDir(), "missing", "orders.json")
	o := order{PublicID:"not-persisted", Status:"pending"}
	if err := s.put(o); err == nil { t.Fatal("expected persistence error") }
	if _, err := s.get(o.PublicID); err == nil { t.Fatal("failed order write remained in memory") }
}

func TestFileStoreRollsBackMemoryWhenAccountWriteFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db", "accounts.json")
	s, err := newFileStore(path)
	if err != nil { t.Fatal(err) }
	s.path = filepath.Join(t.TempDir(), "missing", "accounts.json")
	a := account{Phone:"51999998888", PasswordCipher:"cipher"}
	if err := s.putAccount(a); err == nil { t.Fatal("expected persistence error") }
	if _, ok := s.getAccount(a.Phone); ok { t.Fatal("failed account write remained in memory") }
}


func TestRecomputeExpiryUsesOnlyNonReversedPaymentGrants(t *testing.T) {
	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	acct := account{Grants: []paymentGrant{
		{PaymentID:"p1", ApprovedAt:base},
		{PaymentID:"p2", ApprovedAt:base.Add(2*time.Hour)},
	}}
	expiry, last := recomputeExpiry(acct)
	if want := base.Add(48*time.Hour); !expiry.Equal(want) || last != "p2" {
		t.Fatalf("both grants: expiry=%s last=%s; want %s p2", expiry, last, want)
	}
	acct.Grants[0].Reversed = true
	expiry, last = recomputeExpiry(acct)
	if want := base.Add(26*time.Hour); !expiry.Equal(want) || last != "p2" {
		t.Fatalf("after first reversal: expiry=%s last=%s; want %s p2", expiry, last, want)
	}
	acct.Grants[1].Reversed = true
	expiry, last = recomputeExpiry(acct)
	if !expiry.IsZero() || last != "" {
		t.Fatalf("all grants reversed: expiry=%s last=%s", expiry, last)
	}
}

func TestRecomputeExpiryPreservesLegacyEntitlement(t *testing.T) {
	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	legacy := base.Add(10*time.Hour)
	acct := account{LegacyUntil:legacy, Grants:[]paymentGrant{{PaymentID:"new", ApprovedAt:base.Add(5*time.Hour)}}}
	expiry, last := recomputeExpiry(acct)
	if want := legacy.Add(24*time.Hour); !expiry.Equal(want) || last != "new" {
		t.Fatalf("expiry=%s last=%s; want %s new", expiry, last, want)
	}
}

func TestParseAdminCIDRsRejectsWorld(t *testing.T) {
	if _, err := parseAdminCIDRs("0.0.0.0/0"); err == nil {
		t.Fatal("world-open admin CIDR accepted")
	}
	if _, err := parseAdminCIDRs("192.168.88.10/32"); err != nil {
		t.Fatalf("valid management host CIDR rejected: %v", err)
	}
}

func TestFileStorePersistsEncryptedMercadoPagoCredential(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db", "state.json")
	s, err := newFileStore(path)
	if err != nil { t.Fatal(err) }
	if err := s.setMPTokenCipher("ciphertext-only"); err != nil { t.Fatal(err) }
	s2, err := newFileStore(path)
	if err != nil { t.Fatal(err) }
	if got := s2.getMPTokenCipher(); got != "ciphertext-only" {
		t.Fatalf("stored credential cipher mismatch: %q", got)
	}
}

func TestPublicPaymentDoesNotExposeEncryptedSecrets(t *testing.T) {
	o := order{PublicID:"opaque", MPTokenCipher:"encrypted-merchant-token", PasswordCipher:"encrypted-password", Phone:"51999998888", Status:"pending"}
	raw, err := json.Marshal(publicPayment(o))
	if err != nil { t.Fatal(err) }
	for _, forbidden := range []string{"encrypted-merchant-token", "encrypted-password", "51999998888"} {
		if contains(string(raw), forbidden) { t.Fatalf("public payment exposed %q", forbidden) }
	}
}


func TestFileStorePrunesProvisionedPaymentPresentationData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db", "state.json")
	s, err := newFileStore(path)
	if err != nil { t.Fatal(err) }
	now := time.Now().UTC()
	o := order{
		PublicID:"paid-order", Phone:"51999998888", Email:"client@example.com",
		PasswordCipher:"encrypted-password", MPTokenCipher:"encrypted-token",
		Status:"approved", Provisioned:true, QRCode:"pix-code", QRCodeBase64:"base64",
		TicketURL:"https://ticket.invalid", AccessExpiresAt:now.Add(24*time.Hour),
		CreatedAt:now, UpdatedAt:now,
	}
	if err := s.put(o); err != nil { t.Fatal(err) }
	if err := s.pruneSensitive(now.Add(time.Minute)); err != nil { t.Fatal(err) }
	got, err := s.get(o.PublicID)
	if err != nil { t.Fatal(err) }
	if got.QRCode != "" || got.QRCodeBase64 != "" || got.TicketURL != "" || got.Email != "" || got.PasswordCipher != "" {
		t.Fatalf("transient payment data was not pruned: %+v", got)
	}
	if got.MPTokenCipher == "" || got.Phone == "" {
		t.Fatal("reconciliation data was pruned too early")
	}
	if err := s.pruneSensitive(now.Add(182*24*time.Hour)); err != nil { t.Fatal(err) }
	got, err = s.get(o.PublicID)
	if err != nil { t.Fatal(err) }
	if got.MPTokenCipher != "" || got.Phone != "" {
		t.Fatal("old payment credential or phone was retained beyond reconciliation window")
	}
}


func TestProviderPollingThrottleUsesMemoryForUnchangedStatuses(t *testing.T) {
	a := &app{providerChecks: make(map[string]time.Time)}
	now := time.Now().UTC()
	o := order{PublicID:"pending-1", Status:"pending", CreatedAt:now}
	if !a.providerCheckDue(o, now) { t.Fatal("first pending check should be due") }
	a.markProviderChecked(o.PublicID, now)
	if a.providerCheckDue(o, now.Add(10*time.Second)) { t.Fatal("pending check ran before 30 seconds") }
	if !a.providerCheckDue(o, now.Add(31*time.Second)) { t.Fatal("pending check should be due after 30 seconds") }
	o.Status = "approved"
	o.AccessExpiresAt = now.Add(24*time.Hour)
	a.markProviderChecked(o.PublicID, now)
	if a.providerCheckDue(o, now.Add(30*time.Minute)) { t.Fatal("approved check ran before one hour") }
	if !a.providerCheckDue(o, now.Add(61*time.Minute)) { t.Fatal("approved check should be due after one hour") }
}


func TestStoreRotatesTokensOnlyForSameMerchantOrders(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db", "state.json")
	s, err := newFileStore(path)
	if err != nil { t.Fatal(err) }
	if err := s.setMPTokenInfo("global-old", 101); err != nil { t.Fatal(err) }
	for _, o := range []order{
		{PublicID:"pending-same", MPTokenCipher:"old-same", MPAccountID:101, Status:"pending"},
		{PublicID:"approved-same", MPTokenCipher:"old-same", MPAccountID:101, Status:"approved"},
		{PublicID:"pending-other", MPTokenCipher:"old-other", MPAccountID:202, Status:"pending"},
		{PublicID:"refunded-same", MPTokenCipher:"old-terminal", MPAccountID:101, Status:"refunded"},
	} {
		if err := s.put(o); err != nil { t.Fatal(err) }
	}
	if err := s.setMPTokenInfo("global-new", 101); err != nil { t.Fatal(err) }
	for id, want := range map[string]string{
		"pending-same":"global-new",
		"approved-same":"global-new",
		"pending-other":"old-other",
		"refunded-same":"old-terminal",
	} {
		got, err := s.get(id)
		if err != nil { t.Fatal(err) }
		if got.MPTokenCipher != want { t.Fatalf("%s token=%q want=%q", id, got.MPTokenCipher, want) }
	}
	if s.getMPTokenCipher() != "global-new" || s.getMPAccountID() != 101 {
		t.Fatal("global merchant credential metadata was not updated")
	}
}


func TestStoreSyncsCurrentAccountExpiryToAllApprovedCredits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db", "state.json")
	s, err := newFileStore(path)
	if err != nil { t.Fatal(err) }
	for _, o := range []order{
		{PublicID:"a1", Phone:"51999998888", Status:"approved", AccessExpiresAt:time.Now()},
		{PublicID:"a2", Phone:"51999998888", Status:"approved", AccessExpiresAt:time.Now()},
		{PublicID:"b1", Phone:"51911112222", Status:"approved", AccessExpiresAt:time.Now()},
	} {
		if err := s.put(o); err != nil { t.Fatal(err) }
	}
	expiry := time.Now().UTC().Add(72*time.Hour)
	acct := account{Phone:"51999998888", PasswordCipher:"cipher", ExpiresAt:expiry}
	if err := s.putAccountWithPaymentExpiry(acct); err != nil { t.Fatal(err) }
	for _, id := range []string{"a1","a2"} {
		o, err := s.get(id)
		if err != nil { t.Fatal(err) }
		if !o.AccessExpiresAt.Equal(expiry) { t.Fatalf("%s expiry=%s want=%s", id, o.AccessExpiresAt, expiry) }
	}
	other, err := s.get("b1")
	if err != nil { t.Fatal(err) }
	if other.AccessExpiresAt.Equal(expiry) { t.Fatal("another phone's payment expiry was modified") }
}


func TestPaymentCreateAndStatusValidateMerchantResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" { t.Errorf("missing bearer token") }
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/payments":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":12345, "status":"pending", "external_reference":"order-1",
				"transaction_amount":15.0, "currency_id":"BRL",
				"point_of_interaction":map[string]any{"transaction_data":map[string]any{
					"qr_code":"pix-copy", "qr_code_base64":"cXJjb2Rl",
				}},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/payments/12345":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":12345, "status":"approved", "external_reference":"order-1",
				"transaction_amount":15.0, "currency_id":"BRL", "date_approved":"2026-12-05T12:00:00.000-03:00",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := &paymentClient{token:"test-token", baseURL:server.URL, http:server.Client(), priceCents:1500}
	created, err := client.create(context.Background(), createPaymentRequest{Email:"test@example.com", CPF:"52998224725"}, "order-1", "test-token")
	if err != nil { t.Fatal(err) }
	if created.ProviderID != "12345" || created.QRCode != "pix-copy" { t.Fatalf("unexpected created order: %+v", created) }
	status, approvedAt, err := client.status(context.Background(), "12345", "test-token", "order-1", 1500)
	if err != nil || status != "approved" { t.Fatalf("status=%q err=%v", status, err) }
	if approvedAt.IsZero() || approvedAt.UTC().Format(time.RFC3339) != "2026-12-05T15:00:00Z" { t.Fatalf("unexpected provider approval time: %s", approvedAt) }
	if _, _, err := client.status(context.Background(), "12345", "test-token", "different-order", 1500); err == nil {
		t.Fatal("payment status accepted a mismatched external reference")
	}
}

func TestPaymentStatusRejectsWrongAmountOrCurrency(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":55, "status":"approved", "external_reference":"order-55",
			"transaction_amount":10.0, "currency_id":"BRL",
		})
	}))
	defer server.Close()
	client := &paymentClient{baseURL:server.URL, http:server.Client()}
	if _, _, err := client.status(context.Background(), "55", "token", "order-55", 1500); err == nil {
		t.Fatal("payment with wrong amount was accepted")
	}
}


func TestAdminMiddlewareRequiresAllowedIPAndPassword(t *testing.T) {
	_, network, err := net.ParseCIDR("192.168.99.10/32")
	if err != nil { t.Fatal(err) }
	salt, hash, err := newAdminPasswordHash("a-very-long-test-admin-password")
	if err != nil { t.Fatal(err) }
	a := &app{
		adminUsername:"admin",
		adminPasswordSalt:salt,
		adminPasswordHash:hash,
		adminCIDRs:[]*net.IPNet{network},
		adminLimiter:newRateLimiter(10, time.Minute),
	}
	handler := a.adminOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "https://admin.example/admin", nil)
	req.RemoteAddr = "192.168.99.10:50000"
	req.SetBasicAuth("admin", "a-very-long-test-admin-password")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent { t.Fatalf("allowed admin status=%d", rec.Code) }

	req = httptest.NewRequest(http.MethodGet, "https://admin.example/admin", nil)
	req.RemoteAddr = "192.168.99.11:50000"
	req.SetBasicAuth("admin", "a-very-long-test-admin-password")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound { t.Fatalf("unlisted IP status=%d", rec.Code) }

	req = httptest.NewRequest(http.MethodGet, "https://admin.example/admin", nil)
	req.RemoteAddr = "192.168.99.10:50000"
	req.SetBasicAuth("admin", "wrong-password")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized { t.Fatalf("wrong password status=%d", rec.Code) }
}


func TestRecoverPaymentRequiresPasswordAndReturnsOnlyPublicFields(t *testing.T) {
	key := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32))
	vault, err := newPasswordVault(key)
	if err != nil { t.Fatal(err) }
	cipher, err := vault.seal("correct-horse-123")
	if err != nil { t.Fatal(err) }
	store, err := newFileStore(filepath.Join(t.TempDir(), "db", "state.json"))
	if err != nil { t.Fatal(err) }
	order := order{
		PublicID:"recover-order-1", Phone:"51999998888", PasswordCipher:cipher,
		Status:"pending", AmountCents:1500, QRCode:"pix-copy-value",
		QRCodeBase64:"cXJjb2Rl", CreatedAt:time.Now().UTC(),
	}
	if err := store.put(order); err != nil { t.Fatal(err) }
	a := &app{vault:vault, store:store, recoverLimiter:newRateLimiter(5,time.Minute), recoverPhoneLimiter:newRateLimiter(5,15*time.Minute), providerChecks:make(map[string]time.Time)}
	body, _ := json.Marshal(recoverPaymentRequest{Phone:"51999998888",Password:"wrong-password"})
	req := httptest.NewRequest(http.MethodPost,"https://portal.example/api/v1/payments/recover",bytes.NewReader(body))
	req.RemoteAddr = "192.0.2.10:12345"
	rec := httptest.NewRecorder()
	a.recoverPayment(rec,req)
	if rec.Code != http.StatusUnauthorized { t.Fatalf("wrong password status=%d",rec.Code) }

	body, _ = json.Marshal(recoverPaymentRequest{Phone:"51999998888",Password:"correct-horse-123"})
	req = httptest.NewRequest(http.MethodPost,"https://portal.example/api/v1/payments/recover",bytes.NewReader(body))
	req.RemoteAddr = "192.0.2.10:12345"
	rec = httptest.NewRecorder()
	a.recoverPayment(rec,req)
	if rec.Code != http.StatusOK { t.Fatalf("valid recovery status=%d body=%s",rec.Code,rec.Body.String()) }
	var got publicPaymentResponse
	if err := json.Unmarshal(rec.Body.Bytes(),&got); err != nil { t.Fatal(err) }
	if got.ID != order.PublicID || got.QRCode != order.QRCode || got.Status != "pending" { t.Fatalf("unexpected recovery response: %+v",got) }
	if strings.Contains(rec.Body.String(),"51999998888") || strings.Contains(rec.Body.String(),"correct-horse-123") { t.Fatal("recovery response leaked account credentials") }
}


func TestPublicConfigDisablesPixUntilTokenConfigured(t *testing.T) {
	a := &app{payments:&paymentClient{priceCents:1500}}
	req := httptest.NewRequest(http.MethodGet,"https://portal.example/api/v1/config",nil)
	rec := httptest.NewRecorder()
	a.publicConfig(rec,req)
	if rec.Code != http.StatusOK { t.Fatalf("status=%d",rec.Code) }
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(),&got); err != nil { t.Fatal(err) }
	if got["pix_enabled"] != false { t.Fatalf("pix_enabled should be false: %v",got) }
	if got["price_cents"] != float64(1500) { t.Fatalf("price_cents=%v",got["price_cents"]) }
}


func TestRecomputeExpiryIncludesAdministratorGrant(t *testing.T) {
	base := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	acct := account{Grants:[]paymentGrant{{PaymentID:"paid-1",ApprovedAt:base.Add(-48*time.Hour)}}}
	acct.Grants = append(acct.Grants,paymentGrant{PaymentID:"admin-1",ApprovedAt:base,Manual:true})
	expiry, last := recomputeExpiry(acct)
	if want := base.Add(24*time.Hour); !expiry.Equal(want) || last != "admin-1" { t.Fatalf("manual grant expiry=%s last=%s want=%s",expiry,last,want) }
	acct.Grants = append(acct.Grants,paymentGrant{PaymentID:"paid-2",ApprovedAt:base.Add(time.Hour)})
	expiry, last = recomputeExpiry(acct)
	if want := base.Add(48*time.Hour); !expiry.Equal(want) || last != "paid-2" { t.Fatalf("paid renewal after manual grant: expiry=%s last=%s want=%s",expiry,last,want) }
}
