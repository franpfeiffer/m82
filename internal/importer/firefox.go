package importer

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
)

type Space struct {
	ID   string
	Name string
}

type Folder struct {
	ID        string
	Name      string
	Space     string
	Collapsed bool
}

type Tab struct {
	URL       string
	Title     string
	Space     string
	Folder    string
	Pinned    bool
	Essential bool
}

type Session struct {
	Spaces  []Space
	Folders []Folder
	Tabs    []Tab
}

type Cookie struct {
	Name     string
	Value    string
	Host     string
	Path     string
	Expires  float64
	Secure   bool
	HTTPOnly bool
	SameSite string
}

func firefoxRoots() []Source {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		base := filepath.Join(home, "Library", "Application Support")
		return []Source{
			{Name: "Zen", Dir: filepath.Join(base, "zen"), Kind: Firefox},
			{Name: "Firefox", Dir: filepath.Join(base, "Firefox"), Kind: Firefox},
		}
	case "windows":
		base := os.Getenv("APPDATA")
		return []Source{
			{Name: "Zen", Dir: filepath.Join(base, "zen"), Kind: Firefox},
			{Name: "Firefox", Dir: filepath.Join(base, "Mozilla", "Firefox"), Kind: Firefox},
		}
	}
	return []Source{
		{Name: "Zen", Dir: filepath.Join(home, ".zen"), Kind: Firefox},
		{Name: "Zen", Dir: filepath.Join(home, ".var", "app", "app.zen_browser.zen", ".zen"), Kind: Firefox},
		{Name: "Firefox", Dir: filepath.Join(home, ".mozilla", "firefox"), Kind: Firefox},
		{Name: "Firefox", Dir: filepath.Join(home, ".config", "mozilla", "firefox"), Kind: Firefox},
	}
}

func firefoxProfile(root string) string {
	f, err := os.Open(filepath.Join(root, "profiles.ini"))
	if err != nil {
		return ""
	}
	defer f.Close()
	type section struct {
		name string
		keys map[string]string
	}
	var sections []section
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			sections = append(sections, section{line[1 : len(line)-1], map[string]string{}})
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok && len(sections) > 0 {
			sections[len(sections)-1].keys[k] = v
		}
	}
	resolve := func(p string, relative bool) string {
		if relative {
			p = filepath.Join(root, filepath.FromSlash(p))
		}
		if exists(filepath.Join(p, "places.sqlite")) {
			return p
		}
		return ""
	}
	for _, s := range sections {
		if strings.HasPrefix(s.name, "Install") && s.keys["Default"] != "" {
			if p := resolve(s.keys["Default"], !filepath.IsAbs(s.keys["Default"])); p != "" {
				return p
			}
		}
	}
	var fallback string
	for _, s := range sections {
		if !strings.HasPrefix(s.name, "Profile") || s.keys["Path"] == "" {
			continue
		}
		p := resolve(s.keys["Path"], s.keys["IsRelative"] != "0")
		if p != "" && s.keys["Default"] == "1" {
			return p
		}
		if fallback == "" {
			fallback = p
		}
	}
	return fallback
}

const firefoxBookmarksSQL = "SELECT p.url AS url, COALESCE(b.title, '') AS title FROM moz_bookmarks b JOIN moz_places p ON p.id = b.fk WHERE b.type = 1 AND b.parent NOT IN (SELECT id FROM moz_bookmarks WHERE parent = (SELECT id FROM moz_bookmarks WHERE guid = 'tags________')) ORDER BY b.dateAdded"

const firefoxHistorySQL = "SELECT url AS url, COALESCE(title, '') AS title, visit_count AS count, last_visit_date AS last FROM moz_places WHERE last_visit_date IS NOT NULL AND hidden = 0 ORDER BY last_visit_date DESC LIMIT %d"

const firefoxCookiesSQL = "SELECT name, value, host, path, expiry, isSecure AS secure, isHttpOnly AS httponly, sameSite AS samesite, originAttributes AS oa FROM moz_cookies ORDER BY originAttributes <> ''"

func firefoxBookmarks(dir string) ([]Bookmark, error) {
	out, err := sqliteJSON(filepath.Join(dir, "places.sqlite"), firefoxBookmarksSQL)
	if err != nil || out == nil {
		return nil, err
	}
	var rows []Bookmark
	if err := json.Unmarshal(out, &rows); err != nil {
		return nil, err
	}
	return slices.DeleteFunc(rows, func(b Bookmark) bool { return !web(b.URL) }), nil
}

var containerOnly = regexp.MustCompile(`^\^userContextId=\d+$`)

func (s Source) Cookies() ([]Cookie, error) {
	switch s.Kind {
	case Chromium:
		return s.chromiumCookies()
	case Safari:
		return s.safariCookies()
	}
	out, err := sqliteJSON(filepath.Join(s.Dir, "cookies.sqlite"), firefoxCookiesSQL)
	if err != nil || out == nil {
		return nil, err
	}
	return ParseFirefoxCookies(out, time.Now())
}

func ParseFirefoxCookies(b []byte, now time.Time) ([]Cookie, error) {
	var rows []struct {
		Name     string  `json:"name"`
		Value    string  `json:"value"`
		Host     string  `json:"host"`
		Path     string  `json:"path"`
		Expiry   float64 `json:"expiry"`
		Secure   int     `json:"secure"`
		HTTPOnly int     `json:"httponly"`
		SameSite int     `json:"samesite"`
		OA       string  `json:"oa"`
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []Cookie
	for _, r := range rows {
		if r.OA != "" && !containerOnly.MatchString(r.OA) || r.Host == "" || r.Name == "" && r.Value == "" {
			continue
		}
		expires := r.Expiry
		if expires > 1e11 {
			expires /= 1000
		}
		if expires > 0 && expires < float64(now.Unix()) {
			continue
		}
		key := r.Host + "|" + r.Path + "|" + r.Name
		if seen[key] {
			continue
		}
		seen[key] = true
		c := Cookie{Name: r.Name, Value: r.Value, Host: r.Host, Path: r.Path, Expires: expires, Secure: r.Secure != 0, HTTPOnly: r.HTTPOnly != 0}
		switch r.SameSite {
		case 1:
			c.SameSite = "Lax"
		case 2:
			c.SameSite = "Strict"
		case 0:
			if c.Secure {
				c.SameSite = "None"
			}
		}
		if c.Path == "" {
			c.Path = "/"
		}
		out = append(out, c)
	}
	return out, nil
}

func (s Source) Session() (*Session, error) {
	switch s.Kind {
	case Chromium:
		return s.chromiumSession()
	case Safari:
		return s.safariSession()
	}
	for _, name := range []string{"zen-sessions.jsonlz4", "sessionstore-backups/recovery.jsonlz4", "sessionstore.jsonlz4", "sessionstore-backups/previous.jsonlz4"} {
		b, err := os.ReadFile(filepath.Join(s.Dir, filepath.FromSlash(name)))
		if err != nil {
			continue
		}
		raw, err := DecodeMozLZ4(b)
		if err != nil {
			return nil, err
		}
		sess, err := ParseSession(raw)
		if err != nil {
			return nil, err
		}
		if len(sess.Tabs) > 0 {
			return sess, nil
		}
	}
	return nil, nil
}

type sessionTab struct {
	Entries []struct {
		URL   string `json:"url"`
		Title string `json:"title"`
	} `json:"entries"`
	Index        int    `json:"index"`
	Pinned       bool   `json:"pinned"`
	Hidden       bool   `json:"hidden"`
	GroupID      string `json:"groupId"`
	Workspace    string `json:"zenWorkspace"`
	Essential    bool   `json:"zenEssential"`
	StaticLabel  string `json:"zenStaticLabel"`
	LiveFolderID string `json:"zenLiveFolderItemId"`
}

type sessionGroup struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Collapsed bool   `json:"collapsed"`
	ParentID  string `json:"parentId"`
	Workspace string `json:"workspaceId"`
	Split     bool   `json:"splitViewGroup"`
}

type sessionData struct {
	Spaces []struct {
		UUID string `json:"uuid"`
		Name string `json:"name"`
	} `json:"spaces"`
	Folders []sessionGroup `json:"folders"`
	Groups  []sessionGroup `json:"groups"`
	Tabs    []sessionTab   `json:"tabs"`
	Windows []struct {
		Tabs   []sessionTab   `json:"tabs"`
		Groups []sessionGroup `json:"groups"`
	} `json:"windows"`
}

func ParseSession(b []byte) (*Session, error) {
	var d sessionData
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, err
	}
	tabs, groups := d.Tabs, append(d.Folders, d.Groups...)
	if len(tabs) == 0 {
		for _, w := range d.Windows {
			tabs = append(tabs, w.Tabs...)
			groups = append(groups, w.Groups...)
		}
	}
	sess := &Session{}
	for _, sp := range d.Spaces {
		if sp.UUID != "" {
			sess.Spaces = append(sess.Spaces, Space{ID: sp.UUID, Name: sp.Name})
		}
	}
	byID := map[string]sessionGroup{}
	for _, g := range groups {
		if _, dup := byID[g.ID]; g.ID != "" && !dup {
			byID[g.ID] = g
		}
	}
	root := func(id string) string {
		for range 32 {
			g, ok := byID[id]
			if !ok {
				return ""
			}
			if g.Split || g.ParentID != "" {
				if _, ok := byID[g.ParentID]; ok && g.ParentID != id {
					id = g.ParentID
					continue
				}
				if g.Split {
					return ""
				}
			}
			return id
		}
		return ""
	}
	used := map[string]bool{}
	for _, t := range tabs {
		if len(t.Entries) == 0 || t.LiveFolderID != "" {
			continue
		}
		i := t.Index - 1
		if i < 0 || i >= len(t.Entries) {
			i = len(t.Entries) - 1
		}
		e := t.Entries[i]
		if !web(e.URL) {
			continue
		}
		title := e.Title
		if t.StaticLabel != "" {
			title = t.StaticLabel
		}
		tab := Tab{URL: e.URL, Title: title, Space: t.Workspace, Pinned: t.Pinned, Essential: t.Essential}
		if !tab.Essential {
			tab.Folder = root(t.GroupID)
		}
		if tab.Folder != "" {
			used[tab.Folder] = true
			if tab.Space == "" {
				tab.Space = byID[tab.Folder].Workspace
			}
		}
		sess.Tabs = append(sess.Tabs, tab)
	}
	for _, g := range groups {
		if used[g.ID] {
			used[g.ID] = false
			name := g.Name
			if name == "" {
				name = "Folder"
			}
			sess.Folders = append(sess.Folders, Folder{ID: g.ID, Name: name, Space: g.Workspace, Collapsed: g.Collapsed})
		}
	}
	return sess, nil
}

func (s Source) Extensions() []string {
	if s.Kind != Firefox {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(s.Dir, "extensions.json"))
	if err != nil {
		return nil
	}
	names, _ := ParseExtensions(b)
	return names
}

func ParseExtensions(b []byte) ([]string, error) {
	var d struct {
		Addons []struct {
			Type     string `json:"type"`
			Location string `json:"location"`
			Active   bool   `json:"active"`
			Locale   struct {
				Name string `json:"name"`
			} `json:"defaultLocale"`
		} `json:"addons"`
	}
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, err
	}
	var out []string
	for _, a := range d.Addons {
		if a.Type == "extension" && a.Location == "app-profile" && a.Locale.Name != "" {
			out = append(out, a.Locale.Name)
		}
	}
	return out, nil
}
