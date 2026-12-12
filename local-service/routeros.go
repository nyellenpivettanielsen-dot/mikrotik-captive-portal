package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"net"
	"os"
	"regexp"
	"strings"
	"time"
)

var routerIDPattern = regexp.MustCompile("^\\*[A-Za-z0-9]+$")

type routerOSClient struct {
	baseURL string
	username string
	password string
	http *http.Client
}

func newRouterOSClient(baseURL, username, password, caFile string) (*routerOSClient, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	u, err := url.Parse(baseURL)
	if err != nil || u.Scheme != "https" || u.Host == "" || username == "" || password == "" {
		return nil, fmt.Errorf("RouterOS REST requires an HTTPS URL and credentials")
	}
	roots, err := x509.SystemCertPool()
	if err != nil || roots == nil { roots = x509.NewCertPool() }
	if caFile != "" {
		pem, err := os.ReadFile(caFile)
		if err != nil { return nil, fmt.Errorf("read RouterOS CA file: %w", err) }
		if !roots.AppendCertsFromPEM(pem) { return nil, fmt.Errorf("RouterOS CA file contains no valid certificates") }
	}
	return &routerOSClient{
		baseURL:baseURL, username:username, password:password,
		http:&http.Client{Timeout:8*time.Second, Transport:&http.Transport{
			TLSClientConfig:&tls.Config{RootCAs:roots, MinVersion:tls.VersionTLS12},
			MaxIdleConns:4, IdleConnTimeout:30*time.Second,
		}},
	}, nil
}

func (c *routerOSClient) request(ctx context.Context, method, path string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil { return err }
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil { return err }
	req.SetBasicAuth(c.username,c.password)
	if body != nil { req.Header.Set("Content-Type","application/json") }
	resp, err := c.http.Do(req)
	if err != nil { return fmt.Errorf("RouterOS REST request failed: %w",err) }
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("RouterOS REST returned HTTP %d",resp.StatusCode)
	}
	if out == nil { _,_ = io.Copy(io.Discard,io.LimitReader(resp.Body,64*1024)); return nil }
	if err := json.NewDecoder(io.LimitReader(resp.Body,1024*1024)).Decode(out); err != nil { return fmt.Errorf("decode RouterOS REST response: %w",err) }
	return nil
}

func (c *routerOSClient) findUser(ctx context.Context, username string) (string,error) {
	var rows []map[string]string
	path := "/ip/hotspot/user?name=" + url.QueryEscape(username)
	if err := c.request(ctx,http.MethodGet,path,nil,&rows); err != nil { return "",err }
	for _, row := range rows {
		if row["name"] == username && routerIDPattern.MatchString(row[".id"]) { return row[".id"],nil }
	}
	return "",nil
}

func (c *routerOSClient) upsertUser(ctx context.Context, username, password, profile, comment, existingID string) (string,error) {
	body := map[string]string{"name":username,"password":password,"profile":profile,"comment":comment,"disabled":"false"}
	if existingID != "" {
		if !routerIDPattern.MatchString(existingID) { return "",fmt.Errorf("invalid RouterOS user identifier") }
		if err := c.request(ctx,http.MethodPatch,"/ip/hotspot/user/"+existingID,body,nil); err == nil { return existingID,nil }
		// Recover if a previously stored RouterOS record ID was removed and recreated.
		currentID,findErr:=c.findUser(ctx,username)
		if findErr!=nil { return "",findErr }
		if currentID!="" {
			if err:=c.request(ctx,http.MethodPatch,"/ip/hotspot/user/"+currentID,body,nil); err!=nil { return "",err }
			return currentID,nil
		}
	}
	id, err := c.findUser(ctx,username)
	if err != nil { return "",err }
	if id != "" {
		if err := c.request(ctx,http.MethodPatch,"/ip/hotspot/user/"+id,body,nil); err != nil { return "",err }
		return id,nil
	}
	var created map[string]string
	if err := c.request(ctx,http.MethodPut,"/ip/hotspot/user",body,&created); err != nil { return "",err }
	id = created[".id"]
	if !routerIDPattern.MatchString(id) { return "",fmt.Errorf("RouterOS did not return a valid user identifier") }
	return id,nil
}


type observedHotspotDevice struct {
	MAC string `json:"mac-address"`
	Address string `json:"address"`
	User string `json:"user"`
	HostName string `json:"host-name"`
	ActiveID string `json:".id"`
}

func (c *routerOSClient) findHotspotDevice(ctx context.Context, username, ip string) (observedHotspotDevice, error) {
	clientIP := net.ParseIP(strings.TrimSpace(ip))
	if clientIP == nil { return observedHotspotDevice{}, fmt.Errorf("IP do cliente inválido") }
	var sessions []observedHotspotDevice
	if err := c.request(ctx, http.MethodGet, "/ip/hotspot/active?user="+url.QueryEscape(username), nil, &sessions); err != nil { return observedHotspotDevice{}, err }
	var matched *observedHotspotDevice
	for i := range sessions {
		address := net.ParseIP(strings.TrimSpace(sessions[i].Address))
		if address != nil && address.Equal(clientIP) && sessions[i].User == username && sessions[i].MAC != "" {
			if matched != nil { return observedHotspotDevice{}, fmt.Errorf("mais de uma sessão Hotspot corresponde ao IP") }
			copy := sessions[i]
			matched = &copy
		}
	}
	if matched == nil { return observedHotspotDevice{}, fmt.Errorf("sessão ativa do usuário não encontrada para este IP") }
	matched.MAC = normalizeMAC(matched.MAC)
	if matched.MAC == "" || !routerIDPattern.MatchString(matched.ActiveID) { return observedHotspotDevice{}, fmt.Errorf("sessão Hotspot sem MAC ou identificador válido") }
	// Hostname is best-effort metadata; the MAC and active session are authoritative.
	var leases []map[string]string
	if err := c.request(ctx, http.MethodGet, "/ip/dhcp-server/lease?address="+url.QueryEscape(clientIP.String()), nil, &leases); err == nil {
		for _, lease := range leases {
			if lease["address"] == clientIP.String() && strings.TrimSpace(lease["host-name"]) != "" {
				matched.HostName = strings.TrimSpace(lease["host-name"])
				break
			}
		}
	}
	return *matched, nil
}

func (c *routerOSClient) disconnectHotspotSession(ctx context.Context, username, ip string) error {
	clientIP := net.ParseIP(strings.TrimSpace(ip))
	if clientIP == nil { return fmt.Errorf("IP do cliente inválido") }
	var sessions []map[string]string
	if err := c.request(ctx, http.MethodGet, "/ip/hotspot/active?user="+url.QueryEscape(username), nil, &sessions); err != nil { return err }
	for _, session := range sessions {
		address := net.ParseIP(strings.TrimSpace(session["address"]))
		if address == nil || !address.Equal(clientIP) || session["user"] != username { continue }
		id := session[".id"]
		if !routerIDPattern.MatchString(id) { return fmt.Errorf("identificador de sessão inválido") }
		return c.request(ctx, http.MethodDelete, "/ip/hotspot/active/"+id, nil, nil)
	}
	return nil
}

func (c *routerOSClient) disableAndDisconnect(ctx context.Context, username, id string) error {
	if id != "" {
		if !routerIDPattern.MatchString(id) { return fmt.Errorf("invalid RouterOS user identifier") }
		if err := c.request(ctx,http.MethodPatch,"/ip/hotspot/user/"+id,map[string]string{"disabled":"true"},nil); err != nil { return err }
	}
	var active []map[string]string
	if err := c.request(ctx,http.MethodGet,"/ip/hotspot/active?user="+url.QueryEscape(username),nil,&active); err != nil { return err }
	for _, row := range active {
		activeID := row[".id"]
		if !routerIDPattern.MatchString(activeID) { continue }
		if err := c.request(ctx,http.MethodDelete,"/ip/hotspot/active/"+activeID,nil,nil); err != nil { return err }
	}
	return nil
}

type hotspotActiveSession struct {
	ID string `json:".id"`
	User string `json:"user"`
	Address string `json:"address"`
	MAC string `json:"mac-address"`
	Uptime string `json:"uptime"`
	LoginBy string `json:"login-by"`
	HostName string `json:"host-name,omitempty"`
}

func (c *routerOSClient) listActiveSessions(ctx context.Context) ([]hotspotActiveSession, error) {
	var sessions []hotspotActiveSession
	if err := c.request(ctx, http.MethodGet, "/ip/hotspot/active", nil, &sessions); err != nil {
		return nil, err
	}
	return sessions, nil
}


// enrichActiveSessions attaches the DHCP hostname when RouterOS has one.
// Hostnames are untrusted, optional client-supplied metadata; an empty value
// must remain empty rather than being replaced with a guessed device model.
func (c *routerOSClient) enrichActiveSessions(ctx context.Context, sessions []hotspotActiveSession) []hotspotActiveSession {
	var leases []map[string]string
	if err := c.request(ctx, http.MethodGet, "/ip/dhcp-server/lease", nil, &leases); err != nil {
		return sessions
	}
	hostByIP := make(map[string]string, len(leases))
	for _, lease := range leases {
		ip := strings.TrimSpace(lease["address"])
		host := strings.TrimSpace(lease["host-name"])
		if net.ParseIP(ip) != nil && host != "" {
			hostByIP[ip] = host
		}
	}
	for i := range sessions {
		if host := hostByIP[strings.TrimSpace(sessions[i].Address)]; host != "" {
			sessions[i].HostName = host
		}
	}
	return sessions
}
