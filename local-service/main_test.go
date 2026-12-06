package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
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

func TestCORSAllowsOnlyConfiguredOrigin(t *testing.T) {
	a := &app{origin:"http://hotspot.test"}
	h := a.cors(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	allowed := httptest.NewRequest(http.MethodOptions, "/api/v1/payments", nil)
	allowed.Header.Set("Origin", "http://hotspot.test")
	allowed.Header.Set("Access-Control-Request-Method", "POST")
	allowedResult := httptest.NewRecorder()
	h.ServeHTTP(allowedResult, allowed)
	if allowedResult.Code != http.StatusNoContent { t.Fatalf("allowed origin got %d", allowedResult.Code) }
	if allowedResult.Header().Get("Access-Control-Allow-Origin") != "http://hotspot.test" { t.Fatal("missing CORS allow origin") }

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
