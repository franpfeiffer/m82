package shell

import (
	"os/exec"
	"strings"
	"syscall"
)

const createNoWindow = 0x08000000

const owner = "Add-Type -AssemblyName System.Windows.Forms; $o = New-Object System.Windows.Forms.Form; $o.TopMost = $true; $o.ShowInTaskbar = $false; $o.StartPosition = 'CenterScreen'; $o.Size = New-Object System.Drawing.Size(1, 1); $o.Opacity = 0; $o.Show(); $o.Activate(); "

func powershell(script string, done func(string)) {
	go func() {
		cmd := exec.Command("powershell", "-NoProfile", "-STA", "-Command", "[Console]::OutputEncoding = [Text.Encoding]::UTF8; "+script)
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
		out, err := cmd.Output()
		if v := strings.TrimRight(string(out), "\r\n"); err == nil && v != "" {
			done(v)
		}
	}()
}

func quote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func pickFile(title, ext string, done func(string)) {
	powershell(owner+"$f = New-Object System.Windows.Forms.OpenFileDialog; $f.Title = "+quote(title)+"; $f.Filter = "+quote(ext+" files (*."+ext+")|*."+ext)+"; if ($f.ShowDialog($o) -eq 'OK') { $f.FileName }", done)
}

func pickFolder(title string, done func(string)) {
	powershell(owner+"$f = New-Object System.Windows.Forms.FolderBrowserDialog; $f.Description = "+quote(title)+"; $f.ShowNewFolderButton = $true; if ($f.ShowDialog($o) -eq 'OK') { $f.SelectedPath }", done)
}

func askSecret(title, message string, done func(string)) {
	ask(title, message, "$true", done)
}

func askText(title, message string, done func(string)) {
	ask(title, message, "$false", done)
}

func ask(title, message, secure string, done func(string)) {
	powershell("Add-Type -AssemblyName System.Windows.Forms; $f = New-Object System.Windows.Forms.Form; $f.Text = "+quote(title)+"; $f.Width = 420; $f.Height = 170; $f.FormBorderStyle = 'FixedDialog'; $f.MaximizeBox = $false; $f.MinimizeBox = $false; $f.StartPosition = 'CenterScreen'; $f.TopMost = $true; "+
		"$l = New-Object System.Windows.Forms.Label; $l.Text = "+quote(message)+"; $l.SetBounds(12, 10, 380, 36); $f.Controls.Add($l); "+
		"$t = New-Object System.Windows.Forms.TextBox; $t.UseSystemPasswordChar = "+secure+"; $t.SetBounds(12, 50, 380, 24); $f.Controls.Add($t); "+
		"$ok = New-Object System.Windows.Forms.Button; $ok.Text = 'OK'; $ok.DialogResult = 'OK'; $ok.SetBounds(236, 88, 75, 26); $f.Controls.Add($ok); $f.AcceptButton = $ok; "+
		"$c = New-Object System.Windows.Forms.Button; $c.Text = 'Cancel'; $c.DialogResult = 'Cancel'; $c.SetBounds(317, 88, 75, 26); $f.Controls.Add($c); $f.CancelButton = $c; "+
		"$f.Add_Shown({ $f.Activate(); $t.Focus() }); "+
		"if ($f.ShowDialog() -eq 'OK') { [Console]::Out.Write($t.Text) }", done)
}
