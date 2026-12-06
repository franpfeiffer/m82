package importer

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const historyLimit = 5000

type Kind int

const (
	Chromium Kind = iota
	Safari
	Firefox
)

type Source struct {
	Name    string
	Dir     string
	Kind    Kind
	Keyring string
}

type Bookmark struct {
	URL   string
	Title string
}

type Visit struct {
	URL   string
	Title string
	Count int
	Last  int64
}

type Login struct {
	URL      string
	Username string
	Password string
}

var ErrNoSQLite = errors.New("sqlite3 is not installed")

func Sources() []Source {
	var out []Source
	for _, c := range candidates() {
		if exists(filepath.Join(c.Dir, "Bookmarks")) || exists(filepath.Join(c.Dir, "History")) || exists(filepath.Join(c.Dir, "History.db")) {
			out = append(out, c)
		}
	}
	seen := map[string]bool{}
	for _, r := range firefoxRoots() {
		if p := firefoxProfile(r.Dir); p != "" && !seen[r.Name] {
			seen[r.Name] = true
			out = append(out, Source{Name: r.Name, Dir: p, Kind: Firefox})
		}
	}
	return out
}

func candidates() []Source {
	home, _ := os.UserHomeDir()
	chromium := func(name string, parts ...string) Source {
		keyring := name
		switch {
		case name == "Edge" && runtime.GOOS == "darwin":
			keyring = "Microsoft Edge"
		case name == "Edge" && runtime.GOOS == "linux":
			keyring = "Chromium"
		case name == "Vivaldi" && runtime.GOOS == "linux":
			keyring = "Chrome"
		}
		return Source{Name: name, Dir: filepath.Join(parts...), Kind: Chromium, Keyring: keyring}
	}
	switch runtime.GOOS {
	case "darwin":
		base := filepath.Join(home, "Library", "Application Support")
		return []Source{
			chromium("Chrome", base, "Google", "Chrome", "Default"),
			chromium("Arc", base, "Arc", "User Data", "Default"),
			chromium("Brave", base, "BraveSoftware", "Brave-Browser", "Default"),
			chromium("Edge", base, "Microsoft Edge", "Default"),
			chromium("Vivaldi", base, "Vivaldi", "Default"),
			chromium("Chromium", base, "Chromium", "Default"),
			{Name: "Safari", Dir: filepath.Join(home, "Library", "Safari"), Kind: Safari},
		}
	case "windows":
		base := os.Getenv("LOCALAPPDATA")
		return []Source{
			chromium("Chrome", base, "Google", "Chrome", "User Data", "Default"),
			chromium("Brave", base, "BraveSoftware", "Brave-Browser", "User Data", "Default"),
			chromium("Edge", base, "Microsoft", "Edge", "User Data", "Default"),
			chromium("Vivaldi", base, "Vivaldi", "User Data", "Default"),
			chromium("Chromium", base, "Chromium", "User Data", "Default"),
		}
	}
	base := filepath.Join(home, ".config")
	return []Source{
		chromium("Chrome", base, "google-chrome", "Default"),
		chromium("Brave", base, "BraveSoftware", "Brave-Browser", "Default"),
		chromium("Edge", base, "microsoft-edge", "Default"),
		chromium("Vivaldi", base, "vivaldi", "Default"),
		chromium("Chromium", base, "chromium", "Default"),
	}
}

func (s Source) Bookmarks() ([]Bookmark, error) {
	switch s.Kind {
	case Safari:
		return safariBookmarks(filepath.Join(s.Dir, "Bookmarks.plist"))
	case Firefox:
		return firefoxBookmarks(s.Dir)
	}
	b, err := os.ReadFile(filepath.Join(s.Dir, "Bookmarks"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return ParseChromiumBookmarks(b)
}

func (s Source) History() ([]Visit, error) {
	switch s.Kind {
	case Safari:
		return query(filepath.Join(s.Dir, "History.db"), safariHistorySQL, 978307200, 1)
	case Firefox:
		return query(filepath.Join(s.Dir, "places.sqlite"), firefoxHistorySQL, 0, 1_000_000)
	}
	return query(filepath.Join(s.Dir, "History"), chromiumHistorySQL, -11644473600, 1_000_000)
}

type chromiumNode struct {
	Type     string         `json:"type"`
	Name     string         `json:"name"`
	URL      string         `json:"url"`
	Children []chromiumNode `json:"children"`
}

func ParseChromiumBookmarks(b []byte) ([]Bookmark, error) {
	var file struct {
		Roots map[string]json.RawMessage `json:"roots"`
	}
	if err := json.Unmarshal(b, &file); err != nil {
		return nil, err
	}
	var out []Bookmark
	var walk func(chromiumNode)
	walk = func(n chromiumNode) {
		if n.Type == "url" && web(n.URL) {
			out = append(out, Bookmark{URL: n.URL, Title: n.Name})
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	for _, name := range []string{"bookmark_bar", "other", "synced"} {
		var root chromiumNode
		if raw, ok := file.Roots[name]; ok && json.Unmarshal(raw, &root) == nil {
			walk(root)
		}
	}
	return out, nil
}

type safariNode struct {
	Type     string            `json:"WebBookmarkType"`
	URL      string            `json:"URLString"`
	Title    string            `json:"Title"`
	URIDict  map[string]string `json:"URIDictionary"`
	Children []safariNode      `json:"Children"`
}

func safariBookmarks(path string) ([]Bookmark, error) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	out, err := exec.Command("plutil", "-convert", "json", "-o", "-", path).Output()
	if err != nil {
		return nil, access(path, err)
	}
	return ParseSafariBookmarks(out)
}

func ParseSafariBookmarks(b []byte) ([]Bookmark, error) {
	var root safariNode
	if err := json.Unmarshal(b, &root); err != nil {
		return nil, err
	}
	var out []Bookmark
	var walk func(safariNode)
	walk = func(n safariNode) {
		if n.Type == "WebBookmarkTypeLeaf" && web(n.URL) {
			title := n.URIDict["title"]
			if title == "" {
				title = n.Title
			}
			out = append(out, Bookmark{URL: n.URL, Title: title})
		}
		if n.Title == "com.apple.ReadingList" {
			return
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(root)
	return out, nil
}

const chromiumHistorySQL = "SELECT url AS url, title AS title, visit_count AS count, last_visit_time AS last FROM urls WHERE hidden = 0 ORDER BY last_visit_time DESC LIMIT %d"

const safariHistorySQL = "SELECT i.url AS url, COALESCE((SELECT v2.title FROM history_visits v2 WHERE v2.history_item = i.id ORDER BY v2.visit_time DESC LIMIT 1), '') AS title, i.visit_count AS count, MAX(v.visit_time) AS last FROM history_items i JOIN history_visits v ON v.history_item = i.id GROUP BY i.id ORDER BY last DESC LIMIT %d"

func query(path, sql string, offset int64, scale float64) ([]Visit, error) {
	out, err := sqliteJSON(path, fmt.Sprintf(sql, historyLimit))
	if err != nil || out == nil {
		return nil, err
	}
	return ParseHistoryRows(out, offset, scale)
}

func sqliteJSON(path, sql string) ([]byte, error) {
	if !exists(path) {
		return nil, nil
	}
	bin, err := exec.LookPath("sqlite3")
	if err != nil {
		return nil, ErrNoSQLite
	}
	dir, err := os.MkdirTemp("", "m82-import-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	copyPath := filepath.Join(dir, "data.db")
	for _, suffix := range []string{"", "-wal", "-shm"} {
		if err := copyFile(path+suffix, copyPath+suffix); err != nil && suffix == "" {
			return nil, access(path, err)
		}
	}
	cmd := exec.Command(bin, "-json", copyPath, sql)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("reading %s: %s", filepath.Base(path), strings.TrimSpace(stderr.String()))
	}
	if len(bytes.TrimSpace(out)) == 0 {
		return []byte("[]"), nil
	}
	return out, nil
}

func ParseHistoryRows(b []byte, offset int64, scale float64) ([]Visit, error) {
	if len(bytes.TrimSpace(b)) == 0 {
		return nil, nil
	}
	var rows []struct {
		URL   string  `json:"url"`
		Title string  `json:"title"`
		Count int     `json:"count"`
		Last  float64 `json:"last"`
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, err
	}
	out := make([]Visit, 0, len(rows))
	for _, r := range rows {
		if web(r.URL) {
			out = append(out, Visit{URL: r.URL, Title: r.Title, Count: max(r.Count, 1), Last: int64(r.Last/scale) + offset})
		}
	}
	return out, nil
}

func Passwords(path string) ([]Login, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParsePasswords(f)
}

func ParsePasswords(r io.Reader) ([]Login, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	header, err := cr.Read()
	if err != nil {
		return nil, err
	}
	col := map[string]int{}
	for i, h := range header {
		col[strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")))] = i
	}
	ui, uok := col["url"]
	ni, nok := col["username"]
	pi, pok := col["password"]
	if !uok || !nok || !pok {
		return nil, errors.New("not a password export: expected url, username and password columns")
	}
	var out []Login
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(rec) <= max(ui, ni, pi) {
			continue
		}
		if web(rec[ui]) && rec[pi] != "" {
			out = append(out, Login{URL: rec[ui], Username: rec[ni], Password: rec[pi]})
		}
	}
	return out, nil
}

func web(u string) bool {
	return strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://")
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return err
}

func access(path string, err error) error {
	if runtime.GOOS == "darwin" && strings.Contains(path, "/Library/Safari") {
		return errors.New("m82 needs Full Disk Access to read Safari data (System Settings → Privacy & Security → Full Disk Access)")
	}
	return err
}
