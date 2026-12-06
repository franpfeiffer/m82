package shell

import (
	"github.com/energye/cef/cef"

	"m82/internal/store"
)

const privateSpace = -1

func (s *Shell) privateContext() cef.ICefRequestContext {
	if s.privateCtx == nil {
		s.privateCtx = cef.RequestContextRef.NewWithStrX3BoolX2RCHandler("", "", "", false, false, nil)
	}
	return s.privateCtx
}

func (s *Shell) contextFor(t *Tab) cef.ICefRequestContext {
	if t != nil && t.Private {
		return s.privateContext()
	}
	return nil
}

func (s *Shell) openPrivate() {
	if s.spaceIndex(privateSpace) < 0 {
		if s.space != privateSpace {
			s.lastNormal = s.space
		}
		s.spaces = append(s.spaces, store.Workspace{ID: privateSpace, Name: "Private", Private: true})
	}
	if s.space != privateSpace {
		s.lastNormal = s.space
	}
	s.space = privateSpace
	s.closeGlance()
	s.hide(nil)
	s.shown = nil
	s.active = nil
	s.docked()
	s.win.SetTitle("m82 — Private")
	s.changed()
	s.openPalette("new")
}

func (s *Shell) privateTabs() []*Tab {
	var out []*Tab
	for _, t := range s.tabs {
		if t.Private {
			out = append(out, t)
		}
	}
	return out
}

func (s *Shell) endPrivate() bool {
	if len(s.privateTabs()) > 0 {
		return false
	}
	i := s.spaceIndex(privateSpace)
	if i < 0 {
		return false
	}
	s.spaces = append(s.spaces[:i], s.spaces[i+1:]...)
	delete(s.lastActive, privateSpace)
	s.privateCtx = nil
	if s.space != privateSpace {
		s.changed()
		return true
	}
	next := s.lastNormal
	if s.spaceIndex(next) < 0 && len(s.spaces) > 0 {
		next = s.spaces[0].ID
	}
	s.space = 0
	s.switchSpace(next)
	return true
}

func (s *Shell) closePrivate() {
	for _, t := range s.privateTabs() {
		s.close(t)
	}
	s.endPrivate()
}
