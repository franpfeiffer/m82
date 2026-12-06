package shell

import (
	"os/exec"
	"strings"
)

func pickFile(title, ext string, done func(string)) {
	var cmd *exec.Cmd
	if p, err := exec.LookPath("zenity"); err == nil {
		cmd = exec.Command(p, "--file-selection", "--title="+title, "--file-filter=*."+ext)
	} else if p, err := exec.LookPath("kdialog"); err == nil {
		cmd = exec.Command(p, "--getopenfilename", ".", "*."+ext, "--title", title)
	} else {
		return
	}
	go func() {
		out, err := cmd.Output()
		if path := strings.TrimSpace(string(out)); err == nil && path != "" {
			done(path)
		}
	}()
}

func dialog(zenity, kdialog []string, done func(string)) {
	var cmd *exec.Cmd
	if p, err := exec.LookPath("zenity"); err == nil {
		cmd = exec.Command(p, zenity...)
	} else if p, err := exec.LookPath("kdialog"); err == nil {
		cmd = exec.Command(p, kdialog...)
	} else {
		return
	}
	go func() {
		out, err := cmd.Output()
		if v := strings.TrimRight(string(out), "\n"); err == nil && v != "" {
			done(v)
		}
	}()
}

func pickFolder(title string, done func(string)) {
	dialog([]string{"--file-selection", "--directory", "--title=" + title}, []string{"--getexistingdirectory", ".", "--title", title}, done)
}

func askSecret(title, message string, done func(string)) {
	dialog([]string{"--password", "--title=" + title + ": " + message}, []string{"--password", message, "--title", title}, done)
}

func askText(title, message string, done func(string)) {
	dialog([]string{"--entry", "--title=" + title, "--text=" + message}, []string{"--inputbox", message, "--title", title}, done)
}
