package main

import (
	"errors"
	"github.com/zalando/go-keyring"
	"strings"
	"testing"
)

func TestMacKeychain(t *testing.T) {
	keyring.MockInit()
	defer keyring.MockInit()
	if s, err := loadSettings(keychainService); err != nil || s != (settings{}) {
		t.Fatal("missing entry")
	}
	want := settings{"https://example.atlassian.net", "a@example.com", strings.Repeat("a", 700), ""}
	for _, token := range []string{want.Token, "updated"} {
		want.Token = token
		if err := storeSettings(keychainService, want); err != nil {
			t.Fatal(err)
		}
		if got, err := loadSettings(keychainService); err != nil || got != want {
			t.Fatal("round trip failed")
		}
	}
	if err := saveKeychain(make([]byte, 3000)); err == nil {
		t.Fatal("oversized input")
	}
	if err := keyring.Set(keychainService, keychainAccount, "bad"); err != nil {
		t.Fatal(err)
	}
	if _, err := loadSettings(keychainService); err == nil {
		t.Fatal("invalid record")
	}
	keyring.MockInitWithError(errors.New("locked"))
	if _, err := loadSettings(keychainService); err == nil {
		t.Fatal("locked keychain treated as empty")
	}
	if err := storeSettings(keychainService, want); err == nil {
		t.Fatal("write error ignored")
	}
}
