package importer

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func moz(raw []byte, block []byte) []byte {
	b := append([]byte{}, mozMagic...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(raw)))
	return append(b, block...)
}

func TestDecodeMozLZ4(t *testing.T) {
	long := strings.Repeat("z", 20)
	block := []byte{0x35, 'a', 'b', 'c', 3, 0, 0xF0, 5}
	block = append(block, long...)
	want := "abcabcabcabc" + long
	got, err := DecodeMozLZ4(moz([]byte(want), block))
	if err != nil || string(got) != want {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := DecodeMozLZ4([]byte("nope")); err == nil {
		t.Fatal("accepted bad magic")
	}
	if _, err := DecodeMozLZ4(moz([]byte(want), []byte{0x35, 'a', 'b', 'c', 9, 0})); err == nil {
		t.Fatal("accepted offset before start")
	}
}

const zenSession = `{
  "spaces": [{"uuid": "{w1}", "name": "Work"}, {"uuid": "{w2}", "name": "Home"}],
  "folders": [
    {"id": "f1", "name": "Docs", "collapsed": true, "workspaceId": "{w1}"},
    {"id": "f2", "name": "Inner", "parentId": "f1", "workspaceId": "{w1}"},
    {"id": "s1", "splitViewGroup": true, "workspaceId": "{w2}"}
  ],
  "tabs": [
    {"entries": [{"url": "https://mail.example.com/", "title": "Mail"}], "index": 1, "pinned": true, "zenEssential": true},
    {"entries": [{"url": "https://a.example/", "title": "A"}, {"url": "https://b.example/", "title": "B"}], "index": 1, "pinned": true, "zenWorkspace": "{w1}", "groupId": "f1"},
    {"entries": [{"url": "https://c.example/", "title": "C"}], "index": 1, "pinned": true, "zenWorkspace": "{w1}", "groupId": "f2", "zenStaticLabel": "Renamed"},
    {"entries": [{"url": "https://d.example/", "title": "D"}], "index": 1, "zenWorkspace": "{w2}", "groupId": "s1"},
    {"entries": [{"url": "about:newtab"}], "index": 1, "zenWorkspace": "{w2}"},
    {"entries": [{"url": "https://e.example/", "title": "E"}], "index": 9, "zenWorkspace": "{w2}"}
  ]
}`

func TestParseZenSession(t *testing.T) {
	s, err := ParseSession([]byte(zenSession))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Spaces) != 2 || s.Spaces[0].Name != "Work" {
		t.Fatalf("spaces %+v", s.Spaces)
	}
	want := []Tab{
		{URL: "https://mail.example.com/", Title: "Mail", Pinned: true, Essential: true},
		{URL: "https://a.example/", Title: "A", Space: "{w1}", Folder: "f1", Pinned: true},
		{URL: "https://c.example/", Title: "Renamed", Space: "{w1}", Folder: "f1", Pinned: true},
		{URL: "https://d.example/", Title: "D", Space: "{w2}"},
		{URL: "https://e.example/", Title: "E", Space: "{w2}"},
	}
	if len(s.Tabs) != len(want) {
		t.Fatalf("tabs %+v", s.Tabs)
	}
	for i := range want {
		if s.Tabs[i] != want[i] {
			t.Errorf("tab %d = %+v, want %+v", i, s.Tabs[i], want[i])
		}
	}
	if len(s.Folders) != 1 || s.Folders[0] != (Folder{ID: "f1", Name: "Docs", Space: "{w1}", Collapsed: true}) {
		t.Fatalf("folders %+v", s.Folders)
	}
}

func TestParseFirefoxSession(t *testing.T) {
	raw := `{"windows": [{"tabs": [
		{"entries": [{"url": "https://x.example/", "title": "X"}], "index": 1, "pinned": true, "groupId": "g"},
		{"entries": [{"url": "https://y.example/", "title": "Y"}], "index": 1, "groupId": "g"}
	], "groups": [{"id": "g", "name": "Reading"}]}]}`
	s, err := ParseSession([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Spaces) != 0 || len(s.Tabs) != 2 || !s.Tabs[0].Pinned || s.Tabs[1].Folder != "g" || len(s.Folders) != 1 || s.Folders[0].Name != "Reading" {
		t.Fatalf("%+v", s)
	}
}

func TestParseFirefoxCookies(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	raw := `[
		{"name": "sid", "value": "1", "host": ".example.com", "path": "/", "expiry": 1900000000, "secure": 1, "httponly": 1, "samesite": 1, "oa": ""},
		{"name": "sid", "value": "2", "host": ".example.com", "path": "/", "expiry": 1900000000, "secure": 1, "httponly": 1, "samesite": 1, "oa": "^userContextId=2"},
		{"name": "ms", "value": "3", "host": "host.example", "path": "", "expiry": 1900000000000, "secure": 1, "httponly": 0, "samesite": 0, "oa": ""},
		{"name": "old", "value": "4", "host": ".example.com", "path": "/", "expiry": 1000, "secure": 0, "httponly": 0, "samesite": 0, "oa": ""},
		{"name": "part", "value": "5", "host": ".example.com", "path": "/", "expiry": 1900000000, "secure": 1, "httponly": 0, "samesite": 0, "oa": "^partitionKey=%28https%2Cexample.org%29"},
		{"name": "lax", "value": "6", "host": "plain.example", "path": "/", "expiry": 0, "secure": 0, "httponly": 0, "samesite": 0, "oa": ""}
	]`
	got, err := ParseFirefoxCookies([]byte(raw), now)
	if err != nil {
		t.Fatal(err)
	}
	want := []Cookie{
		{Name: "sid", Value: "1", Host: ".example.com", Path: "/", Expires: 1900000000, Secure: true, HTTPOnly: true, SameSite: "Lax"},
		{Name: "ms", Value: "3", Host: "host.example", Path: "/", Expires: 1900000000, Secure: true, SameSite: "None"},
		{Name: "lax", Value: "6", Host: "plain.example", Path: "/"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("cookie %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestParseExtensions(t *testing.T) {
	raw := `{"addons": [
		{"type": "extension", "location": "app-profile", "defaultLocale": {"name": "uBlock Origin"}},
		{"type": "extension", "location": "app-builtin", "defaultLocale": {"name": "Built In"}},
		{"type": "theme", "location": "app-profile", "defaultLocale": {"name": "Dark"}}
	]}`
	got, err := ParseExtensions([]byte(raw))
	if err != nil || len(got) != 1 || got[0] != "uBlock Origin" {
		t.Fatalf("%v %v", got, err)
	}
}

func TestFirefoxProfileAndPlaces(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("sqlite3 not installed")
	}
	root := t.TempDir()
	prof := filepath.Join(root, "Profiles", "abc.Default (release)")
	other := filepath.Join(root, "Profiles", "old")
	for _, d := range []string{prof, other} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	ini := "[Profile1]\nName=old\nIsRelative=1\nPath=Profiles/old\nDefault=1\n\n[Install4F96D1932A9F858E]\nDefault=Profiles/abc.Default (release)\nLocked=1\n"
	if err := os.WriteFile(filepath.Join(root, "profiles.ini"), []byte(ini), 0o644); err != nil {
		t.Fatal(err)
	}
	sql := `CREATE TABLE moz_places (id INTEGER PRIMARY KEY, url TEXT, title TEXT, visit_count INTEGER, last_visit_date INTEGER, hidden INTEGER DEFAULT 0);
CREATE TABLE moz_bookmarks (id INTEGER PRIMARY KEY, type INTEGER, fk INTEGER, parent INTEGER, title TEXT, guid TEXT, dateAdded INTEGER);
INSERT INTO moz_places VALUES (1, 'https://go.dev/', 'Go', 3, 1700000000000000, 0), (2, 'https://tagged.example/', 'T', 1, NULL, 0), (3, 'place:sort=8', NULL, 0, NULL, 0);
INSERT INTO moz_bookmarks VALUES (1, 2, NULL, 0, '', 'root________', 1), (4, 2, NULL, 1, 'tags', 'tags________', 1), (5, 2, NULL, 4, 'mytag', 'tag1', 1), (6, 1, 2, 5, NULL, 'b1', 2), (7, 2, NULL, 1, 'toolbar', 'toolbar_____', 1), (8, 1, 1, 7, 'Go site', 'b2', 3), (9, 1, 3, 7, 'Recent', 'b3', 4);`
	for _, d := range []string{prof, other} {
		if out, err := exec.Command("sqlite3", filepath.Join(d, "places.sqlite"), sql).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	if got := firefoxProfile(root); got != prof {
		t.Fatalf("profile = %q, want install default %q", got, prof)
	}
	src := Source{Name: "Zen", Dir: prof, Kind: Firefox}
	marks, err := src.Bookmarks()
	if err != nil || len(marks) != 1 || marks[0] != (Bookmark{URL: "https://go.dev/", Title: "Go site"}) {
		t.Fatalf("bookmarks %+v %v", marks, err)
	}
	visits, err := src.History()
	if err != nil || len(visits) != 1 || visits[0].URL != "https://go.dev/" || visits[0].Last != 1700000000 || visits[0].Count != 3 {
		t.Fatalf("history %+v %v", visits, err)
	}
	raw := []byte(zenSession)
	block := append([]byte{0xF0}, bytes.Repeat([]byte{255}, (len(raw)-15)/255)...)
	block = append(block, byte((len(raw)-15)%255))
	block = append(block, raw...)
	if err := os.WriteFile(filepath.Join(prof, "zen-sessions.jsonlz4"), moz(raw, block), 0o644); err != nil {
		t.Fatal(err)
	}
	sess, err := src.Session()
	if err != nil || sess == nil || len(sess.Tabs) != 5 {
		t.Fatalf("session %+v %v", sess, err)
	}
}
