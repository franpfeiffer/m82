package shell

import (
	"encoding/json"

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

func (s *Shell) handlePasswords(c cef.IChromium_150) {
	c.SetOnLoadEnd(func(sender lcl.IObject, browser cef.ICefBrowser, frame cef.ICefFrame, status int32) {
		if !frame.IsMain() || !owns(c, browser) || s.captureJS == "" {
			return
		}
		u := frame.GetUrl()
		if site := siteOf(u); len(site) > 7 && (site[:7] == "http://" || site[:8] == "https://") {
			frame.ExecuteJavaScript(s.captureJS, u, 0)
			frame.ExecuteJavaScript(s.glanceJS, u, 0)
		}
	})
	c.SetOnProcessMessageReceived(func(sender lcl.IObject, browser cef.ICefBrowser, frame cef.ICefFrame, src cefTypes.TCefProcessId, msg cef.ICefProcessMessage, handled *bool) {
		if frame == nil || !frame.IsMain() || !owns(c, browser) {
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
			s.fill(frame, origin)
		case "glance":
			url := m.URL
			later(func() { s.openGlance(s.tabOf(c), url) })
		}
	})
}

func (s *Shell) captured(c cef.IChromium_150, origin, user, pass string) {
	t := s.tabOf(c)
	if t == nil || t.Private || origin == "" {
		return
	}
	if pass == "" {
		t.loginUser = user
		return
	}
	if user == "" {
		user = t.loginUser
	}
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

func (s *Shell) fill(frame cef.ICefFrame, origin string) {
	creds, err := s.vault.Lookup(origin)
	if err != nil || len(creds) == 0 || s.fillJS == "" {
		return
	}
	c := creds[0]
	user, _ := json.Marshal(c.Username)
	pass, _ := json.Marshal(c.Password)
	frame.ExecuteJavaScript(s.fillJS+"("+string(user)+","+string(pass)+")", frame.GetUrl(), 0)
	go s.vault.Touch(origin, c.Username)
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
	kept := s.saves[:0]
	for _, p := range s.saves {
		if p.tab != t {
			kept = append(kept, p)
		}
	}
	clear(s.saves[len(kept):])
	s.saves = kept
}
