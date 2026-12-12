package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const mpBaseURL = "https://api.mercadopago.com"

func (p *paymentClient) baseURLValue() string {
	if p.baseURL != "" { return strings.TrimRight(p.baseURL, "/") }
	return mpBaseURL
}

func (p *paymentClient) infiniteBaseURLValue() string {
	if p.infiniteBaseURL != "" { return strings.TrimRight(p.infiniteBaseURL, "/") }
	return infinitePayCheckoutBase
}

type paymentClient struct {
	mu sync.RWMutex
	token string
	baseURL string
	infiniteBaseURL string
	http *http.Client
	priceCents int64
	provider string
	infiniteHandle string
	infiniteAPIKey string
	infiniteRedirectURL string
	infiniteWebhookURL string
}

type mpCreateResponse struct {
	ID int64 `json:"id"`
	Status string `json:"status"`
	DateApproved string `json:"date_approved"`
	ExternalReference string `json:"external_reference"`
	TransactionAmount float64 `json:"transaction_amount"`
	CurrencyID string `json:"currency_id"`
	PointOfInteraction struct {
		TransactionData struct {
			QRCode string `json:"qr_code"`
			QRCodeBase64 string `json:"qr_code_base64"`
			TicketURL string `json:"ticket_url"`
		} `json:"transaction_data"`
	} `json:"point_of_interaction"`
}

type mpStatusResponse struct {
	ID int64 `json:"id"`
	Status string `json:"status"`
	DateApproved string `json:"date_approved"`
	ExternalReference string `json:"external_reference"`
	TransactionAmount float64 `json:"transaction_amount"`
	CurrencyID string `json:"currency_id"`
}

type mpSearchResponse struct {
	Results []struct {
		ID int64 `json:"id"`
		Status string `json:"status"`
		DateApproved string `json:"date_approved"`
		ExternalReference string `json:"external_reference"`
		TransactionAmount float64 `json:"transaction_amount"`
		CurrencyID string `json:"currency_id"`
		PointOfInteraction struct {
			TransactionData struct {
				QRCode string `json:"qr_code"`
				QRCodeBase64 string `json:"qr_code_base64"`
				TicketURL string `json:"ticket_url"`
			} `json:"transaction_data"`
		} `json:"point_of_interaction"`
	} `json:"results"`
}

type mpAccountResponse struct {
	ID int64 `json:"id"`
	Nickname string `json:"nickname"`
	Email string `json:"email"`
}

type order struct {
	PublicID string `json:"public_id"`
	Name string `json:"name,omitempty"`
	ProviderID string `json:"provider_id"`
	Phone string `json:"phone"`
	Email string `json:"email,omitempty"`
	PasswordCipher string `json:"password_cipher,omitempty"`
	MPTokenCipher string `json:"mp_token_cipher,omitempty"`
	MPAccountID int64 `json:"mp_account_id,omitempty"`
	Provider string `json:"provider,omitempty"`
	ProviderCredentialCipher string `json:"provider_credential_cipher,omitempty"`
	ProviderHandle string `json:"provider_handle,omitempty"`
	ProviderSlug string `json:"provider_slug,omitempty"`
	TransactionNSU string `json:"transaction_nsu,omitempty"`
	ProviderReviewRequired bool `json:"provider_review_required,omitempty"`
	Status string `json:"status"`
	AmountCents int64 `json:"amount_cents"`
	QRCode string `json:"qr_code,omitempty"`
	QRCodeBase64 string `json:"qr_code_base64,omitempty"`
	TicketURL string `json:"ticket_url,omitempty"`
	AccessExpiresAt time.Time `json:"access_expires_at,omitempty"`
	ApprovedAt time.Time `json:"approved_at,omitempty"`
	ReversedAt time.Time `json:"reversed_at,omitempty"`
	LastProviderCheckAt time.Time `json:"last_provider_check_at,omitempty"`
	Provisioned bool `json:"provisioned"`
	ReversalApplied bool `json:"reversal_applied,omitempty"`
	ProvisioningError string `json:"provisioning_error,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type createPaymentBody struct {
	TransactionAmount float64 `json:"transaction_amount"`
	Description string `json:"description"`
	PaymentMethodID string `json:"payment_method_id"`
	Payer struct {
		Email string `json:"email"`
		Identification struct {
			Type string `json:"type"`
			Number string `json:"number"`
		} `json:"identification"`
	} `json:"payer"`
	ExternalReference string `json:"external_reference"`
	DateOfExpiration string `json:"date_of_expiration"`
}

func (p *paymentClient) setToken(token string) {
	p.mu.Lock()
	p.token = strings.TrimSpace(token)
	p.mu.Unlock()
}

func (p *paymentClient) currentToken() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.token
}

func (p *paymentClient) currentProvider() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.provider == "" { return "mercadopago" }
	return p.provider
}

func (p *paymentClient) setProvider(provider string) {
	p.mu.Lock()
	p.provider = provider
	p.mu.Unlock()
}

func (p *paymentClient) setInfinitePayConfig(handle, apiKey string) {
	p.mu.Lock()
	p.infiniteHandle = strings.TrimSpace(handle)
	p.infiniteAPIKey = strings.TrimSpace(apiKey)
	p.mu.Unlock()
}

func (p *paymentClient) infinitePayConfig() (string, string) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.infiniteHandle, p.infiniteAPIKey
}

func (p *paymentClient) create(ctx context.Context, req createPaymentRequest, publicID, token string) (order, error) {
	if p.currentProvider() == "infinitepay" { return p.createInfinitePay(ctx, req, publicID) }
	if token == "" { return order{}, fmt.Errorf("Mercado Pago token is not configured") }
	if p.priceCents < 100 { return order{}, fmt.Errorf("invalid PRICE_CENTS") }
	body := createPaymentBody{
		TransactionAmount: float64(p.priceCents)/100,
		Description: "Acesso Hotspot — 24 horas",
		PaymentMethodID: "pix",
		ExternalReference: publicID,
		DateOfExpiration: time.Now().UTC().Add(30*time.Minute).Format(time.RFC3339),
	}
	body.Payer.Email = req.Email
	body.Payer.Identification.Type = "CPF"
	body.Payer.Identification.Number = req.CPF
	raw, err := json.Marshal(body)
	if err != nil { return order{}, err }
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURLValue()+"/v1/payments", bytes.NewReader(raw))
	if err != nil { return order{}, err }
	httpReq.Header.Set("Authorization", "Bearer "+token)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Idempotency-Key", publicID)
	resp, err := p.http.Do(httpReq)
	if err != nil { return order{}, err }
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return order{}, fmt.Errorf("Mercado Pago create returned HTTP %d", resp.StatusCode)
	}
	var result mpCreateResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1024*1024)).Decode(&result); err != nil { return order{}, err }
	if result.ID == 0 || result.ExternalReference != publicID || result.CurrencyID != "BRL" ||
		int64(result.TransactionAmount*100+0.5) != p.priceCents ||
		result.PointOfInteraction.TransactionData.QRCode == "" {
		return order{}, fmt.Errorf("provider response missing Pix data")
	}
	now := time.Now().UTC()
	status := normalizeStatus(result.Status)
	o := order{
		PublicID: publicID, ProviderID: strconv.FormatInt(result.ID, 10), Provider:"mercadopago",
		Name:req.Name, Email: req.Email, Phone: req.Phone, Status: status,
		AmountCents: p.priceCents,
		QRCode: result.PointOfInteraction.TransactionData.QRCode,
		QRCodeBase64: result.PointOfInteraction.TransactionData.QRCodeBase64,
		TicketURL: result.PointOfInteraction.TransactionData.TicketURL,
		CreatedAt: now, UpdatedAt: now,
	}
	if status == "approved" { o.ApprovedAt = parseApprovalTime(result.DateApproved, now) }
	return o, nil
}

func (p *paymentClient) status(ctx context.Context, providerID, token, expectedReference string, expectedAmount int64) (string, time.Time, error) {
	if token == "" { return "", time.Time{}, fmt.Errorf("payment credential unavailable") }
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURLValue()+"/v1/payments/"+providerID, nil)
	if err != nil { return "", time.Time{}, err }
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := p.http.Do(req)
	if err != nil { return "", time.Time{}, err }
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", time.Time{}, fmt.Errorf("Mercado Pago status returned HTTP %d", resp.StatusCode)
	}
	var result mpStatusResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 256*1024)).Decode(&result); err != nil { return "", time.Time{}, err }
	expectedID, parseErr := strconv.ParseInt(providerID, 10, 64)
	if parseErr != nil || result.ID != expectedID || result.ExternalReference != expectedReference ||
		result.CurrencyID != "BRL" || int64(result.TransactionAmount*100+0.5) != expectedAmount {
		return "", time.Time{}, fmt.Errorf("Mercado Pago payment identity or amount did not match the local order")
	}
	return normalizeStatus(result.Status), parseApprovalTime(result.DateApproved, time.Time{}), nil
}


func (p *paymentClient) findByExternalReference(ctx context.Context, reference, token string) (order, bool, error) {
	if token == "" { return order{}, false, fmt.Errorf("payment credential unavailable") }
	endpoint := p.baseURLValue() + "/v1/payments/search?external_reference=" + url.QueryEscape(reference)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil { return order{}, false, err }
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := p.http.Do(req)
	if err != nil { return order{}, false, err }
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return order{}, false, fmt.Errorf("Mercado Pago search returned HTTP %d", resp.StatusCode)
	}
	var result mpSearchResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1024*1024)).Decode(&result); err != nil { return order{}, false, err }
	for _, item := range result.Results {
		if item.ID == 0 || item.ExternalReference != reference || item.CurrencyID != "BRL" ||
			int64(item.TransactionAmount*100+0.5) != p.priceCents { continue }
		now := time.Now().UTC()
		o := order{
			PublicID: reference,
			ProviderID: strconv.FormatInt(item.ID, 10),
			Status: normalizeStatus(item.Status),
			QRCode: item.PointOfInteraction.TransactionData.QRCode,
			QRCodeBase64: item.PointOfInteraction.TransactionData.QRCodeBase64,
			TicketURL: item.PointOfInteraction.TransactionData.TicketURL,
			CreatedAt: now,
			UpdatedAt: now,
		}
		if o.Status == "approved" { o.ApprovedAt = parseApprovalTime(item.DateApproved, now) }
		return o, true, nil
	}
	return order{}, false, nil
}

func (p *paymentClient) validateToken(ctx context.Context, token string) (mpAccountResponse, error) {
	if token == "" { return mpAccountResponse{}, fmt.Errorf("token is empty") }
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURLValue()+"/users/me", nil)
	if err != nil { return mpAccountResponse{}, err }
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := p.http.Do(req)
	if err != nil { return mpAccountResponse{}, err }
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return mpAccountResponse{}, fmt.Errorf("Mercado Pago rejected the credential (HTTP %d)", resp.StatusCode)
	}
	var account mpAccountResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 256*1024)).Decode(&account); err != nil { return mpAccountResponse{}, err }
	if account.ID == 0 { return mpAccountResponse{}, fmt.Errorf("Mercado Pago returned no account ID") }
	return account, nil
}


func parseApprovalTime(raw string, fallback time.Time) time.Time {
	if raw == "" { return fallback }
	if parsed, err := time.Parse(time.RFC3339Nano, raw); err == nil { return parsed.UTC() }
	if parsed, err := time.Parse(time.RFC3339, raw); err == nil { return parsed.UTC() }
	return fallback
}

func normalizeStatus(s string) string {
	switch strings.ToLower(s) {
	case "approved":
		return "approved"
	case "cancelled", "rejected":
		return "rejected"
	case "refunded", "charged_back", "partially_refunded":
		return "refunded"
	case "expired":
		return "expired"
	default:
		return "pending"
	}
}

func randomID() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil { return "", err }
	return hex.EncodeToString(b), nil
}

type publicPaymentResponse struct {
	ID string `json:"id"`
	Provider string `json:"provider,omitempty"`
	Status string `json:"status"`
	AmountCents int64 `json:"amount_cents"`
	QRCode string `json:"qr_code"`
	QRCodeBase64 string `json:"qr_code_base64"`
	TicketURL string `json:"ticket_url"`
	Provisioned bool `json:"provisioned"`
	AccessExpiresAt *time.Time `json:"access_expires_at,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func publicPayment(o order) publicPaymentResponse {
	var expiry *time.Time
	if !o.AccessExpiresAt.IsZero() { expiry = &o.AccessExpiresAt }
	return publicPaymentResponse{
		ID:o.PublicID, Provider:o.Provider, Status:o.Status, AmountCents:o.AmountCents,
		QRCode:o.QRCode, QRCodeBase64:o.QRCodeBase64, TicketURL:o.TicketURL,
		Provisioned:o.Provisioned, AccessExpiresAt:expiry, CreatedAt:o.CreatedAt,
	}
}
