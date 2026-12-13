package shell

import (
	"slices"
	"time"

	"github.com/energye/cef/cef"
	cefTypes "github.com/energye/cef/cef/types"

	"m82/internal/search"
)

var unloadChoices = []int{0, 5, 10, 30, 60}

type settingsChoice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type settingsState struct {
	Version    string           `json:"version"`
	Engine     string           `json:"engine"`
	Engines    []settingsChoice `json:"engines"`
	Unload     int              `json:"unload"`
	Unloads    []int            `json:"unloads"`
	Accent     string           `json:"accent"`
	AV1        bool             `json:"av1"`
	Shared     bool             `json:"shared"`
	GPU        bool             `json:"gpu"`
	Downloads  string           `json:"downloads"`
	Sync       string           `json:"sync"`
	SyncLocked bool             `json:"syncLocked"`
	CanDefault bool             `json:"canDefault"`
	Default    bool             `json:"default"`
	Imports    []settingsChoice `json:"imports"`
}

func (s *Shell) toggleSettings() {
	if s.settingsOn {
		s.closeSettings()
		return
	}
	s.openSettings()
}

func (s *Shell) openSettings() {
	s.closePalette(false)
	s.closeTasks()
	if s.settingsUI == nil {
		s.settingsUI = s.newUIView("settings", s.onSettings)
		s.settingsOV = s.win.AddOverlayView(s.settingsUI.view.BrowserView(), cefTypes.CEF_DOCKING_MODE_CUSTOM, true)
		show(s.settingsOV, false)
	}
	s.settingsOn = true
	s.pushSettings()
	s.place()
	later(func() {
		if s.settingsOn && s.mayFocus() {
			s.settingsUI.focus()
		}
	})
}

func (s *Shell) closeSettings() {
	if !s.settingsOn {
		return
	}
	s.settingsOn = false
	s.place()
	s.focusContent()
}

func (s *Shell) placeSettings() {
	if s.settingsOV == nil {
		return
	}
	s.settingsOV.SetBounds(s.dialogBounds())
	show(s.settingsOV, s.settingsOn)
}

func (s *Shell) dialogBounds() cef.TCefRect {
	area := s.width
	if !s.settings.SidebarCollapsed {
		area -= s.settings.SidebarWidth
	}
	w := max(min(int32(560), area-4*gap), 320)
	h := max(min(int32(680), s.height-8*gap), 320)
	return cef.TCefRect{X: max((area-w)/2, gap), Y: max((s.height-h)/2, gap), Width: w, Height: h}
}

func (s *Shell) pushSettings() {
	if s.settingsUI == nil {
		return
	}
	st := settingsState{
		Version:   s.version,
		Engine:    string(s.settings.Engine),
		Engines:   []settingsChoice{{string(search.Google), search.Google.Name()}, {string(search.DuckDuckGo), search.DuckDuckGo.Name()}},
		Unload:    s.settings.UnloadMinutes,
		Unloads:   unloadChoices,
		Accent:    s.settings.Accent,
		AV1:       s.settings.AV1,
		Shared:    s.settings.SharedProcesses,
		GPU:       !s.settings.NoGPU,
		Downloads: downloadDir(),
		Sync:      s.settings.SyncDir,
	}
	st.SyncLocked = st.Sync != "" && s.sync == nil
	st.CanDefault, st.Default = defaultBrowser()
	for _, c := range s.importCommands() {
		st.Imports = append(st.Imports, settingsChoice{c.action, c.title})
	}
	s.settingsUI.emitState("settings", st)
}

func (s *Shell) onSettings(m message) {
	switch m.Op {
	case "ready", "refresh":
	case "close":
		s.closeSettings()
		return
	case "engine":
		if e := search.Engine(m.Text); e.Valid() && e != s.settings.Engine {
			s.settings.Engine = e
			_ = s.store.SaveSettings(s.settings)
			s.syncMenu()
			s.push()
			s.syncSoon()
		}
	case "av1":
		s.settings.AV1 = m.Allow
		_ = s.store.SaveSettings(s.settings)
	case "shared":
		s.settings.SharedProcesses = m.Allow
		_ = s.store.SaveSettings(s.settings)
	case "gpu":
		s.settings.NoGPU = !m.Allow
		_ = s.store.SaveSettings(s.settings)
	case "unload":
		if slices.Contains(unloadChoices, m.To) {
			s.settings.UnloadMinutes = m.To
			_ = s.store.SaveSettings(s.settings)
		}
	case "accent":
		s.setAccent(m.Text)
		s.syncSoon()
	case "downloads":
		pickFolder("Choose where m82 saves downloads.", func(dir string) {
			later(func() {
				s.settings.DownloadDir = dir
				downloadFolder.Store(&s.settings.DownloadDir)
				_ = s.store.SaveSettings(s.settings)
				s.pushSettings()
			})
		})
		return
	case "command":
		s.command(m.Text)
		time.AfterFunc(500*time.Millisecond, func() { later(s.pushSettings) })
	}
	s.pushSettings()
}

func (s *Shell) copyURL() {
	if s.active == nil || !webURL(s.active.URL) {
		return
	}
	setClipboard(s.active.URL)
	s.notify("Copied the link to this page.", "", nil, 2*time.Second)
}
