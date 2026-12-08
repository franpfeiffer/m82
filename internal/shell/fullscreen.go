package shell

import (
	"slices"

	"github.com/energye/cef/cef"
	"github.com/energye/lcl/lcl"
)

func (s *Shell) watchFullscreen(c cef.IChromium_150) {
	c.SetOnFullScreenModeChange(func(sender lcl.IObject, browser cef.ICefBrowser, on bool) {
		later(func() { s.fullscreen(s.tabOf(c), on) })
	})
}

func (s *Shell) fullscreen(t *Tab, on bool) {
	if t == nil || on == (s.cinema == t) || on && !slices.Contains(s.shown, t) || !on && s.cinema != t {
		return
	}
	if on {
		s.closePalette(false)
		s.closeGlance()
		s.cinema = t
		if !s.win.IsFullscreen() {
			s.cinemaWin = true
			s.win.SetIsFullscreen(true)
		}
	} else {
		s.cinema = nil
		if s.cinemaWin {
			s.cinemaWin = false
			s.win.SetIsFullscreen(false)
		}
	}
	for _, x := range s.shown {
		if x != t && x.view != nil {
			x.view.SetVisible(!on)
		}
	}
	s.peeking = false
	s.docked()
	s.apply()
	s.content.Layout()
}

func (s *Shell) exitCinema() {
	t := s.cinema
	if t == nil {
		return
	}
	if t.chromium != nil && t.chromium.Initialized() {
		t.chromium.ExitFullscreen(true)
	}
	s.fullscreen(t, false)
}

func (s *Shell) windowFullscreened(done bool) {
	if done && s.cinema != nil && !s.win.IsFullscreen() {
		s.cinemaWin = false
		s.exitCinema()
	}
}
