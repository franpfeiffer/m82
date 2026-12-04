package shell

import "testing"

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
