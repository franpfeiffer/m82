package importer

import (
	"bytes"
	"errors"
	"os/exec"
)

func (s Source) decryptor() (decryptor, error) {
	if s.Keyring == "" {
		return nil, errors.New("no keychain entry known for " + s.Name)
	}
	out, err := exec.Command("security", "find-generic-password", "-w", "-a", s.Keyring, "-s", s.Keyring+" Safe Storage").Output()
	if err != nil {
		return nil, errors.New("macOS didn't allow access to " + s.Keyring + " Safe Storage")
	}
	key := cbcKey(bytes.TrimRight(out, "\n"), 1003)
	return cbcDecryptor(map[string][][]byte{"v10": {key}}, true), nil
}
