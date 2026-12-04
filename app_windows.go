package main

import (
	"os"
	"path/filepath"
	"regexp"

	"golang.org/x/sys/windows/registry"
)

var scoopVersion = regexp.MustCompile(`(?i)(\\apps\\m82\\)[^\\]+(\\m82\.exe)$`)

func prepareApplication() {
	exe, err := os.Executable()
	if err != nil || os.Getenv("M82_PROFILE") != "" {
		return
	}
	if current := scoopVersion.ReplaceAllString(exe, "${1}current${2}"); current != exe && exists(current) {
		exe = current
	}
	quoted := `"` + exe + `"`
	open := quoted + ` "%1"`
	icon := exe + ",0"
	if ico := filepath.Join(filepath.Dir(exe), "m82.ico"); exists(ico) {
		icon = ico
	}
	const base = `Software\Clients\StartMenuInternet\m82`
	keys := []struct {
		path   string
		values map[string]string
	}{
		{base, map[string]string{"": "m82"}},
		{base + `\DefaultIcon`, map[string]string{"": icon}},
		{base + `\shell\open\command`, map[string]string{"": quoted}},
		{base + `\Capabilities`, map[string]string{"ApplicationName": "m82", "ApplicationDescription": "Chromium browser with vertical tabs", "ApplicationIcon": icon}},
		{base + `\Capabilities\URLAssociations`, map[string]string{"http": "m82URL", "https": "m82URL"}},
		{base + `\Capabilities\FileAssociations`, map[string]string{".htm": "m82HTML", ".html": "m82HTML", ".xhtml": "m82HTML"}},
		{`Software\RegisteredApplications`, map[string]string{"m82": base + `\Capabilities`}},
		{`Software\Classes\m82URL`, map[string]string{"": "m82 URL", "URL Protocol": ""}},
		{`Software\Classes\m82URL\DefaultIcon`, map[string]string{"": icon}},
		{`Software\Classes\m82URL\shell\open\command`, map[string]string{"": open}},
		{`Software\Classes\m82HTML`, map[string]string{"": "m82 HTML Document"}},
		{`Software\Classes\m82HTML\DefaultIcon`, map[string]string{"": icon}},
		{`Software\Classes\m82HTML\shell\open\command`, map[string]string{"": open}},
	}
	for _, k := range keys {
		key, _, err := registry.CreateKey(registry.CURRENT_USER, k.path, registry.QUERY_VALUE|registry.SET_VALUE)
		if err != nil {
			continue
		}
		for name, value := range k.values {
			if old, _, err := key.GetStringValue(name); err != nil || old != value {
				_ = key.SetStringValue(name, value)
			}
		}
		key.Close()
	}
}
