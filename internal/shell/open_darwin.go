package shell

import "os/exec"

func openPath(path string, reveal bool) {
	args := []string{path}
	if reveal {
		args = []string{"-R", path}
	}
	cmd := exec.Command("open", args...)
	if cmd.Start() == nil {
		go cmd.Wait()
	}
}
