package shell

import "sync"

var queue struct {
	sync.Mutex
	fns []func()
}

func later(fn func()) {
	queue.Lock()
	queue.fns = append(queue.fns, fn)
	queue.Unlock()
}

func pump() {
	queue.Lock()
	fns := queue.fns
	queue.fns = nil
	queue.Unlock()
	for _, fn := range fns {
		fn()
	}
	post(pump, 10)
}
