package shell

import (
	"time"

	"github.com/energye/cef/cef"
)

func (s *Shell) inPair(t *Tab) bool {
	return t != nil && (s.pair[0] == t || s.pair[1] == t)
}

func (s *Shell) hide(keep []*Tab) {
	for _, x := range s.shown {
		visible := false
		for _, k := range keep {
			visible = visible || k == x
		}
		if !visible && x.view != nil {
			x.view.SetVisible(false)
			x.seen = time.Now()
		}
	}
}

func (s *Shell) splitWith(t *Tab) {
	a := s.active
	if a == nil || t == nil || t == a || a.Chrome && t.Chrome {
		return
	}
	s.pair = [2]*Tab{a, t}
	s.activate(a)
}

func (s *Shell) unsplit() {
	if s.pair[0] == nil {
		return
	}
	s.pair = [2]*Tab{}
	if s.active != nil {
		s.activate(s.active)
	}
}

func (s *Shell) toggleSplit() {
	if s.inPair(s.active) {
		s.unsplit()
		return
	}
	if p := s.previous; p != nil && s.index(p) >= 0 && s.inSpace(p) {
		s.splitWith(p)
	}
}

func (s *Shell) focused(c cef.IChromium_150) {
	t := s.tabOf(c)
	if t == nil || t == s.active || !s.inPair(t) || !s.inPair(s.active) {
		return
	}
	s.previous = s.active
	s.active = t
	s.lastActive[s.space] = t
	s.docked()
	s.win.SetTitle(t.Title)
	s.changed()
}
