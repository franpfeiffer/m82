package shell

import (
	"net/url"
	"slices"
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
	Home    string
	Loading bool
	Chrome  bool
	Audible bool
	Muted   bool
	Space   int
	Folder  int
	Private bool
	Key     string
	syncURL string

	loginUser   string
	loginOrigin string

	chromium cef.IChromium_150
	view     cef.ICEFBrowserViewComponent_150
	devtools cef.ICEFPanelComponent_150
	devID    int32
	inspect  bool
	pid      int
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
	Audible bool   `json:"audible"`
	Muted   bool   `json:"muted"`
	Space   int    `json:"space"`
	Folder  int    `json:"folder"`
	Private bool   `json:"private"`
	Split   bool   `json:"split"`
}

type state struct {
	Tabs       []tabState        `json:"tabs"`
	Active     int               `json:"active"`
	Engine     string            `json:"engine"`
	CanBack    bool              `json:"canBack"`
	CanForward bool              `json:"canForward"`
	Zoom       int               `json:"zoom"`
	Bookmarked bool              `json:"bookmarked"`
	Prompt     *promptState      `json:"prompt,omitempty"`
	Save       *savePrompt       `json:"save,omitempty"`
	Fill       *fillOffer        `json:"fill,omitempty"`
	Spaces     []store.Workspace `json:"spaces"`
	Folders    []store.Folder    `json:"folders"`
	Space      int               `json:"space"`
	Notices    []*notice         `json:"notices"`
	Collapsed  bool              `json:"collapsed"`
	Peeking    bool              `json:"peeking"`
	Accent     string            `json:"accent,omitempty"`
}

func (s *Shell) restore() {
	sess := s.store.LoadSession()
	s.closed = sess.Closed
	s.spaces = sess.Workspaces
	s.folders = sess.Folders
	if len(s.spaces) == 0 {
		s.spaces = []store.Workspace{{ID: 1, Name: "Home"}}
	}
	s.space = s.spaces[0].ID
	if s.spaceIndex(sess.Workspace) >= 0 {
		s.space = sess.Workspace
	}
	s.lastNormal = s.space
	for _, st := range sess.Tabs {
		t := s.newTab(st.URL, st.Title, st.Pinned)
		if st.Pinned && st.Home != "" {
			t.Home = st.Home
		}
		t.Key, t.syncURL = st.Key, st.URL
		if s.spaceIndex(st.Workspace) >= 0 {
			t.Space = st.Workspace
		} else {
			t.Space = s.spaces[0].ID
		}
		t.Folder = st.Folder
		s.tabs = append(s.tabs, t)
	}
	if len(s.tabs) == 0 {
		s.open(s.settings.Engine.Home(), true)
		return
	}
	s.activate(s.tabs[sess.Active])
}

func (s *Shell) newTab(url, title string, pinned bool) *Tab {
	s.nextID++
	t := &Tab{ID: s.nextID, URL: url, Title: title, Pinned: pinned, Space: s.space, Private: s.space == privateSpace, Chrome: chromePage(url) && s.chromeTab() == nil}
	if pinned {
		t.Home = url
	}
	return t
}

func (t *Tab) pinKey() string {
	if t.Home != "" {
		return t.Home
	}
	return t.URL
}

func webURL(u string) bool {
	p, err := url.Parse(u)
	return err == nil && (p.Scheme == "http" || p.Scheme == "https")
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

func (s *Shell) openFrom(src *Tab, url string, focus bool) {
	if src == nil || chromePage(url) {
		s.open(url, focus)
		return
	}
	space := s.space
	s.space = src.Space
	s.add(url, focus, src)
	if !focus {
		s.space = space
	}
}

func (s *Shell) open(url string, focus bool) *Tab {
	return s.add(url, focus, nil)
}

func (s *Shell) add(url string, focus bool, after *Tab) *Tab {
	if chromePage(url) && s.space == privateSpace && s.lastNormal != 0 {
		s.space = s.lastNormal
	}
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
	if after != nil && s.index(after) >= 0 {
		i = s.index(after) + 1
		if f := after.Folder; f != 0 {
			for i < len(s.tabs) && s.tabs[i].Folder == f {
				i++
			}
		}
	} else {
		for j, o := range s.tabs {
			if o.Space == t.Space && !o.Pinned {
				i = j
				break
			}
		}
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
	if s.cinema != t {
		s.exitCinema()
	}
	s.closePalette(false)
	show := []*Tab{t}
	if s.inPair(t) {
		show = []*Tab{s.pair[0], s.pair[1]}
	}
	s.closeGlance()
	s.hide(show)
	if s.active != nil && s.active != t {
		s.previous = s.active
	}
	if !t.Pinned {
		s.space = t.Space
	}
	s.lastActive[s.space] = t
	s.active = t
	for _, x := range show {
		x.seen = time.Now()
		if x.view == nil {
			s.wake(x, true)
		} else {
			x.view.SetVisible(true)
		}
	}
	if len(show) == 2 {
		s.content.ReorderChildView(show[0].view.BrowserView(), 0)
		s.content.ReorderChildView(show[1].view.BrowserView(), 1)
	}
	s.shown = show
	s.content.Layout()
	s.docked()
	if s.prompting() {
		s.revealPrompt()
	}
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

func (s *Shell) newView(url string, chrome bool, ctx cef.ICefRequestContext) (cef.IChromium_150, cef.ICEFBrowserViewComponent_150) {
	var v cef.ICEFBrowserViewComponent_150
	c, v := s.makeView(url, chrome, ctx, func() { s.content.RemoveChildView(v.BrowserView()) })
	v.SetVisible(false)
	s.content.AddChildView(v.BrowserView())
	s.watchFullscreen(c)
	return c, v
}

func (s *Shell) makeView(url string, chrome bool, ctx cef.ICefRequestContext, detach func()) (cef.IChromium_150, cef.ICEFBrowserViewComponent_150) {
	c := cef.NewChromium(s.owner)
	v := cef.NewBrowserViewComponent(s.owner)

	v.SetOnGetBrowserRuntimeStyle(func(sender lcl.IObject, r *cefTypes.TCefRuntimeStyle) {
		if chrome {
			*r = cefTypes.CEF_RUNTIME_STYLE_CHROME
		} else {
			*r = cefTypes.CEF_RUNTIME_STYLE_ALLOY
		}
	})
	v.SetOnGetPreferredSize(func(sender lcl.IObject, view cef.ICefView, r *cef.TCefSize) {
		*r = cef.TCefSize{Width: 1, Height: 1}
	})
	v.SetOnGetChromeToolbarType(func(sender lcl.IObject, bv cef.ICefBrowserView, r *cef.TCefChromeToolbarType) {
		*r = cefTypes.CEF_CTT_NONE
	})
	v.SetOnPopupBrowserViewCreated(func(sender lcl.IObject, bv, popup cef.ICefBrowserView, devtools bool, result *bool) {
		t := s.tabOf(c)
		if !devtools {
			*result = true
			s.popupWindow(popup)
			return
		}
		if t == nil {
			return
		}
		*result = true
		if t.devtools == nil {
			t.devtools = cef.NewPanelComponent(s.owner)
			t.devtools.CreatePanel()
			t.devtools.SetToFillLayout()
			s.dev.AddChildView(t.devtools.AsView())
		}
		t.devtools.AddChildView(popup)
		if b := popup.GetBrowser(); b != nil {
			t.devID = b.GetIdentifier()
		}
		t.inspect = true
		s.docked()
	})

	c.SetOnPreKeyEvent(s.onPreKey)
	c.SetOnGotFocus(func(sender lcl.IObject, browser cef.ICefBrowser) {
		if owns(c, browser) {
			later(func() {
				s.dismissPalette()
				s.closeExtension()
				if s.glanceOf(c) == nil {
					s.closeGlance()
				}
				s.focused(c)
			})
		}
	})
	s.contextMenu(c)
	s.trackDownloads(c)
	s.handlePermissions(c)
	s.handlePasswords(c)
	c.SetOnAddressChange(func(sender lcl.IObject, browser cef.ICefBrowser, frame cef.ICefFrame, url string) {
		if !frame.IsMain() || !owns(c, browser) {
			return
		}
		later(func() {
			if t := s.tabOf(c); t != nil && url != "about:blank" {
				s.dropTabPrompts(t, siteOf(url))
				if o := s.offer; o != nil && o.tab == t && o.dismissed {
					s.offer = nil
				}
				t.URL = url
				s.changed()
			} else if g := s.glanceOf(c); g != nil {
				g.url = url
				s.glanceBar()
			}
		})
	})
	c.SetOnTitleChange(func(sender lcl.IObject, browser cef.ICefBrowser, title string) {
		if !owns(c, browser) {
			return
		}
		later(func() {
			t := s.tabOf(c)
			if g := s.glanceOf(c); g != nil {
				g.title = title
				s.glanceBar()
			}
			if t == nil || title == "about:blank" {
				return
			}
			t.Title = title
			if !t.Private {
				s.history.Title(t.URL, title)
				s.marks.Title(t.URL, title)
			}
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
			if !loading && !t.Private {
				s.history.Add(t.URL, t.Title)
			}
			s.push()
		})
	})
	route := func(url string, d cefTypes.TCefWindowOpenDisposition, gesture bool) bool {
		if !gesture || !webURL(url) && url != "about:blank" {
			return true
		}
		switch d {
		case cefTypes.CEF_WOD_NEW_BACKGROUND_TAB:
			later(func() { s.openFrom(s.tabOf(c), url, false) })
			return true
		case cefTypes.CEF_WOD_NEW_FOREGROUND_TAB, cefTypes.CEF_WOD_NEW_WINDOW:
			later(func() { s.openFrom(s.tabOf(c), url, true) })
			return true
		}
		return false
	}
	c.SetOnOpenUrlFromTab(func(sender lcl.IObject, browser cef.ICefBrowser, frame cef.ICefFrame, url string, d cefTypes.TCefWindowOpenDisposition, gesture bool, result *bool) {
		*result = route(url, d, gesture)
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
		if chrome || s.closing || !owns(c, browser) || detach == nil {
			*action = cefTypes.CbaClose
			return
		}
		*action = cefTypes.CbaDelay
		later(detach)
	})

	c.CreateBrowserWithStrBVComponentRContextDValue(url, v, ctx, nil)
	return c, v
}

func (s *Shell) wake(t *Tab, visible bool) {
	t.seen = time.Now()
	if t.Chrome {
		t.chromium, t.view = s.chromeC, s.chromeV
		t.chromium.LoadURLWithStrFrame(t.URL, t.chromium.Browser().GetMainFrame())
	} else {
		t.chromium, t.view = s.newView(t.URL, false, s.contextFor(t))
		if t.Muted {
			t.chromium.SetAudioMuted(true)
		}
	}
	t.view.SetVisible(visible)
}

func (s *Shell) drop(t *Tab) {
	c, v := t.chromium, t.view
	if c == nil {
		return
	}
	s.dropTabPrompts(t, "")
	s.dropSaves(t)
	if t.view != nil {
		t.view.SetVisible(false)
	}
	if t.devtools != nil {
		panel := t.devtools
		t.devtools, t.devID, t.inspect = nil, 0, false
		panel.SetVisible(false)
		s.docked()
		s.undocking++
		c.CloseDevTools()
	}
	t.chromium, t.view, t.Loading, t.Audible, t.pid = nil, nil, false, false, 0
	s.shown = slices.DeleteFunc(s.shown, func(x *Tab) bool { return x == t })
	if t.Chrome {
		c.LoadURLWithStrFrame("about:blank", c.Browser().GetMainFrame())
		return
	}
	if v != nil {
		s.content.RemoveChildView(v.BrowserView())
		ov := s.win.AddOverlayView(v.BrowserView(), cefTypes.CEF_DOCKING_MODE_CUSTOM, false)
		show(ov, false)
		c.SetOnClose(func(sender lcl.IObject, browser cef.ICefBrowser, action *cefTypes.TCefCloseBrowserAction) {
			*action = cefTypes.CbaClose
		})
		c.SetOnBeforeClose(func(sender lcl.IObject, browser cef.ICefBrowser) {
			later(func() {
				if ov.IsValid() {
					ov.DestroyOverlay()
				}
			})
		})
	}
	c.CloseBrowser(true)
}

func (s *Shell) close(t *Tab) {
	if s.cinema == t {
		s.exitCinema()
	}
	i := s.index(t)
	if i < 0 {
		return
	}
	var partner *Tab
	if s.inPair(t) {
		partner = s.pair[0]
		if partner == t {
			partner = s.pair[1]
		}
		s.pair = [2]*Tab{}
	}
	if s.previous == t {
		s.previous = nil
	}
	s.drop(t)
	if !t.Private {
		s.closed = append(s.closed, store.SavedTab{URL: t.URL, Title: t.Title, Pinned: t.Pinned})
		if len(s.closed) > maxClosed {
			s.closed = s.closed[1:]
		}
	}
	s.tabs = append(s.tabs[:i], s.tabs[i+1:]...)
	if s.active != t {
		if t.Private {
			s.endPrivate()
		}
		s.changed()
		return
	}
	s.active = nil
	if t.Private && s.endPrivate() {
		return
	}
	if partner != nil {
		s.activate(partner)
		return
	}
	if next := s.neighbor(i); next != nil {
		s.activate(next)
		return
	}
	s.blank()
}

func (s *Shell) unloadPin(t *Tab) {
	if s.inPair(t) {
		s.pair = [2]*Tab{}
	}
	if t == s.active {
		next := s.previous
		if next == nil || next == t || s.index(next) < 0 || !s.inSpace(next) {
			next = nil
			for _, x := range s.visible() {
				if x != t && (next == nil || next.Pinned && !x.Pinned) {
					next = x
				}
			}
		}
		if next != nil {
			s.activate(next)
		} else {
			s.blank()
		}
	}
	s.drop(t)
	if t.Home != "" {
		t.URL = t.Home
	}
	if s.previous == t {
		s.previous = nil
	}
	s.changed()
}

func (s *Shell) unload(t *Tab) bool {
	if s.cinema == t {
		s.exitCinema()
	}
	if t == nil || t.chromium == nil {
		return false
	}
	if t == s.active {
		next := s.previous
		if next == nil || next == t || s.index(next) < 0 || !s.inSpace(next) {
			next = nil
			for _, x := range s.visible() {
				if x != t && (next == nil || next.chromium == nil && x.chromium != nil) {
					next = x
				}
			}
		}
		if next == nil {
			return false
		}
		s.pair = [2]*Tab{}
		s.activate(next)
	} else if s.inPair(t) {
		s.unsplit()
	}
	s.drop(t)
	if s.previous == t {
		s.previous = nil
	}
	s.changed()
	return true
}

func (s *Shell) sweep() {
	if s.settings.UnloadMinutes <= 0 {
		return
	}
	limit := time.Duration(s.settings.UnloadMinutes) * time.Minute
	dirty := false
	for _, t := range s.tabs {
		if t != s.active && !t.Audible && !slices.Contains(s.shown, t) && t.chromium != nil && time.Since(t.seen) > limit {
			s.drop(t)
			dirty = true
		}
	}
	if dirty {
		s.push()
	}
}

func (s *Shell) neighbor(i int) *Tab {
	for j := i; j < len(s.tabs); j++ {
		if s.inSpace(s.tabs[j]) {
			return s.tabs[j]
		}
	}
	for j := min(i, len(s.tabs)) - 1; j >= 0; j-- {
		if s.inSpace(s.tabs[j]) {
			return s.tabs[j]
		}
	}
	return nil
}

func (s *Shell) blank() {
	s.closePalette(false)
	s.closeGlance()
	s.hide(nil)
	s.shown = nil
	s.active = nil
	s.docked()
	s.win.SetTitle("m82")
	s.changed()
	if !s.keyTarget() {
		s.openPalette("new")
		return
	}
	s.focusContent()
}

func (s *Shell) navigate(url string) {
	if s.active == nil || chromePage(url) != s.active.Chrome {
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
	t, target := s.tabs[from], s.tabs[to]
	if !t.Pinned && !target.Pinned && t.Space == target.Space {
		t.Folder = target.Folder
	}
	s.shift(from, to)
	s.changed()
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

func (s *Shell) mute(t *Tab) {
	t.Muted = !t.Muted
	if t.chromium != nil && !t.Chrome {
		t.chromium.SetAudioMuted(t.Muted)
	}
	s.push()
}

func (s *Shell) inspect(t *Tab, on bool) {
	t.inspect = on
	s.docked()
	if !on {
		s.focusContent()
	}
}

func (s *Shell) devtoolsOf(browser cef.ICefBrowser) *Tab {
	for _, t := range s.tabs {
		if t.devtools != nil && browser != nil && t.devID != 0 && t.devID == browser.GetIdentifier() {
			return t
		}
	}
	return nil
}

func (s *Shell) docked() {
	open := false
	for _, t := range s.tabs {
		if t.devtools != nil {
			show := t == s.active && t.inspect && s.cinema == nil
			t.devtools.SetVisible(show)
			open = open || show
		}
	}
	s.dev.SetVisible(open)
	s.column.Layout()
}

func (s *Shell) popup(browser cef.ICefBrowser) bool {
	if s.side.owns(browser) || s.palette.owns(browser) || owns(s.chromeC, browser) || s.ownsExtension(browser) || s.ownsGlance(browser) {
		return false
	}
	for _, t := range s.tabs {
		if t.chromium != nil && owns(t.chromium, browser) {
			return false
		}
	}
	return true
}

func (s *Shell) mayFocus() bool {
	return mac || s.win.IsActive() || foreground()
}

func (s *Shell) keyTarget() bool {
	return mac || s.active != nil || s.sideShown()
}

func (s *Shell) focusContent() {
	if !s.mayFocus() {
		return
	}
	keyMain()
	if s.active == nil && !mac && s.sideShown() {
		s.side.focus()
		return
	}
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
	s.pruneFolders()
	s.save()
	s.push()
	s.syncSoon()
}

func (s *Shell) save() {
	sess := s.session()
	s.saver.Lock()
	pending := s.saver.next != nil
	s.saver.next = &sess
	s.saver.Unlock()
	if !pending {
		time.AfterFunc(400*time.Millisecond, s.writeSession)
	}
}

func (s *Shell) writeSession() {
	s.saver.write.Lock()
	defer s.saver.write.Unlock()
	s.saver.Lock()
	next := s.saver.next
	s.saver.next = nil
	s.saver.Unlock()
	if next != nil {
		_ = s.store.SaveSession(*next)
	}
}

func (s *Shell) session() store.Session {
	sess := store.Session{Closed: slices.Clone(s.closed), Workspace: s.space}
	if s.space == privateSpace {
		sess.Workspace = s.lastNormal
	}
	for _, w := range s.spaces {
		if !w.Private {
			sess.Workspaces = append(sess.Workspaces, w)
		}
	}
	for _, f := range s.folders {
		if f.Space != privateSpace {
			sess.Folders = append(sess.Folders, f)
		}
	}
	for _, t := range s.tabs {
		if t.Private {
			continue
		}
		if t == s.active {
			sess.Active = len(sess.Tabs)
		}
		sess.Tabs = append(sess.Tabs, store.SavedTab{URL: t.URL, Title: t.Title, Pinned: t.Pinned, Home: t.Home, Workspace: t.Space, Folder: t.Folder, Key: t.Key})
	}
	return sess
}

func (s *Shell) push() {
	if s.pushing || s.side == nil {
		return
	}
	s.pushing = true
	later(s.flush)
}

func (s *Shell) flush() {
	s.pushing = false
	if s.side == nil {
		return
	}
	st := state{
		Tabs:      make([]tabState, len(s.tabs)),
		Engine:    string(s.settings.Engine),
		Collapsed: s.settings.SidebarCollapsed,
		Peeking:   s.peeking,
		Prompt:    s.currentPrompt(),
		Save:      s.currentSave(),
		Fill:      s.currentFill(),
		Spaces:    s.spaces,
		Folders:   s.folders,
		Space:     s.space,
		Notices:   s.notices,
		Accent:    s.settings.Accent,
	}
	for i, t := range s.tabs {
		st.Tabs[i] = tabState{ID: t.ID, URL: t.URL, Title: t.Title, Icon: t.Icon, Pinned: t.Pinned, Loading: t.Loading, Asleep: t.chromium == nil, Chrome: t.Chrome, Audible: t.Audible, Muted: t.Muted, Space: t.Space, Folder: t.Folder, Private: t.Private, Split: s.inPair(t)}
	}
	if c := s.ready(); c != nil {
		st.Active = s.active.ID
		st.CanBack = c.CanGoBack()
		st.CanForward = c.CanGoForward()
		if b := c.Browser(); b != nil && b.IsValid() {
			st.Zoom = zoomPct(b.GetHost().GetZoomLevel())
		}
	} else if s.active != nil {
		st.Active = s.active.ID
	}
	if s.active != nil {
		st.Bookmarked = s.marks.Has(s.active.URL)
	}
	s.side.emitState("state", st)
}
