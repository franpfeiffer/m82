package store

import "testing"

func TestBookmarks(t *testing.T) {
	s := &Store{Dir: t.TempDir()}
	b := s.Bookmarks()
	if on, _ := b.Toggle("https://go.dev/doc", "Documentation"); !on {
		t.Fatal("first toggle should add")
	}
	_, _ = b.Toggle("https://github.com/", "GitHub")
	_, _ = b.Toggle("about:blank", "")
	if got := len(s.Bookmarks().All()); got != 2 {
		t.Fatalf("persisted %d bookmarks, want 2", got)
	}
	if got := b.Search("git", 5); len(got) != 1 || got[0].URL != "https://github.com/" {
		t.Fatalf("Search(git) = %+v", got)
	}
	if got := b.Search("docu", 5); len(got) != 1 {
		t.Fatalf("Search(docu) = %+v", got)
	}
	if got := b.Search("", 1); len(got) != 1 || got[0].URL != "https://github.com/" {
		t.Fatalf("empty search should list newest first, got %+v", got)
	}
	if on, _ := b.Toggle("https://go.dev/doc", ""); on || b.Has("https://go.dev/doc") {
		t.Fatal("second toggle should remove")
	}
}

func TestBookmarkImport(t *testing.T) {
	b := (&Store{Dir: t.TempDir()}).Bookmarks()
	_, _ = b.Toggle("https://a.example/", "A")
	n, err := b.Import([]Bookmark{{URL: "https://a.example/"}, {URL: "https://b.example/"}, {URL: "https://b.example/"}})
	if err != nil || n != 1 {
		t.Fatalf("Import = %d, %v", n, err)
	}
	if all := b.All(); len(all) != 2 || all[1].Title != "https://b.example/" {
		t.Fatalf("All = %+v", all)
	}
}
