package importer

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"m82/internal/vault"
)

var errAppBound = errors.New("this browser locks its cookies to itself on Windows")

func (s Source) decryptor() (decryptor, error) {
	var key []byte
	if b, err := os.ReadFile(filepath.Join(filepath.Dir(s.Dir), "Local State")); err == nil {
		var state struct {
			OSCrypt struct {
				Key string `json:"encrypted_key"`
			} `json:"os_crypt"`
		}
		if json.Unmarshal(b, &state) == nil {
			if raw, err := base64.StdEncoding.DecodeString(state.OSCrypt.Key); err == nil && bytes.HasPrefix(raw, []byte("DPAPI")) {
				key, _ = vault.Unprotect(raw[5:])
			}
		}
	}
	return func(v []byte) ([]byte, error) {
		switch {
		case bytes.HasPrefix(v, []byte("v20")):
			return nil, errAppBound
		case bytes.HasPrefix(v, []byte("v10")):
			if key == nil {
				return nil, errUndecryptable
			}
			return decryptGCM(key, v[3:])
		}
		return vault.Unprotect(v)
	}, nil
}
