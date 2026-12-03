//go:build !darwin

package shell

import (
	"strings"
	"sync"
)

var (
	linksMu sync.Mutex
	links   []string
)

func Listen(args []string) {
	linksMu.Lock()
	defer linksMu.Unlock()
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

func activateApp() {}
