package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var errNotFound = errors.New("not found")

type paymentGrant struct {
	PaymentID string `json:"payment_id"`
	ApprovedAt time.Time `json:"approved_at"`
	Reversed bool `json:"reversed,omitempty"`
}

type account struct {
	Phone string `json:"phone"`
	PasswordCipher string `json:"password_cipher"`
	RouterOSUserID string `json:"routeros_user_id"`
	ExpiresAt time.Time `json:"expires_at"`
	LegacyUntil time.Time `json:"legacy_until,omitempty"`
	Grants []paymentGrant `json:"grants,omitempty"`
	LastPaymentID string `json:"last_payment_id"`
	Disabled bool `json:"disabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type storeData struct {
	Orders map[string]order `json:"orders"`
	Accounts map[string]account `json:"accounts"`
	MPTokenCipher string `json:"mp_token_cipher,omitempty"`
	MPAccountID int64 `json:"mp_account_id,omitempty"`
}

type fileStore struct {
	mu sync.RWMutex
	path string
	data storeData
}

func newFileStore(path string) (*fileStore, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil { return nil, err }
	s := &fileStore{path:path, data:storeData{Orders:map[string]order{}, Accounts:map[string]account{}}}
	raw, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) { return nil, err }
	if err == nil {
		if err := json.Unmarshal(raw, &s.data); err != nil {
			// Backward compatibility with the original orders-only JSON map.
			var legacy map[string]order
			if legacyErr := json.Unmarshal(raw, &legacy); legacyErr != nil { return nil, err }
			s.data.Orders = legacy
		}
		if s.data.Orders == nil { s.data.Orders = map[string]order{} }
		if s.data.Accounts == nil { s.data.Accounts = map[string]account{} }
	}
	return s, nil
}

func (s *fileStore) put(o order) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	o.UpdatedAt = time.Now().UTC()
	if old, ok := s.data.Orders[o.PublicID]; ok {
		o.CreatedAt = old.CreatedAt
	} else if o.CreatedAt.IsZero() {
		o.CreatedAt = time.Now().UTC()
	}
	old, hadOld := s.data.Orders[o.PublicID]
	s.data.Orders[o.PublicID] = o
	if err := s.flushLocked(); err != nil {
		if hadOld { s.data.Orders[o.PublicID] = old } else { delete(s.data.Orders, o.PublicID) }
		return err
	}
	return nil
}

func (s *fileStore) get(id string) (order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	o, ok := s.data.Orders[id]
	if !ok { return order{}, errNotFound }
	return o, nil
}

func (s *fileStore) putAccount(a account) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	if old, ok := s.data.Accounts[a.Phone]; ok {
		a.CreatedAt = old.CreatedAt
	} else if a.CreatedAt.IsZero() {
		a.CreatedAt = now
	}
	a.UpdatedAt = now
	old, hadOld := s.data.Accounts[a.Phone]
	s.data.Accounts[a.Phone] = a
	if err := s.flushLocked(); err != nil {
		if hadOld { s.data.Accounts[a.Phone] = old } else { delete(s.data.Accounts, a.Phone) }
		return err
	}
	return nil
}


func (s *fileStore) putAccountWithPaymentExpiry(a account) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	if old, ok := s.data.Accounts[a.Phone]; ok {
		a.CreatedAt = old.CreatedAt
	} else if a.CreatedAt.IsZero() {
		a.CreatedAt = now
	}
	a.UpdatedAt = now
	oldAccount, hadAccount := s.data.Accounts[a.Phone]
	oldExpiries := make(map[string]time.Time)
	for id, o := range s.data.Orders {
		if o.Phone == a.Phone && o.Status == "approved" {
			oldExpiries[id] = o.AccessExpiresAt
			o.AccessExpiresAt = a.ExpiresAt
			s.data.Orders[id] = o
		}
	}
	s.data.Accounts[a.Phone] = a
	if err := s.flushLocked(); err != nil {
		if hadAccount { s.data.Accounts[a.Phone] = oldAccount } else { delete(s.data.Accounts, a.Phone) }
		for id, expiry := range oldExpiries {
			o := s.data.Orders[id]
			o.AccessExpiresAt = expiry
			s.data.Orders[id] = o
		}
		return err
	}
	return nil
}

func (s *fileStore) getAccount(phone string) (account, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.data.Accounts[phone]
	return a, ok
}

func (s *fileStore) hasPendingPhone(phone string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, o := range s.data.Orders {
		if o.Phone == phone && ((o.Status == "creating" && time.Since(o.CreatedAt) < time.Hour) || (o.Status == "pending" && time.Since(o.CreatedAt) < time.Hour) || (o.Status == "approved" && !o.Provisioned)) {
			return true
		}
	}
	return false
}


func (s *fileStore) latestRecoverableOrder(phone string) (order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var latest order
	found := false
	for _, o := range s.data.Orders {
		if o.Phone != phone || (o.Status != "creating" && o.Status != "pending" && o.Status != "approved") { continue }
		if !found || o.CreatedAt.After(latest.CreatedAt) {
			latest = o
			found = true
		}
	}
	if !found { return order{}, errNotFound }
	return latest, nil
}

func (s *fileStore) listOrders() []order {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]order, 0, len(s.data.Orders))
	for _, o := range s.data.Orders { out = append(out, o) }
	return out
}

func (s *fileStore) listAccounts() []account {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]account, 0, len(s.data.Accounts))
	for _, a := range s.data.Accounts { out = append(out, a) }
	return out
}

func (s *fileStore) getMPTokenCipher() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.MPTokenCipher
}


func (s *fileStore) getMPAccountID() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.MPAccountID
}

func (s *fileStore) setMPAccountID(accountID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.data.MPAccountID
	s.data.MPAccountID = accountID
	if err := s.flushLocked(); err != nil {
		s.data.MPAccountID = old
		return err
	}
	return nil
}

// Rotates the current credential and, only when it is the same merchant
// account, updates still-reconcilable orders in one durable store write.
func (s *fileStore) setMPTokenInfo(ciphertext string, accountID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	oldCipher, oldAccountID := s.data.MPTokenCipher, s.data.MPAccountID
	changedOrders := make(map[string]string)
	if oldAccountID != 0 && oldAccountID == accountID {
		for id, o := range s.data.Orders {
			if o.MPAccountID == accountID && (o.Status == "creating" || o.Status == "pending" || o.Status == "approved") {
				changedOrders[id] = o.MPTokenCipher
				o.MPTokenCipher = ciphertext
				s.data.Orders[id] = o
			}
		}
	}
	s.data.MPTokenCipher = ciphertext
	s.data.MPAccountID = accountID
	if err := s.flushLocked(); err != nil {
		s.data.MPTokenCipher, s.data.MPAccountID = oldCipher, oldAccountID
		for id, old := range changedOrders {
			o := s.data.Orders[id]
			o.MPTokenCipher = old
			s.data.Orders[id] = o
		}
		return err
	}
	return nil
}

func (s *fileStore) setMPTokenCipher(ciphertext string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.data.MPTokenCipher
	s.data.MPTokenCipher = ciphertext
	if err := s.flushLocked(); err != nil {
		s.data.MPTokenCipher = old
		return err
	}
	return nil
}

// Drop transient personal/payment presentation data after provisioning. The
// encrypted merchant credential remains while chargeback reconciliation may run.
func (s *fileStore) pruneSensitive(now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := false
	for id, o := range s.data.Orders {
		if o.Provisioned && (o.QRCode != "" || o.QRCodeBase64 != "" || o.TicketURL != "" || o.Email != "" || o.PasswordCipher != "") {
			o.QRCode = ""
			o.QRCodeBase64 = ""
			o.TicketURL = ""
			o.Email = ""
			o.PasswordCipher = ""
			o.UpdatedAt = now.UTC()
			s.data.Orders[id] = o
			changed = true
		}
		if (o.Status == "rejected" || o.Status == "expired" || o.Status == "refunded" || o.Status == "creation_failed") && now.Sub(o.UpdatedAt) > 30*24*time.Hour {
			if o.MPTokenCipher != "" { o.MPTokenCipher = ""; changed = true }
			if o.Phone != "" { o.Phone = ""; changed = true }
			s.data.Orders[id] = o
		}
		if o.Status == "approved" && !o.AccessExpiresAt.IsZero() && now.After(o.AccessExpiresAt.Add(180*24*time.Hour)) {
			if o.MPTokenCipher != "" { o.MPTokenCipher = ""; changed = true }
			if o.Phone != "" { o.Phone = ""; changed = true }
			s.data.Orders[id] = o
		}
	}
	if !changed { return nil }
	return s.flushLocked()
}

func (s *fileStore) flushLocked() error {
	raw, err := json.Marshal(s.data)
	if err != nil { return err }
	tmp := s.path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil { return err }
	if _, err = f.Write(raw); err != nil { _ = f.Close(); return err }
	if err = f.Sync(); err != nil { _ = f.Close(); return err }
	if err = f.Close(); err != nil { return err }
	if err = os.Rename(tmp, s.path); err != nil { return err }
	dir, err := os.Open(filepath.Dir(s.path))
	if err == nil {
		_ = dir.Sync()
		_ = dir.Close()
	}
	return nil
}func (s *fileStore) flush() error {
	raw, err := json.Marshal(s.data)
	if err != nil { return err }
	tmp := s.path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil { return err }
	if err := f.Chmod(0600); err != nil { _ = f.Close(); return err }
	if _, err := f.Write(raw); err != nil { _ = f.Close(); return err }
	if err := f.Sync(); err != nil { _ = f.Close(); return err }
	if err := f.Close(); err != nil { return err }
	if err := os.Rename(tmp, s.path); err != nil { return err }
	// Best-effort directory sync makes the rename more durable across sudden power loss.
	if dir, err := os.Open(filepath.Dir(s.path)); err == nil {
		_ = dir.Sync()
		_ = dir.Close()
	}
	return nil
}

type account struct {
	Phone string `json:"phone"`
	PasswordCipher string `json:"password_cipher"`
	RouterOSUserID string `json:"routeros_user_id"`
	ExpiresAt time.Time `json:"expires_at"`
	LegacyUntil time.Time `json:"legacy_until,omitempty"`
	Grants []paymentGrant `json:"grants,omitempty"`
	LastPaymentID string `json:"last_payment_id"`
	Disabled bool `json:"disabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type storeData struct {
	Orders map[string]order `json:"orders"`
	Accounts map[string]account `json:"accounts"`
	MPTokenCipher string `json:"mp_token_cipher,omitempty"`
	MPAccountID int64 `json:"mp_account_id,omitempty"`
}

type fileStore struct {
	mu sync.RWMutex
	path string
	data storeData
}

func newFileStore(path string) (*fileStore, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil { return nil, err }
	s := &fileStore{path:path, data:storeData{Orders:map[string]order{}, Accounts:map[string]account{}}}
	raw, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) { return nil, err }
	if err == nil {
		if err := json.Unmarshal(raw, &s.data); err != nil {
			// Backward compatibility with the original orders-only JSON map.
			var legacy map[string]order
			if legacyErr := json.Unmarshal(raw, &legacy); legacyErr != nil { return nil, err }
			s.data.Orders = legacy
		}
		if s.data.Orders == nil { s.data.Orders = map[string]order{} }
		if s.data.Accounts == nil { s.data.Accounts = map[string]account{} }
	}
	return s, nil
}

func (s *fileStore) put(o order) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	o.UpdatedAt = time.Now().UTC()
	if old, ok := s.data.Orders[o.PublicID]; ok {
		o.CreatedAt = old.CreatedAt
	} else if o.CreatedAt.IsZero() {
		o.CreatedAt = time.Now().UTC()
	}
	old, hadOld := s.data.Orders[o.PublicID]
	s.data.Orders[o.PublicID] = o
	if err := s.flushLocked(); err != nil {
		if hadOld { s.data.Orders[o.PublicID] = old } else { delete(s.data.Orders, o.PublicID) }
		return err
	}
	return nil
}

func (s *fileStore) get(id string) (order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	o, ok := s.data.Orders[id]
	if !ok { return order{}, errNotFound }
	return o, nil
}

func (s *fileStore) putAccount(a account) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	if old, ok := s.data.Accounts[a.Phone]; ok {
		a.CreatedAt = old.CreatedAt
	} else if a.CreatedAt.IsZero() {
		a.CreatedAt = now
	}
	a.UpdatedAt = now
	old, hadOld := s.data.Accounts[a.Phone]
	s.data.Accounts[a.Phone] = a
	if err := s.flushLocked(); err != nil {
		if hadOld { s.data.Accounts[a.Phone] = old } else { delete(s.data.Accounts, a.Phone) }
		return err
	}
	return nil
}


func (s *fileStore) putAccountWithPaymentExpiry(a account) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	if old, ok := s.data.Accounts[a.Phone]; ok {
		a.CreatedAt = old.CreatedAt
	} else if a.CreatedAt.IsZero() {
		a.CreatedAt = now
	}
	a.UpdatedAt = now
	oldAccount, hadAccount := s.data.Accounts[a.Phone]
	oldExpiries := make(map[string]time.Time)
	for id, o := range s.data.Orders {
		if o.Phone == a.Phone && o.Status == "approved" {
			oldExpiries[id] = o.AccessExpiresAt
			o.AccessExpiresAt = a.ExpiresAt
			s.data.Orders[id] = o
		}
	}
	s.data.Accounts[a.Phone] = a
	if err := s.flushLocked(); err != nil {
		if hadAccount { s.data.Accounts[a.Phone] = oldAccount } else { delete(s.data.Accounts, a.Phone) }
		for id, expiry := range oldExpiries {
			o := s.data.Orders[id]
			o.AccessExpiresAt = expiry
			s.data.Orders[id] = o
		}
		return err
	}
	return nil
}

func (s *fileStore) getAccount(phone string) (account, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.data.Accounts[phone]
	return a, ok
}

func (s *fileStore) hasPendingPhone(phone string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, o := range s.data.Orders {
		if o.Phone == phone && ((o.Status == "creating" && time.Since(o.CreatedAt) < time.Hour) || (o.Status == "pending" && time.Since(o.CreatedAt) < time.Hour) || (o.Status == "approved" && !o.Provisioned)) {
			return true
		}
	}
	return false
}


func (s *fileStore) latestRecoverableOrder(phone string) (order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var latest order
	found := false
	for _, o := range s.data.Orders {
		if o.Phone != phone || (o.Status != "creating" && o.Status != "pending" && o.Status != "approved") { continue }
		if !found || o.CreatedAt.After(latest.CreatedAt) {
			latest = o
			found = true
		}
	}
	if !found { return order{}, errNotFound }
	return latest, nil
}

func (s *fileStore) listOrders() []order {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]order, 0, len(s.data.Orders))
	for _, o := range s.data.Orders { out = append(out, o) }
	return out
}

func (s *fileStore) listAccounts() []account {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]account, 0, len(s.data.Accounts))
	for _, a := range s.data.Accounts { out = append(out, a) }
	return out
}

func (s *fileStore) getMPTokenCipher() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.MPTokenCipher
}


func (s *fileStore) getMPAccountID() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.MPAccountID
}

func (s *fileStore) setMPAccountID(accountID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.data.MPAccountID
	s.data.MPAccountID = accountID
	if err := s.flushLocked(); err != nil {
		s.data.MPAccountID = old
		return err
	}
	return nil
}

// Rotates the current credential and, only when it is the same merchant
// account, updates still-reconcilable orders in one durable store write.
func (s *fileStore) setMPTokenInfo(ciphertext string, accountID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	oldCipher, oldAccountID := s.data.MPTokenCipher, s.data.MPAccountID
	changedOrders := make(map[string]string)
	if oldAccountID != 0 && oldAccountID == accountID {
		for id, o := range s.data.Orders {
			if o.MPAccountID == accountID && (o.Status == "creating" || o.Status == "pending" || o.Status == "approved") {
				changedOrders[id] = o.MPTokenCipher
				o.MPTokenCipher = ciphertext
				s.data.Orders[id] = o
			}
		}
	}
	s.data.MPTokenCipher = ciphertext
	s.data.MPAccountID = accountID
	if err := s.flushLocked(); err != nil {
		s.data.MPTokenCipher, s.data.MPAccountID = oldCipher, oldAccountID
		for id, old := range changedOrders {
			o := s.data.Orders[id]
			o.MPTokenCipher = old
			s.data.Orders[id] = o
		}
		return err
	}
	return nil
}

func (s *fileStore) setMPTokenCipher(ciphertext string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.data.MPTokenCipher
	s.data.MPTokenCipher = ciphertext
	if err := s.flushLocked(); err != nil {
		s.data.MPTokenCipher = old
		return err
	}
	return nil
}

// Drop transient personal/payment presentation data after provisioning. The
// encrypted merchant credential remains while chargeback reconciliation may run.
func (s *fileStore) pruneSensitive(now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := false
	for id, o := range s.data.Orders {
		if o.Provisioned && (o.QRCode != "" || o.QRCodeBase64 != "" || o.TicketURL != "" || o.Email != "" || o.PasswordCipher != "") {
			o.QRCode = ""
			o.QRCodeBase64 = ""
			o.TicketURL = ""
			o.Email = ""
			o.PasswordCipher = ""
			o.UpdatedAt = now.UTC()
			s.data.Orders[id] = o
			changed = true
		}
		if (o.Status == "rejected" || o.Status == "expired" || o.Status == "refunded" || o.Status == "creation_failed") && now.Sub(o.UpdatedAt) > 30*24*time.Hour {
			if o.MPTokenCipher != "" { o.MPTokenCipher = ""; changed = true }
			if o.Phone != "" { o.Phone = ""; changed = true }
			s.data.Orders[id] = o
		}
		if o.Status == "approved" && !o.AccessExpiresAt.IsZero() && now.After(o.AccessExpiresAt.Add(180*24*time.Hour)) {
			if o.MPTokenCipher != "" { o.MPTokenCipher = ""; changed = true }
			if o.Phone != "" { o.Phone = ""; changed = true }
			s.data.Orders[id] = o
		}
	}
	if !changed { return nil }
	return s.flushLocked()
}

func (s *fileStore) flushLocked() error {
	raw, err := json.Marshal(s.data)
	if err != nil { return err }
	tmp := s.path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil { return err }
	if _, err = f.Write(raw); err != nil { _ = f.Close(); return err }
	if err = f.Sync(); err != nil { _ = f.Close(); return err }
	if err = f.Close(); err != nil { return err }
	if err = os.Rename(tmp, s.path); err != nil { return err }
	dir, err := os.Open(filepath.Dir(s.path))
	if err == nil {
		_ = dir.Sync()
		_ = dir.Close()
	}
	return nil
}
