package vault

import (
	"bytes"
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var keyringMarker = []byte("m82-keyring\n")

func SystemKey(dir string, mock bool) func() ([]byte, error) {
	if mock {
		return FileKey(dir, Plain, Plain)
	}
	attrs := []string{"application", "m82", "profile", dir}
	protect := func(key []byte) ([]byte, error) {
		if storeSecret(attrs, key) != nil {
			return key, nil
		}
		return keyringMarker, nil
	}
	unprotect := func(raw []byte) ([]byte, error) {
		if bytes.Equal(raw, keyringMarker) {
			return lookupSecret(attrs)
		}
		if storeSecret(attrs, raw) == nil {
			if got, err := lookupSecret(attrs); err == nil && bytes.Equal(got, raw) {
				_ = os.WriteFile(filepath.Join(dir, "passwords.key"), keyringMarker, 0o600)
			}
		}
		return raw, nil
	}
	return FileKey(dir, protect, unprotect)
}

func storeSecret(attrs []string, key []byte) error {
	cmd := exec.Command("secret-tool", append([]string{"store", "--label=m82 Passwords"}, attrs...)...)
	cmd.Stdin = strings.NewReader(base64.StdEncoding.EncodeToString(key))
	return cmd.Run()
}

func lookupSecret(attrs []string) ([]byte, error) {
	out, err := exec.Command("secret-tool", append([]string{"lookup"}, attrs...)...).Output()
	if err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(strings.TrimSpace(string(out)))
}
