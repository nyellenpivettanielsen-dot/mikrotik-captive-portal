package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type registerAccountRequest struct {
	Name string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
	Password string `json:"password"`
}

func (a *app) registerAccount(w http.ResponseWriter, r *http.Request) {
	if !a.deviceLimiter.allow(clientIP(r)) {
		writeJSON(w,http.StatusTooManyRequests,map[string]string{"error":"muitas tentativas; aguarde um pouco"})
		return
	}
	var req registerAccountRequest
	dec:=json.NewDecoder(http.MaxBytesReader(w,r.Body,4096))
	dec.DisallowUnknownFields()
	if err:=dec.Decode(&req); err!=nil {
		writeJSON(w,http.StatusBadRequest,map[string]string{"error":"dados inválidos"}); return
	}
	req.Name=strings.TrimSpace(req.Name)
	req.Phone=normalizePhone(req.Phone)
	req.Email=strings.TrimSpace(req.Email)
	if len([]rune(req.Name))<2||len([]rune(req.Name))>80||!validPhone(req.Phone)||!validEmail(req.Email)||len(req.Password)<8||len(req.Password)>72 {
		writeJSON(w,http.StatusBadRequest,map[string]string{"error":"informe telefone, e-mail válido e senha de 8 a 72 caracteres"}); return
	}
	a.createMu.Lock()
	defer a.createMu.Unlock()
	if _,exists:=a.store.getAccount(req.Phone); exists {
		writeJSON(w,http.StatusConflict,map[string]string{"error":"este telefone já possui cadastro; entre na sua conta"}); return
	}
	ctx,cancel:=context.WithTimeout(r.Context(),8*time.Second)
	defer cancel()
	id,err:=a.router.findUser(ctx,req.Phone)
	if err!=nil { writeJSON(w,http.StatusServiceUnavailable,map[string]string{"error":"serviço Hotspot temporariamente indisponível"}); return }
	if id!="" { writeJSON(w,http.StatusConflict,map[string]string{"error":"telefone já cadastrado no MikroTik; solicite migração ao administrador"}); return }
	cipher,err:=a.vault.seal(req.Password)
	if err!=nil { writeJSON(w,http.StatusInternalServerError,map[string]string{"error":"não foi possível proteger a senha"}); return }
	acct:=account{Name:req.Name,Phone:req.Phone,Email:req.Email,PasswordCipher:cipher,Disabled:true}
	if err:=a.store.putAccount(acct); err!=nil { writeJSON(w,http.StatusInternalServerError,map[string]string{"error":"não foi possível salvar o cadastro"}); return }
	writeJSON(w,http.StatusCreated,map[string]any{"registered":true,"name":acct.Name,"phone":acct.Phone,"status":"no_plan"})
}

func (a *app) accountDashboard(w http.ResponseWriter, r *http.Request) {
	if !a.deviceLimiter.allow(clientIP(r)) {
		writeJSON(w,http.StatusTooManyRequests,map[string]string{"error":"muitas tentativas; aguarde um pouco"}); return
	}
	var req struct {
		Phone string `json:"phone"`
		Password string `json:"password"`
	}
	dec:=json.NewDecoder(http.MaxBytesReader(w,r.Body,4096))
	dec.DisallowUnknownFields()
	if err:=dec.Decode(&req); err!=nil {
		writeJSON(w,http.StatusBadRequest,map[string]string{"error":"dados inválidos"}); return
	}
	req.Phone=normalizePhone(req.Phone)
	if !validPhone(req.Phone)||len(req.Password)<8||len(req.Password)>72 {
		writeJSON(w,http.StatusBadRequest,map[string]string{"error":"telefone ou senha inválidos"}); return
	}
	acct,ok:=a.store.getAccount(req.Phone)
	if !ok { writeJSON(w,http.StatusUnauthorized,map[string]string{"error":"telefone ou senha não conferem"}); return }
	password,err:=a.vault.open(acct.PasswordCipher)
	if err!=nil||subtle.ConstantTimeCompare([]byte(password),[]byte(req.Password))!=1 {
		writeJSON(w,http.StatusUnauthorized,map[string]string{"error":"telefone ou senha não conferem"}); return
	}
	now:=time.Now().UTC()
	status:="no_plan"
	if acct.Disabled&&acct.ExpiresAt.After(now) { status="blocked" } else if acct.ExpiresAt.After(now) { status="active" } else if !acct.ExpiresAt.IsZero() { status="expired" }
	remaining:=int64(0)
	if acct.ExpiresAt.After(now) { remaining=int64(acct.ExpiresAt.Sub(now).Seconds()) }
	ctx,cancel:=context.WithTimeout(r.Context(),8*time.Second)
	defer cancel()
	sessions,sessionErr:=a.router.listActiveSessions(ctx)
	active:=make([]map[string]string,0)
	for _,session:=range sessions {
		if session.User==req.Phone {
			active=append(active,map[string]string{"ip":session.Address,"mac":normalizeMAC(session.MAC),"uptime":session.Uptime})
		}
	}
	if sessionErr!=nil { active=[]map[string]string{} }
	writeJSON(w,http.StatusOK,map[string]any{
		"name":acct.Name,"phone":acct.Phone,"email":acct.Email,"status":status,"expires_at":acct.ExpiresAt,
		"remaining_seconds":remaining,"devices":acct.Devices,"device_count":len(acct.Devices),
		"device_limit":3,"active_sessions":active,
	})
}
