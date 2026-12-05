//go:build windows

package shell

import (
	"syscall"
	"unsafe"

	"github.com/energye/cef/cef"
	"github.com/energye/lcl/types"
	"golang.org/x/sys/windows/registry"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	openClipboard    = user32.NewProc("OpenClipboard")
	closeClipboard   = user32.NewProc("CloseClipboard")
	emptyClipboard   = user32.NewProc("EmptyClipboard")
	setClipboardData = user32.NewProc("SetClipboardData")
	getCursorPos     = user32.NewProc("GetCursorPos")
	releaseCapture   = user32.NewProc("ReleaseCapture")
	sendMessage      = user32.NewProc("SendMessageW")
	foregroundWindow = user32.NewProc("GetForegroundWindow")
	windowProcess    = user32.NewProc("GetWindowThreadProcessId")
	globalAlloc      = kernel32.NewProc("GlobalAlloc")
	globalFree       = kernel32.NewProc("GlobalFree")
	globalLock       = kernel32.NewProc("GlobalLock")
	globalUnlock     = kernel32.NewProc("GlobalUnlock")
	moveMemory       = kernel32.NewProc("RtlMoveMemory")
)

const (
	cfUnicodeText = 13
	gmemMoveable  = 0x0002
)

func cursor() (int32, int32, bool) {
	var p types.TPoint
	if r, _, _ := getCursorPos.Call(uintptr(unsafe.Pointer(&p))); r == 0 {
		return 0, 0, false
	}
	p = cef.DisplayRef.ScreenPointFromPixels(p)
	return p.X, p.Y, true
}

func dragWindow(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	releaseCapture.Call()
	sendMessage.Call(hwnd, 0xA1, 2, 0)
}

func foreground() bool {
	w, _, _ := foregroundWindow.Call()
	if w == 0 {
		return false
	}
	var pid uint32
	windowProcess.Call(w, uintptr(unsafe.Pointer(&pid)))
	return pid == uint32(syscall.Getpid())
}

func systemDark() bool {
	return true
}

func keyChild(width, height int32) bool {
	return false
}

func keyMain() {}

func setClipboard(text string) {
	data, err := syscall.UTF16FromString(text)
	if err != nil {
		return
	}
	if r, _, _ := openClipboard.Call(0); r == 0 {
		return
	}
	defer closeClipboard.Call()
	emptyClipboard.Call()
	size := uintptr(len(data) * 2)
	h, _, _ := globalAlloc.Call(gmemMoveable, size)
	if h == 0 {
		return
	}
	p, _, _ := globalLock.Call(h)
	if p == 0 {
		globalFree.Call(h)
		return
	}
	moveMemory.Call(p, uintptr(unsafe.Pointer(&data[0])), size)
	globalUnlock.Call(h)
	if r, _, _ := setClipboardData.Call(cfUnicodeText, h); r == 0 {
		globalFree.Call(h)
	}
}

func defaultBrowser() (supported, current bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\Shell\Associations\UrlAssociations\https\UserChoice`, registry.QUERY_VALUE)
	if err != nil {
		return true, false
	}
	defer k.Close()
	id, _, err := k.GetStringValue("ProgId")
	return true, err == nil && id == "m82URL"
}

func makeDefaultBrowser() {
	openPath("ms-settings:defaultapps", false)
}
