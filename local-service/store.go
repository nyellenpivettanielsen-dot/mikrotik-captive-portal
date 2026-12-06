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

type account struct {
	Phone string `json:"phone"`
	PasswordCipher string `json:"password_cipher"`
	RouterOSUserID string `json:"routeros_user_id"`
	ExpiresAt time.Time `json:"expires_at"`
	LastPaymentID string `json:"last_payment_id"`
	Disabled bool `json:"disabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type storeData struct {
	Orders map[string]order `json:"orders"`
	Accounts map[string]account `json:"accounts"`
	Settings map[string]string `json:"settings"`
}

type fileStore struct {
	mu sync.RWMutex
	path string
	data storeData
}

func newFileStore(path string) (*fileStore,error) {
	if err := os.MkdirAll(filepath.Dir(path),0700); err != nil { return nil,err }
	s:=&fileStore{path:path,data:storeData{Orders:map[string]order{},Accounts:map[string]account{},Settings:map[string]string{}}}
	raw,err:=os.ReadFile(path)
	if err!=nil && !os.IsNotExist(err) { return nil,err }
	if err==nil {
		if err:=json.Unmarshal(raw,&s.data); err!=nil { return nil,err }
		if s.data.Orders==nil {
			// One-time compatibility with the initial prototype's orders-only JSON map.
			var legacy map[string]order
			if legacyErr:=json.Unmarshal(raw,&legacy); legacyErr!=nil { return nil,legacyErr }
			s.data.Orders=legacy
		}
		if s.data.Accounts==nil { s.data.Accounts=map[string]account{} }
		if s.data.Settings==nil { s.data.Settings=map[string]string{} }
	}
	return s,nil
}

func (s *fileStore) put(o order) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	o.UpdatedAt=time.Now().UTC()
	if old,ok:=s.data.Orders[o.PublicID]; ok { o.CreatedAt=old.CreatedAt } else if o.CreatedAt.IsZero() { o.CreatedAt=time.Now().UTC() }
	s.data.Orders[o.PublicID]=o
	return s.flush()
}

func (s *fileStore) get(id string) (order,error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	o,ok:=s.data.Orders[id]
	if !ok { return order{},errNotFound }
	return o,nil
}

func (s *fileStore) putAccount(a account) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now:=time.Now().UTC()
	if old,ok:=s.data.Accounts[a.Phone]; ok { a.CreatedAt=old.CreatedAt } else if a.CreatedAt.IsZero() { a.CreatedAt=now }
	a.UpdatedAt=now
	s.data.Accounts[a.Phone]=a
	return s.flush()
}

func (s *fileStore) getAccount(phone string) (account,bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a,ok:=s.data.Accounts[phone]
	return a,ok
}

func (s *fileStore) hasPendingPhone(phone string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _,o:=range s.data.Orders {
		if o.Phone==phone && (o.Status=="creating" || o.Status=="pending" || (o.Status=="approved" && !o.Provisioned)) { return true }
	}
	return false
}

func (s *fileStore) listOrders() []order {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out:=make([]order,0,len(s.data.Orders))
	for _,o:=range s.data.Orders { out=append(out,o) }
	return out
}

func (s *fileStore) listAccounts() []account {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out:=make([]account,0,len(s.data.Accounts))
	for _,a:=range s.data.Accounts { out=append(out,a) }
	return out
}

func (s *fileStore) getSetting(key string) (string,bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v,ok:=s.data.Settings[key]
	return v,ok
}

func (s *fileStore) putSetting(key,value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data.Settings==nil { s.data.Settings=map[string]string{} }
	s.data.Settings[key]=value
	return s.flush()
}

func (s *fileStore) flush() error {
	raw,err:=json.Marshal(s.data)
	if err!=nil { return err }
	tmp:=s.path+".tmp"
	if err:=os.WriteFile(tmp,raw,0600); err!=nil { return err }
	return os.Rename(tmp,s.path)
}
