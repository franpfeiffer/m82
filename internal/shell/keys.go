package shell

import (
	"io/fs"
	"math"
	"runtime"
	"slices"

	"github.com/energye/cef/cef"
	cefTypes "github.com/energye/cef/cef/types"
	"github.com/energye/lcl/lcl"
	"github.com/energye/lcl/types"
)

const (
	vkTab       = 0x09
	vkReturn    = 0x0D
	vkEscape    = 0x1B
	vkLeft      = 0x25
	vkUp        = 0x26
	vkRight     = 0x27
	vkDown      = 0x28
	vkF5        = 0x74
	vkF11       = 0x7A
	vkF12       = 0x7B
	vkNumpad0   = 0x60
	vkNumpad1   = 0x61
	vkNumpad9   = 0x69
	vkAdd       = 0x6B
	vkSubtract  = 0x6D
	vkComma     = 0xBC
	vkPlus      = 0xBB
	vkMinus     = 0xBD
	vkOpen      = 0xDB
	vkClose     = 0xDD
	vkBackslash = 0xDC
)

const (
	mac     = runtime.GOOS == "darwin"
	windows = runtime.GOOS == "windows"
	linux   = runtime.GOOS == "linux"
)

type keyMods struct {
	mod, shift, alt, ctrl bool
}

func (s *Shell) onPreKey(sender lcl.IObject, browser cef.ICefBrowser, e cef.TCefKeyEvent, osEvent cefTypes.TCefEventHandle, isShortcut *bool, result *bool) {
	if e.Kind != cefTypes.KEYEVENT_RAWKEYDOWN {
		return
	}
	m := keyMods{
		shift: e.Modifiers&cefTypes.EVENTFLAG_SHIFT_DOWN != 0,
		alt:   e.Modifiers&cefTypes.EVENTFLAG_ALT_DOWN != 0,
		ctrl:  e.Modifiers&cefTypes.EVENTFLAG_CONTROL_DOWN != 0,
	}
	if mac {
		m.mod = e.Modifiers&cefTypes.EVENTFLAG_COMMAND_DOWN != 0
	} else {
		m.mod = m.ctrl
	}
	if mac && m.mod && !m.alt && edit(browser, e.WindowsKeyCode, m.shift) {
		*result = true
		return
	}
	if e.WindowsKeyCode == vkEscape && s.palette.owns(browser) {
		return
	}
	if run, ok := s.glanceKey(browser, e.WindowsKeyCode, m); ok {
		*result = true
		later(run)
		return
	}
	if e.WindowsKeyCode == vkEscape && s.ownsExtension(browser) {
		*result = true
		later(func() {
			s.closeExtension()
			s.focusContent()
		})
		return
	}
	if !(m.mod && e.WindowsKeyCode == 'Q') && s.popup(browser) {
		k := e.WindowsKeyCode
		if m.mod && !m.shift && !m.alt && k == 'W' || m.mod && m.alt && k == 'I' || k == vkF12 && !m.mod {
			*result = true
			if t := s.devtoolsOf(browser); t != nil {
				later(func() { s.inspect(t, false) })
			} else {
				browser.GetHost().CloseBrowser(false)
			}
		}
		return
	}
	run := s.shortcut(e.WindowsKeyCode, m)
	if run == nil {
		return
	}
	*result = true
	later(run)
}

func spaceKey(m keyMods) bool {
	if mac {
		return m.ctrl && !m.mod && !m.alt && !m.shift
	}
	return m.alt && !m.ctrl && !m.shift
}

func edit(browser cef.ICefBrowser, key int32, shift bool) bool {
	frame := browser.GetFocusedFrame()
	if frame == nil || !frame.IsValid() {
		return false
	}
	switch key {
	case 'C':
		if shift {
			return false
		}
		frame.Copy()
	case 'X':
		frame.Cut()
	case 'V':
		frame.Paste()
	case 'A':
		frame.SelectAll()
	case 'Z':
		if shift {
			frame.Redo()
		} else {
			frame.Undo()
		}
	default:
		return false
	}
	return true
}

func (s *Shell) shortcut(key int32, m keyMods) func() {
	switch {
	case key == vkEscape && !m.mod && s.paletteOpen:
		return func() { s.closePalette(true) }
	case m.ctrl && key == vkTab:
		if m.shift {
			return func() { s.cycle(-1) }
		}
		return func() { s.cycle(1) }
	case key == vkF5 && !m.mod:
		if m.shift {
			return s.hardReload
		}
		return s.reload
	case key == vkF12 && !m.mod:
		return s.devtools
	case !mac && key == vkF11 && !m.mod:
		return func() { s.win.SetIsFullscreen(!s.win.IsFullscreen()) }
	case !mac && m.alt && !m.mod && key == vkLeft:
		return s.back
	case !mac && m.alt && !m.mod && key == vkRight:
		return s.forward
	case spaceKey(m) && key >= '1' && key <= '9':
		n := int(key - '1')
		return func() { s.nthSpace(n) }
	case spaceKey(m) && key >= vkNumpad1 && key <= vkNumpad9:
		n := int(key - vkNumpad1)
		return func() { s.nthSpace(n) }
	case !m.mod:
		return nil
	case m.alt && key == vkLeft:
		return func() { s.cycle(-1) }
	case m.alt && key == vkRight:
		return func() { s.cycle(1) }
	case m.alt && key == 'I':
		return s.devtools
	case m.alt && key == vkUp:
		return func() { s.cycleSpace(-1) }
	case m.alt && key == vkDown:
		return func() { s.cycleSpace(1) }
	case m.alt:
		return nil
	}

	switch key {
	case 'T':
		if m.shift {
			return s.reopen
		}
		return func() { s.openPalette("new") }
	case 'N':
		if m.shift {
			return s.openPrivate
		}
		return func() { s.openPalette("new") }
	case 'L':
		return s.editURL
	case 'P':
		if !m.shift {
			return s.print
		}
	case 'F':
		return s.focusFind
	case 'G':
		return func() { s.side.emit("findStep", !m.shift) }
	case 'W':
		if m.shift {
			return func() { s.win.Close() }
		}
		return s.closeTab
	case 'R':
		if m.shift {
			return s.hardReload
		}
		return s.reload
	case 'S':
		return s.toggleSidebar
	case vkBackslash:
		if m.shift {
			return s.toggleSplit
		}
	case 'M':
		if m.shift {
			return func() {
				if s.active != nil {
					s.mute(s.active)
				}
			}
		}
	case 'D':
		if m.shift {
			return func() {
				if s.active != nil {
					s.togglePin(s.active)
				}
			}
		}
		return s.bookmark
	case 'Y':
		if mac {
			return func() { s.open("chrome://history", true) }
		}
	case 'H':
		if !mac {
			return func() { s.open("chrome://history", true) }
		}
	case 'J':
		if m.shift {
			return func() { s.open("chrome://downloads", true) }
		}
	case vkComma:
		return s.toggleSettings
	case 'C':
		if m.shift {
			return s.copyURL
		}
	case vkOpen:
		if mac {
			return s.back
		}
	case vkClose:
		if mac {
			return s.forward
		}
	case vkPlus, vkAdd:
		return func() { s.zoom(1) }
	case vkMinus, vkSubtract:
		return func() { s.zoom(-1) }
	case '0', vkNumpad0:
		return func() { s.zoom(0) }
	case 'Q':
		if mac || m.shift {
			return func() { s.win.Close() }
		}
	}
	switch {
	case key >= '1' && key <= '9':
		n := int(key - '1')
		return func() { s.nth(n) }
	case key >= vkNumpad1 && key <= vkNumpad9:
		n := int(key - vkNumpad1)
		return func() { s.nth(n) }
	}
	return nil
}

func (s *Shell) closeTab() {
	if s.active != nil && s.active.Pinned {
		s.unloadPin(s.active)
		return
	}
	if s.active == nil || len(s.tabs) == 1 {
		s.win.Close()
		return
	}
	s.close(s.active)
}

func (s *Shell) cycle(delta int) {
	tabs := s.visible()
	if len(tabs) == 0 {
		return
	}
	i := slices.Index(tabs, s.active) + delta
	if s.active == nil && delta < 0 {
		i = len(tabs) - 1
	}
	if i < 0 {
		i = len(tabs) - 1
	} else if i >= len(tabs) {
		i = 0
	}
	s.activate(tabs[i])
}

func (s *Shell) nth(n int) {
	tabs := s.visible()
	if len(tabs) == 0 {
		return
	}
	if n >= 8 || n >= len(tabs) {
		n = len(tabs) - 1
	}
	s.activate(tabs[n])
}

func (s *Shell) back() {
	if c := s.ready(); c != nil {
		c.GoBack()
	}
}

func (s *Shell) forward() {
	if c := s.ready(); c != nil {
		c.GoForward()
	}
}

func (s *Shell) reload() {
	if c := s.ready(); c != nil {
		c.Reload()
	}
}

func (s *Shell) hardReload() {
	if c := s.ready(); c != nil {
		c.ReloadIgnoreCache()
	}
}

var zoomSteps = []float64{25, 33, 50, 67, 75, 80, 90, 100, 110, 125, 150, 175, 200, 250, 300, 400, 500}

func zoomPct(level float64) int {
	return int(math.Round(100 * math.Pow(1.2, level)))
}

func nextZoom(pct, dir int) float64 {
	next := 100.0
	switch {
	case dir > 0:
		next = zoomSteps[len(zoomSteps)-1]
		for _, z := range zoomSteps {
			if z > float64(pct) {
				next = z
				break
			}
		}
	case dir < 0:
		next = zoomSteps[0]
		for i := len(zoomSteps) - 1; i >= 0; i-- {
			if zoomSteps[i] < float64(pct) {
				next = zoomSteps[i]
				break
			}
		}
	}
	return math.Log(next/100) / math.Log(1.2)
}

func (s *Shell) zoom(dir int) {
	c := s.ready()
	if c == nil {
		return
	}
	host := c.Browser().GetHost()
	host.SetZoomLevel(nextZoom(zoomPct(host.GetZoomLevel()), dir))
	later(s.push)
}

func (s *Shell) devtools() {
	c := s.ready()
	if c == nil {
		return
	}
	if s.active.devtools != nil {
		s.inspect(s.active, !s.active.inspect)
		return
	}
	c.ShowDevToolsWithPointWinControl(types.Point(0, 0), nil)
}

func (s *Shell) bookmark() {
	if s.active == nil {
		return
	}
	_, _ = s.marks.Toggle(s.active.URL, s.active.Title)
	s.push()
	s.syncSoon()
}

func (s *Shell) reopen() {
	n := len(s.closed)
	if n == 0 {
		return
	}
	saved := s.closed[n-1]
	s.closed = s.closed[:n-1]
	t := s.open(saved.URL, true)
	t.Title, t.Pinned = saved.Title, saved.Pinned && !t.Private
	if t.Pinned {
		t.Home = t.URL
	}
	s.changed()
}

func (s *Shell) focusFind() {
	s.closePalette(false)
	s.finding = true
	if s.settings.SidebarCollapsed {
		s.peek(true)
	}
	s.side.emit("find", nil)
	s.focusSide()
}

func (s *Shell) focusSide() {
	later(func() {
		if !s.mayFocus() {
			return
		}
		size := s.sideOV.GetSize()
		keyChild(size.Width, size.Height)
		s.side.focus()
	})
}

func (s *Shell) findText(text string, forward bool) {
	c := s.ready()
	if c == nil {
		return
	}
	if text == "" {
		c.StopFinding(true)
		s.side.emit("findResult", []int32{0, 0})
		return
	}
	c.Find(text, forward, false, true)
}

func (s *Shell) stopFind() {
	s.finding = false
	if linux && s.peeking && s.settings.SidebarCollapsed {
		s.peek(false)
	}
	if c := s.ready(); c != nil {
		c.StopFinding(true)
	}
	s.focusContent()
}

func readFile(fsys fs.FS, name string) (string, error) {
	b, err := fs.ReadFile(fsys, name)
	return string(b), err
}
