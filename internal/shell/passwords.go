package shell

import (
	"encoding/json"
	"net/url"

	"github.com/energye/cef/cef"
	cefTypes "github.com/energye/cef/cef/types"
	"github.com/energye/lcl/lcl"

	"m82/internal/vault"
)

type savePrompt struct {
	ID     int    `json:"id"`
	Host   string `json:"host"`
	User   string `json:"user"`
	Update bool   `json:"update"`

	tab    *Tab
	origin string
	pass   string
}

type fillOffer struct {
	Host  string   `json:"host"`
	Users []string `json:"users"`

	tab       *Tab
	origin    string
	dismissed bool
}

func (s *Shell) handlePasswords(c cef.IChromium_150) {
	c.SetOnLoadEnd(func(sender lcl.IObject, browser cef.ICefBrowser, frame cef.ICefFrame, status int32) {
		if !owns(c, browser) {
			return
		}
		u := frame.GetUrl()
		site := siteOf(u)
		web := len(site) > 7 && (site[:7] == "http://" || site[:8] == "https://")
		if web && s.popupJS != "" {
			frame.ExecuteJavaScript(s.popupJS, u, 0)
		}
		if !frame.IsMain() || s.captureJS == "" {
			return
		}
		later(func() {
			if t := s.tabOf(c); t != nil && t.Audible {
				t.Audible = false
				s.push()
			}
		})
		if web {
			frame.ExecuteJavaScript(s.captureJS, u, 0)
			frame.ExecuteJavaScript(s.glanceJS, u, 0)
		}
	})
	c.SetOnProcessMessageReceived(func(sender lcl.IObject, browser cef.ICefBrowser, frame cef.ICefFrame, src cefTypes.TCefProcessId, msg cef.ICefProcessMessage, handled *bool) {
		if frame == nil || !frame.IsMain() || !owns(c, browser) {
			return
		}
		if msg.GetName() == "m82pid" {
			*handled = true
			pid := int(msg.GetArgumentList().GetInt(0))
			later(func() {
				if t := s.tabOf(c); t != nil {
					t.pid = pid
				}
			})
			return
		}
		m, ok := decode(msg)
		if !ok {
			return
		}
		*handled = true
		origin := siteOf(frame.GetUrl())
		switch m.Op {
		case "credential":
			later(func() { s.captured(c, origin, m.User, m.Pass) })
		case "fill":
			later(func() { s.offerFill(c, origin) })
		case "audible":
			on := m.Allow
			later(func() {
				if t := s.tabOf(c); t != nil && t.Audible != on && !t.Chrome {
					t.Audible = on
					s.push()
				}
			})
		case "glance":
			url := m.URL
			later(func() { s.openGlance(s.tabOf(c), url) })
		}
	})
}

func (s *Shell) captured(c cef.IChromium_150, origin, user, pass string) {
	t := s.tabOf(c)
	if t == nil || t.Private || !secure(origin) {
		return
	}
	if pass == "" {
		t.loginUser, t.loginOrigin = user, origin
		return
	}
	if user == "" && t.loginOrigin == origin {
		user = t.loginUser
	}
	t.loginUser, t.loginOrigin = "", ""
	same, never, err := s.vault.Known(origin, user, pass)
	if err != nil || same || never {
		return
	}
	for _, p := range s.saves {
		if p.tab == t && p.origin == origin && p.User == user && p.pass == pass {
			return
		}
	}
	existing, _ := s.vault.Lookup(origin)
	update := false
	for _, x := range existing {
		update = update || x.Username == user
	}
	s.dropSaves(t)
	s.nextPrompt++
	s.saves = append(s.saves, &savePrompt{ID: s.nextPrompt, Host: displayHost(origin), User: user, Update: update, tab: t, origin: origin, pass: pass})
	if t == s.active {
		s.revealPrompt()
	}
	s.push()
}

func secure(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	h := u.Hostname()
	return u.Scheme == "https" || u.Scheme == "http" && (h == "localhost" || h == "127.0.0.1" || h == "::1")
}

func (s *Shell) offerFill(c cef.IChromium_150, origin string) {
	t := s.tabOf(c)
	if t == nil || t.Private || !secure(origin) || siteOf(t.URL) != origin {
		return
	}
	if o := s.offer; o != nil && o.tab == t && o.origin == origin {
		return
	}
	creds, err := s.vault.Lookup(origin)
	if err != nil || len(creds) == 0 {
		return
	}
	users := make([]string, len(creds))
	for i, c := range creds {
		users[i] = c.Username
	}
	s.offer = &fillOffer{Host: displayHost(origin), Users: users, tab: t, origin: origin}
	if t == s.active {
		s.revealPrompt()
	}
	s.push()
}

func (s *Shell) currentFill() *fillOffer {
	if o := s.offer; o != nil && !o.dismissed && o.tab == s.active && siteOf(o.tab.URL) == o.origin {
		return o
	}
	return nil
}

func (s *Shell) answerFill(i int) {
	o := s.currentFill()
	if o == nil {
		return
	}
	o.dismissed = true
	if i >= 0 && i < len(o.Users) && o.tab.chromium != nil && s.fillJS != "" {
		if f := o.tab.chromium.Browser().GetMainFrame(); f != nil && siteOf(f.GetUrl()) == o.origin {
			creds, _ := s.vault.Lookup(o.origin)
			for _, c := range creds {
				if c.Username == o.Users[i] {
					user, _ := json.Marshal(c.Username)
					pass, _ := json.Marshal(c.Password)
					f.ExecuteJavaScript(s.fillJS+"("+string(user)+","+string(pass)+")", f.GetUrl(), 0)
					go s.vault.Touch(o.origin, c.Username)
					break
				}
			}
		}
	}
	s.push()
	s.settle()
}

func (s *Shell) currentSave() *savePrompt {
	for _, p := range s.saves {
		if p.tab == s.active {
			return p
		}
	}
	return nil
}

func (s *Shell) answerSave(id int, op string) {
	var p *savePrompt
	for _, x := range s.saves {
		if x.ID == id {
			p = x
		}
	}
	if p == nil {
		return
	}
	switch op {
	case "save":
		_ = s.vault.Save(vault.Credential{Origin: p.origin, Username: p.User, Password: p.pass})
	case "never":
		_ = s.vault.Never(p.origin)
	}
	s.dropSaves(p.tab)
	s.push()
	s.settle()
}

func (s *Shell) dropSaves(t *Tab) {
	if s.offer != nil && s.offer.tab == t {
		s.offer = nil
	}
	kept := s.saves[:0]
	for _, p := range s.saves {
		if p.tab != t {
			kept = append(kept, p)
		}
	}
	clear(s.saves[len(kept):])
	s.saves = kept
}
