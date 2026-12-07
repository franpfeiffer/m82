package shell

import (
	"sync"

	"github.com/energye/cef/cef"
	cefTypes "github.com/energye/cef/cef/types"
)

var queue struct {
	sync.Mutex
	fns []func()
}

var tick cef.IEngTask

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
	for tick == nil {
		t := cef.NewEngTask()
		t.SetOnTaskExecute(pump)
		tick = cef.AsEngTask(t.AsIntfTask())
	}
	cef.MiscFunc.CefPostDelayedTask(cefTypes.TID_UI, tick, 10)
}
