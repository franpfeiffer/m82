package store

import (
	"testing"
	"time"
)

func history(visits ...Visit) *History {
	h := &History{visits: map[string]*Visit{}}
	now := time.Now().Unix()
	for i := range visits {
		v := visits[i]
		if v.Last == 0 {
			v.Last = now
		}
		h.visits[v.URL] = &v
	}
	return h
}

func TestComplete(t *testing.T) {
	h := history(
		Visit{URL: "https://www.youtube.com/", Count: 2},
		Visit{URL: "https://www.youtube.com/watch?v=a", Count: 2},
		Visit{URL: "https://www.youtube.com/watch?v=b", Count: 1},
		Visit{URL: "https://yourdictionary.com/word", Count: 3},
		Visit{URL: "https://github.com/franpfeiffer/m82/actions", Count: 5},
	)
	cases := map[string]string{
		"y":                   "youtube.com",
		"YouT":                "youtube.com",
		"youtube.com/w":       "youtube.com/watch?v=a",
		"git":                 "github.com",
		"github.com/franpfei": "github.com/franpfeiffer/m82/actions",
		"youtube video":       "",
		"https://you":         "",
		"zzz":                 "",
		"":                    "",
	}
	for q, want := range cases {
		if got := h.Complete(q); got != want {
			t.Errorf("Complete(%q) = %q, want %q", q, got, want)
		}
	}
}

func TestCompleteRecency(t *testing.T) {
	old := time.Now().Add(-90 * 24 * time.Hour).Unix()
	h := history(
		Visit{URL: "https://reddit.com/", Count: 6, Last: old},
		Visit{URL: "https://react.dev/", Count: 2},
	)
	if got := h.Complete("re"); got != "react.dev" {
		t.Errorf("Complete(re) = %q, want react.dev", got)
	}
}

func TestSearchWordStart(t *testing.T) {
	h := history(
		Visit{URL: "https://github.com/", Title: "GitHub keeps you ahead", Count: 9},
		Visit{URL: "https://www.youtube.com/", Title: "YouTube", Count: 1},
	)
	got := h.Search("y", 5)
	if len(got) != 2 || got[0].URL != "https://www.youtube.com/" {
		t.Fatalf("Search(y) = %+v", got)
	}
	if got := h.Search("yo", 5); len(got) != 2 {
		t.Fatalf("Search(yo) = %d results, want 2", len(got))
	}
	if got := h.Search("ub", 5); len(got) != 0 {
		t.Fatalf("Search(ub) = %d results, want 0", len(got))
	}
	if got := h.Search("ube", 5); len(got) != 1 {
		t.Fatalf("Search(ube) = %d results, want 1", len(got))
	}
}

func TestHistoryReplaceAndCleared(t *testing.T) {
	h := history(Visit{URL: "https://a/", Title: "A", Count: 1, Last: 100}, Visit{URL: "https://b/", Title: "B", Count: 2, Last: 200})
	h.Clear(150)
	if got := h.TakeCleared(); len(got) != 1 || got[0] != "https://b/" || h.TakeCleared() != nil {
		t.Fatalf("cleared = %v", got)
	}
	want := map[string]Visit{"https://a/": {URL: "https://a/", Title: "A", Count: 1, Last: 100}}
	if h.Replace(want) {
		t.Fatal("identical set reported a change")
	}
	want["https://c/"] = Visit{Title: "C", Count: 3, Last: 300}
	if !h.Replace(want) || len(h.All()) != 2 || h.visits["https://c/"].URL != "https://c/" {
		t.Fatalf("All = %+v", h.All())
	}
}
