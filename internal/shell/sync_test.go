package shell

import (
	"slices"
	"testing"

	"m82/internal/store"
	"m82/internal/syncer"
	"m82/internal/vault"
)

func syncShell(t *testing.T, name string) *Shell {
	st := &store.Store{Dir: t.TempDir(), MockKeychain: true}
	s := &Shell{store: st, settings: store.Settings{Engine: "duckduckgo", SyncDevice: name}, history: st.History(), perms: st.Permissions(), marks: st.Bookmarks(), lastActive: map[int]*Tab{}}
	s.vault = vault.Open(st.Dir, vault.SystemKey(st.Dir, true))
	s.spaces = []store.Workspace{{ID: 1, Name: "Home"}}
	s.space, s.lastNormal = 1, 1
	s.sync = &syncSession{name: name, records: syncer.Records{}}
	return s
}

func (s *Shell) folderTab(url string, folder int) *Tab {
	tab := s.newTab(url, url, false)
	tab.Folder = folder
	s.tabs = append(s.tabs, tab)
	return tab
}

func round(now int64, s *Shell, others ...*Shell) {
	ss := s.sync
	local, deletable := s.syncSnapshot(ss)
	ss.records.Update(local, deletable, now, s.settings.SyncDevice)
	for _, o := range others {
		ss.records.Merge(o.sync.records)
	}
	s.syncApply(ss)
	s.pruneFolders()
}

func folderURLs(s *Shell, name string) []string {
	i := slices.IndexFunc(s.folders, func(f store.Folder) bool { return f.Name == name })
	if i < 0 {
		return nil
	}
	var out []string
	for _, t := range s.tabs {
		if t.Folder == s.folders[i].ID {
			out = append(out, t.URL)
		}
	}
	slices.Sort(out)
	return out
}

func TestSyncFoldersAndPermissions(t *testing.T) {
	a, b := syncShell(t, "a"), syncShell(t, "b")
	a.folders = []store.Folder{{ID: 1, Name: "Work", Space: 1}}
	a.folderTab("https://a.example/", 1)
	a.folderTab("https://b.example/", 1)
	b.folders = []store.Folder{{ID: 7, Name: "Work", Space: 1}}
	b.folderTab("https://c.example/", 7)
	_ = a.perms.Set("https://cam.example", []string{"camera"}, true)
	a.settings.Accent = "#336699"

	round(5, a)
	round(1, b, a)
	round(10, a, b)
	want := []string{"https://a.example/", "https://b.example/", "https://c.example/"}
	if got := folderURLs(a, "Work"); !slices.Equal(got, want) {
		t.Fatalf("a folder: %v", got)
	}
	if got := folderURLs(b, "Work"); !slices.Equal(got, want) {
		t.Fatalf("b folder: %v", got)
	}
	if allow, known := b.perms.Decide("https://cam.example", []string{"camera"}); !allow || !known {
		t.Fatal("permission didn't sync")
	}
	if b.settings.Accent != "#336699" {
		t.Fatalf("accent: %q", b.settings.Accent)
	}

	for _, tab := range a.tabs {
		if tab.URL == "https://a.example/" {
			tab.URL = "https://a.example/next"
		}
	}
	round(15, a, b)
	round(16, b, a)
	round(17, a, b)
	want = []string{"https://a.example/next", "https://b.example/", "https://c.example/"}
	if got := folderURLs(b, "Work"); !slices.Equal(got, want) {
		t.Fatalf("navigation didn't follow: %v", got)
	}
	if got := folderURLs(a, "Work"); !slices.Equal(got, want) {
		t.Fatalf("navigation bounced back: %v", got)
	}

	for _, tab := range slices.Clone(a.tabs) {
		if tab.URL == "https://b.example/" {
			a.close(tab)
		}
	}
	round(20, a, b)
	round(21, b, a)
	if got := folderURLs(b, "Work"); !slices.Equal(got, []string{"https://a.example/next", "https://c.example/"}) {
		t.Fatalf("closed tab stayed: %v", got)
	}

	a.closeFolder(a.folders[0].ID)
	a.pruneFolders()
	round(30, a, b)
	round(31, b, a)
	if len(b.folders) != 0 || len(b.tabs) != 0 {
		t.Fatalf("closed folder stayed: %v %d", b.folders, len(b.tabs))
	}
}

func TestSyncFolderDuplicatesAndBlankTabs(t *testing.T) {
	a, b := syncShell(t, "a"), syncShell(t, "b")
	a.folders = []store.Folder{{ID: 1, Name: "Work", Space: 1}}
	a.folderTab("https://same.example/", 1)
	b.folders = []store.Folder{{ID: 1, Name: "Work", Space: 1}}
	b.folderTab("https://same.example/", 1)
	round(5, a)
	round(1, b, a)
	round(10, a, b)
	round(11, b, a)
	if got := folderURLs(a, "Work"); len(got) != 1 {
		t.Fatalf("a duplicated: %v", got)
	}
	if got := folderURLs(b, "Work"); len(got) != 1 {
		t.Fatalf("b duplicated: %v", got)
	}

	a.tabs[0].URL = "about:blank"
	round(20, a, b)
	round(21, b, a)
	if len(folderURLs(a, "Work")) != 1 || len(folderURLs(b, "Work")) != 1 {
		t.Fatalf("blank tab closed: a %v b %v", folderURLs(a, "Work"), folderURLs(b, "Work"))
	}
}
