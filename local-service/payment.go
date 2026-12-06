package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const mpBaseURL = "https://api.mercadopago.com"

type paymentClient struct {
	token string
	http *http.Client
	priceCents string
}

type mpCreateResponse struct {
	ID int64 `json:"id"`
	Status string `json:"status"`
	PointOfInteraction struct {
		TransactionData struct {
			QRCode string `json:"qr_code"`
			QRCodeBase64 string `json:"qr_code_base64"`
			TicketURL string `json:"ticket_url"`
		} `json:"transaction_data"`
	} `json:"point_of_interaction"`
}

type mpStatusResponse struct { Status string `json:"status"` }

type order struct {
	PublicID string `json:"public_id"`
	ProviderID string `json:"provider_id"`
	Email string `json:"email"`
	Phone string `json:"phone"`
	PasswordCipher string `json:"password_cipher"`
	Status string `json:"status"`
	AmountCents int64 `json:"amount_cents"`
	QRCode string `json:"qr_code"`
	QRCodeBase64 string `json:"qr_code_base64"`
	TicketURL string `json:"ticket_url"`
	AccessExpiresAt time.Time `json:"access_expires_at,omitempty"`
	LastProviderCheckAt time.Time `json:"last_provider_check_at,omitempty"`
	Provisioned bool `json:"provisioned"`
	ProvisioningError string `json:"provisioning_error,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type createPaymentBody struct {
	TransactionAmount float64 `json:"transaction_amount"`
	Description string `json:"description"`
	PaymentMethodID string `json:"payment_method_id"`
	Payer struct { Email string `json:"email"`; Identification struct { Type string `json:"type"`; Number string `json:"number"` } `json:"identification"` } `json:"payer"`
	ExternalReference string `json:"external_reference"`
	DateOfExpiration string `json:"date_of_expiration"`
}

func (p *paymentClient) create(ctx context.Context,req createPaymentRequest) (order,error) {
	cents,err:=strconv.ParseInt(p.priceCents,10,64)
	if err!=nil || cents<100 { return order{},fmt.Errorf("invalid PRICE_CENTS") }
	id,err:=randomID()
	if err!=nil { return order{},err }
	body:=createPaymentBody{TransactionAmount:float64(cents)/100,Description:"Acesso Hotspot — 24 horas",PaymentMethodID:"pix",ExternalReference:id,DateOfExpiration:time.Now().UTC().Add(30*time.Minute).Format(time.RFC3339)}
	body.Payer.Email=req.Email
	body.Payer.Identification.Type="CPF"
	body.Payer.Identification.Number=req.CPF
	raw,err:=json.Marshal(body)
	if err!=nil { return order{},err }
	httpReq,err:=http.NewRequestWithContext(ctx,http.MethodPost,mpBaseURL+"/v1/payments",bytes.NewReader(raw))
	if err!=nil { return order{},err }
	httpReq.Header.Set("Authorization","Bearer "+p.token)
	httpReq.Header.Set("Content-Type","application/json")
	httpReq.Header.Set("X-Idempotency-Key",id)
	resp,err:=p.http.Do(httpReq)
	if err!=nil { return order{},err }
	defer resp.Body.Close()
	if resp.StatusCode<200 || resp.StatusCode>=300 { return order{},fmt.Errorf("Mercado Pago create returned HTTP %d",resp.StatusCode) }
	var result mpCreateResponse
	if err:=json.NewDecoder(resp.Body).Decode(&result); err!=nil { return order{},err }
	if result.ID==0 || result.PointOfInteraction.TransactionData.QRCode=="" { return order{},fmt.Errorf("provider response missing Pix data") }
	now:=time.Now().UTC()
	return order{PublicID:id,ProviderID:strconv.FormatInt(result.ID,10),Email:req.Email,Phone:req.Phone,
		Status:normalizeStatus(result.Status),AmountCents:cents,QRCode:result.PointOfInteraction.TransactionData.QRCode,
		QRCodeBase64:result.PointOfInteraction.TransactionData.QRCodeBase64,TicketURL:result.PointOfInteraction.TransactionData.TicketURL,
		CreatedAt:now,UpdatedAt:now},nil
}

func (p *paymentClient) status(ctx context.Context,providerID string) (string,error) {
	req,err:=http.NewRequestWithContext(ctx,http.MethodGet,mpBaseURL+"/v1/payments/"+providerID,nil)
	if err!=nil { return "",err }
	req.Header.Set("Authorization","Bearer "+p.token)
	resp,err:=p.http.Do(req)
	if err!=nil { return "",err }
	defer resp.Body.Close()
	if resp.StatusCode<200 || resp.StatusCode>=300 { return "",fmt.Errorf("Mercado Pago status returned HTTP %d",resp.StatusCode) }
	var result mpStatusResponse
	if err:=json.NewDecoder(resp.Body).Decode(&result); err!=nil { return "",err }
	return normalizeStatus(result.Status),nil
}

func normalizeStatus(s string) string {
	switch strings.ToLower(s) {
	case "approved": return "approved"
	case "cancelled","rejected": return "rejected"
	case "refunded","charged_back": return "refunded"
	case "expired": return "expired"
	default: return "pending"
	}
}

func randomID() (string,error) {
	b:=make([]byte,24)
	if _,err:=rand.Read(b); err!=nil { return "",err }
	return hex.EncodeToString(b),nil
}

type publicPaymentResponse struct {
	ID string `json:"id"`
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
	if !o.AccessExpiresAt.IsZero() { expiry=&o.AccessExpiresAt }
	return publicPaymentResponse{ID:o.PublicID,Status:o.Status,AmountCents:o.AmountCents,QRCode:o.QRCode,
		QRCodeBase64:o.QRCodeBase64,TicketURL:o.TicketURL,Provisioned:o.Provisioned,AccessExpiresAt:expiry,CreatedAt:o.CreatedAt}
}
