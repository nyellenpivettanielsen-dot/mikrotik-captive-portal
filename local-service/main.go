package main

import (
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

type app struct {
	payments *paymentClient
	store    *fileStore
	origin   string
	limiter  *rateLimiter
	pollLimiter *rateLimiter
}

func main() {
	token := strings.TrimSpace(os.Getenv("MP_ACCESS_TOKEN"))
	if token == "" {
		log.Fatal("MP_ACCESS_TOKEN is required")
	}
	portalOrigin := strings.TrimRight(strings.TrimSpace(os.Getenv("PORTAL_ORIGIN")), "/")
	if portalOrigin == "" {
		log.Fatal("PORTAL_ORIGIN must be set to the exact captive portal origin")
	}
	storePath := envOr("DATA_FILE", "/var/lib/hotspot/orders.json")
	store, err := newFileStore(storePath)
	if err != nil {
		log.Fatalf("open payment store: %v", err)
	}
	price := envOr("PRICE_CENTS", "1500")
	client := &http.Client{Timeout: 12 * time.Second}
	a := &app{
		payments: &paymentClient{token: token, http: client, priceCents: price},
		store: store,
		origin: portalOrigin,
		limiter: newRateLimiter(10, time.Minute),
		pollLimiter: newRateLimiter(30, time.Minute),
	}
	addr := envOr("LISTEN_ADDR", ":8080")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.health)
	mux.HandleFunc("POST /api/v1/payments", a.createPayment)
	mux.HandleFunc("GET /api/v1/payments/{id}", a.getPayment)
	server := &http.Server{
		Addr: addr, Handler: a.cors(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout: 60 * time.Second,
	}
	log.Printf("local payment API listening on %s", addr)
	log.Fatal(server.ListenAndServe())
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" { return v }
	return fallback
}

func (a *app) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && a.origin != "" && origin == a.origin {
			w.Header().Set("Access-Control-Allow-Origin", a.origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		}
		if r.Method == http.MethodOptions {
			if origin == "" || origin != a.origin {
				http.Error(w, "origin not allowed", http.StatusForbidden); return
			}
			w.WriteHeader(http.StatusNoContent); return
		}
		if origin != "" && origin != a.origin {
			http.Error(w, "origin not allowed", http.StatusForbidden); return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *app) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status":"ok"})
}

type createPaymentRequest struct {
	Email string `json:"email"`
	Phone string `json:"phone"`
}

func (a *app) createPayment(w http.ResponseWriter, r *http.Request) {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip == "" { ip = r.RemoteAddr }
	if !a.limiter.allow(ip) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error":"rate limit exceeded"}); return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	var req createPaymentRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invalid request"}); return
	}
	req.Email = strings.TrimSpace(req.Email)
	req.Phone = strings.TrimSpace(req.Phone)
	if !validEmail(req.Email) || len(req.Phone) < 8 || len(req.Phone) > 20 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"valid email and phone are required"}); return
	}
	order, err := a.payments.create(r.Context(), req)
	if err != nil {
		log.Printf("payment creation failed: %v", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error":"payment provider unavailable"}); return
	}
	if err := a.store.put(order); err != nil {
		log.Printf("payment persistence failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"could not persist payment"}); return
	}
	writeJSON(w, http.StatusCreated, publicPayment(order))
}

func (a *app) getPayment(w http.ResponseWriter, r *http.Request) {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip == "" { ip = r.RemoteAddr }
	if !a.pollLimiter.allow(ip) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error":"rate limit exceeded"}); return
	}
	id := r.PathValue("id")
	order, err := a.store.get(id)
	if err != nil {
		if errors.Is(err, errNotFound) { writeJSON(w, http.StatusNotFound, map[string]string{"error":"payment not found"}); return }
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"payment lookup failed"}); return
	}
	if order.Status == "pending" {
		status, err := a.payments.status(r.Context(), order.ProviderID)
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error":"payment status temporarily unavailable"}); return
		}
		if status != order.Status {
			order.Status = status
			if err := a.store.put(order); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"could not persist payment status"}); return
			}
		}
	}
	writeJSON(w, http.StatusOK, publicPayment(order))
}

func validEmail(s string) bool {
	if len(s) < 5 || len(s) > 254 { return false }
	at := strings.LastIndexByte(s, '@')
	return at > 0 && at < len(s)-3 && strings.Contains(s[at+1:], ".")
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
