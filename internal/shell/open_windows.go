package shell

import "os/exec"

func openPath(path string, reveal bool) {
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	if reveal {
		cmd = exec.Command("explorer", "/select,", path)
	}
	if cmd.Start() == nil {
		go cmd.Wait()
	}
}
