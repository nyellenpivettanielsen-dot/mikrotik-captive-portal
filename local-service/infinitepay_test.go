package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInfinitePayCreateLinkUsesServerPriceAndSinglePayment(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/links" { t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path) }
		if r.Header.Get("X-Api-Key") != "inchk_test_key" { t.Fatal("InfinitePay API key missing") }
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil { t.Fatal(err) }
		if body["handle"] != "ernestonet" || body["order_nsu"] != "order-123" { t.Fatalf("unexpected order identity: %#v", body) }
		items, ok := body["items"].([]any)
		if !ok || len(items) != 1 { t.Fatalf("expected one item: %#v", body["items"]) }
		item := items[0].(map[string]any)
		if item["price"] != float64(1500) || item["quantity"] != float64(1) { t.Fatalf("server price mismatch: %#v", item) }
		options := body["options"].(map[string]any)
		if options["single_payment"] != true { t.Fatal("checkout link must be single payment") }
		if !strings.Contains(options["valid_until"].(string), "T") { t.Fatal("checkout link must have an expiry") }
		if body["redirect_url"] != "https://portal.example/login.html" { t.Fatalf("redirect URL missing: %#v", body) }
		webhook := body["webhook"].(map[string]any)
		if webhook["url"] != "https://portal.example:8444/api/v1/webhooks/infinitepay" { t.Fatalf("webhook URL missing: %#v", webhook) }
		events := webhook["events"].([]any)
		if len(events) != 4 { t.Fatalf("expected paid, settled, refunded and canceled events: %#v", events) }
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"url":"https://checkout.infinitepay.io/pay/test"}`))
	}))
	defer server.Close()

	p := &paymentClient{
		http:server.Client(), priceCents:1500, infiniteHandle:"ernestonet",
		infiniteAPIKey:"inchk_test_key", infiniteBaseURL:server.URL,
		infiniteRedirectURL:"https://portal.example/login.html",
		infiniteWebhookURL:"https://portal.example:8444/api/v1/webhooks/infinitepay",
	}
	got, err := p.createInfinitePay(context.Background(), createPaymentRequest{Phone:"51999990000", Email:"customer@example.com"}, "order-123")
	if err != nil { t.Fatal(err) }
	if got.Provider != "infinitepay" || got.Status != "pending" || got.ProviderID != "order-123" { t.Fatalf("unexpected order: %+v", got) }
	if got.TicketURL != "https://checkout.infinitepay.io/pay/test" || got.AmountCents != 1500 { t.Fatalf("unexpected checkout: %+v", got) }
}

func TestInfinitePayPaymentCheckConfirmsOriginalAmountNotPaidAmount(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/payment_check" || r.Method != http.MethodPost { t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path) }
		if r.Header.Get("X-Api-Key") != "inchk_test_key" { t.Fatal("API key missing from confirmation") }
		var body infinitePayCheckRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil { t.Fatal(err) }
		if body.Handle != "ernestonet" || body.OrderNSU != "order-123" || body.TransactionNSU != "txn-123" || body.Slug != "slug-123" {
			t.Fatalf("unexpected confirmation identity: %+v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"paid":true,"amount":1500,"paid_amount":1530,"capture_method":"credit_card"}`))
	}))
	defer server.Close()

	p := &paymentClient{http:server.Client(), infiniteBaseURL:server.URL}
	paid, err := p.checkInfinitePay(context.Background(), "ernestonet", "inchk_test_key", "order-123", "txn-123", "slug-123", 1500)
	if err != nil { t.Fatal(err) }
	if !paid { t.Fatal("confirmed payment should be paid") }
}

func TestInfinitePayPaymentCheckRejectsMismatchedOrderAmount(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"paid":true,"amount":1499,"paid_amount":1499}`))
	}))
	defer server.Close()
	p := &paymentClient{http:server.Client(), infiniteBaseURL:server.URL}
	paid, err := p.checkInfinitePay(context.Background(), "ernestonet", "inchk_test_key", "order-123", "txn-123", "slug-123", 1500)
	if err == nil || paid { t.Fatal("payment with mismatched original amount must not be accepted") }
}


func TestInfinitePayWebhookNeverGrantsWithoutServerSideCheck(t *testing.T) {
	store, err := newFileStore(t.TempDir()+"/state.json")
	if err != nil { t.Fatal(err) }
	o := order{PublicID:"order-123",ProviderID:"order-123",Provider:"infinitepay",Phone:"51999990000",Status:"pending",AmountCents:1500}
	if err := store.put(o); err != nil { t.Fatal(err) }
	a := &app{store:store}
	body := strings.NewReader(`{"order_nsu":"order-123","invoice_slug":"slug-123","transaction_nsu":"txn-123","event":"paid"}`)
	req := httptest.NewRequest(http.MethodPost,"https://portal.example:8444/api/v1/webhooks/infinitepay",body)
	req.RemoteAddr = "198.51.100.10:44321"
	rec := httptest.NewRecorder()
	a.infinitePayWebhook(rec,req)
	if rec.Code != http.StatusOK { t.Fatalf("webhook status=%d body=%s",rec.Code,rec.Body.String()) }
	stored, err := store.get("order-123")
	if err != nil { t.Fatal(err) }
	if stored.Status != "pending" || stored.Provisioned { t.Fatalf("unsigned webhook granted access: %+v",stored) }
	if stored.ProviderSlug != "slug-123" || stored.TransactionNSU != "txn-123" { t.Fatalf("transaction identifiers were not persisted: %+v",stored) }
}

func TestInfinitePayRefundWebhookOnlyFlagsManualReview(t *testing.T) {
	store, err := newFileStore(t.TempDir()+"/state.json")
	if err != nil { t.Fatal(err) }
	o := order{PublicID:"order-456",ProviderID:"order-456",Provider:"infinitepay",Status:"approved",Provisioned:true,AmountCents:1500}
	if err := store.put(o); err != nil { t.Fatal(err) }
	a := &app{store:store}
	body := strings.NewReader(`{"order_nsu":"order-456","event":"refunded"}`)
	req := httptest.NewRequest(http.MethodPost,"https://portal.example:8444/api/v1/webhooks/infinitepay",body)
	req.RemoteAddr = "198.51.100.10:44321"
	rec := httptest.NewRecorder()
	a.infinitePayWebhook(rec,req)
	if rec.Code != http.StatusOK { t.Fatalf("refund webhook status=%d",rec.Code) }
	stored, err := store.get("order-456")
	if err != nil { t.Fatal(err) }
	if !stored.ProviderReviewRequired || stored.Status != "approved" { t.Fatalf("refund notice should flag review without changing payment state: %+v",stored) }
}
