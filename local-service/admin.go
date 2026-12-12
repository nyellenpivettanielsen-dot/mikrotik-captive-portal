package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"net"
	"net/http"
	"log"
	"strings"
	"time"
)

//go:embed admin.html
var adminHTML []byte

func (a *app) adminPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	_, _ = w.Write(adminHTML)
}

func (a *app) adminStatus(w http.ResponseWriter, r *http.Request) {
	if a.payments.currentToken() == "" {
		writeJSON(w, http.StatusOK, map[string]any{"configured":false, "price_cents":a.payments.priceCents})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	account, err := a.payments.validateToken(ctx, a.payments.currentToken())
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error":"não foi possível validar a conta Mercado Pago"})
		return
	}
	if a.store.getMPAccountID() != account.ID {
		if err := a.store.setMPAccountID(account.ID); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"não foi possível salvar a identificação da conta"})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"configured": true,
		"account_id": account.ID,
		"nickname": account.Nickname,
		"price_cents": a.payments.priceCents,
		"plan_duration_hours": 24,
	})
}

func (a *app) adminSetToken(w http.ResponseWriter, r *http.Request) {
	a.createMu.Lock()
	defer a.createMu.Unlock()
	expectedOrigin := "https://" + r.Host
	if r.Header.Get("Origin") != expectedOrigin {
		http.Error(w, "origin not allowed", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	var req struct { AccessToken string `json:"access_token"` }
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"requisição inválida"})
		return
	}
	token := strings.TrimSpace(req.AccessToken)
	if len(token) < 20 || len(token) > 500 || strings.ContainsAny(token, "\r\n") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"Access Token inválido"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	account, err := a.payments.validateToken(ctx, token)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"Mercado Pago não aceitou esse Access Token"})
		return
	}
	previousAccountID := a.store.getMPAccountID()
	encrypted, err := a.vault.seal(token)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"não foi possível proteger a credencial"})
		return
	}
	if err := a.store.setMPTokenInfo(encrypted, account.ID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"não foi possível salvar a credencial"})
		return
	}
	a.payments.setToken(token)
	if err := a.store.setPaymentProvider("mercadopago"); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"credencial salva, mas não foi possível selecionar Mercado Pago"})
		return
	}
	a.payments.setProvider("mercadopago")
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if host == "" { host = r.RemoteAddr }
	// Never log the token or its request body.
	log.Printf("Mercado Pago credential updated: account_id=%d source=%s", account.ID, host)
	writeJSON(w, http.StatusOK, map[string]any{
		"saved": true,
		"account_id": account.ID,
		"nickname": account.Nickname,
		"same_merchant": previousAccountID != 0 && previousAccountID == account.ID,
		"first_setup": previousAccountID == 0,
	})
}


// adminSetInfinitePay stores the merchant's InfinitePay Checkout credentials.
// The provider has no sandbox: credentials are stored securely, then validated
// by the first real low-value payment/confirmation flow, not by creating a
// surprise charge during configuration.
func (a *app) adminSetInfinitePay(w http.ResponseWriter, r *http.Request) {
	a.createMu.Lock()
	defer a.createMu.Unlock()
	expectedOrigin := "https://" + r.Host
	if r.Header.Get("Origin") != expectedOrigin {
		http.Error(w, "origin not allowed", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	var req struct {
		Handle string `json:"handle"`
		APIKey string `json:"api_key"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"requisição inválida"})
		return
	}
	handle := strings.TrimSpace(strings.TrimPrefix(req.Handle, "$"))
	apiKey := strings.TrimSpace(req.APIKey)
	if handle == "" || len(handle) > 100 || strings.ContainsAny(handle, " \t\r\n") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"InfiniteTag/handle inválida"})
		return
	}
	if !strings.HasPrefix(apiKey, "inchk_") || len(apiKey) > 500 || strings.ContainsAny(apiKey, "\r\n") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"API Key InfinitePay inválida; ela deve começar com inchk_"})
		return
	}
	cipher, err := a.vault.seal(apiKey)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"não foi possível proteger a credencial"})
		return
	}
	if err := a.store.setInfinitePayConfig(handle, cipher); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"não foi possível salvar a configuração InfinitePay"})
		return
	}
	if err := a.store.setPaymentProvider("infinitepay"); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"credencial salva, mas não foi possível selecionar InfinitePay"})
		return
	}
	a.payments.setInfinitePayConfig(handle, apiKey)
	a.payments.setProvider("infinitepay")
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if host == "" { host = r.RemoteAddr }
	log.Printf("InfinitePay Checkout credentials updated: handle=%s source=%s", handle, host)
	writeJSON(w, http.StatusOK, map[string]any{
		"saved":true,"provider":"infinitepay","handle":handle,
		"webhook_url":a.payments.infiniteWebhookURL,
		"note":"A InfinitePay não oferece sandbox para este Checkout. Faça o primeiro teste com uma cobrança real de baixo valor e confirme o retorno/webhook antes de liberar produção.",
	})
}

func (a *app) adminPaymentConfig(w http.ResponseWriter, r *http.Request) {
	handle, cipher := a.store.getInfinitePayConfig()
	writeJSON(w, http.StatusOK, map[string]any{
		"active_provider":a.payments.currentProvider(),
		"mercadopago_configured":a.payments.currentToken() != "",
		"infinitepay_configured":handle != "" && cipher != "",
		"infinitepay_handle":handle,
		"infinitepay_webhook_url":a.payments.infiniteWebhookURL,
		"price_cents":a.payments.priceCents,
		"plan_duration_hours":24,
	})
}
