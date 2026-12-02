package store

import (
	"sort"
	"strings"
	"time"
)

const historyLimit = 5000

type Visit struct {
	URL   string `json:"url"`
	Title string `json:"title"`
	Count int    `json:"count"`
	Last  int64  `json:"last"`
}

type History struct {
	store  *Store
	visits map[string]*Visit
	dirty  bool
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
		v     *Visit
		score float64
	}
	var hits []scored
	for _, v := range h.visits {
		url, title := strings.ToLower(v.URL), strings.ToLower(v.Title)
		if !strings.Contains(url, q) && !strings.Contains(title, q) {
			continue
		}
		age := float64(now-v.Last) / 86400
		score := float64(v.Count) / (1 + age/7)
		if strings.HasPrefix(strings.TrimPrefix(strings.TrimPrefix(url, "https://"), "www."), q) {
			score *= 4
		}
		hits = append(hits, scored{v, score})
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	if len(hits) > n {
		hits = hits[:n]
	}
	out := make([]Visit, len(hits))
	for i, s := range hits {
		out[i] = *s.v
	}
	return out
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
