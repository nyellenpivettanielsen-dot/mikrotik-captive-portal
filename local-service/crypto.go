package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"io"
)

type passwordVault struct { aead cipher.AEAD }

func newPasswordVault(encodedKey string) (*passwordVault,error) {
	key,err:=base64.StdEncoding.DecodeString(encodedKey)
	if err!=nil || len(key)!=32 { return nil,fmt.Errorf("DATA_ENCRYPTION_KEY must be base64 for exactly 32 random bytes") }
	block,err:=aes.NewCipher(key)
	if err!=nil { return nil,err }
	aead,err:=cipher.NewGCM(block)
	if err!=nil { return nil,err }
	return &passwordVault{aead:aead},nil
}

func (v *passwordVault) seal(plaintext string) (string,error) {
	nonce:=make([]byte,v.aead.NonceSize())
	if _,err:=io.ReadFull(rand.Reader,nonce); err!=nil { return "",err }
	ciphertext:=v.aead.Seal(nonce,nonce,[]byte(plaintext),nil)
	return base64.RawStdEncoding.EncodeToString(ciphertext),nil
}

func (v *passwordVault) open(encoded string) (string,error) {
	raw,err:=base64.RawStdEncoding.DecodeString(encoded)
	if err!=nil || len(raw)<v.aead.NonceSize() { return "",fmt.Errorf("invalid encrypted password") }
	nonce:=raw[:v.aead.NonceSize()]
	plain,err:=v.aead.Open(nil,nonce,raw[v.aead.NonceSize():],nil)
	if err!=nil { return "",fmt.Errorf("cannot decrypt account password") }
	return string(plain),nil
}

func sameSecret(a,b string) bool {
	if len(a)!=len(b) { return false }
	return subtle.ConstantTimeCompare([]byte(a),[]byte(b))==1
}
