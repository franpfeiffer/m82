package shell

import (
	"slices"
	"strings"
	"time"

	"github.com/energye/cef/cef"
	cefTypes "github.com/energye/cef/cef/types"
	"github.com/energye/lcl/lcl"
)

const glanceBarHeight = 40

type glance struct {
	c     cef.IChromium_150
	v     cef.ICEFBrowserViewComponent_150
	ov    cef.ICefOverlayController
	url   string
	title string
	from  *Tab
}

func (s *Shell) openGlance(from *Tab, url string) {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") || from == nil || !slices.Contains(s.shown, from) {
		return
	}
	s.closeExtension()
	if s.paletteOpen {
		s.closePalette(false)
	}
	if g := s.glance; g != nil {
		g.url, g.title = url, ""
		g.c.LoadURLWithStrFrame(url, g.c.Browser().GetMainFrame())
		s.glanceBar()
		return
	}
	g := &glance{url: url, from: from}
	g.c, g.v = s.makeView(url, false, s.contextFor(from), nil)
	g.c.SetOnBeforeClose(func(sender lcl.IObject, browser cef.ICefBrowser) {
		later(func() {
			if s.glance == g {
				s.closeGlance()
			}
			if g.ov.IsValid() {
				g.ov.DestroyOverlay()
			}
		})
	})
	g.ov = s.win.AddOverlayView(g.v.BrowserView(), cefTypes.CEF_DOCKING_MODE_CUSTOM, true)
	if s.glanceUI == nil {
		s.glanceUI = s.newUIView(s.page("glancebar"), s.onGlance)
		s.glanceBarOV = s.win.AddOverlayView(s.glanceUI.view.BrowserView(), cefTypes.CEF_DOCKING_MODE_CUSTOM, true)
	}
	s.glance = g
	s.dim(true)
	s.glanceBar()
	s.place()
	show(s.glanceBarOV, true)
	later(func() {
		if s.glance != g || !s.mayFocus() {
			return
		}
		size := g.ov.GetSize()
		keyChild(size.Width, size.Height)
		g.v.RequestFocus()
		if g.c.Initialized() {
			g.c.SetFocus(true)
		}
	})
}

func (s *Shell) closeGlance() {
	g := s.glance
	if g == nil {
		return
	}
	s.glance = nil
	show(g.ov, false)
	show(s.glanceBarOV, false)
	s.dim(false)
	g.c.CloseBrowser(true)
	keyMain()
}

func (s *Shell) expandGlance() {
	g := s.glance
	if g == nil {
		return
	}
	show(s.glanceBarOV, false)
	s.dim(false)
	s.glance = nil
	s.openFrom(g.from, g.url, true)
	t, start := s.active, time.Now()
	var wait func()
	wait = func() {
		if t != nil && t.Loading || time.Since(start) < 300*time.Millisecond {
			if time.Since(start) < 3*time.Second {
				time.AfterFunc(100*time.Millisecond, func() { later(wait) })
				return
			}
		}
		show(g.ov, false)
		g.c.CloseBrowser(true)
	}
	wait()
}

func (s *Shell) dim(on bool) {
	code := "window.__m82dim && window.__m82dim(false)"
	if on {
		code = "window.__m82dim && window.__m82dim(true)"
	}
	for _, t := range s.shown {
		if t.chromium != nil && t.chromium.Initialized() {
			if b := t.chromium.Browser(); b != nil && b.IsValid() {
				f := b.GetMainFrame()
				f.ExecuteJavaScript(code, f.GetUrl(), 0)
			}
		}
	}
}

func (s *Shell) glanceOf(c cef.IChromium_150) *glance {
	if s.glance != nil && s.glance.c == c {
		return s.glance
	}
	return nil
}

func (s *Shell) ownsGlance(browser cef.ICefBrowser) bool {
	return s.glance != nil && owns(s.glance.c, browser) || s.glanceUI != nil && s.glanceUI.owns(browser)
}

func (s *Shell) glanceBar() {
	if g := s.glance; g != nil {
		s.glanceUI.emit("glance", map[string]string{"url": g.url, "title": g.title, "host": displayHost(siteOf(g.url))})
	}
}

func (s *Shell) onGlance(m message) {
	switch m.Op {
	case "ready":
		s.glanceBar()
	case "expand":
		s.expandGlance()
	case "close":
		s.closeGlance()
		s.focusContent()
	}
}

func (s *Shell) placeGlance() {
	g := s.glance
	if g == nil {
		return
	}
	right := s.width - gap
	if !s.settings.SidebarCollapsed {
		right = s.width - s.settings.SidebarWidth
	}
	left, top, bottom := int32(gap), int32(gap), s.height-gap
	margin := max((right-left)/14, 24)
	x, w := left+margin, right-left-2*margin
	y := top + 12
	h := bottom - 12 - y
	s.glanceBarOV.SetBounds(cef.TCefRect{X: x, Y: y, Width: w, Height: glanceBarHeight})
	g.ov.SetBounds(cef.TCefRect{X: x, Y: y + glanceBarHeight, Width: w, Height: h - glanceBarHeight})
	show(g.ov, true)
}

func (s *Shell) glanceKey(browser cef.ICefBrowser, key int32, m keyMods) (func(), bool) {
	if !s.ownsGlance(browser) {
		return nil, false
	}
	switch {
	case key == vkEscape && !m.mod:
		return func() {
			s.closeGlance()
			s.focusContent()
		}, true
	case m.mod && !m.shift && key == 'W':
		return func() {
			s.closeGlance()
			s.focusContent()
		}, true
	case m.mod && key == vkReturn:
		return s.expandGlance, true
	}
	return nil, false
}
