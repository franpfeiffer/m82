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

func (s *Shell) openPalette(mode string) {
	s.closeExtension()
	s.closeGlance()
	s.paletteMode = mode
	s.paletteOpen = true
	s.peeking = false
	s.place()
	text := ""
	var items []item
	if mode == "url" && s.active != nil {
		text = s.active.URL
	} else {
		items = s.bookmarkItems("", 8)
	}
	s.palette.emit("open", map[string]any{"mode": mode, "text": text, "items": items})
	later(func() {
		later(func() {
			if !s.mayFocus() {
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
	s.place()
	keyMain()
	if refocus && s.active == nil {
		s.open(s.settings.Engine.Home(), true)
		return
	}
	if refocus {
		s.focusContent()
	}
}

func (s *Shell) onPalette(m message) {
	switch m.Op {
	case "query":
		s.query(m.Seq, m.Text)
	case "height":
		if m.Height > 0 {
			s.paletteH = min(m.Height, s.height-s.height/6-gap)
			s.place()
		}
	case "go":
		s.closePalette(false)
		u := search.Resolve(m.Text, s.settings.Engine)
		if m.URL != "" {
			u = m.URL
		}
		if s.paletteMode == "new" || s.active == nil {
			s.open(u, true)
		} else {
			s.navigate(u)
		}
	case "tab":
		s.closePalette(false)
		if t := s.find(m.ID); t != nil {
			s.activate(t)
		}
	case "command":
		s.closePalette(true)
		s.command(m.Text)
	case "close":
		s.closePalette(true)
	}
}

func (s *Shell) query(seq int, text string) {
	q := strings.ToLower(strings.TrimSpace(text))
	var items []item
	if q == "" {
		items = s.bookmarkItems("", 8)
	} else {
		for _, t := range s.tabs {
			if len(items) >= 4 {
				break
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
	s.palette.emit("results", results{Seq: seq, Items: items, More: q != "", Complete: s.history.Complete(text)})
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
			s.palette.emit("suggestions", results{Seq: seq, Items: out})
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
		if t := s.find(m.ID); t != nil {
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
	case "move":
		s.move(m.From, m.To)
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
	}
	switch m.Op {
	case "ready", "palette", "find", "findStop", "content", "download", "extension", "accent":
	default:
		s.settle()
	}
}

func (s *Shell) page(name string) string {
	html, err := readFile(s.ui, "ui/"+name+".html")
	if err != nil {
		return "about:blank"
	}
	css, _ := readFile(s.ui, "ui/base.css")
	js, _ := readFile(s.ui, "ui/"+name+".js")
	html = strings.Replace(html, "<!--style-->", "<style>"+css+"</style>", 1)
	html = strings.Replace(html, "<!--script-->", "<script>"+js+"</script>", 1)
	return "data:text/html;charset=utf-8," + url.PathEscape(html)
}
