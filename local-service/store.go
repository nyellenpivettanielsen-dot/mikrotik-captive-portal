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

type fileStore struct {
	mu sync.RWMutex
	path string
	orders map[string]order
}

func newFileStore(path string) (*fileStore,error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil { return nil,err }
	s := &fileStore{path:path,orders:map[string]order{}}
	raw, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) { return nil,err }
	if err == nil {
		if err := json.Unmarshal(raw,&s.orders); err != nil { return nil,err }
	}
	return s,nil
}

func (s *fileStore) put(o order) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	o.UpdatedAt = time.Now().UTC()
	if old,ok := s.orders[o.PublicID]; ok { o.CreatedAt=old.CreatedAt }
	s.orders[o.PublicID]=o
	return s.flush()
}

func (s *fileStore) get(id string) (order,error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	o,ok:=s.orders[id]
	if !ok { return order{},errNotFound }
	return o,nil
}

func (s *fileStore) flush() error {
	raw,err:=json.Marshal(s.orders)
	if err!=nil { return err }
	tmp:=s.path+".tmp"
	if err:=os.WriteFile(tmp,raw,0600); err!=nil { return err }
	return os.Rename(tmp,s.path)
}
