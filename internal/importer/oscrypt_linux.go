package importer

import (
	"bytes"
	"os/exec"
	"strings"
)

func (s Source) decryptor() (decryptor, error) {
	keys := map[string][][]byte{"v10": {cbcKey([]byte("peanuts"), 1), cbcKey(nil, 1)}}
	if bin, err := exec.LookPath("secret-tool"); err == nil {
		app := strings.ToLower(strings.Fields(s.Keyring + " chrome")[0])
		if out, err := exec.Command(bin, "lookup", "application", app).Output(); err == nil && len(bytes.TrimSpace(out)) > 0 {
			keys["v11"] = [][]byte{cbcKey(bytes.TrimRight(out, "\n"), 1), cbcKey(nil, 1)}
		}
	}
	return cbcDecryptor(keys, false), nil
}
