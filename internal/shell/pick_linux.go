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
