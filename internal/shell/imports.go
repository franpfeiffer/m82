package shell

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"m82/internal/importer"
	"m82/internal/store"
	"m82/internal/vault"
)

func (s *Shell) importCommands() []command {
	var out []command
	for _, src := range importer.Sources() {
		out = append(out, command{"Import Bookmarks and History from " + src.Name, "import:" + src.Name})
	}
	return append(out, command{"Import Passwords from a CSV File", "passwords"})
}

func (s *Shell) importFrom(name string) {
	var src *importer.Source
	for _, x := range importer.Sources() {
		if x.Name == name {
			src = &x
		}
	}
	if src == nil {
		return
	}
	text := "Importing from " + name + "…"
	if src.Kind == importer.Chromium && runtime.GOOS == "darwin" {
		text += " macOS will ask to let m82 use “" + src.Keyring + " Safe Storage”. Allow it so m82 can read your cookies and passwords."
	}
	progress := s.notify(text, "", nil, 0)
	go func() {
		marks, markErr := src.Bookmarks()
		visits, visitErr := src.History()
		cookies, cookieErr := src.Cookies()
		logins, loginErr := src.Passwords()
		sess, sessErr := src.Session()
		extensions := src.Extensions()
		later(func() {
			s.dismiss(progress)
			bm := make([]store.Bookmark, len(marks))
			for i, m := range marks {
				bm[i] = store.Bookmark{URL: m.URL, Title: m.Title}
			}
			hv := make([]store.Visit, len(visits))
			for i, v := range visits {
				hv[i] = store.Visit{URL: v.URL, Title: v.Title, Count: v.Count, Last: v.Last}
			}
			nb, _ := s.marks.Import(bm)
			nh := s.history.Import(hv)
			_ = s.history.Flush()
			parts := []string{plural(nb, "bookmark"), plural(nh, "history entry")}
			if sess != nil {
				spaces, tabs, folders := s.importSession(name, sess)
				parts = append([]string{plural(spaces, "space"), plural(tabs, "tab"), plural(folders, "folder")}, parts...)
			}
			if len(cookies) > 0 {
				parts = append(parts, plural(s.importCookies(cookies), "cookie"))
			}
			if len(logins) > 0 {
				n, err := s.vault.Import(credentials(logins))
				if err != nil {
					loginErr = errors.Join(loginErr, err)
				}
				parts = append(parts, plural(n, "new password"))
			}
			msg := "Imported " + strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1] + " from " + name + "."
			if err := errors.Join(markErr, visitErr, cookieErr, loginErr, sessErr); err != nil {
				msg += " Some data couldn't be read: " + strings.ReplaceAll(err.Error(), "\n", "; ")
			}
			s.notify(msg, "", nil, 0)
			switch {
			case src.Kind == importer.Firefox:
				s.notify("To bring your passwords, export them from "+name+" (Settings → Passwords → ⋯ → Export Passwords), then choose the file here.", "Choose CSV…", s.pickPasswords, 0)
			case src.Kind == importer.Safari:
				s.notify("Safari keeps passwords in the Passwords app. Open it, choose File → Export All Passwords…, then choose the file here.", "Choose CSV…", s.pickPasswords, 0)
			case loginErr != nil && len(logins) == 0:
				s.notify("To bring your passwords, export them from "+name+" (Settings → Passwords → Export), then choose the file here.", "Choose CSV…", s.pickPasswords, 0)
			}
			if len(extensions) > 0 {
				s.notify(name+" extensions don't run in m82. Most have a Chrome Web Store version: "+strings.Join(extensions, ", ")+".", "Open Web Store", func() { s.open("https://chromewebstore.google.com", true) }, 0)
			}
			s.changed()
		})
	}()
}

func (s *Shell) importSession(name string, sess *importer.Session) (spaces, tabs, folders int) {
	next := 0
	for _, w := range s.spaces {
		next = max(next, w.ID)
	}
	spaceOf := map[string]int{}
	for _, sp := range sess.Spaces {
		id := 0
		for _, w := range s.spaces {
			if !w.Private && strings.EqualFold(w.Name, sp.Name) {
				id = w.ID
			}
		}
		if id == 0 {
			next++
			id = next
			s.spaces = append(s.spaces, store.Workspace{ID: id, Name: sp.Name})
			spaces++
		}
		spaceOf[sp.ID] = id
	}
	fallback := 0
	space := func(id string) int {
		if n, ok := spaceOf[id]; ok {
			return n
		}
		if len(sess.Spaces) > 0 && s.spaceIndex(s.lastNormal) >= 0 {
			return s.lastNormal
		}
		if fallback == 0 {
			next++
			fallback = next
			s.spaces = append(s.spaces, store.Workspace{ID: fallback, Name: name})
			spaces++
		}
		return fallback
	}
	nextFolder := 0
	for _, f := range s.folders {
		nextFolder = max(nextFolder, f.ID)
	}
	folderOf := map[string]int{}
	for _, f := range sess.Folders {
		nextFolder++
		folderOf[f.ID] = nextFolder
	}
	open := map[string]bool{}
	for _, t := range s.tabs {
		open[tabKey(t.pinKey(), t.Pinned, t.Space)] = true
	}
	for _, it := range sess.Tabs {
		pinned := it.Essential || it.Pinned && len(sess.Spaces) == 0
		sp := 0
		if !pinned {
			sp = space(it.Space)
		}
		if open[tabKey(it.URL, pinned, sp)] {
			continue
		}
		open[tabKey(it.URL, pinned, sp)] = true
		t := s.newTab(it.URL, it.Title, pinned)
		t.Private = false
		t.Space = sp
		if pinned {
			t.Space = s.lastNormal
		}
		t.Folder = folderOf[it.Folder]
		s.tabs = append(s.tabs, t)
		tabs++
	}
	for _, f := range sess.Folders {
		id := folderOf[f.ID]
		for _, t := range s.tabs {
			if t.Folder == id {
				s.folders = append(s.folders, store.Folder{ID: id, Name: f.Name, Space: t.Space, Collapsed: f.Collapsed})
				folders++
				break
			}
		}
	}
	return spaces, tabs, folders
}

func tabKey(url string, pinned bool, space int) string {
	if pinned {
		space = 0
	}
	return fmt.Sprintf("%t|%d|%s", pinned, space, url)
}

func (s *Shell) importCookies(cookies []importer.Cookie) int {
	n := 0
	for _, c := range cookies {
		p := map[string]any{"name": c.Name, "value": c.Value, "path": c.Path, "secure": c.Secure, "httpOnly": c.HTTPOnly}
		if strings.HasPrefix(c.Host, ".") {
			p["domain"] = c.Host
		} else {
			scheme := "http"
			if c.Secure {
				scheme = "https"
			}
			p["url"] = scheme + "://" + c.Host + c.Path
		}
		if c.SameSite != "" {
			p["sameSite"] = c.SameSite
		}
		if c.Expires > 0 {
			p["expires"] = c.Expires
		}
		if s.devtoolsCall("Network.setCookie", p) {
			n++
		}
	}
	return n
}

func (s *Shell) pickPasswords() {
	pickFile("Choose a passwords CSV exported from another browser", "csv", func(path string) {
		later(func() { s.importPasswords(path) })
	})
}

func credentials(logins []importer.Login) []vault.Credential {
	now := time.Now().Unix()
	creds := make([]vault.Credential, 0, len(logins))
	for _, l := range logins {
		creds = append(creds, vault.Credential{Origin: siteOf(l.URL), Username: l.Username, Password: l.Password, Used: now})
	}
	return creds
}

func (s *Shell) importPasswords(path string) {
	logins, err := importer.Passwords(path)
	if err != nil {
		s.notify("Couldn't import passwords: "+err.Error(), "", nil, 15*time.Second)
		return
	}
	creds := credentials(logins)
	n, err := s.vault.Import(creds)
	if err != nil {
		s.notify("Couldn't save passwords: "+err.Error(), "", nil, 15*time.Second)
		return
	}
	msg := fmt.Sprintf("Imported %s. The CSV file still holds them in plain text.", plural(n, "new password"))
	if updated := len(creds) - n; updated > 0 {
		msg = fmt.Sprintf("Imported %s and updated %d. The CSV file still holds them in plain text.", plural(n, "new password"), updated)
	}
	s.notify(msg, "Delete file", func() { _ = os.Remove(path) }, 0)
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	if strings.HasSuffix(word, "entry") {
		return fmt.Sprintf("%d %sentries", n, strings.TrimSuffix(word, "entry"))
	}
	return fmt.Sprintf("%d %ss", n, word)
}
