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

func Resolve(input string, e Engine) string {
	s := strings.TrimSpace(input)
	if s == "" {
		return e.Home()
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
