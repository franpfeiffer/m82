package shell

import (
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/energye/cef/cef"
	cefTypes "github.com/energye/cef/cef/types"
	"github.com/energye/lcl/lcl"

	"m82/internal/store"
	"m82/internal/vault"
)

const (
	gap        = 8
	edge       = 6
	maxClosed  = 25
	minSidebar = 180
	maxSidebar = 600
)

type Shell struct {
	pushing bool
	watch   atomic.Bool
	saver   struct {
		sync.Mutex
		write sync.Mutex
		next  *store.Session
	}
	store    *store.Store
	settings store.Settings
	history  *store.History
	perms    *store.Permissions
	marks    *store.Bookmarks
	vault    *vault.Vault

	captureJS string
	fillJS    string
	glanceJS  string
	popupJS   string
	ui        fs.FS
	quit      func()
	version   string

	sync          *syncSession
	updateChecked time.Time
	updateShown   bool

	owner   lcl.IComponent
	win     cef.ICEFWindowComponent_150
	column  cef.ICEFPanelComponent_150
	content cef.ICEFPanelComponent_150
	dev     cef.ICEFPanelComponent_150
	spacer  cef.ICEFPanelComponent_150

	chromeC cef.IChromium_150
	chromeV cef.ICEFBrowserViewComponent_150

	side      *uiView
	sideOV    cef.ICefOverlayController
	palette   *uiView
	paletteOV cef.ICefOverlayController

	glance      *glance
	glanceUI    *uiView
	settingsUI  *uiView
	settingsOV  cef.ICefOverlayController
	settingsOn  bool
	tasksUI     *uiView
	tasksOV     cef.ICefOverlayController
	tasksOn     bool
	tasksGen    int
	glanceBarOV cef.ICefOverlayController

	width, height int32
	screenX       int32
	screenY       int32
	paletteOpen   bool
	paletteMode   string
	asking        func(string)
	paletteAt     time.Time
	paletteH      int32

	tabs         []*Tab
	spaces       []store.Workspace
	folders      []store.Folder
	privateCtx   cef.ICefRequestContext
	uiCtx        cef.ICefRequestContext
	lastNormal   int
	space        int
	lastActive   map[int]*Tab
	shown        []*Tab
	cinema       *Tab
	cinemaWin    bool
	pair         [2]*Tab
	previous     *Tab
	downloads    []*download
	prompts      []*prompt
	saves        []*savePrompt
	offer        *fillOffer
	notices      []*notice
	exts         []extension
	extsSent     bool
	ext          *extPopup
	nextPrompt   int
	cancels      map[uint32]bool
	downloadsDue bool
	active       *Tab
	closed       []store.SavedTab
	nextID       int
	peeking      bool
	editing      bool
	finding      bool
	dark         bool
	undocking    int
	closing      bool
	built        bool
	popups       []cef.ICEFWindowComponent
}

func New(st *store.Store, ui fs.FS, quit func(), version string) *Shell {
	s := &Shell{version: version, store: st, settings: st.LoadSettings(), history: st.History(), perms: st.Permissions(), marks: st.Bookmarks(), vault: vault.Open(st.Dir, vault.SystemKey(st.Dir, st.MockKeychain)), ui: ui, quit: quit, paletteH: 64, cancels: map[uint32]bool{}, lastActive: map[int]*Tab{}}
	downloadFolder.Store(&s.settings.DownloadDir)
	s.captureJS, _ = readFile(ui, "ui/passwords.js")
	s.fillJS, _ = readFile(ui, "ui/fill.js")
	s.glanceJS, _ = readFile(ui, "ui/glance.js")
	s.popupJS, _ = readFile(ui, "ui/popup.js")
	prompter = s.prompt
	return s
}

func (s *Shell) Start() {
	pump()
	_ = os.RemoveAll(filepath.Join(s.store.Dir, "filters"))
	s.owner = lcl.NewComponent(nil)
	s.dark = systemDark()
	s.win = cef.NewWindowComponent(s.owner)
	s.win.SetOnWindowCreated(func(sender lcl.IObject, w cef.ICefWindow) { s.build() })
	if mac || windows {
		s.win.SetOnIsFrameless(func(sender lcl.IObject, w cef.ICefWindow, r *bool) { *r = true })
	}
	if mac {
		s.win.SetOnWithStandardWindowButtons(func(sender lcl.IObject, w cef.ICefWindow, r *bool) { *r = false })
	}
	s.win.SetOnGetWindowRuntimeStyle(func(sender lcl.IObject, r *cefTypes.TCefRuntimeStyle) {
		*r = cefTypes.CEF_RUNTIME_STYLE_CHROME
	})
	s.win.SetOnGetInitialBounds(func(sender lcl.IObject, w cef.ICefWindow, r *cef.TCefRect) {
		*r = cef.TCefRect{X: 80, Y: 60, Width: 1280, Height: 820}
	})
	s.win.SetOnGetLinuxWindowProperties(appID)
	s.win.SetOnCanResize(func(sender lcl.IObject, w cef.ICefWindow, r *bool) { *r = true })
	s.win.SetOnCanMaximize(func(sender lcl.IObject, w cef.ICefWindow, r *bool) { *r = true })
	s.win.SetOnCanMinimize(func(sender lcl.IObject, w cef.ICefWindow, r *bool) { *r = true })
	s.win.SetOnWindowBoundsChanged(func(sender lcl.IObject, w cef.ICefWindow, b cef.TCefRect) {
		s.measure(b)
		s.place()
	})
	s.win.SetOnWindowFullscreenTransition(func(sender lcl.IObject, w cef.ICefWindow, done bool) { s.windowFullscreened(done) })
	s.win.SetOnCanClose(s.canClose)
	s.win.SetOnWindowClosing(func(sender lcl.IObject, w cef.ICefWindow) { s.quit() })
	s.win.CreateTopLevelWindow()
}

func (s *Shell) build() {
	s.win.SetTitle("m82")
	s.layout()
	s.chromeC, s.chromeV = s.newView("", true, nil)
	s.chromeV.SetVisible(false)

	s.side = s.newUIView("sidebar", s.onSidebar)
	s.sideOV = s.win.AddOverlayView(s.side.view.BrowserView(), cefTypes.CEF_DOCKING_MODE_CUSTOM, true)

	s.palette = s.newUIView("palette", s.onPalette)
	s.paletteOV = s.win.AddOverlayView(s.palette.view.BrowserView(), cefTypes.CEF_DOCKING_MODE_CUSTOM, true)
	show(s.paletteOV, false)

	s.measure(s.win.BoundsInScreen())
	s.built = true
	s.apply()
	s.win.Show()
	s.restore()
	s.startSync()
	installMenu(encodeMenu(s.menuGroups()))
	s.syncMenu()
	go s.tick()
	time.AfterFunc(15*time.Second, func() { later(s.checkUpdate) })
}

func (s *Shell) layout() {
	bg := s.background()
	s.win.SetBackgroundColor(bg)
	box := s.win.SetToBoxLayout(cef.TCefBoxLayoutSettings{Horizontal: 1, CrossAxisAlignment: cefTypes.CEF_AXIS_ALIGNMENT_STRETCH})

	s.column = cef.NewPanelComponent(s.owner)
	s.column.CreatePanel()
	s.column.SetBackgroundColor(bg)
	s.win.AddChildView(s.column.AsView())
	box.SetFlexForView(s.column.AsView(), 1)

	s.content = cef.NewPanelComponent(s.owner)
	s.content.CreatePanel()
	s.content.SetToBoxLayout(cef.TCefBoxLayoutSettings{
		Horizontal:          1,
		CrossAxisAlignment:  cefTypes.CEF_AXIS_ALIGNMENT_STRETCH,
		DefaultFlex:         1,
		BetweenChildSpacing: gap,
	})
	s.content.SetBackgroundColor(bg)
	s.column.AddChildView(s.content.AsView())

	s.dev = cef.NewPanelComponent(s.owner)
	s.dev.CreatePanel()
	s.dev.SetToFillLayout()
	s.dev.SetBackgroundColor(bg)
	s.dev.SetOnGetPreferredSize(func(sender lcl.IObject, v cef.ICefView, r *cef.TCefSize) {
		*r = cef.TCefSize{Width: 1, Height: 1}
	})
	s.dev.SetVisible(false)
	s.column.AddChildView(s.dev.AsView())

	s.spacer = cef.NewPanelComponent(s.owner)
	s.spacer.CreatePanel()
	s.spacer.SetBackgroundColor(bg)
	s.spacer.SetOnGetPreferredSize(func(sender lcl.IObject, v cef.ICefView, r *cef.TCefSize) {
		*r = cef.TCefSize{Width: s.settings.SidebarWidth, Height: 1}
	})
	s.win.AddChildView(s.spacer.AsView())
	box.SetFlexForView(s.spacer.AsView(), 0)
}

func (s *Shell) apply() {
	collapsed := s.settings.SidebarCollapsed
	s.watch.Store(collapsed && !linux)
	box := s.column.SetToBoxLayout(cef.TCefBoxLayoutSettings{
		CrossAxisAlignment:  cefTypes.CEF_AXIS_ALIGNMENT_STRETCH,
		DefaultFlex:         1,
		BetweenChildSpacing: gap,
	})
	box.SetFlexForView(s.content.AsView(), 3)
	box.SetFlexForView(s.dev.AsView(), 2)
	s.spacer.SetVisible(!collapsed && s.cinema == nil)
	s.column.Layout()
	s.win.Layout()
	s.place()
}

func (s *Shell) place() {
	if !s.built {
		return
	}
	w := s.settings.SidebarWidth
	x := s.width - w
	if !mac && !s.sideShown() {
		x, w = s.width-1, 1
		if linux {
			x, w = s.width-edge, s.settings.SidebarWidth
		}
	}
	s.sideOV.SetBounds(cef.TCefRect{X: x, Y: 0, Width: w, Height: s.height})
	show(s.sideOV, s.cinema == nil && (!mac || s.sideShown()))

	area := s.width
	if !s.settings.SidebarCollapsed {
		area -= w
	}
	pw := max(min(int32(680), area-4*gap), 240)
	s.paletteOV.SetBounds(cef.TCefRect{X: max((area-pw)/2, gap), Y: s.height / 6, Width: pw, Height: s.paletteH})
	show(s.paletteOV, s.paletteOpen)
	s.placeExtension()
	s.placeGlance()
	s.placeSettings()
	s.placeTasks()
}

func (s *Shell) measure(b cef.TCefRect) {
	if windows {
		b = s.win.ClientAreaBoundsInScreen()
	}
	s.screenX, s.screenY, s.width, s.height = b.X, b.Y, b.Width, b.Height
}

func (s *Shell) sideShown() bool {
	return s.cinema == nil && (!s.settings.SidebarCollapsed || s.peeking)
}

func (s *Shell) background() cefTypes.TCefColor {
	if s.dark {
		return cefTypes.TCefColor(0xff000000)
	}
	return cefTypes.TCefColor(0xffe9e9ee)
}

func (s *Shell) theme() {
	dark := systemDark()
	if dark == s.dark {
		return
	}
	s.dark = dark
	bg := s.background()
	s.win.SetBackgroundColor(bg)
	s.column.SetBackgroundColor(bg)
	s.content.SetBackgroundColor(bg)
	s.dev.SetBackgroundColor(bg)
	s.spacer.SetBackgroundColor(bg)
}

func (s *Shell) toggleSidebar() {
	s.settings.SidebarCollapsed = !s.settings.SidebarCollapsed
	s.peeking = false
	_ = s.store.SaveSettings(s.settings)
	s.apply()
	s.push()
	s.settle()
}

func (s *Shell) resizeSidebar(w int32, done bool) {
	w = min(max(w, minSidebar), maxSidebar, s.width/2)
	if w != s.settings.SidebarWidth {
		s.settings.SidebarWidth = w
		s.spacer.InvalidateLayout()
		s.win.Layout()
		s.place()
	}
	if done {
		_ = s.store.SaveSettings(s.settings)
	}
}

func (s *Shell) settle() {
	later(func() {
		if !s.paletteOpen && !s.finding {
			s.focusContent()
		}
	})
}

func (s *Shell) windowOp(op string) {
	switch op {
	case "minimize":
		s.win.Minimize()
	case "maximize":
		if s.win.IsMaximized() {
			s.win.Restore()
		} else {
			s.win.Maximize()
		}
	case "close":
		s.win.Close()
	case "drag":
		dragWindow(uintptr(s.win.WindowHandle()))
	}
}

func (s *Shell) peek(on bool) {
	if !s.settings.SidebarCollapsed || s.peeking == on {
		return
	}
	s.peeking = on
	s.place()
	s.push()
	s.settle()
}

func (s *Shell) hover() {
	if !s.built || !s.settings.SidebarCollapsed || s.paletteOpen || s.cinema != nil {
		return
	}
	x, y, ok := cursor()
	if !ok {
		return
	}
	b := cef.TCefRect{X: s.screenX, Y: s.screenY, Width: s.width, Height: s.height}
	if !mac {
		b = s.win.ClientAreaBoundsInScreen()
	}
	inY := y >= b.Y && y <= b.Y+b.Height
	right := b.X + b.Width
	switch {
	case !s.peeking && inY && x >= right-edge && x <= right+1:
		s.peek(true)
	case s.peeking && !s.finding && !s.editing && !s.prompting() && (!inY || x < right-s.settings.SidebarWidth-12 || x > right+40):
		s.peek(false)
	}
}

func (s *Shell) tick() {
	fast := time.NewTicker(60 * time.Millisecond)
	second := time.NewTicker(time.Second)
	slow := time.NewTicker(30 * time.Second)
	dark := systemDark()
	defer fast.Stop()
	defer second.Stop()
	defer slow.Stop()
	for {
		select {
		case <-fast.C:
			links, w, acts := incoming(), woke(), menuActions()
			if len(links) == 0 && !w && len(acts) == 0 && !s.watch.Load() {
				continue
			}
			later(func() {
				s.hover()
				s.openIncoming(links, w)
				for _, a := range acts {
					s.onMenu(a)
				}
			})
		case <-second.C:
			if !mac {
				if d := systemDark(); d == dark {
					continue
				} else {
					dark = d
				}
			}
			later(s.theme)
		case <-slow.C:
			later(func() {
				s.checkUpdate()
				s.syncRound()
				s.sweep()
				s.refreshExtensions()
				_ = s.history.Flush()
			})
		}
	}
}

func (s *Shell) canClose(sender lcl.IObject, w cef.ICefWindow, result *bool) {
	if s.undocking > 0 {
		s.undocking--
		*result = false
		return
	}
	if !s.closing {
		s.closing = true
		s.save()
		s.writeSession()
		_ = s.history.Flush()
		cef.CookieManagerRef.Global(nil).FlushStore(nil)
	}
	*result = true
}

func appID(sender lcl.IObject, w cef.ICefWindow, p *cef.TLinuxWindowProperties, r *bool) {
	p.WaylandAppId, p.WmClassClass, p.WmClassName = "m82", "m82", "m82"
	*r = true
}

func show(ov cef.ICefOverlayController, on bool) {
	if !on {
		ov.SetBounds(cef.TCefRect{})
	}
	if ov.IsVisible() != on {
		ov.SetVisible(on)
	}
}
