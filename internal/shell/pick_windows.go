package shell

import (
	"os/exec"
	"strings"
	"syscall"
)

func pickFile(title, ext string, done func(string)) {
	script := "Add-Type -AssemblyName System.Windows.Forms; $f = New-Object System.Windows.Forms.OpenFileDialog; $f.Title = '" + strings.ReplaceAll(title, "'", "''") + "'; $f.Filter = '" + ext + " files (*." + ext + ")|*." + ext + "'; if ($f.ShowDialog() -eq 'OK') { $f.FileName }"
	go func() {
		cmd := exec.Command("powershell", "-NoProfile", "-STA", "-Command", script)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		out, err := cmd.Output()
		if path := strings.TrimSpace(string(out)); err == nil && path != "" {
			done(path)
		}
	}()
}
