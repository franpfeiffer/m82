package store

import (
	"sort"
	"strings"
	"time"
	"unicode"
)

const historyLimit = 5000

type Visit struct {
	URL   string `json:"url"`
	Title string `json:"title"`
	Count int    `json:"count"`
	Last  int64  `json:"last"`
}

type History struct {
	store   *Store
	visits  map[string]*Visit
	dirty   bool
	cleared []string
}

func (s *Store) History() *History {
	var list []*Visit
	s.read("history.json", &list)
	h := &History{store: s, visits: make(map[string]*Visit, len(list))}
	for _, v := range list {
		if v.URL != "" {
			h.visits[v.URL] = v
		}
	}
	return h
}

func (h *History) Add(url, title string) {
	if url == "" || strings.HasPrefix(url, "data:") || strings.HasPrefix(url, "about:") {
		return
	}
	v := h.visits[url]
	if v == nil {
		v = &Visit{URL: url}
		h.visits[url] = v
	}
	if title != "" {
		v.Title = title
	}
	v.Count++
	v.Last = time.Now().Unix()
	h.dirty = true
}

func (h *History) Import(list []Visit) int {
	added := 0
	for _, x := range list {
		if x.URL == "" {
			continue
		}
		v := h.visits[x.URL]
		if v == nil {
			v = &Visit{URL: x.URL}
			h.visits[x.URL] = v
			added++
		}
		if v.Title == "" {
			v.Title = x.Title
		}
		v.Count = max(v.Count, x.Count)
		v.Last = max(v.Last, x.Last)
		h.dirty = true
	}
	return added
}

func (h *History) Title(url, title string) {
	if v := h.visits[url]; v != nil && title != "" && v.Title != title {
		v.Title = title
		h.dirty = true
	}
}

func (h *History) Search(q string, n int) []Visit {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return nil
	}
	now := time.Now().Unix()
	type scored struct {
		v      *Visit
		prefix bool
		score  float64
	}
	var hits []scored
	for _, v := range h.visits {
		url := bare(v.URL)
		if !matches(url, q) && !matches(strings.ToLower(v.Title), q) {
			continue
		}
		age := float64(now-v.Last) / 86400
		hits = append(hits, scored{v, strings.HasPrefix(url, q), float64(v.Count) / (1 + age/7)})
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].prefix != hits[j].prefix {
			return hits[i].prefix
		}
		return hits[i].score > hits[j].score
	})
	if len(hits) > n {
		hits = hits[:n]
	}
	out := make([]Visit, len(hits))
	for i, s := range hits {
		out[i] = *s.v
	}
	return out
}

func (h *History) Complete(q string) string {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" || strings.ContainsAny(q, " ") || strings.Contains(q, "://") {
		return ""
	}
	now := time.Now().Unix()
	weight := map[string]float64{}
	for _, v := range h.visits {
		rest := bare(v.URL)
		if !strings.HasPrefix(rest, q) {
			continue
		}
		host, _, _ := strings.Cut(rest, "/")
		cand := host
		if len(q) > len(host) {
			cand = strings.TrimSuffix(rest, "/")
		}
		age := float64(now-v.Last) / 86400
		weight[cand] += float64(v.Count) / (1 + age/7)
	}
	best, top := "", 0.0
	for cand, w := range weight {
		if w > top || w == top && len(cand) < len(best) {
			best, top = cand, w
		}
	}
	return best
}

func (h *History) Clear(since int64) []string {
	seen := map[string]bool{}
	var origins []string
	for url, v := range h.visits {
		if v.Last < since {
			continue
		}
		if o := origin(url); o != "" && !seen[o] {
			seen[o] = true
			origins = append(origins, o)
		}
		delete(h.visits, url)
		h.cleared = append(h.cleared, url)
		h.dirty = true
	}
	return origins
}

func (h *History) TakeCleared() []string {
	out := h.cleared
	h.cleared = nil
	return out
}

func (h *History) All() []Visit {
	out := make([]Visit, 0, len(h.visits))
	for _, v := range h.visits {
		out = append(out, *v)
	}
	return out
}

func (h *History) Replace(want map[string]Visit) bool {
	changed := false
	for url := range h.visits {
		if _, ok := want[url]; !ok {
			delete(h.visits, url)
			changed = true
		}
	}
	for url, w := range want {
		if v := h.visits[url]; v == nil || *v != w {
			w.URL = url
			h.visits[url] = &w
			changed = true
		}
	}
	if changed {
		h.dirty = true
	}
	return changed
}

func origin(raw string) string {
	scheme, rest, ok := strings.Cut(raw, "://")
	if !ok || scheme != "http" && scheme != "https" {
		return ""
	}
	host, _, _ := strings.Cut(rest, "/")
	host, _, _ = strings.Cut(host, "?")
	host, _, _ = strings.Cut(host, "#")
	return scheme + "://" + host
}

func matches(s, q string) bool {
	if len(q) >= 3 {
		return strings.Contains(s, q)
	}
	for i := 0; ; {
		j := strings.Index(s[i:], q)
		if j < 0 {
			return false
		}
		i += j
		if i == 0 || !unicode.IsLetter(rune(s[i-1])) && !unicode.IsDigit(rune(s[i-1])) {
			return true
		}
		i++
	}
}

func bare(url string) string {
	rest := strings.ToLower(url)
	for _, p := range []string{"https://", "http://", "www."} {
		rest = strings.TrimPrefix(rest, p)
	}
	return rest
}

func (h *History) Flush() error {
	if !h.dirty {
		return nil
	}
	list := make([]*Visit, 0, len(h.visits))
	for _, v := range h.visits {
		list = append(list, v)
	}
	if len(list) > historyLimit {
		sort.Slice(list, func(i, j int) bool { return list[i].Last > list[j].Last })
		for _, v := range list[historyLimit:] {
			delete(h.visits, v.URL)
		}
		list = list[:historyLimit]
	}
	h.dirty = false
	return h.store.write("history.json", list)
}
