package store

import (
	"sort"
	"strings"
	"time"
)

type Bookmark struct {
	URL   string `json:"url"`
	Title string `json:"title"`
	Added int64  `json:"added"`
}

type Bookmarks struct {
	store *Store
	list  []Bookmark
}

func (s *Store) Bookmarks() *Bookmarks {
	b := &Bookmarks{store: s}
	s.read("bookmarks.json", &b.list)
	return b
}

func (b *Bookmarks) Has(url string) bool {
	return b.index(url) >= 0
}

func (b *Bookmarks) Toggle(url, title string) (bool, error) {
	if i := b.index(url); i >= 0 {
		b.list = append(b.list[:i], b.list[i+1:]...)
		return false, b.save()
	}
	if url == "" || strings.HasPrefix(url, "data:") || strings.HasPrefix(url, "about:") {
		return false, nil
	}
	b.list = append([]Bookmark{{URL: url, Title: title, Added: time.Now().Unix()}}, b.list...)
	return true, b.save()
}

func (b *Bookmarks) Import(list []Bookmark) (int, error) {
	added := 0
	now := time.Now().Unix()
	for _, x := range list {
		if x.URL == "" || b.index(x.URL) >= 0 {
			continue
		}
		if x.Title == "" {
			x.Title = x.URL
		}
		x.Added = now
		b.list = append(b.list, x)
		added++
	}
	if added == 0 {
		return 0, nil
	}
	return added, b.save()
}

func (b *Bookmarks) Title(url, title string) {
	if i := b.index(url); i >= 0 && title != "" && b.list[i].Title == b.list[i].URL {
		b.list[i].Title = title
		_ = b.save()
	}
}

func (b *Bookmarks) All() []Bookmark {
	return append([]Bookmark(nil), b.list...)
}

func (b *Bookmarks) Search(q string, n int) []Bookmark {
	q = strings.ToLower(strings.TrimSpace(q))
	var prefix, rest []Bookmark
	for _, x := range b.list {
		url := bare(x.URL)
		switch {
		case q == "":
			rest = append(rest, x)
		case strings.HasPrefix(url, q):
			prefix = append(prefix, x)
		case matches(url, q) || matches(strings.ToLower(x.Title), q):
			rest = append(rest, x)
		}
	}
	out := append(prefix, rest...)
	if len(out) > n {
		out = out[:n]
	}
	return out
}

func (b *Bookmarks) Replace(want map[string]string) bool {
	changed := false
	kept := b.list[:0]
	have := map[string]bool{}
	for _, x := range b.list {
		title, ok := want[x.URL]
		if !ok {
			changed = true
			continue
		}
		if x.Title != title {
			x.Title = title
			changed = true
		}
		have[x.URL] = true
		kept = append(kept, x)
	}
	b.list = kept
	now := time.Now().Unix()
	var added []Bookmark
	for url, title := range want {
		if !have[url] {
			added = append(added, Bookmark{URL: url, Title: title, Added: now})
		}
	}
	if len(added) > 0 {
		sort.Slice(added, func(i, j int) bool { return added[i].URL < added[j].URL })
		b.list = append(added, b.list...)
		changed = true
	}
	if changed {
		_ = b.save()
	}
	return changed
}

func (b *Bookmarks) index(url string) int {
	for i, x := range b.list {
		if x.URL == url {
			return i
		}
	}
	return -1
}

func (b *Bookmarks) save() error {
	return b.store.write("bookmarks.json", b.list)
}
