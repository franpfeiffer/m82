package adblock

import (
	"strings"
	"testing"
)

const list = `[Adblock Plus 2.0]
! comment
||doubleclick.net^
||tracker.example^$third-party
||ads.cdn.example^$script,image
||popup.example^$popup
||site.example^$domain=other.example
||path.example^*/banner/
@@||good.doubleclick.net^
example.com##.ad
`

func TestBlocks(t *testing.T) {
	f := New()
	f.Parse(strings.NewReader(list))
	cases := []struct {
		req, page string
		want      bool
	}{
		{"https://doubleclick.net/x.js", "https://news.example/", true},
		{"https://stats.g.doubleclick.net/collect", "https://news.example/", true},
		{"https://good.doubleclick.net/ok", "https://news.example/", false},
		{"https://cdn.tracker.example/t.js", "https://news.example/", true},
		{"https://cdn.tracker.example/t.js", "https://www.tracker.example/", false},
		{"https://ads.cdn.example/a.png", "https://news.example/", true},
		{"https://popup.example/", "https://news.example/", false},
		{"https://site.example/", "https://news.example/", false},
		{"https://path.example/banner/x", "https://news.example/", false},
		{"https://notdoubleclick.net/", "https://news.example/", false},
		{"data:text/plain,hi", "https://news.example/", false},
	}
	for _, c := range cases {
		if got := f.Blocks(c.req, c.page); got != c.want {
			t.Errorf("Blocks(%q, %q) = %v, want %v", c.req, c.page, got, c.want)
		}
	}
}

func TestSite(t *testing.T) {
	cases := map[string]string{
		"a.b.example.com":   "example.com",
		"example.com":       "example.com",
		"www.bbc.co.uk":     "bbc.co.uk",
		"www.clarin.com.ar": "clarin.com.ar",
		"localhost":         "localhost",
	}
	for in, want := range cases {
		if got := Site(in); got != want {
			t.Errorf("Site(%q) = %q, want %q", in, got, want)
		}
	}
}
