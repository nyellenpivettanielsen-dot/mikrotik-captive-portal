package main

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"time"
)

func (a *app) customerDashboard(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Phone string `json:"phone"`
		IP string `json:"ip"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"dados inválidos"})
		return
	}
	req.Phone = normalizePhone(req.Phone)
	ip := net.ParseIP(strings.TrimSpace(req.IP))
	if !validPhone(req.Phone) || ip == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"sessão inválida"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	device, err := a.router.findHotspotDevice(ctx, req.Phone, ip.String())
	if err != nil {
		writeJSON(w, http.StatusForbidden, map[string]string{"error":"sessão não encontrada no MikroTik"})
		return
	}
	acct, ok := a.store.getAccount(req.Phone)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error":"cadastro não encontrado"})
		return
	}
	if acct.Disabled || !acct.ExpiresAt.After(time.Now().UTC()) {
		_ = a.router.disconnectHotspotSession(ctx, req.Phone, ip.String())
		writeJSON(w, http.StatusForbidden, map[string]string{"error":"acesso vencido ou bloqueado"})
		return
	}
	registered := false
	for _, d := range acct.Devices {
		if d.MAC == device.MAC { registered = true; break }
	}
	if !registered {
		writeJSON(w, http.StatusForbidden, map[string]string{"error":"aparelho ainda não cadastrado"})
		return
	}
	remaining := int64(time.Until(acct.ExpiresAt).Seconds())
	writeJSON(w, http.StatusOK, map[string]any{
		"name":acct.Name,"phone":acct.Phone,"email":acct.Email,
		"status":"active",
		"expires_at":acct.ExpiresAt,
		"remaining_seconds":remaining,
		"devices":acct.Devices,
		"device_limit":3,
		"connected_mac":device.MAC,
		"connected_name":device.HostName,
	})
}

func (a *app) adminOverview(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	active, routerErr := a.router.listActiveSessions(ctx)
	routerOnline := routerErr == nil
	if active == nil { active = []hotspotActiveSession{} }
	active = a.router.enrichActiveSessions(ctx, active)
	now := time.Now().UTC()
	accounts := a.store.listAccounts()
	accountByPhone := make(map[string]account, len(accounts))
	for _, acct := range accounts { accountByPhone[acct.Phone] = acct }
	accountRows := make([]map[string]any, 0, len(accounts))
	for _, acct := range accounts {
		state := "no_plan"
		if acct.Disabled && !acct.ExpiresAt.IsZero() { state = "blocked" } else if acct.ExpiresAt.After(now) { state = "active" } else if !acct.ExpiresAt.IsZero() { state = "expired" }
		accountRows = append(accountRows, map[string]any{
			"name":acct.Name,"phone":acct.Phone,"email":acct.Email,"status":state,"expires_at":acct.ExpiresAt,
			"devices":acct.Devices,"device_count":len(acct.Devices),
			"created_at":acct.CreatedAt,"updated_at":acct.UpdatedAt,
		})
	}
	orders := a.store.listOrders()
	orderRows := make([]map[string]any, 0, len(orders))
	for _, o := range orders {
		orderRows = append(orderRows, map[string]any{
			"id":o.PublicID,"name":o.Name,"phone":o.Phone,"email":o.Email,"provider":o.Provider,"status":o.Status,"provider_review_required":o.ProviderReviewRequired,
			"amount_cents":o.AmountCents,"created_at":o.CreatedAt,
			"approved_at":o.ApprovedAt,"expires_at":o.AccessExpiresAt,
			"provisioned":o.Provisioned,
		})
	}
	sessionRows := make([]map[string]any, 0, len(active))
	for _, session := range active {
		phone := session.User
		acct, hasAccount := accountByPhone[phone]
		deviceName := strings.TrimSpace(session.HostName)
		if hasAccount {
			for _, registered := range acct.Devices {
				if registered.MAC == normalizeMAC(session.MAC) && strings.TrimSpace(registered.Name) != "" && strings.TrimSpace(registered.Name) != "Dispositivo 1" && strings.TrimSpace(registered.Name) != "Dispositivo 2" && strings.TrimSpace(registered.Name) != "Dispositivo 3" {
					deviceName = registered.Name
					break
				}
			}
		}
		if deviceName == "" { deviceName = "Não identificado pelo roteador" }
		ownerStatus := "sem_cadastro_local"
		ownerName := ""
		ownerEmail := ""
		if hasAccount {
			ownerStatus = "conta_local"
			ownerName = acct.Name
			ownerEmail = acct.Email
		}
		if strings.HasPrefix(strings.ToUpper(phone), "T-") {
			ownerStatus = "janela_pagamento"
			phone = ""
			ownerEmail = ""
		}
		sessionRows = append(sessionRows, map[string]any{
			"user":session.User,"owner_name":ownerName,"owner_phone":phone,"owner_email":ownerEmail,
			"owner_status":ownerStatus,"device_name":deviceName,
			"ip":session.Address,"mac":normalizeMAC(session.MAC),
			"uptime":session.Uptime,"login_by":session.LoginBy,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"accounts":accountRows,"orders":orderRows,"active_sessions":sessionRows,
		"summary":map[string]int{"customers":len(accounts),"connected":len(active),"payments":len(orders)},
		"price_cents":a.payments.priceCents,"pix_configured":a.paymentGatewayConfigured(), "router_online":routerOnline,
	})
}

func (a *app) adminBlockAccount(w http.ResponseWriter, r *http.Request) {
	var req struct { Phone string `json:"phone"` }
	if err := json.NewDecoder(http.MaxBytesReader(w,r.Body,2048)).Decode(&req); err != nil {
		writeJSON(w,http.StatusBadRequest,map[string]string{"error":"dados inválidos"}); return
	}
	phone := normalizePhone(req.Phone)
	acct, ok := a.store.getAccount(phone)
	if !ok { writeJSON(w,http.StatusNotFound,map[string]string{"error":"cliente não encontrado"}); return }
	ctx,cancel := context.WithTimeout(r.Context(),8*time.Second)
	defer cancel()
	id := acct.RouterOSUserID
	if id == "" {
		var err error
		id,err = a.router.findUser(ctx,phone)
		if err != nil { writeJSON(w,http.StatusServiceUnavailable,map[string]string{"error":"não foi possível consultar o usuário no MikroTik"}); return }
	}
	if err := a.router.disableAndDisconnect(ctx,phone,id); err != nil {
		writeJSON(w,http.StatusBadGateway,map[string]string{"error":"não foi possível bloquear o cliente no MikroTik"}); return
	}
	acct.RouterOSUserID=id
	acct.Disabled=true
	if err := a.store.putAccount(acct); err != nil { writeJSON(w,http.StatusInternalServerError,map[string]string{"error":"bloqueado no roteador, mas falhou ao salvar estado local"}); return }
	writeJSON(w,http.StatusOK,map[string]any{"blocked":true,"phone":phone})
}

func (a *app) adminReleaseAccount(w http.ResponseWriter, r *http.Request) {
	var req struct { Phone string `json:"phone"` }
	if err := json.NewDecoder(http.MaxBytesReader(w,r.Body,2048)).Decode(&req); err != nil {
		writeJSON(w,http.StatusBadRequest,map[string]string{"error":"dados inválidos"}); return
	}
	phone := normalizePhone(req.Phone)
	acct, ok := a.store.getAccount(phone)
	if !ok { writeJSON(w,http.StatusNotFound,map[string]string{"error":"cliente não encontrado"}); return }
	now := time.Now().UTC()
	if !acct.ExpiresAt.After(now) {
		manualID, err := randomID()
		if err != nil { writeJSON(w,http.StatusInternalServerError,map[string]string{"error":"não foi possível criar a liberação administrativa"}); return }
		acct.Grants = append(acct.Grants,paymentGrant{PaymentID:"admin-"+manualID,ApprovedAt:now,Manual:true})
		acct.ExpiresAt,acct.LastPaymentID=recomputeExpiry(acct)
	}
	password,err := a.vault.open(acct.PasswordCipher)
	if err != nil { writeJSON(w,http.StatusInternalServerError,map[string]string{"error":"não foi possível recuperar a credencial do cliente"}); return }
	ctx,cancel := context.WithTimeout(r.Context(),8*time.Second)
	defer cancel()
	comment := "ernestonet admin-release expires="+acct.ExpiresAt.Format(time.RFC3339)
	id,err := a.router.upsertUser(ctx,phone,password,a.profile,comment,acct.RouterOSUserID)
	if err != nil { writeJSON(w,http.StatusBadGateway,map[string]string{"error":"não foi possível liberar o cliente no MikroTik"}); return }
	acct.RouterOSUserID=id
	acct.Disabled=false
	if err := a.store.putAccountWithPaymentExpiry(acct); err != nil { writeJSON(w,http.StatusInternalServerError,map[string]string{"error":"liberado no roteador, mas falhou ao salvar estado local"}); return }
	writeJSON(w,http.StatusOK,map[string]any{"released":true,"phone":phone,"expires_at":acct.ExpiresAt})
}
