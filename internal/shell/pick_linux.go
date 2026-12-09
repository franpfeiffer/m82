package shell

import (
	"fmt"
	"net/url"
	"os/exec"
	"strings"
	"sync/atomic"

	"github.com/godbus/dbus/v5"
)

type portalFilter struct {
	Name     string
	Patterns []portalPattern
}

type portalPattern struct {
	Kind    uint32
	Pattern string
}

var portalToken atomic.Int64

func portalPick(title string, opts map[string]dbus.Variant, done func(string)) bool {
	bus, err := dbus.SessionBus()
	if err != nil || len(bus.Names()) == 0 {
		return false
	}
	token := fmt.Sprintf("m82_%d", portalToken.Add(1))
	sender := strings.ReplaceAll(strings.TrimPrefix(bus.Names()[0], ":"), ".", "_")
	path := dbus.ObjectPath("/org/freedesktop/portal/desktop/request/" + sender + "/" + token)
	match := []dbus.MatchOption{dbus.WithMatchObjectPath(path), dbus.WithMatchInterface("org.freedesktop.portal.Request"), dbus.WithMatchMember("Response")}
	if bus.AddMatchSignal(match...) != nil {
		return false
	}
	ch := make(chan *dbus.Signal, 8)
	bus.Signal(ch)
	stop := func() {
		bus.RemoveSignal(ch)
		_ = bus.RemoveMatchSignal(match...)
	}
	opts["handle_token"] = dbus.MakeVariant(token)
	desktop := bus.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop")
	if desktop.Call("org.freedesktop.portal.FileChooser.OpenFile", 0, "", title, opts).Err != nil {
		stop()
		return false
	}
	go func() {
		defer stop()
		for sig := range ch {
			if sig.Path != path || len(sig.Body) < 2 {
				continue
			}
			code, _ := sig.Body[0].(uint32)
			res, _ := sig.Body[1].(map[string]dbus.Variant)
			uris, _ := res["uris"].Value().([]string)
			if code == 0 && len(uris) > 0 {
				if u, err := url.Parse(uris[0]); err == nil && u.Scheme == "file" {
					done(u.Path)
				}
			}
			return
		}
	}()
	return true
}

func pickFile(title, ext string, done func(string)) {
	filters := []portalFilter{{strings.ToUpper(ext) + " files", []portalPattern{{0, "*." + ext}}}}
	if portalPick(title, map[string]dbus.Variant{"filters": dbus.MakeVariant(filters)}, done) {
		return
	}
	dialog([]string{"--file-selection", "--title=" + title, "--file-filter=*." + ext}, []string{"--getopenfilename", ".", "*." + ext, "--title", title}, done)
}

func pickFolder(title string, done func(string)) {
	if portalPick(title, map[string]dbus.Variant{"directory": dbus.MakeVariant(true)}, done) {
		return
	}
	dialog([]string{"--file-selection", "--directory", "--title=" + title}, []string{"--getexistingdirectory", ".", "--title", title}, done)
}

func dialog(zenity, kdialog []string, done func(string)) {
	var cmd *exec.Cmd
	if p, err := exec.LookPath("zenity"); err == nil {
		cmd = exec.Command(p, zenity...)
	} else if p, err := exec.LookPath("kdialog"); err == nil {
		cmd = exec.Command(p, kdialog...)
	} else {
		return
	}
	go func() {
		out, err := cmd.Output()
		if v := strings.TrimRight(string(out), "\n"); err == nil && v != "" {
			done(v)
		}
	}()
}

func askSecret(title, message string, done func(string)) {
	later(func() { prompter(title, message, true, done) })
}

func askText(title, message string, done func(string)) {
	later(func() { prompter(title, message, false, done) })
}
