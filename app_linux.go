package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
)

var cellar = regexp.MustCompile(`^(.*)/Cellar/m82/[^/]+/libexec/m82$`)

func prepareApplication() {
	real, err := os.Executable()
	if err != nil || os.Getenv("M82_PROFILE") != "" {
		return
	}
	exe := real
	if m := cellar.FindStringSubmatch(real); m != nil {
		if bin := filepath.Join(m[1], "bin", "m82"); exists(bin) {
			exe = bin
		}
	}
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return
		}
		data = filepath.Join(home, ".local", "share")
	}
	if icon, err := os.ReadFile(filepath.Join(filepath.Dir(real), "m82.svg")); err == nil {
		writeIfChanged(filepath.Join(data, "icons", "hicolor", "scalable", "apps", "m82.svg"), icon)
	}
	entry := "[Desktop Entry]\nType=Application\nName=m82\nGenericName=Web Browser\nComment=Browse the web\nExec=" + exe + " %U\nIcon=m82\nTerminal=false\nCategories=Network;WebBrowser;\nMimeType=text/html;application/xhtml+xml;x-scheme-handler/http;x-scheme-handler/https;\nStartupNotify=true\nStartupWMClass=m82\n"
	writeIfChanged(filepath.Join(data, "applications", "m82.desktop"), []byte(entry))
}

func writeIfChanged(path string, b []byte) {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, b) {
		return
	}
	if os.MkdirAll(filepath.Dir(path), 0o755) == nil {
		_ = os.WriteFile(path, b, 0o644)
	}
}
