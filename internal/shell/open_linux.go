package shell

import (
	"os/exec"
	"path/filepath"
)

func openPath(path string, reveal bool) {
	if reveal {
		path = filepath.Dir(path)
	}
	cmd := exec.Command("xdg-open", path)
	if cmd.Start() == nil {
		go cmd.Wait()
	}
}
