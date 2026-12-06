package shell

import (
	"strconv"
	"strings"

	"m82/internal/importer"
)

const (
	modCmd = 1 << iota
	modShift
	modAlt
	modCtrl
)

const (
	keyUp   = ""
	keyDown = ""
)

type menuEntry struct {
	title, action, key string
	mods               int
}

type menuGroup struct {
	title   string
	entries []menuEntry
}

var sep = menuEntry{}

func (s *Shell) menuGroups() []menuGroup {
	file := []menuEntry{
		{"New Tab", "newtab", "t", modCmd},
		{"New Private Tab", "private", "n", modCmd | modShift},
		{"Open Location…", "location", "l", modCmd},
		sep,
		{"Reopen Closed Tab", "reopen", "t", modCmd | modShift},
		{"Close Tab", "close", "w", modCmd},
		{"Close Window", "closewindow", "w", modCmd | modShift},
		sep,
		{"Save Page as PDF", "pdf", "", 0},
		{"Print…", "print", "p", modCmd},
		sep,
	}
	var spaces []menuEntry
	for i := range 9 {
		n := strconv.Itoa(i + 1)
		spaces = append(spaces, menuEntry{"Space " + n, "spacen:" + strconv.Itoa(i), n, modCtrl})
	}
	for _, src := range importer.Sources() {
		file = append(file, menuEntry{"Import from " + src.Name, "import:" + src.Name, "", 0})
	}
	file = append(file, menuEntry{"Import Passwords from CSV…", "passwords", "", 0})

	return []menuGroup{
		{"m82", []menuEntry{
			{"About m82", ":orderFrontStandardAboutPanel:", "", 0},
			sep,
			{"Settings…", "settings", ",", modCmd},
			{"Set m82 as Default Browser", "default", "", 0},
			sep,
			{"Hide m82", ":hide:", "h", modCmd},
			{"Hide Others", ":hideOtherApplications:", "h", modCmd | modAlt},
			{"Show All", ":unhideAllApplications:", "", 0},
			sep,
			{"Quit m82", "quit", "q", modCmd},
		}},
		{"File", file},
		{"Edit", []menuEntry{
			{"Undo", ":undo:", "z", modCmd},
			{"Redo", ":redo:", "z", modCmd | modShift},
			sep,
			{"Cut", ":cut:", "x", modCmd},
			{"Copy", ":copy:", "c", modCmd},
			{"Copy URL", "copyurl", "c", modCmd | modShift},
			{"Paste", ":paste:", "v", modCmd},
			{"Select All", ":selectAll:", "a", modCmd},
			sep,
			{"Find…", "find", "f", modCmd},
			{"Find Next", "find:next", "g", modCmd},
			{"Find Previous", "find:prev", "g", modCmd | modShift},
		}},
		{"View", []menuEntry{
			{"Show Sidebar", "sidebar", "s", modCmd},
			sep,
			{"Reload Page", "reload", "r", modCmd},
			{"Reload Ignoring Cache", "reload:hard", "r", modCmd | modShift},
			sep,
			{"Actual Size", "zoom:0", "0", modCmd},
			{"Zoom In", "zoom:1", "+", modCmd},
			{"Zoom Out", "zoom:-1", "-", modCmd},
			sep,
			{"Split View", "split", "\\", modCmd | modShift},
			{"Enter Full Screen", ":toggleFullScreen:", "f", modCmd | modCtrl},
			sep,
			{"Developer Tools", "devtools", "i", modCmd | modAlt},
		}},
		{"History", []menuEntry{
			{"Back", "back", "[", modCmd},
			{"Forward", "forward", "]", modCmd},
			sep,
			{"Show All History", "history", "y", modCmd},
			sep,
			{"Clear Last Hour", "clear:hour", "", 0},
			{"Clear Last Day", "clear:day", "", 0},
			{"Clear All Browsing Data", "clear:all", "", 0},
		}},
		{"Bookmarks", []menuEntry{
			{"Bookmark This Page", "bookmark", "d", modCmd},
		}},
		{"Spaces", append([]menuEntry{
			{"New Space", "space:new", "", 0},
			{"Next Space", "space:1", keyDown, modCmd | modAlt},
			{"Previous Space", "space:-1", keyUp, modCmd | modAlt},
			sep,
		}, spaces...)},
		{"Tools", []menuEntry{
			{"Downloads", "downloads", "j", modCmd | modShift},
			{"Extensions", "extensions", "", 0},
			sep,
			{"Block Ads", "adblock", "", 0},
			sep,
			{"Set Up Sync with a Server…", "sync:server", "", 0},
			{"Set Up Sync with a Folder…", "sync:setup", "", 0},
			{"Sync Now", "sync:now", "", 0},
		}},
		{"Window", []menuEntry{
			{"Minimize", ":performMiniaturize:", "m", modCmd},
			{"Zoom", ":performZoom:", "", 0},
			sep,
			{"Next Tab", "tab:1", "\t", modCtrl},
			{"Previous Tab", "tab:-1", "\t", modCtrl | modShift},
			{"Pin Tab", "pin", "d", modCmd | modShift},
			{"Mute Tab", "mute", "m", modCmd | modShift},
			sep,
			{"Bring All to Front", ":arrangeInFront:", "", 0},
		}},
		{"Help", []menuEntry{
			{"m82 on GitHub", "github", "", 0},
		}},
	}
}

func encodeMenu(groups []menuGroup) string {
	var b strings.Builder
	for _, g := range groups {
		b.WriteString("M\t" + g.title + "\n")
		for _, e := range g.entries {
			if e.title == "" {
				b.WriteString("-\n")
				continue
			}
			b.WriteString("I\t" + e.title + "\t" + e.action + "\t" + e.key + "\t" + strconv.Itoa(e.mods) + "\n")
		}
	}
	return b.String()
}

func (s *Shell) menuChecks() map[string]bool {
	return map[string]bool{
		"sidebar": !s.settings.SidebarCollapsed,
		"adblock": !s.settings.AdBlockOff,
	}
}

func (s *Shell) onMenu(action string) {
	name, arg, _ := strings.Cut(action, ":")
	n, _ := strconv.Atoi(arg)
	switch name {
	case "newtab":
		s.openPalette("new")
	case "location":
		s.editURL()
	case "reopen":
		s.reopen()
	case "close":
		s.closeTab()
	case "closewindow":
		s.win.Close()
	case "settings":
		s.toggleSettings()
	case "copyurl":
		s.copyURL()
	case "quit":
		s.win.Close()
	case "find":
		switch arg {
		case "":
			s.focusFind()
		default:
			s.side.emit("findStep", arg == "next")
		}
	case "sidebar":
		s.toggleSidebar()
	case "reload":
		if arg == "hard" {
			s.hardReload()
		} else {
			s.reload()
		}
	case "zoom":
		s.zoom(n)
	case "split":
		s.toggleSplit()
	case "devtools":
		s.devtools()
	case "back":
		s.back()
	case "forward":
		s.forward()
	case "history":
		s.open("chrome://history", true)
	case "bookmark":
		s.bookmark()
	case "spacen":
		s.nthSpace(n)
	case "space":
		if arg == "new" {
			s.newSpace()
		} else {
			s.cycleSpace(n)
		}
	case "downloads":
		s.open("chrome://downloads", true)
	case "extensions":
		s.open("chrome://extensions", true)
	case "adblock":
		if s.settings.AdBlockOff {
			s.adCommand("on")
		} else {
			s.adCommand("off")
		}
	case "tab":
		s.cycle(n)
	case "pin":
		if s.active != nil {
			s.togglePin(s.active)
		}
	case "mute":
		if s.active != nil {
			s.mute(s.active)
		}
	case "github":
		s.open("https://github.com/franpfeiffer/m82", true)
	default:
		s.command(action)
	}
	s.syncMenu()
}

func (s *Shell) syncMenu() {
	for action, on := range s.menuChecks() {
		checkMenu(action, on)
	}
}
