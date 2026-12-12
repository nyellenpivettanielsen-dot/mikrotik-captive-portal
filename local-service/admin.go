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
		writeJSON(w, http.StatusOK, map[string]any{"configured":false, "price_cents":a.payments.currentPriceCents()})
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
		"price_cents": a.payments.currentPriceCents(),
		"plan_duration_days": 30,
	})
}

func (a *app) adminSetToken(w http.ResponseWriter, r *http.Request) {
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

func (a *app) adminSetSettings(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != "https://" + r.Host { http.Error(w, "origin not allowed", http.StatusForbidden); return }
	r.Body = http.MaxBytesReader(w, r.Body, 2*1024)
	var req struct { PriceCents int64 `json:"price_cents"` }
	dec := json.NewDecoder(r.Body); dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil { writeJSON(w, http.StatusBadRequest, map[string]string{"error":"requisição inválida"}); return }
	if req.PriceCents < 100 || req.PriceCents > 100000000 { writeJSON(w, http.StatusBadRequest, map[string]string{"error":"o preço deve ficar entre R$ 1,00 e R$ 1.000.000,00"}); return }
	if err := a.store.setPriceCents(req.PriceCents); err != nil { writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"não foi possível salvar o preço"}); return }
	a.payments.setPriceCents(req.PriceCents)
	log.Printf("Hotspot plan price updated: price_cents=%d", req.PriceCents)
	writeJSON(w, http.StatusOK, map[string]any{"saved":true,"price_cents":req.PriceCents,"plan_duration_days":30})
}
