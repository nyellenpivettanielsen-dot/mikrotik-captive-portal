package main

import "testing"

func TestAdminPasswordHash(t *testing.T) {
	salt, hash, err := newAdminPasswordHash("Example-Master-Password-2026!")
	if err != nil { t.Fatal(err) }
	if len(salt) != 16 || len(hash) != 32 { t.Fatalf("unexpected verifier lengths: salt=%d hash=%d", len(salt), len(hash)) }
	if !verifyAdminPassword("Example-Master-Password-2026!", salt, hash) { t.Fatal("correct password rejected") }
	if verifyAdminPassword("wrong-password", salt, hash) { t.Fatal("incorrect password accepted") }
}
