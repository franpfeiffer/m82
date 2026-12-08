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

var (
	tick cef.IEngTask
	idle int
)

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
	delay := int64(10)
	if len(fns) > 0 {
		idle = 0
	} else if idle++; idle > 100 {
		delay = 50
	}
	for tick == nil {
		t := cef.NewEngTask()
		t.SetOnTaskExecute(pump)
		tick = cef.AsEngTask(t.AsIntfTask())
	}
	cef.MiscFunc.CefPostDelayedTask(cefTypes.TID_UI, tick, delay)
}
