package shell

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"m82/internal/search"
)

type item struct {
	Kind   string `json:"kind"`
	Title  string `json:"title"`
	URL    string `json:"url"`
	ID     int    `json:"id,omitempty"`
	Action string `json:"action,omitempty"`
	Label  string `json:"label,omitempty"`
}

type results struct {
	Seq      int    `json:"seq"`
	Items    []item `json:"items"`
	More     bool   `json:"more"`
	Complete string `json:"complete,omitempty"`
}

var pages = []item{
	{Kind: "page", Title: "Settings", URL: "chrome://settings"},
	{Kind: "page", Title: "Extensions", URL: "chrome://extensions"},
	{Kind: "page", Title: "Chrome Web Store", URL: "https://chromewebstore.google.com"},
	{Kind: "page", Title: "Downloads", URL: "chrome://downloads"},
	{Kind: "page", Title: "History", URL: "chrome://history"},
	{Kind: "page", Title: "Passwords", URL: "chrome://password-manager"},
	{Kind: "page", Title: "Flags", URL: "chrome://flags"},
}

var client = &http.Client{Timeout: 1500 * time.Millisecond}

var prompter func(title, message string, secret bool, done func(string))

func (s *Shell) prompt(title, message string, secret bool, done func(string)) {
	s.openPalette("ask")
	s.asking = done
	s.palette.emit("ask", map[string]any{"title": title, "message": message, "secret": secret})
}

func (s *Shell) openPalette(mode string) {
	s.closeExtension()
	s.closeGlance()
	s.paletteMode = mode
	s.paletteOpen = true
	s.asking = nil
	s.paletteAt = time.Now()
	s.peeking = false
	s.place()
	text := ""
	var items []item
	if mode == "url" && s.active != nil {
		text = s.active.URL
	} else if mode != "ask" {
		items = s.bookmarkItems("", 8)
	}
	s.palette.emit("open", map[string]any{"mode": mode, "text": text, "items": items})
	if !mac && s.mayFocus() {
		s.palette.focus()
	}
	later(func() {
		later(func() {
			if !s.paletteOpen || !s.mayFocus() {
				return
			}
			size := s.paletteOV.GetSize()
			keyChild(size.Width, size.Height)
			s.palette.focus()
		})
	})
}

func (s *Shell) closePalette(refocus bool) {
	if !s.paletteOpen {
		return
	}
	s.paletteOpen = false
	s.asking = nil
	s.place()
	keyMain()
	if refocus && !s.keyTarget() {
		s.open(s.settings.Engine.Home(), true)
		return
	}
	if refocus {
		s.focusContent()
	}
}

func (s *Shell) dismissPalette() {
	if s.paletteOpen && time.Since(s.paletteAt) > 300*time.Millisecond {
		s.closePalette(false)
	}
}

func (s *Shell) onPalette(m message) {
	switch m.Op {
	case "query":
		if s.asking == nil {
			s.query(s.palette, m.Seq, m.Text)
		}
	case "answer":
		done := s.asking
		s.closePalette(false)
		s.focusContent()
		if done != nil && m.Text != "" {
			done(m.Text)
		}
	case "height":
		if m.Height > 0 {
			s.paletteH = min(m.Height, s.height-s.height/6-gap)
			s.place()
		}
	case "go", "tab":
		s.closePalette(false)
		s.pick(m, s.paletteMode)
	case "command":
		s.closePalette(true)
		s.pick(m, s.paletteMode)
	case "close":
		s.closePalette(true)
	}
}

func (s *Shell) pick(m message, mode string) {
	switch m.Op {
	case "go":
		u := search.Resolve(m.Text, s.settings.Engine)
		if m.URL != "" {
			u = m.URL
		}
		if mode == "new" || s.active == nil {
			s.open(u, true)
		} else {
			s.navigate(u)
		}
	case "tab":
		if t := s.find(m.ID); t != nil {
			s.activate(t)
		}
	case "command":
		s.command(m.Text)
	}
}

func (s *Shell) editURL() {
	if !s.sideShown() {
		s.openPalette("url")
		return
	}
	s.closePalette(false)
	s.side.emit("urlbar", nil)
	s.focusSide()
}

func (s *Shell) query(to *uiView, seq int, text string) {
	q := strings.ToLower(strings.TrimSpace(text))
	var items []item
	if q == "" {
		items = s.bookmarkItems("", 8)
	} else {
		if name, u, ok := search.Shortcut(text); ok {
			t := strings.TrimSpace(text)
			items = append(items, item{Kind: "url", Title: "Search " + name + " for “" + strings.TrimSpace(t[strings.IndexAny(t, " \t"):]) + "”", URL: u, Label: "Shortcut"})
		}
		for _, t := range s.tabs {
			if len(items) >= 4 {
				break
			}
			if t.Private != (s.space == privateSpace) && !t.Pinned {
				continue
			}
			if strings.Contains(strings.ToLower(t.Title), q) || strings.Contains(strings.ToLower(t.URL), q) {
				items = append(items, item{Kind: "tab", Title: t.Title, URL: t.URL, ID: t.ID})
			}
		}
		for _, b := range s.bookmarkItems(q, 4) {
			if !slices.ContainsFunc(items, func(it item) bool { return it.URL == b.URL }) {
				items = append(items, b)
			}
		}
		for _, r := range s.remoteTabItems(q, 3) {
			if !slices.ContainsFunc(items, func(it item) bool { return it.URL == r.URL }) {
				items = append(items, r)
			}
		}
		items = append(items, s.commandItems(q)...)
		for _, p := range pages {
			if strings.Contains(strings.ToLower(p.Title), q) || strings.HasPrefix(p.URL, q) {
				items = append(items, p)
			}
		}
		seen := map[string]bool{}
		for _, it := range items {
			seen[it.URL] = true
		}
		for _, v := range s.history.Search(q, 5) {
			if !seen[v.URL] {
				items = append(items, item{Kind: "history", Title: v.Title, URL: v.URL})
			}
		}
	}
	engine := s.settings.Engine
	to.emit("results", results{Seq: seq, Items: items, More: q != "", Complete: s.history.Complete(text)})
	if q == "" {
		return
	}
	go func() {
		list := suggest(engine, text)
		later(func() {
			out := make([]item, 0, len(list))
			for _, sug := range list {
				out = append(out, item{Kind: "search", Title: sug, URL: engine.Query(sug)})
			}
			to.emit("suggestions", results{Seq: seq, Items: out})
		})
	}()
}

func (s *Shell) bookmarkItems(q string, n int) []item {
	var out []item
	for _, b := range s.marks.Search(q, n) {
		title := b.Title
		if title == "" {
			title = b.URL
		}
		out = append(out, item{Kind: "bookmark", Title: title, URL: b.URL})
	}
	return out
}

func suggest(e search.Engine, q string) []string {
	endpoint := "https://suggestqueries.google.com/complete/search?client=firefox&q=" + url.QueryEscape(q)
	if e == search.DuckDuckGo {
		endpoint = "https://duckduckgo.com/ac/?type=list&q=" + url.QueryEscape(q)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return nil
	}
	var raw []json.RawMessage
	if json.Unmarshal(body, &raw) != nil || len(raw) < 2 {
		return nil
	}
	var list []string
	if json.Unmarshal(raw[1], &list) != nil {
		return nil
	}
	if len(list) > 6 {
		list = list[:6]
	}
	return list
}

func (s *Shell) onSidebar(m message) {
	switch m.Op {
	case "ready":
		s.push()
		s.emitDownloads()
		s.extsSent = false
		s.refreshExtensions()
	case "extension":
		s.openExtension(m.Text)
	case "download":
		s.onDownload(m.Mode, m.Download)
	case "permission":
		s.answerPrompt(m.ID, m.Allow)
	case "notice":
		s.onNotice(m.ID, m.Allow)
	case "savePassword":
		s.answerSave(m.ID, m.Mode)
	case "fillPassword":
		s.answerFill(m.ID)
	case "palette":
		s.openPalette(m.Mode)
	case "select":
		if t := s.find(m.ID); t != nil {
			s.activate(t)
		}
	case "close":
		if t := s.find(m.ID); t != nil && t.Pinned && m.Mode != "force" {
			s.unloadPin(t)
		} else if t != nil {
			s.close(t)
		}
	case "pin":
		if t := s.find(m.ID); t != nil {
			s.togglePin(t)
		}
	case "mute":
		if t := s.find(m.ID); t != nil {
			s.mute(t)
		}
	case "unload":
		s.unload(s.find(m.ID))
	case "move":
		s.move(s.index(s.find(m.ID)), s.index(s.find(m.To)))
	case "back":
		s.back()
	case "forward":
		s.forward()
	case "reload":
		s.reload()
	case "zoomReset":
		s.zoom(0)
	case "accent":
		s.setAccent(m.Text)
	case "engine":
		if e := search.Engine(m.Engine); e.Valid() {
			s.settings.Engine = e
			_ = s.store.SaveSettings(s.settings)
			s.push()
		}
	case "bookmark":
		s.bookmark()
	case "space":
		s.switchSpace(m.ID)
	case "newSpace":
		s.newSpace()
	case "renameSpace":
		s.renameSpace(m.ID, m.Text)
	case "deleteSpace":
		s.deleteSpace(m.ID)
	case "split":
		if t := s.find(m.ID); t != nil {
			s.splitWith(t)
		}
	case "unsplit":
		s.unsplit()
	case "duplicate":
		if t := s.find(m.ID); t != nil {
			s.open(t.URL, true)
		}
	case "newFolder":
		if t := s.find(m.ID); t != nil {
			s.newFolder(t)
		}
	case "addToFolder":
		if t := s.find(m.ID); t != nil {
			s.addToFolder(t, m.To)
		}
	case "leaveFolder":
		if t := s.find(m.ID); t != nil {
			s.leaveFolder(t)
		}
	case "renameFolder":
		s.renameFolder(m.ID, m.Text)
	case "toggleFolder":
		s.toggleFolder(m.ID)
	case "ungroup":
		s.ungroup(m.ID)
	case "closeFolder":
		s.closeFolder(m.ID)
	case "moveSpace":
		if t := s.find(m.ID); t != nil {
			s.moveToSpace(t, m.To)
		}
	case "toggleSidebar":
		s.toggleSidebar()
	case "window":
		s.windowOp(m.Mode)
	case "sidebarWidth":
		s.resizeSidebar(m.Width, m.Mode == "done")
	case "page":
		s.open(m.URL, true)
	case "find":
		s.findText(m.Text, m.Forward)
	case "findStop":
		s.stopFind()
	case "content":
		s.focusContent()
	case "dismiss":
		s.dismissPalette()
	case "query":
		s.query(s.side, m.Seq, m.Text)
	case "go", "tab", "command":
		s.editing = false
		s.pick(m, "url")
	case "peek":
		if m.Allow || !s.finding && !s.editing && !s.prompting() {
			s.peek(m.Allow)
		}
	case "urlbar":
		s.editing = m.Allow
		if m.Allow && s.finding {
			s.finding = false
			if c := s.ready(); c != nil {
				c.StopFinding(true)
			}
		}
		if !m.Allow && m.Mode == "focus" {
			s.settle()
		}
	}
	switch m.Op {
	case "ready", "palette", "find", "findStop", "content", "download", "extension", "accent", "dismiss", "query", "urlbar", "peek":
	default:
		s.settle()
	}
}

func (s *Shell) page(name string) string {
	html, err := readFile(s.ui, "ui/"+name+".html")
	if err != nil {
		return ""
	}
	css, _ := readFile(s.ui, "ui/base.css")
	omni, _ := readFile(s.ui, "ui/omni.js")
	js, _ := readFile(s.ui, "ui/"+name+".js")
	js = omni + js
	html = strings.Replace(html, "<!--style-->", "<style>"+css+"</style>", 1)
	html = strings.Replace(html, "<!--script-->", "<script>"+js+"</script>", 1)
	return html
}
