package main

import (
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestParseSettings(t *testing.T) {
	old := settings{"https://example.atlassian.net", "a@example.com", "dummy", ""}
	for _, input := range []string{"https://other.atlassian.net\na@example.com\n", old.URL + "\nb@example.com\n", old.URL + "\na@example.com\nx\ny", "x\ny\n" + strings.Repeat("a", 16384)} {
		if _, err := parseSettings(strings.NewReader(input), old); err == nil {
			t.Fatal("accepted invalid settings")
		}
	}
	s, err := parseSettings(strings.NewReader(old.URL+"/\n"+old.Email+"\n"), old)
	if err != nil || s != old {
		t.Fatal("reuse failed", err)
	}
	s, err = parseSettings(strings.NewReader(old.URL+"\nb@example.com\nnew"), old)
	if err != nil || s.Token != "new" {
		t.Fatal("replacement failed", err)
	}
}

func TestHostCredential(t *testing.T) {
	if runtime.GOOS != "linux" || os.Getenv("REX_JIRA_TEST_HOST_CREDS") != "1" {
		t.Skip("requires systemd host key")
	}
	t.Setenv("HOME", t.TempDir())
	path, err := credentialPath()
	if err != nil {
		t.Fatal(err)
	}
	want := settings{"https://example.atlassian.net", "a@example.com", "dummy-only-test-token", ""}
	if err := storeSettings(path, want); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("unsafe credential permissions")
	}
	data, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(data), want.Token) {
		t.Fatal("expected encrypted credential")
	}
	got, err := loadSettings(path)
	if err != nil || got != want {
		t.Fatal("failed credential roundtrip", err)
	}
}
