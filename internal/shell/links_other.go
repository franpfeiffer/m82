//go:build !darwin

package shell

import (
	"strings"
	"sync"
)

var (
	linksMu sync.Mutex
	links   []string
	woken   bool
)

func Listen(args []string) {
	linksMu.Lock()
	defer linksMu.Unlock()
	woken = true
	for _, a := range args {
		if a != "" && !strings.HasPrefix(a, "-") {
			links = append(links, a)
		}
	}
}

func incoming() []string {
	linksMu.Lock()
	defer linksMu.Unlock()
	out := links
	links = nil
	return out
}

func woke() bool {
	linksMu.Lock()
	defer linksMu.Unlock()
	w := woken
	woken = false
	return w
}

func activateApp() {}

func installMenu(spec string) {}

func menuActions() []string { return nil }

func checkMenu(action string, on bool) {}
