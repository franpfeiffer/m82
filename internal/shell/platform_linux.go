//go:build linux

package shell

import (
	"os"
	"os/exec"
	"strings"
)

func cursor() (int32, int32, bool) {
	return 0, 0, false
}

func systemDark() bool {
	return true
}

func keyChild(width, height int32) bool {
	return false
}

func keyMain() {}

func setClipboard(text string) {
	tools := [][]string{{"xclip", "-selection", "clipboard"}, {"xsel", "--clipboard", "--input"}}
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		tools = append([][]string{{"wl-copy"}}, tools...)
	}
	for _, t := range tools {
		path, err := exec.LookPath(t[0])
		if err != nil {
			continue
		}
		cmd := exec.Command(path, t[1:]...)
		cmd.Stdin = strings.NewReader(text)
		if cmd.Start() == nil {
			go cmd.Wait()
			return
		}
	}
}

func defaultBrowser() (supported, current bool) {
	return false, false
}

func makeDefaultBrowser() {}
