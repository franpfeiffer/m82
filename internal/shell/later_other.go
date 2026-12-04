//go:build !linux

package shell

func later(fn func()) {
	post(fn, 0)
}

func pump() {}
