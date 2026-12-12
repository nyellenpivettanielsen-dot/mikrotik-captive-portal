package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestNormalizeMAC(t *testing.T) {
	cases := map[string]string{
		"aa:bb:cc:11:22:33": "AA:BB:CC:11:22:33",
		"aa-bb-cc-11-22-33": "AA:BB:CC:11:22:33",
		"invalid": "",
		"aa:bb:cc:11:22": "",
		"gg:bb:cc:11:22:33": "",
	}
	for input, want := range cases {
		if got := normalizeMAC(input); got != want { t.Fatalf("normalizeMAC(%q)=%q want %q", input, got, want) }
	}
}

func TestDeviceRegistryEnforcesThreeUniqueMACsAndAllowsRemoval(t *testing.T) {
	s, err := newFileStore(filepath.Join(t.TempDir(), "state.json")); if err != nil { t.Fatal(err) }
	acct := account{Phone:"51999990000",PasswordCipher:"cipher",ExpiresAt:time.Now().Add(time.Hour)}
	if err := s.putAccount(acct); err != nil { t.Fatal(err) }
	now := time.Now().UTC()
	for i, mac := range []string{"AA:BB:CC:00:00:01","AA:BB:CC:00:00:02","AA:BB:CC:00:00:03"} {
		updated, err := s.upsertDevice(acct.Phone,mac,"Device "+string(rune('1'+i)),now)
		if err != nil { t.Fatal(err) }
		if len(updated.Devices) != i+1 { t.Fatalf("device count=%d want %d",len(updated.Devices),i+1) }
	}
	if _, err := s.upsertDevice(acct.Phone,"AA:BB:CC:00:00:04","Fourth",now); err == nil { t.Fatal("expected fourth device rejection") }
	// Renaming is a customer action; a later DHCP hostname must not overwrite it.
	updated, err := s.renameDevice(acct.Phone,"AA:BB:CC:00:00:01","Meu notebook",now.Add(time.Minute))
	if err != nil { t.Fatal(err) }
	updated, err = s.upsertDevice(acct.Phone,"aa-bb-cc-00-00-01","dhcp-hostname",now.Add(2*time.Minute))
	if err != nil { t.Fatal(err) }
	if len(updated.Devices) != 3 || updated.Devices[0].Name != "Meu notebook" { t.Fatal("same device must update last-seen and preserve its custom name") }
	updated, err = s.deleteDevice(acct.Phone,"AA:BB:CC:00:00:02")
	if err != nil { t.Fatal(err) }
	if len(updated.Devices) != 2 { t.Fatalf("after delete count=%d want 2",len(updated.Devices)) }
	if _, err := s.upsertDevice(acct.Phone,"AA:BB:CC:00:00:04","Fourth",now); err != nil { t.Fatalf("slot not released after delete: %v",err) }
}

func TestDeviceRegistryPersistsAcrossRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(),"state.json")
	s, err := newFileStore(path); if err != nil { t.Fatal(err) }
	acct := account{Phone:"51999990000",PasswordCipher:"cipher",ExpiresAt:time.Now().Add(time.Hour)}
	if err := s.putAccount(acct); err != nil { t.Fatal(err) }
	if _, err := s.upsertDevice(acct.Phone,"AA:BB:CC:11:22:33","Notebook",time.Now()); err != nil { t.Fatal(err) }
	reloaded, err := newFileStore(path); if err != nil { t.Fatal(err) }
	got, ok := reloaded.getAccount(acct.Phone)
	if !ok || len(got.Devices) != 1 || got.Devices[0].Name != "Notebook" { t.Fatal("device registry did not persist") }
}

func TestRouterOSDeviceMustMatchAuthenticatedUserAndIP(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
		switch r.URL.Path {
		case "/ip/hotspot/active":
			_ = json.NewEncoder(w).Encode([]map[string]string{{".id":"*A1","address":"192.0.2.10","mac-address":"aa:bb:cc:11:22:33","user":"51999990000"}})
		case "/ip/dhcp-server/lease":
			_ = json.NewEncoder(w).Encode([]map[string]string{{"address":"192.0.2.10","host-name":"Notebook-User"}})
		default:
			http.NotFound(w,r)
		}
	}))
	defer server.Close()
	client := &routerOSClient{baseURL:server.URL,http:server.Client()}
	device, err := client.findHotspotDevice(context.Background(),"51999990000","192.0.2.10")
	if err != nil { t.Fatal(err) }
	if device.MAC != "AA:BB:CC:11:22:33" || device.HostName != "Notebook-User" { t.Fatalf("unexpected device: %+v",device) }
	if _, err := client.findHotspotDevice(context.Background(),"51999990000","192.0.2.11"); err == nil { t.Fatal("must not accept a different IP/session") }
	if _, err := client.findHotspotDevice(context.Background(),"51999990001","192.0.2.10"); err == nil { t.Fatal("must not accept another user's active session") }
}


func TestAdminSessionEnrichmentUsesActualDHCPHostnameAndLeavesUnknownBlank(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/ip/dhcp-server/lease" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode([]map[string]string{
			{"address":"192.0.2.10","host-name":"Notebook-Real"},
			{"address":"192.0.2.11","host-name":""},
		})
	}))
	defer server.Close()
	client := &routerOSClient{baseURL:server.URL, http:server.Client()}
	sessions := []hotspotActiveSession{
		{User:"51999990000",Address:"192.0.2.10",MAC:"AA:BB:CC:00:00:01"},
		{User:"51999990001",Address:"192.0.2.11",MAC:"AA:BB:CC:00:00:02"},
	}
	got := client.enrichActiveSessions(context.Background(), sessions)
	if got[0].HostName != "Notebook-Real" { t.Fatalf("hostname=%q, want actual DHCP hostname", got[0].HostName) }
	if got[1].HostName != "" { t.Fatalf("unknown hostname must remain empty, got %q", got[1].HostName) }
}
