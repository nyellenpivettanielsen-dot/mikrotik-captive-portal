package main

import (
	"bytes"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCustomerCanRegisterWithoutInternetEntitlementAndLoginDashboard(t *testing.T) {
	server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		w.Header().Set("Content-Type","application/json")
		switch r.URL.Path {
		case "/ip/hotspot/user","/ip/hotspot/active":
			_,_=w.Write([]byte("[]"))
		default:
			http.NotFound(w,r)
		}
	}))
	defer server.Close()
	cert:=pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:server.Certificate().Raw})
	caPath:=filepath.Join(t.TempDir(),"router-ca.pem")
	if err:=os.WriteFile(caPath,cert,0600);err!=nil{t.Fatal(err)}
	router,err:=newRouterOSClient(server.URL,"svc","secret",caPath)
	if err!=nil{t.Fatal(err)}
	vault,err:=newPasswordVault("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	if err!=nil{t.Fatal(err)}
	store,err:=newFileStore(filepath.Join(t.TempDir(),"state.json"))
	if err!=nil{t.Fatal(err)}
	a:=&app{router:router,vault:vault,store:store,deviceLimiter:newRateLimiter(20,time.Minute)}
	registerBody,_:=json.Marshal(registerAccountRequest{Name:"Cliente de Teste",Phone:"51999998888",Email:"cliente@example.com",Password:"password-123"})
	req:=httptest.NewRequest(http.MethodPost,"https://portal.example/api/v1/accounts/register",bytes.NewReader(registerBody))
	req.RemoteAddr="192.0.2.10:12345"
	rec:=httptest.NewRecorder()
	a.registerAccount(rec,req)
	if rec.Code!=http.StatusCreated{t.Fatalf("register status=%d body=%s",rec.Code,rec.Body.String())}
	acct,ok:=store.getAccount("51999998888")
	if !ok||acct.Name!="Cliente de Teste"||!acct.Disabled||!acct.ExpiresAt.IsZero(){t.Fatalf("new account must not receive internet entitlement: %+v",acct)}
	loginBody,_:=json.Marshal(map[string]string{"phone":"51999998888","password":"password-123"})
	req=httptest.NewRequest(http.MethodPost,"https://portal.example/api/v1/accounts/dashboard",bytes.NewReader(loginBody))
	req.RemoteAddr="192.0.2.10:12345"
	rec=httptest.NewRecorder()
	a.accountDashboard(rec,req)
	if rec.Code!=http.StatusOK{t.Fatalf("dashboard status=%d body=%s",rec.Code,rec.Body.String())}
	var dashboard map[string]any
	if err:=json.Unmarshal(rec.Body.Bytes(),&dashboard);err!=nil{t.Fatal(err)}
	if dashboard["status"]!="no_plan"{t.Fatalf("new account dashboard status=%v",dashboard["status"])}
	if dashboard["name"]!="Cliente de Teste"{t.Fatalf("dashboard name=%v",dashboard["name"])}
	loginBody,_=json.Marshal(map[string]string{"phone":"51999998888","password":"incorrect-password"})
	req=httptest.NewRequest(http.MethodPost,"https://portal.example/api/v1/accounts/dashboard",bytes.NewReader(loginBody))
	req.RemoteAddr="192.0.2.10:12345"
	rec=httptest.NewRecorder()
	a.accountDashboard(rec,req)
	if rec.Code!=http.StatusUnauthorized{t.Fatalf("wrong password status=%d",rec.Code)}
}


func TestAdminCanStoreAndSelectInfinitePayWithoutExposingKey(t *testing.T) {
	store, err := newFileStore(filepath.Join(t.TempDir(), "state.json"))
	if err != nil { t.Fatal(err) }
	vault, err := newPasswordVault("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	if err != nil { t.Fatal(err) }
	payments := &paymentClient{}
	a := &app{store:store, vault:vault, payments:payments}
	body := bytes.NewBufferString(`{"handle":"$ernestonet","api_key":"inchk_secret_test_key"}`)
	req := httptest.NewRequest(http.MethodPost, "https://portal.example/admin/api/infinitepay", body)
	req.Header.Set("Origin", "https://portal.example")
	req.RemoteAddr = "192.0.2.10:12345"
	rec := httptest.NewRecorder()
	a.adminSetInfinitePay(rec, req)
	if rec.Code != http.StatusOK { t.Fatalf("setup status=%d body=%s", rec.Code, rec.Body.String()) }
	if store.getPaymentProvider() != "infinitepay" || payments.currentProvider() != "infinitepay" { t.Fatal("InfinitePay should be selected after configuration") }
	handle, cipher := store.getInfinitePayConfig()
	if handle != "ernestonet" || cipher == "" || cipher == "inchk_secret_test_key" { t.Fatalf("credential was not encrypted: handle=%q cipher=%q", handle, cipher) }
	key, err := vault.open(cipher)
	if err != nil || key != "inchk_secret_test_key" { t.Fatal("stored InfinitePay key could not be decrypted") }
	if contains(rec.Body.String(), "inchk_secret_test_key") { t.Fatal("API key leaked in admin response") }
}
