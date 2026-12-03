package importer

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

const chromiumCookiesSQL = "SELECT host_key AS host, name, value, hex(encrypted_value) AS ev, path, expires_utc AS expires, is_secure AS secure, is_httponly AS httponly, samesite FROM cookies"

const chromiumLoginsSQL = "SELECT origin_url AS url, username_value AS username, hex(password_value) AS pv FROM logins WHERE blacklisted_by_user = 0"

var errSessionEncrypted = errors.New("this browser encrypts its open tabs")

func firstExisting(paths ...string) string {
	for _, p := range paths {
		if exists(p) {
			return p
		}
	}
	return ""
}

func (s Source) chromiumCookies() ([]Cookie, error) {
	path := firstExisting(filepath.Join(s.Dir, "Network", "Cookies"), filepath.Join(s.Dir, "Cookies"))
	if path == "" {
		return nil, nil
	}
	meta := 0
	if out, err := sqliteJSON(path, "SELECT value FROM meta WHERE key = 'version'"); err == nil {
		var rows []struct {
			Value string `json:"value"`
		}
		if json.Unmarshal(out, &rows) == nil && len(rows) == 1 {
			meta, _ = strconv.Atoi(rows[0].Value)
		}
	}
	out, err := sqliteJSON(path, chromiumCookiesSQL)
	if err != nil || out == nil {
		return nil, err
	}
	dec, err := s.decryptor()
	if err != nil {
		return nil, err
	}
	return ParseChromiumCookies(out, meta, dec, time.Now())
}

func ParseChromiumCookies(b []byte, meta int, dec decryptor, now time.Time) ([]Cookie, error) {
	var rows []struct {
		Host     string `json:"host"`
		Name     string `json:"name"`
		Value    string `json:"value"`
		EV       string `json:"ev"`
		Path     string `json:"path"`
		Expires  int64  `json:"expires"`
		Secure   int    `json:"secure"`
		HTTPOnly int    `json:"httponly"`
		SameSite int    `json:"samesite"`
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, err
	}
	var out []Cookie
	var firstErr error
	failed := 0
	for _, r := range rows {
		value := r.Value
		if value == "" && r.EV != "" {
			raw, err := hex.DecodeString(r.EV)
			if err != nil {
				continue
			}
			plain, err := dec(raw)
			if err != nil {
				failed++
				if firstErr == nil {
					firstErr = err
				}
				continue
			}
			if meta >= 24 && len(plain) >= 32 {
				plain = plain[32:]
			}
			value = string(plain)
		}
		var expires float64
		if r.Expires > 0 {
			expires = float64(r.Expires)/1e6 - 11644473600
			if expires < float64(now.Unix()) {
				continue
			}
		}
		c := Cookie{Name: r.Name, Value: value, Host: r.Host, Path: r.Path, Expires: expires, Secure: r.Secure != 0, HTTPOnly: r.HTTPOnly != 0}
		switch r.SameSite {
		case 0:
			if c.Secure {
				c.SameSite = "None"
			}
		case 1:
			c.SameSite = "Lax"
		case 2:
			c.SameSite = "Strict"
		}
		if c.Path == "" {
			c.Path = "/"
		}
		out = append(out, c)
	}
	if failed > 0 {
		return out, fmt.Errorf("%d cookies couldn't be decrypted: %w", failed, firstErr)
	}
	return out, nil
}

func (s Source) Passwords() ([]Login, error) {
	if s.Kind != Chromium {
		return nil, nil
	}
	var outs [][]byte
	for _, name := range []string{"Login Data", "Login Data For Account"} {
		if out, err := sqliteJSON(filepath.Join(s.Dir, name), chromiumLoginsSQL); err != nil {
			return nil, err
		} else if out != nil {
			outs = append(outs, out)
		}
	}
	if len(outs) == 0 {
		return nil, nil
	}
	dec, err := s.decryptor()
	if err != nil {
		return nil, err
	}
	var all []Login
	var errs []error
	for _, out := range outs {
		logins, err := ParseChromiumLogins(out, dec)
		all = append(all, logins...)
		errs = append(errs, err)
	}
	seen := map[string]bool{}
	all = slices.DeleteFunc(all, func(l Login) bool {
		k := l.URL + "\n" + l.Username
		if seen[k] {
			return true
		}
		seen[k] = true
		return false
	})
	return all, errors.Join(errs...)
}

func ParseChromiumLogins(b []byte, dec decryptor) ([]Login, error) {
	var rows []struct {
		URL      string `json:"url"`
		Username string `json:"username"`
		PV       string `json:"pv"`
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, err
	}
	var out []Login
	failed := 0
	var firstErr error
	for _, r := range rows {
		raw, err := hex.DecodeString(r.PV)
		if err != nil || len(raw) == 0 || !web(r.URL) {
			continue
		}
		plain, err := dec(raw)
		if err != nil {
			failed++
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if len(plain) > 0 {
			out = append(out, Login{URL: r.URL, Username: r.Username, Password: string(plain)})
		}
	}
	if failed > 0 {
		return out, fmt.Errorf("%d passwords couldn't be decrypted: %w", failed, firstErr)
	}
	return out, nil
}

func (s Source) chromiumSession() (*Session, error) {
	if s.Name == "Arc" {
		if sess, err := arcSession(); sess != nil || err != nil {
			return sess, err
		}
	}
	entries, err := os.ReadDir(filepath.Join(s.Dir, "Sessions"))
	if err != nil {
		return nil, nil
	}
	var newest string
	var newestTime time.Time
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), "Session_") {
			continue
		}
		if info, err := e.Info(); err == nil && info.ModTime().After(newestTime) {
			newest, newestTime = e.Name(), info.ModTime()
		}
	}
	if newest == "" {
		return nil, nil
	}
	b, err := os.ReadFile(filepath.Join(s.Dir, "Sessions", newest))
	if err != nil {
		return nil, err
	}
	return ParseSNSS(b)
}

type pickle struct {
	b []byte
	i int
}

func newPickle(b []byte) *pickle {
	if len(b) < 4 {
		return &pickle{b: nil}
	}
	n := int(binary.LittleEndian.Uint32(b))
	if n > len(b)-4 {
		n = len(b) - 4
	}
	return &pickle{b: b[4 : 4+n]}
}

func (p *pickle) read(n int) ([]byte, bool) {
	if n < 0 || p.i+n > len(p.b) {
		return nil, false
	}
	out := p.b[p.i : p.i+n]
	p.i += (n + 3) &^ 3
	return out, true
}

func (p *pickle) int32() (int32, bool) {
	b, ok := p.read(4)
	if !ok {
		return 0, false
	}
	return int32(binary.LittleEndian.Uint32(b)), true
}

func (p *pickle) uint64() (uint64, bool) {
	b, ok := p.read(8)
	if !ok {
		return 0, false
	}
	return binary.LittleEndian.Uint64(b), true
}

func (p *pickle) string() (string, bool) {
	n, ok := p.int32()
	if !ok {
		return "", false
	}
	b, ok := p.read(int(n))
	return string(b), ok
}

func (p *pickle) string16() (string, bool) {
	n, ok := p.int32()
	if !ok {
		return "", false
	}
	b, ok := p.read(int(n) * 2)
	if !ok {
		return "", false
	}
	u := make([]uint16, n)
	for i := range u {
		u[i] = binary.LittleEndian.Uint16(b[2*i:])
	}
	return string(utf16.Decode(u)), true
}

type snssNav struct {
	index int32
	url   string
	title string
}

type snssTab struct {
	id       int32
	window   int32
	index    int32
	selected int32
	pinned   bool
	group    string
	navs     []snssNav
}

func le32(b []byte, off int) int32 {
	return int32(binary.LittleEndian.Uint32(b[off:]))
}

func ParseSNSS(b []byte) (*Session, error) {
	if len(b) < 8 || string(b[:4]) != "SNSS" {
		return nil, errors.New("not a Chromium session file")
	}
	switch version := le32(b, 4); version {
	case 1, 3:
	case 5:
		return nil, errSessionEncrypted
	default:
		return nil, fmt.Errorf("unknown session file version %d", version)
	}
	tabs := map[int32]*snssTab{}
	tab := func(id int32) *snssTab {
		t := tabs[id]
		if t == nil {
			t = &snssTab{id: id, selected: -1}
			tabs[id] = t
		}
		return t
	}
	closedWindows := map[int32]bool{}
	groupNames := map[string]string{}
	groupCollapsed := map[string]bool{}
	token := func(high, low uint64) string { return fmt.Sprintf("%016x%016x", high, low) }
	for i := 8; i+2 <= len(b); {
		size := int(binary.LittleEndian.Uint16(b[i:]))
		i += 2
		if size == 0 || i+size > len(b) {
			break
		}
		id, c := b[i], b[i+1:i+size]
		i += size
		switch id {
		case 0:
			if len(c) >= 8 {
				tab(le32(c, 4)).window = le32(c, 0)
			}
		case 2:
			if len(c) >= 8 {
				tab(le32(c, 0)).index = le32(c, 4)
			}
		case 6:
			p := newPickle(c)
			tid, ok1 := p.int32()
			idx, ok2 := p.int32()
			url, ok3 := p.string()
			title, _ := p.string16()
			if !ok1 || !ok2 || !ok3 {
				continue
			}
			t := tab(tid)
			j := slices.IndexFunc(t.navs, func(n snssNav) bool { return n.index == idx })
			if j >= 0 {
				t.navs[j] = snssNav{idx, url, title}
			} else {
				t.navs = append(t.navs, snssNav{idx, url, title})
			}
		case 7:
			if len(c) >= 8 {
				tab(le32(c, 0)).selected = le32(c, 4)
			}
		case 12:
			if len(c) >= 5 {
				tab(le32(c, 0)).pinned = c[4] != 0
			}
		case 16:
			if len(c) >= 4 {
				delete(tabs, le32(c, 0))
			}
		case 17:
			if len(c) >= 4 {
				closedWindows[le32(c, 0)] = true
			}
		case 24:
			if len(c) >= 12 {
				t, start, count := tab(le32(c, 0)), le32(c, 4), le32(c, 8)
				if start < 0 || count <= 0 {
					continue
				}
				kept := t.navs[:0]
				for _, n := range t.navs {
					switch {
					case n.index < start:
						kept = append(kept, n)
					case n.index >= start+count:
						n.index -= count
						kept = append(kept, n)
					}
				}
				t.navs = kept
				switch {
				case t.selected >= start+count:
					t.selected -= count
				case t.selected >= start:
					t.selected = start - 1
				}
			}
		case 25:
			if len(c) >= 25 {
				t := tab(le32(c, 0))
				if c[24] != 0 {
					t.group = token(binary.LittleEndian.Uint64(c[8:]), binary.LittleEndian.Uint64(c[16:]))
				} else {
					t.group = ""
				}
			}
		case 27:
			p := newPickle(c)
			high, ok1 := p.uint64()
			low, ok2 := p.uint64()
			title, ok3 := p.string16()
			if !ok1 || !ok2 || !ok3 {
				continue
			}
			g := token(high, low)
			groupNames[g] = title
			if _, ok := p.int32(); ok {
				if collapsed, ok := p.int32(); ok {
					groupCollapsed[g] = collapsed != 0
				}
			}
		}
	}
	var list []*snssTab
	for _, t := range tabs {
		if !closedWindows[t.window] && len(t.navs) > 0 {
			list = append(list, t)
		}
	}
	slices.SortFunc(list, func(a, b *snssTab) int {
		if a.window != b.window {
			return int(a.window - b.window)
		}
		if a.index != b.index {
			return int(a.index - b.index)
		}
		return int(a.id - b.id)
	})
	sess := &Session{}
	used := map[string]bool{}
	for _, t := range list {
		nav := t.navs[0]
		for _, n := range t.navs {
			if n.index == t.selected || t.selected < 0 && n.index > nav.index {
				nav = n
			}
		}
		if !web(nav.url) {
			continue
		}
		tb := Tab{URL: nav.url, Title: nav.title, Pinned: t.pinned, Essential: t.pinned}
		if t.group != "" && !t.pinned {
			tb.Folder = t.group
			if !used[t.group] {
				used[t.group] = true
				name := groupNames[t.group]
				if name == "" {
					name = "Group"
				}
				sess.Folders = append(sess.Folders, Folder{ID: t.group, Name: name, Collapsed: groupCollapsed[t.group]})
			}
		}
		sess.Tabs = append(sess.Tabs, tb)
	}
	return sess, nil
}

func arcSidebarPath() string {
	home, _ := os.UserHomeDir()
	if runtime.GOOS == "windows" {
		matches, _ := filepath.Glob(filepath.Join(os.Getenv("LOCALAPPDATA"), "Packages", "TheBrowserCompany.Arc*", "LocalCache", "Local", "Arc", "StorableSidebar.json"))
		if len(matches) > 0 {
			return matches[0]
		}
		return ""
	}
	return filepath.Join(home, "Library", "Application Support", "Arc", "StorableSidebar.json")
}

func arcSession() (*Session, error) {
	path := arcSidebarPath()
	if path == "" {
		return nil, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, nil
	}
	return ParseArcSidebar(b)
}

func pairs(list []json.RawMessage) [][2]json.RawMessage {
	var out [][2]json.RawMessage
	for i := 0; i+1 < len(list); i += 2 {
		out = append(out, [2]json.RawMessage{list[i], list[i+1]})
	}
	return out
}

type arcItem struct {
	ID          string   `json:"id"`
	Title       *string  `json:"title"`
	ParentID    string   `json:"parentID"`
	ChildrenIDs []string `json:"childrenIds"`
	Data        struct {
		Tab *struct {
			SavedURL   string `json:"savedURL"`
			SavedTitle string `json:"savedTitle"`
		} `json:"tab"`
		List      *json.RawMessage `json:"list"`
		SplitView *json.RawMessage `json:"splitView"`
	} `json:"data"`
}

type arcSpace struct {
	ID           string            `json:"id"`
	Title        string            `json:"title"`
	ContainerIDs []json.RawMessage `json:"containerIDs"`
}

func ParseArcSidebar(b []byte) (*Session, error) {
	var root struct {
		Sidebar struct {
			Containers []json.RawMessage `json:"containers"`
		} `json:"sidebar"`
	}
	if err := json.Unmarshal(b, &root); err != nil {
		return nil, err
	}
	sess := &Session{}
	for _, pair := range pairs(root.Sidebar.Containers) {
		var kind map[string]json.RawMessage
		if json.Unmarshal(pair[0], &kind) != nil || kind["global"] == nil {
			continue
		}
		var container struct {
			Items  []json.RawMessage `json:"items"`
			Spaces []json.RawMessage `json:"spaces"`
			TopApp []json.RawMessage `json:"topAppsContainerIDs"`
		}
		if json.Unmarshal(pair[1], &container) != nil {
			continue
		}
		items := map[string]*arcItem{}
		var order []*arcItem
		for _, p := range pairs(container.Items) {
			var it arcItem
			if json.Unmarshal(p[1], &it) == nil && it.ID != "" {
				items[it.ID] = &it
				order = append(order, &it)
			}
		}
		children := func(id string) []*arcItem {
			var out []*arcItem
			if parent := items[id]; parent != nil {
				for _, c := range parent.ChildrenIDs {
					if it := items[c]; it != nil {
						out = append(out, it)
					}
				}
			}
			if len(out) == 0 {
				for _, it := range order {
					if it.ParentID == id {
						out = append(out, it)
					}
				}
			}
			return out
		}
		visited := map[string]bool{}
		var walk func(id, space, folder string, depth int, add func(Tab))
		walk = func(id, space, folder string, depth int, add func(Tab)) {
			if depth > 32 {
				return
			}
			for _, it := range children(id) {
				if visited[it.ID] {
					continue
				}
				visited[it.ID] = true
				switch {
				case it.Data.Tab != nil:
					if !web(it.Data.Tab.SavedURL) {
						continue
					}
					title := it.Data.Tab.SavedTitle
					if it.Title != nil && *it.Title != "" {
						title = *it.Title
					}
					add(Tab{URL: it.Data.Tab.SavedURL, Title: title, Space: space, Folder: folder})
				case it.Data.List != nil:
					f := folder
					if f == "" {
						f = it.ID
						name := ""
						if it.Title != nil {
							name = *it.Title
						}
						if name == "" {
							name = "Folder"
						}
						sess.Folders = append(sess.Folders, Folder{ID: f, Name: name, Space: space})
					}
					walk(it.ID, space, f, depth+1, add)
				case it.Data.SplitView != nil:
					walk(it.ID, space, folder, depth+1, add)
				}
			}
		}
		for _, p := range pairs(container.TopApp) {
			var id string
			if json.Unmarshal(p[1], &id) == nil {
				walk(id, "", "", 0, func(t Tab) {
					t.Folder, t.Pinned, t.Essential = "", true, true
					sess.Tabs = append(sess.Tabs, t)
				})
			}
		}
		n := 0
		for _, p := range pairs(container.Spaces) {
			var sp arcSpace
			if json.Unmarshal(p[1], &sp) != nil || sp.ID == "" {
				continue
			}
			n++
			name := strings.TrimSpace(sp.Title)
			if name == "" {
				name = "Space " + strconv.Itoa(n)
			}
			sess.Spaces = append(sess.Spaces, Space{ID: sp.ID, Name: name})
			for _, c := range pairs(sp.ContainerIDs) {
				var key, id string
				if json.Unmarshal(c[0], &key) != nil || json.Unmarshal(c[1], &id) != nil {
					continue
				}
				if key == "pinned" || key == "unpinned" {
					walk(id, sp.ID, "", 0, func(t Tab) {
						t.Pinned = key == "pinned"
						sess.Tabs = append(sess.Tabs, t)
					})
				}
			}
		}
	}
	used := map[string]bool{}
	for _, t := range sess.Tabs {
		used[t.Folder] = true
	}
	sess.Folders = slices.DeleteFunc(sess.Folders, func(f Folder) bool { return !used[f.ID] })
	return sess, nil
}
