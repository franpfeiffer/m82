package shell

import (
	"testing"

	"m82/internal/vault"
)

func TestSecure(t *testing.T) {
	for origin, want := range map[string]bool{
		"https://example.com":    true,
		"http://example.com":     false,
		"http://localhost:3000":  true,
		"http://127.0.0.1":       true,
		"http://localhost.evil":  false,
		"file:///tmp/login.html": false,
		"":                       false,
	} {
		if got := secure(origin); got != want {
			t.Errorf("secure(%q) = %v, want %v", origin, got, want)
		}
	}
}

func TestLoginsWWW(t *testing.T) {
	s := syncShell(t, "a")
	_ = s.vault.Save(vault.Credential{Origin: "https://example.com", Username: "me", Password: "pw"})
	_ = s.vault.Save(vault.Credential{Origin: "https://www.other.com", Username: "you", Password: "pw"})
	for origin, want := range map[string]string{
		"https://example.com":     "https://example.com",
		"https://www.example.com": "https://example.com",
		"https://other.com":       "https://www.other.com",
		"https://evil.com":        "",
		"http://example.com":      "",
	} {
		saved, creds := s.logins(origin)
		if len(creds) == 0 {
			saved = ""
		}
		if saved != want {
			t.Errorf("logins(%q) = %q, want %q", origin, saved, want)
		}
	}
}
