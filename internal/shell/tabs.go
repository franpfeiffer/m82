package shell

import (
	"net/url"
	"strings"
	"time"

	"github.com/energye/cef/cef"
	cefTypes "github.com/energye/cef/cef/types"
	"github.com/energye/lcl/lcl"

	"m82/internal/store"
)

type Tab struct {
	ID      int
	URL     string
	Title   string
	Icon    string
	Pinned  bool
	Loading bool
	Chrome  bool

	chromium cef.IChromium_150
	view     cef.ICEFBrowserViewComponent_150
	seen     time.Time
}

type tabState struct {
	ID      int    `json:"id"`
	URL     string `json:"url"`
	Title   string `json:"title"`
	Icon    string `json:"icon"`
	Pinned  bool   `json:"pinned"`
	Loading bool   `json:"loading"`
	Asleep  bool   `json:"asleep"`
	Chrome  bool   `json:"chrome"`
}

type state struct {
	Tabs       []tabState `json:"tabs"`
	Active     int        `json:"active"`
	Engine     string     `json:"engine"`
	CanBack    bool       `json:"canBack"`
	CanForward bool       `json:"canForward"`
	Collapsed  bool       `json:"collapsed"`
	Peeking    bool       `json:"peeking"`
}

func (s *Shell) restore() {
	sess := s.store.LoadSession()
	for _, st := range sess.Tabs {
		s.tabs = append(s.tabs, s.newTab(st.URL, st.Title, st.Pinned))
	}
	if len(s.tabs) == 0 {
		s.open(s.settings.Engine.Home(), true)
		return
	}
	s.activate(s.tabs[sess.Active])
}

func (s *Shell) newTab(url, title string, pinned bool) *Tab {
	s.nextID++
	return &Tab{ID: s.nextID, URL: url, Title: title, Pinned: pinned, Chrome: chromePage(url) && s.chromeTab() == nil}
}

func chromePage(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return u.Scheme == "chrome" || u.Host == "chromewebstore.google.com" || u.Host == "chrome.google.com" && strings.HasPrefix(u.Path, "/webstore")
}

func (s *Shell) chromeTab() *Tab {
	for _, t := range s.tabs {
		if t.Chrome {
			return t
		}
	}
	return nil
}

func (s *Shell) open(url string, focus bool) *Tab {
	if chromePage(url) {
		if t := s.chromeTab(); t != nil {
			t.URL = url
			if t.chromium != nil {
				t.chromium.LoadURLWithStrFrame(url, t.chromium.Browser().GetMainFrame())
			}
			s.activate(t)
			return t
		}
	}
	t := s.newTab(url, url, false)
	t.Chrome = chromePage(url)
	i := len(s.tabs)
	if s.active != nil {
		i = s.index(s.active) + 1
	}
	s.tabs = append(s.tabs, nil)
	copy(s.tabs[i+1:], s.tabs[i:])
	s.tabs[i] = t
	if focus {
		s.activate(t)
	} else {
		s.wake(t, false)
		s.changed()
	}
	return t
}

func (s *Shell) activate(t *Tab) {
	if s.active != nil && s.active != t && s.active.view != nil {
		s.active.view.SetVisible(false)
		s.active.seen = time.Now()
	}
	s.active = t
	t.seen = time.Now()
	if t.view == nil {
		s.wake(t, true)
	} else {
		t.view.SetVisible(true)
	}
	s.content.Layout()
	s.focusContent()
	s.win.SetTitle(t.Title)
	s.changed()
}

func (s *Shell) tabOf(c cef.IChromium_150) *Tab {
	for _, t := range s.tabs {
		if t.chromium == c {
			return t
		}
	}
	return nil
}

func (s *Shell) newView(url string, chrome bool) (cef.IChromium_150, cef.ICEFBrowserViewComponent_150) {
	c := cef.NewChromium(s.owner)
	v := cef.NewBrowserViewComponent(s.owner)

	v.SetOnGetBrowserRuntimeStyle(func(sender lcl.IObject, r *cefTypes.TCefRuntimeStyle) {
		if chrome {
			*r = cefTypes.CEF_RUNTIME_STYLE_CHROME
		} else {
			*r = cefTypes.CEF_RUNTIME_STYLE_ALLOY
		}
	})
	v.SetOnGetChromeToolbarType(func(sender lcl.IObject, bv cef.ICefBrowserView, r *cef.TCefChromeToolbarType) {
		*r = cefTypes.CEF_CTT_NONE
	})

	c.SetOnPreKeyEvent(s.onPreKey)
	s.contextMenu(c)
	c.SetOnAddressChange(func(sender lcl.IObject, browser cef.ICefBrowser, frame cef.ICefFrame, url string) {
		if !frame.IsMain() || !owns(c, browser) {
			return
		}
		later(func() {
			if t := s.tabOf(c); t != nil && url != "about:blank" {
				t.URL = url
				s.changed()
			}
		})
	})
	c.SetOnTitleChange(func(sender lcl.IObject, browser cef.ICefBrowser, title string) {
		if !owns(c, browser) {
			return
		}
		later(func() {
			t := s.tabOf(c)
			if t == nil || title == "about:blank" {
				return
			}
			t.Title = title
			s.history.Title(t.URL, title)
			if t == s.active {
				s.win.SetTitle(title)
			}
			s.changed()
		})
	})
	c.SetOnFavIconUrlChange(func(sender lcl.IObject, browser cef.ICefBrowser, urls lcl.IStrings) {
		if urls.Count() == 0 || !owns(c, browser) {
			return
		}
		icon := urls.Strings(0)
		later(func() {
			if t := s.tabOf(c); t != nil {
				t.Icon = icon
				s.push()
			}
		})
	})
	c.SetOnLoadingStateChange(func(sender lcl.IObject, browser cef.ICefBrowser, loading, back, forward bool) {
		if !owns(c, browser) {
			return
		}
		later(func() {
			t := s.tabOf(c)
			if t == nil {
				return
			}
			t.Loading = loading
			if !loading {
				s.history.Add(t.URL, t.Title)
			}
			s.push()
		})
	})
	route := func(url string, d cefTypes.TCefWindowOpenDisposition) bool {
		switch d {
		case cefTypes.CEF_WOD_NEW_BACKGROUND_TAB:
			later(func() { s.open(url, false) })
			return true
		case cefTypes.CEF_WOD_NEW_FOREGROUND_TAB, cefTypes.CEF_WOD_NEW_WINDOW:
			later(func() { s.open(url, true) })
			return true
		}
		return false
	}
	c.SetOnOpenUrlFromTab(func(sender lcl.IObject, browser cef.ICefBrowser, frame cef.ICefFrame, url string, d cefTypes.TCefWindowOpenDisposition, gesture bool, result *bool) {
		*result = route(url, d)
	})
	onBeforePopup(c, route)
	c.SetOnFindResult(func(sender lcl.IObject, browser cef.ICefBrowser, id, count int32, rect cef.TCefRect, ordinal int32, final bool) {
		later(func() {
			if t := s.tabOf(c); t != nil && t == s.active {
				s.side.emit("findResult", []int32{ordinal, count})
			}
		})
	})
	c.SetOnClose(func(sender lcl.IObject, browser cef.ICefBrowser, action *cefTypes.TCefCloseBrowserAction) {
		if chrome || s.closing || !owns(c, browser) {
			*action = cefTypes.CbaClose
			return
		}
		*action = cefTypes.CbaDelay
		later(func() { s.content.RemoveChildView(v.BrowserView()) })
	})

	c.CreateBrowserWithStrBVComponentRContextDValue(url, v, nil, nil)
	s.content.AddChildView(v.BrowserView())
	return c, v
}

func (s *Shell) wake(t *Tab, visible bool) {
	t.seen = time.Now()
	if t.Chrome {
		t.chromium, t.view = s.chromeC, s.chromeV
		t.chromium.LoadURLWithStrFrame(t.URL, t.chromium.Browser().GetMainFrame())
	} else {
		t.chromium, t.view = s.newView(t.URL, false)
	}
	t.view.SetVisible(visible)
}

func (s *Shell) drop(t *Tab) {
	c := t.chromium
	if c == nil {
		return
	}
	if t.view != nil {
		t.view.SetVisible(false)
	}
	t.chromium, t.view, t.Loading = nil, nil, false
	if t.Chrome {
		c.LoadURLWithStrFrame("about:blank", c.Browser().GetMainFrame())
		return
	}
	c.CloseBrowser(true)
}

func (s *Shell) close(t *Tab) {
	i := s.index(t)
	if i < 0 {
		return
	}
	s.drop(t)
	s.closed = append(s.closed, store.SavedTab{URL: t.URL, Title: t.Title, Pinned: t.Pinned})
	if len(s.closed) > maxClosed {
		s.closed = s.closed[1:]
	}
	s.tabs = append(s.tabs[:i], s.tabs[i+1:]...)
	if s.active != t {
		s.changed()
		return
	}
	s.active = nil
	if len(s.tabs) == 0 {
		s.win.SetTitle("m82")
		s.changed()
		s.openPalette("new")
		return
	}
	if i >= len(s.tabs) {
		i = len(s.tabs) - 1
	}
	s.activate(s.tabs[i])
}

func (s *Shell) navigate(url string) {
	if s.active == nil || chromePage(url) && !s.active.Chrome {
		s.open(url, true)
		return
	}
	t := s.active
	t.URL = url
	if t.chromium == nil {
		s.wake(t, true)
	} else {
		t.chromium.LoadURLWithStrFrame(url, t.chromium.Browser().GetMainFrame())
	}
	s.changed()
	s.focusContent()
}

func (s *Shell) move(from, to int) {
	if from < 0 || from >= len(s.tabs) || to < 0 || to >= len(s.tabs) || from == to {
		return
	}
	t := s.tabs[from]
	s.tabs = append(s.tabs[:from], s.tabs[from+1:]...)
	s.tabs = append(s.tabs[:to], append([]*Tab{t}, s.tabs[to:]...)...)
	s.changed()
}

func (s *Shell) sweep() {
	if s.settings.UnloadMinutes <= 0 {
		return
	}
	limit := time.Duration(s.settings.UnloadMinutes) * time.Minute
	dirty := false
	for _, t := range s.tabs {
		if t != s.active && t.chromium != nil && time.Since(t.seen) > limit {
			s.drop(t)
			dirty = true
		}
	}
	if dirty {
		s.push()
	}
}

func (s *Shell) find(id int) *Tab {
	for _, t := range s.tabs {
		if t.ID == id {
			return t
		}
	}
	return nil
}

func (s *Shell) index(t *Tab) int {
	for i, x := range s.tabs {
		if x == t {
			return i
		}
	}
	return -1
}

func (s *Shell) ready() cef.IChromium_150 {
	if s.active == nil || s.active.chromium == nil || !s.active.chromium.Initialized() {
		return nil
	}
	return s.active.chromium
}

func (s *Shell) popup(browser cef.ICefBrowser) bool {
	if s.side.owns(browser) || s.palette.owns(browser) || owns(s.chromeC, browser) {
		return false
	}
	for _, t := range s.tabs {
		if t.chromium != nil && owns(t.chromium, browser) {
			return false
		}
	}
	return true
}

func (s *Shell) focusContent() {
	keyMain()
	if s.active != nil && s.active.view != nil {
		s.active.view.RequestFocus()
		if s.active.chromium.Initialized() {
			s.active.chromium.SetFocus(true)
		}
	}
}

func (s *Shell) changed() {
	if s.closing {
		return
	}
	s.save()
	s.push()
}

func (s *Shell) save() {
	sess := store.Session{Tabs: make([]store.SavedTab, len(s.tabs))}
	for i, t := range s.tabs {
		sess.Tabs[i] = store.SavedTab{URL: t.URL, Title: t.Title, Pinned: t.Pinned}
		if t == s.active {
			sess.Active = i
		}
	}
	_ = s.store.SaveSession(sess)
}

func (s *Shell) push() {
	if s.side == nil {
		return
	}
	st := state{
		Tabs:      make([]tabState, len(s.tabs)),
		Engine:    string(s.settings.Engine),
		Collapsed: s.settings.SidebarCollapsed,
		Peeking:   s.peeking,
	}
	for i, t := range s.tabs {
		st.Tabs[i] = tabState{ID: t.ID, URL: t.URL, Title: t.Title, Icon: t.Icon, Pinned: t.Pinned, Loading: t.Loading, Asleep: t.chromium == nil, Chrome: t.Chrome}
	}
	if c := s.ready(); c != nil {
		st.Active = s.active.ID
		st.CanBack = c.CanGoBack()
		st.CanForward = c.CanGoForward()
	} else if s.active != nil {
		st.Active = s.active.ID
	}
	s.side.emit("state", st)
}
