//go:build linux

package shell

import (
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/godbus/dbus/v5"
)

func cursor() (int32, int32, bool) {
	return 0, 0, false
}

func dragWindow(hwnd uintptr) {}

func foreground() bool {
	return false
}

var dark struct {
	once sync.Once
	on   atomic.Bool
}

func systemDark() bool {
	dark.once.Do(func() {
		dark.on.Store(true)
		go watchDark()
	})
	return dark.on.Load()
}

func watchDark() {
	bus, err := dbus.SessionBus()
	if err != nil {
		return
	}
	set := func(v dbus.Variant) {
		scheme, _ := v.Value().(uint32)
		dark.on.Store(scheme != 2)
	}
	var v dbus.Variant
	if bus.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop").Call("org.freedesktop.portal.Settings.ReadOne", 0, "org.freedesktop.appearance", "color-scheme").Store(&v) == nil {
		set(v)
	}
	if bus.AddMatchSignal(dbus.WithMatchInterface("org.freedesktop.portal.Settings"), dbus.WithMatchMember("SettingChanged")) != nil {
		return
	}
	ch := make(chan *dbus.Signal, 8)
	bus.Signal(ch)
	for sig := range ch {
		if len(sig.Body) == 3 && sig.Body[0] == "org.freedesktop.appearance" && sig.Body[1] == "color-scheme" {
			if v, ok := sig.Body[2].(dbus.Variant); ok {
				set(v)
			}
		}
	}
}

func keyChild(width, height int32) bool {
	return false
}

func keyMain() {}

func setClipboard(text string) {
	tools := [][]string{{"xclip", "-selection", "clipboard"}, {"xsel", "--clipboard", "--input"}}
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		tools = append([][]string{{"wl-copy"}}, tools...)
	}
	for _, t := range tools {
		path, err := exec.LookPath(t[0])
		if err != nil {
			continue
		}
		cmd := exec.Command(path, t[1:]...)
		cmd.Stdin = strings.NewReader(text)
		if cmd.Start() == nil {
			go cmd.Wait()
			return
		}
	}
}

var browserCheck struct {
	at                 time.Time
	supported, current bool
}

func defaultBrowser() (supported, current bool) {
	if time.Since(browserCheck.at) < time.Minute {
		return browserCheck.supported, browserCheck.current
	}
	browserCheck.at = time.Now()
	path, err := exec.LookPath("xdg-settings")
	if err != nil {
		browserCheck.supported, browserCheck.current = false, false
		return false, false
	}
	out, err := exec.Command(path, "get", "default-web-browser").Output()
	browserCheck.supported, browserCheck.current = true, err == nil && strings.TrimSpace(string(out)) == "m82.desktop"
	return browserCheck.supported, browserCheck.current
}

func makeDefaultBrowser() {
	if path, err := exec.LookPath("xdg-settings"); err == nil && exec.Command(path, "set", "default-web-browser", "m82.desktop").Run() == nil {
		browserCheck.at = time.Time{}
	}
}
