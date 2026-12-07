package shell

import (
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/energye/cef/cef"
)

type command struct {
	title  string
	action string
}

type notice struct {
	ID     int    `json:"id"`
	Text   string `json:"text"`
	Code   string `json:"code,omitempty"`
	Action string `json:"action,omitempty"`

	run       func()
	dismissed func()
}

func (s *Shell) commands() []command {
	var out []command
	if ok, current := defaultBrowser(); ok && !current {
		out = append(out, command{"Set m82 as Default Browser", "default"})
	}
	out = append(out, command{"Settings", "settings"}, command{"Task Manager", "tasks"}, command{"Copy URL", "copyurl"}, command{"New Private Tab", "private"})
	if s.active != nil {
		out = append(out, command{"Unload Tab", "unload"})
	}
	if len(s.privateTabs()) > 0 {
		out = append(out, command{"Close All Private Tabs", "private:close"})
	}
	out = append(out,
		command{"Clear Browsing Data from the Last Hour", "clear:hour"},
		command{"Clear Browsing Data from the Last Day", "clear:day"},
		command{"Clear All Browsing Data", "clear:all"},
	)
	out = append(out, command{"Change Accent Color", "accent"})
	out = append(out, command{"Print…", "print"}, command{"Save Page as PDF", "pdf"})
	out = append(out, s.syncCommands()...)
	return append(out, s.importCommands()...)
}

func (s *Shell) commandItems(q string) []item {
	var out []item
	for _, c := range s.commands() {
		if words(strings.ToLower(c.title), q) {
			out = append(out, item{Kind: "command", Title: c.title, Action: c.action})
		}
	}
	return out
}

func words(text, q string) bool {
	fields := strings.Fields(q)
	for _, f := range fields {
		if !strings.Contains(text, f) {
			return false
		}
	}
	return len(fields) > 0
}

func (s *Shell) command(action string) {
	name, arg, _ := strings.Cut(action, ":")
	switch name {
	case "private":
		if arg == "close" {
			s.closePrivate()
		} else {
			s.openPrivate()
		}
	case "default":
		makeDefaultBrowser()
	case "print":
		s.print()
	case "pdf":
		s.savePDF()
	case "settings":
		s.openSettings()
	case "tasks":
		s.openTasks()
	case "chromium":
		s.open("chrome://settings", true)
	case "copyurl":
		s.copyURL()
	case "unload":
		s.unload(s.active)
	case "accent":
		s.side.emit("accentPicker", nil)
		if s.settings.SidebarCollapsed {
			s.peek(true)
		}
	case "clear":
		s.clearData(arg)
	case "import":
		s.importFrom(arg)
	case "passwords":
		s.pickPasswords()
	case "sync":
		s.syncCommand(arg)
	}
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func (s *Shell) setAccent(c string) {
	if c != "" && !hexColor.MatchString(c) {
		return
	}
	s.settings.Accent = strings.ToLower(c)
	_ = s.store.SaveSettings(s.settings)
	s.push()
}

func (s *Shell) notify(text, action string, run func(), ttl time.Duration) int {
	s.nextPrompt++
	n := &notice{ID: s.nextPrompt, Text: text, Action: action, run: run}
	s.notices = append(s.notices, n)
	if ttl > 0 {
		id := n.ID
		time.AfterFunc(ttl, func() { later(func() { s.dismiss(id) }) })
	}
	s.push()
	return n.ID
}

func (s *Shell) dismiss(id int) {
	for i, n := range s.notices {
		if n.ID == id {
			s.notices = append(s.notices[:i], s.notices[i+1:]...)
			s.push()
			return
		}
	}
}

func (s *Shell) onNotice(id int, act bool) {
	for _, n := range s.notices {
		if n.ID == id {
			s.dismiss(id)
			if act && n.run != nil {
				n.run()
			}
			if !act && n.dismissed != nil {
				n.dismissed()
			}
			return
		}
	}
}

func (s *Shell) noticeCode(id int, code string) {
	for _, n := range s.notices {
		if n.ID == id {
			n.Code = code
		}
	}
	s.push()
}

func (s *Shell) onDismiss(id int, fn func()) {
	for _, n := range s.notices {
		if n.ID == id {
			n.dismissed = fn
		}
	}
}

func (s *Shell) openIncoming() {
	list := incoming()
	if w := woke(); len(list) == 0 && !w || !s.built {
		return
	}
	for _, u := range list {
		if filepath.IsAbs(u) {
			p := filepath.ToSlash(u)
			if !strings.HasPrefix(p, "/") {
				p = "/" + p
			}
			u = "file://" + p
		}
		s.open(u, true)
	}
	activateApp()
	s.win.Activate()
}

func (s *Shell) clearData(span string) {
	var since int64
	label := "all time"
	switch span {
	case "hour":
		since, label = time.Now().Add(-time.Hour).Unix(), "the last hour"
	case "day":
		since, label = time.Now().Add(-24*time.Hour).Unix(), "the last day"
	}
	origins := s.history.Clear(since)
	if span == "all" {
		s.devtoolsCall("Network.clearBrowserCache", nil)
		s.devtoolsCall("Network.clearBrowserCookies", nil)
		s.closed = nil
	}
	for _, o := range origins {
		s.devtoolsCall("Storage.clearDataForOrigin", map[string]any{"origin": o, "storageTypes": "all"})
	}
	_ = s.history.Flush()
	s.changed()
	s.notify("Cleared m82 history, cookies and site data from "+label+".", "More options", func() { s.open("chrome://settings/clearBrowserData", true) }, 10*time.Second)
}

func (s *Shell) devtoolsCall(method string, params map[string]any) bool {
	if s.chromeC == nil || !s.chromeC.Initialized() {
		return false
	}
	d := cef.DictionaryValueRef.New()
	for k, v := range params {
		switch v := v.(type) {
		case string:
			d.SetString(k, v)
		case bool:
			d.SetBool(k, v)
		case float64:
			d.SetDouble(k, v)
		}
	}
	s.chromeC.ExecuteDevToolsMethod(0, method, d)
	return true
}
