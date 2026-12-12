package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const infinitePayCheckoutBase = "https://api.checkout.infinitepay.io"

type infinitePayLinkRequest struct {
	Handle string `json:"handle,omitempty"`
	Items []struct {
		Description string `json:"description"`
		Price int64 `json:"price"`
		Quantity int `json:"quantity"`
	} `json:"items"`
	OrderNSU string `json:"order_nsu"`
	RedirectURL string `json:"redirect_url,omitempty"`
	Webhook struct { URL string `json:"url"`; Events []string `json:"events"` } `json:"webhook,omitempty"`
	Customer struct {
		Name string `json:"name,omitempty"`
		Email string `json:"email,omitempty"`
		PhoneNumber string `json:"phone_number,omitempty"`
	} `json:"customer,omitempty"`
	Options struct {
		SinglePayment bool `json:"single_payment"`
		ValidUntil string `json:"valid_until"`
		PaymentMethodsEnabled []string `json:"payment_methods_enabled"`
	} `json:"options"`
}

func (p *paymentClient) createInfinitePay(ctx context.Context, req createPaymentRequest, publicID string) (order, error) {
	p.mu.RLock()
	handle, apiKey := p.infiniteHandle, p.infiniteAPIKey
	redirectURL, webhookURL := p.infiniteRedirectURL, p.infiniteWebhookURL
	httpClient, price := p.http, p.priceCents
	p.mu.RUnlock()
	if handle == "" || apiKey == "" {
		return order{}, fmt.Errorf("InfinitePay handle and API Key are not configured")
	}
	if httpClient == nil || price < 100 {
		return order{}, fmt.Errorf("payment service is not configured")
	}
	body := infinitePayLinkRequest{
		Handle: handle,
		OrderNSU: publicID,
		RedirectURL: redirectURL,
		
	}
	body.Webhook.URL = webhookURL
	body.Webhook.Events = []string{"created", "paid", "settled", "canceled", "refunded", "payment_failed"}
	body.Items = append(body.Items, struct {
		Description string `json:"description"`
		Price int64 `json:"price"`
		Quantity int `json:"quantity"`
	}{Description:"ErnestoNet — acesso à internet por 24 horas", Price:price, Quantity:1})
	body.Customer.Name = req.Name
	body.Customer.Email = req.Email
	if req.Phone != "" { body.Customer.PhoneNumber = "+55" + req.Phone }
	body.Options.SinglePayment = true
	body.Options.ValidUntil = time.Now().UTC().Add(35*time.Minute).Format(time.RFC3339)
	body.Options.PaymentMethodsEnabled = []string{"pix"}
	raw, err := json.Marshal(body)
	if err != nil { return order{}, err }
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.infiniteBaseURLValue()+"/links", bytes.NewReader(raw))
	if err != nil { return order{}, err }
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Api-Key", apiKey)
	resp, err := httpClient.Do(httpReq)
	if err != nil { return order{}, err }
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return order{}, fmt.Errorf("InfinitePay link creation returned HTTP %d", resp.StatusCode)
	}
	var result map[string]json.RawMessage
	if err := json.NewDecoder(io.LimitReader(resp.Body, 512*1024)).Decode(&result); err != nil { return order{}, err }
	link := ""
	for _, key := range []string{"url", "link", "checkout_url", "payment_url"} {
		if rawValue := result[key]; len(rawValue) > 0 {
			_ = json.Unmarshal(rawValue, &link)
			if link != "" { break }
		}
	}
	if !strings.HasPrefix(link, "https://") {
		return order{}, fmt.Errorf("InfinitePay did not return a valid HTTPS checkout URL")
	}
	now := time.Now().UTC()
	return order{
		PublicID:publicID, ProviderID:publicID, Provider:"infinitepay",
		ProviderHandle:handle, Name:req.Name, Phone:req.Phone, Email:req.Email,
		Status:"pending", AmountCents:price, TicketURL:link,
		CreatedAt:now, UpdatedAt:now,
	}, nil
}

type infinitePayCheckRequest struct {
	Handle string `json:"handle"`
	OrderNSU string `json:"order_nsu"`
	TransactionNSU string `json:"transaction_nsu"`
	Slug string `json:"slug"`
}

type infinitePayCheckResponse struct {
	Success bool `json:"success"`
	Paid bool `json:"paid"`
	Amount int64 `json:"amount"`
	PaidAmount int64 `json:"paid_amount"`
	CaptureMethod string `json:"capture_method"`
}

func (p *paymentClient) checkInfinitePay(ctx context.Context, handle, apiKey, orderNSU, transactionNSU, slug string, expectedAmount int64) (bool, error) {
	if handle == "" || orderNSU == "" || transactionNSU == "" || slug == "" || apiKey == "" {
		return false, fmt.Errorf("InfinitePay confirmation is missing required transaction identifiers")
	}
	body, err := json.Marshal(infinitePayCheckRequest{Handle:handle, OrderNSU:orderNSU, TransactionNSU:transactionNSU, Slug:slug})
	if err != nil { return false, err }
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.infiniteBaseURLValue()+"/payment_check", bytes.NewReader(body))
	if err != nil { return false, err }
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Api-Key", apiKey)
	resp, err := p.http.Do(req)
	if err != nil { return false, err }
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return false, fmt.Errorf("InfinitePay payment_check returned HTTP %d", resp.StatusCode)
	}
	var result infinitePayCheckResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 256*1024)).Decode(&result); err != nil { return false, err }
	if !result.Success || !result.Paid { return false, nil }
	// InfinitePay documents amount as the original order amount. paid_amount may
	// legitimately be higher when card installment fees are passed to the buyer.
	if result.Amount != expectedAmount {
		return false, fmt.Errorf("InfinitePay confirmed a different original order amount")
	}
	return true, nil
}

func (a *app) infinitePayCredentialsForOrder(o order) (string, string, error) {
	handle := o.ProviderHandle
	if handle == "" {
		handle, _ = a.store.getInfinitePayConfig()
	}
	if o.ProviderCredentialCipher != "" {
		key, err := a.vault.open(o.ProviderCredentialCipher)
		return handle, key, err
	}
	_, cipher := a.store.getInfinitePayConfig()
	if cipher == "" { return handle, "", fmt.Errorf("InfinitePay credential is unavailable") }
	key, err := a.vault.open(cipher)
	return handle, key, err
}

type infinitePayNotice struct {
	OrderNSU string `json:"order_nsu"`
	InvoiceSlug string `json:"invoice_slug"`
	Slug string `json:"slug"`
	TransactionNSU string `json:"transaction_nsu"`
	Event string `json:"event"`
	EventType string `json:"event_type"`
	Type string `json:"type"`
}

func (a *app) confirmInfinitePayNotice(w http.ResponseWriter, r *http.Request, notice infinitePayNotice) {
	orderNSU := strings.TrimSpace(notice.OrderNSU)
	slug := strings.TrimSpace(notice.InvoiceSlug)
	if slug == "" { slug = strings.TrimSpace(notice.Slug) }
	transactionNSU := strings.TrimSpace(notice.TransactionNSU)
	if orderNSU == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"referência do pedido InfinitePay ausente"})
		return
	}
	if notice.Event == "refunded" || notice.Event == "canceled" {
		// The InfinitePay Checkout API does not expose a signed event or a
		// documented refund-status query. Flag it for an administrator, but
		// never revoke or grant access based only on this unsigned notification.
		if o, err := a.store.get(orderNSU); err == nil && o.Provider == "infinitepay" {
			o.ProviderReviewRequired = true
			_ = a.store.put(o)
		}
		writeJSON(w, http.StatusAccepted, map[string]string{"status":"requires_provider_reconciliation"})
		return
	}
	if slug == "" || transactionNSU == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"identificadores da transação InfinitePay ausentes"})
		return
	}
	a.billingMu.Lock()
	defer a.billingMu.Unlock()
	o, err := a.store.get(orderNSU)
	if err != nil || o.Provider != "infinitepay" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error":"pedido InfinitePay não encontrado"})
		return
	}
	o.ProviderSlug = slug
	o.TransactionNSU = transactionNSU
	if err := a.store.put(o); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"não foi possível salvar os dados de confirmação"})
		return
	}
	handle, apiKey, err := a.infinitePayCredentialsForOrder(o)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error":"credencial InfinitePay indisponível"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	paid, err := a.payments.checkInfinitePay(ctx, handle, apiKey, o.PublicID, transactionNSU, slug, o.AmountCents)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error":"não foi possível confirmar a transação diretamente com a InfinitePay"})
		return
	}
	if !paid {
		writeJSON(w, http.StatusAccepted, map[string]string{"status":"pending"})
		return
	}
	if err := a.applyProviderStatus(ctx, o, "approved", time.Now().UTC()); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"pagamento confirmado, mas não foi possível atualizar o acesso"})
		return
	}
	latest, _ := a.store.get(o.PublicID)
	if err := a.provisionOrder(ctx, latest); err != nil {
		writeJSON(w, http.StatusAccepted, map[string]string{"status":"approved_provisioning_pending"})
		return
	}
	latest, _ = a.store.get(o.PublicID)
	writeJSON(w, http.StatusOK, publicPayment(latest))
}

func (a *app) infinitePayWebhook(w http.ResponseWriter, r *http.Request) {
	if a.webhookLimiter != nil && !a.webhookLimiter.allow(clientIP(r)) { writeJSON(w, http.StatusTooManyRequests, map[string]string{"error":"muitas notificações; tente novamente"}); return }
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	var notice infinitePayNotice
	if err := json.NewDecoder(r.Body).Decode(&notice); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"notificação inválida"})
		return
	}
	if notice.Event == "" { notice.Event = notice.EventType }
	if notice.Event == "" { notice.Event = notice.Type }
	if notice.Event == "" { notice.Event = r.Header.Get("X-InfinitePay-Event") }
	notice.Event = strings.ToLower(strings.TrimSpace(notice.Event))
	orderNSU := strings.TrimSpace(notice.OrderNSU)
	if orderNSU == "" { writeJSON(w, http.StatusBadRequest, map[string]string{"error":"order_nsu ausente"}); return }
	o, err := a.store.get(orderNSU)
	if err != nil || o.Provider != "infinitepay" { writeJSON(w, http.StatusBadRequest, map[string]string{"error":"pedido não reconhecido"}); return }
	if notice.Event == "refunded" {
		o.ProviderReviewRequired = true
		if err := a.store.put(o); err != nil { writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"não foi possível registrar alerta"}); return }
		writeJSON(w, http.StatusOK, map[string]string{"received":"true","status":"requires_provider_review"})
		return
	}
	if notice.Event == "canceled" || notice.Event == "created" || notice.Event == "payment_failed" {
		writeJSON(w, http.StatusOK, map[string]string{"received":"true","status":"no_access_change"})
		return
	}
	slug := strings.TrimSpace(notice.InvoiceSlug)
	if slug == "" { slug = strings.TrimSpace(notice.Slug) }
	transactionNSU := strings.TrimSpace(notice.TransactionNSU)
	if slug == "" || transactionNSU == "" {
		if notice.Event == "" {
			writeJSON(w, http.StatusOK, map[string]string{"received":"true","status":"no_access_change"})
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invoice_slug/transaction_nsu ausentes"})
		return
	}
	o.ProviderSlug = slug
	o.TransactionNSU = transactionNSU
	if err := a.store.put(o); err != nil { writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"não foi possível salvar a referência da transação"}); return }
	// Acknowledge promptly. The periodic worker and the customer polling path
	// independently call payment_check; this webhook payload never grants access.
	writeJSON(w, http.StatusOK, map[string]string{"received":"true","status":"verification_queued"})
}

func (a *app) infinitePayReturn(w http.ResponseWriter, r *http.Request) {
	if a.webhookLimiter != nil && !a.webhookLimiter.allow(clientIP(r)) { writeJSON(w, http.StatusTooManyRequests, map[string]string{"error":"muitas tentativas; aguarde"}); return }
	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	var notice infinitePayNotice
	if err := json.NewDecoder(r.Body).Decode(&notice); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"retorno de pagamento inválido"})
		return
	}
	a.confirmInfinitePayNotice(w, r, notice)
}
