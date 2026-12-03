package adblock

import (
	"bufio"
	"io"
	"net/url"
	"strings"
)

const (
	anyParty uint8 = 1 << iota
	thirdParty
)

type Filter struct {
	block map[string]uint8
	allow map[string]bool
}

func New() *Filter {
	return &Filter{block: map[string]uint8{}, allow: map[string]bool{}}
}

func (f *Filter) Len() int {
	return len(f.block)
}

func (f *Filter) Parse(r io.Reader) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		f.add(strings.TrimSpace(sc.Text()))
	}
}

func (f *Filter) add(line string) {
	exception := strings.HasPrefix(line, "@@")
	line = strings.TrimPrefix(line, "@@")
	if !strings.HasPrefix(line, "||") {
		return
	}
	rule, opts, _ := strings.Cut(line[2:], "$")
	host, ok := strings.CutSuffix(rule, "^")
	if !ok || host == "" || strings.ContainsAny(host, "/*^|:") || !strings.Contains(host, ".") {
		return
	}
	party := anyParty
	for _, o := range strings.Split(opts, ",") {
		switch o = strings.TrimSpace(o); {
		case o == "", o == "important", o == "all", knownType(strings.TrimPrefix(o, "~")):
		case o == "third-party" || o == "3p":
			party = thirdParty
		case exception && (o == "document" || o == "elemhide" || o == "generichide"):
		default:
			return
		}
	}
	host = strings.ToLower(host)
	if exception {
		f.allow[host] = true
		return
	}
	f.block[host] |= party
}

func knownType(o string) bool {
	switch o {
	case "script", "image", "stylesheet", "xmlhttprequest", "subdocument", "media", "font", "ping", "other", "object", "websocket", "fetch", "xhr", "css", "frame":
		return true
	}
	return false
}

func (f *Filter) Blocks(request, page string) bool {
	host := hostOf(request)
	if host == "" {
		return false
	}
	var rule uint8
	for d := host; d != ""; d = parent(d) {
		if f.allow[d] {
			return false
		}
		rule |= f.block[d]
	}
	if rule == 0 {
		return false
	}
	if rule&anyParty != 0 {
		return true
	}
	return Site(host) != Site(hostOf(page))
}

func hostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "ws" && u.Scheme != "wss" {
		return ""
	}
	return strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
}

func parent(host string) string {
	_, rest, ok := strings.Cut(host, ".")
	if !ok || !strings.Contains(rest, ".") {
		return ""
	}
	return rest
}

var secondLevel = map[string]bool{"co": true, "com": true, "net": true, "org": true, "gov": true, "edu": true, "ac": true, "gob": true, "or": true, "ne": true, "go": true}

func Site(host string) string {
	labels := strings.Split(host, ".")
	n := len(labels)
	if n <= 2 {
		return host
	}
	if len(labels[n-1]) == 2 && secondLevel[labels[n-2]] {
		return strings.Join(labels[n-3:], ".")
	}
	return strings.Join(labels[n-2:], ".")
}
