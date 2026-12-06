package search

import (
	"net"
	"net/url"
	"strings"
)

type Engine string

const (
	Google     Engine = "google"
	DuckDuckGo Engine = "duckduckgo"
)

func (e Engine) Valid() bool {
	return e == Google || e == DuckDuckGo
}

func (e Engine) Query(q string) string {
	v := url.QueryEscape(q)
	if e == DuckDuckGo {
		return "https://duckduckgo.com/?q=" + v
	}
	return "https://www.google.com/search?q=" + v
}

func (e Engine) Name() string {
	if e == DuckDuckGo {
		return "DuckDuckGo"
	}
	return "Google"
}

func (e Engine) Home() string {
	if e == DuckDuckGo {
		return "https://duckduckgo.com/"
	}
	return "https://www.google.com/"
}

var shortcuts = map[string]struct{ name, url string }{
	"g":    {"Google", "https://www.google.com/search?q="},
	"ddg":  {"DuckDuckGo", "https://duckduckgo.com/?q="},
	"yt":   {"YouTube", "https://www.youtube.com/results?search_query="},
	"gh":   {"GitHub", "https://github.com/search?q="},
	"w":    {"Wikipedia", "https://en.wikipedia.org/w/index.php?search="},
	"rd":   {"Reddit", "https://www.reddit.com/search/?q="},
	"maps": {"Google Maps", "https://www.google.com/maps/search/"},
	"npm":  {"npm", "https://www.npmjs.com/search?q="},
	"pkg":  {"Go Packages", "https://pkg.go.dev/search?q="},
	"amz":  {"Amazon", "https://www.amazon.com/s?k="},
}

func Shortcut(input string) (string, string, bool) {
	s := strings.TrimSpace(input)
	i := strings.IndexAny(s, " \t")
	if i < 0 {
		return "", "", false
	}
	sc, ok := shortcuts[strings.ToLower(s[:i])]
	q := strings.TrimSpace(s[i+1:])
	if !ok || q == "" {
		return "", "", false
	}
	if sc.name == "Google Maps" {
		return sc.name, sc.url + url.PathEscape(q), true
	}
	return sc.name, sc.url + url.QueryEscape(q), true
}

func Resolve(input string, e Engine) string {
	s := strings.TrimSpace(input)
	if s == "" {
		return e.Home()
	}
	if _, u, ok := Shortcut(s); ok {
		return u
	}
	if strings.ContainsAny(s, " \t\n") {
		return e.Query(s)
	}
	if at := strings.IndexByte(s, '@'); at >= 0 && !strings.Contains(s[:at], "/") && !strings.Contains(s, "://") {
		return e.Query(s)
	}
	if u, err := url.Parse(s); err == nil && u.Scheme != "" && u.Opaque == "" && u.Host != "" {
		return s
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "about:") || strings.HasPrefix(lower, "chrome://") || strings.HasPrefix(lower, "file://") {
		return s
	}
	host := s
	if i := strings.IndexAny(host, "/?#"); i >= 0 {
		host = host[:i]
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if host == "localhost" || net.ParseIP(strings.Trim(host, "[]")) != nil || localTLD(host) {
		return "http://" + s
	}
	if i := strings.LastIndexByte(host, '.'); i > 0 && i < len(host)-1 && isTLD(host[i+1:]) {
		return "https://" + s
	}
	return e.Query(s)
}

func localTLD(host string) bool {
	i := strings.LastIndexByte(host, '.')
	if i < 0 {
		return false
	}
	switch strings.ToLower(host[i+1:]) {
	case "local", "test", "localhost", "internal", "lan", "home":
		return true
	}
	return false
}

func isTLD(s string) bool {
	if len(s) < 2 {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '-' || r >= 0x80) {
			return false
		}
	}
	return true
}
