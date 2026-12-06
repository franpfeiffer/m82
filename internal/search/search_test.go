package search

import "testing"

func TestResolve(t *testing.T) {
	cases := []struct {
		in   string
		e    Engine
		want string
	}{
		{"", Google, "https://www.google.com/"},
		{"", DuckDuckGo, "https://duckduckgo.com/"},
		{"golang", Google, "https://www.google.com/search?q=golang"},
		{"go generics", DuckDuckGo, "https://duckduckgo.com/?q=go+generics"},
		{"github.com", Google, "https://github.com"},
		{"github.com/golang/go?tab=issues", Google, "https://github.com/golang/go?tab=issues"},
		{"https://example.org/a b", Google, "https://www.google.com/search?q=https%3A%2F%2Fexample.org%2Fa+b"},
		{"http://example.org", Google, "http://example.org"},
		{"me@example.com", Google, "https://www.google.com/search?q=me%40example.com"},
		{"dev.local:5173", Google, "http://dev.local:5173"},
		{"myapp.test", Google, "http://myapp.test"},
		{"github.com/@user", Google, "https://github.com/@user"},
		{"localhost:3000", Google, "http://localhost:3000"},
		{"127.0.0.1:8080/x", Google, "http://127.0.0.1:8080/x"},
		{"about:blank", Google, "about:blank"},
		{"chrome://version", Google, "chrome://version"},
		{"1.5", Google, "https://www.google.com/search?q=1.5"},
		{"node.js", Google, "https://node.js"},
		{"what is 2+2", DuckDuckGo, "https://duckduckgo.com/?q=what+is+2%2B2"},
		{"yt cats", Google, "https://www.youtube.com/results?search_query=cats"},
		{"YT cats", DuckDuckGo, "https://www.youtube.com/results?search_query=cats"},
		{"gh m82", Google, "https://github.com/search?q=m82"},
		{"w go language", Google, "https://en.wikipedia.org/w/index.php?search=go+language"},
		{"rd golang", Google, "https://www.reddit.com/search/?q=golang"},
		{"r tutorial", Google, "https://www.google.com/search?q=r+tutorial"},
		{"maps buenos aires", Google, "https://www.google.com/maps/search/buenos%20aires"},
		{"g x", DuckDuckGo, "https://www.google.com/search?q=x"},
		{"ddg x", Google, "https://duckduckgo.com/?q=x"},
		{"npm left-pad", Google, "https://www.npmjs.com/search?q=left-pad"},
		{"pkg errgroup", Google, "https://pkg.go.dev/search?q=errgroup"},
		{"amz usb c cable", Google, "https://www.amazon.com/s?k=usb+c+cable"},
		{"  yt   a&b  ", Google, "https://www.youtube.com/results?search_query=a%26b"},
		{"yt", Google, "https://www.google.com/search?q=yt"},
		{"yt ", Google, "https://www.google.com/search?q=yt"},
		{"gh", DuckDuckGo, "https://duckduckgo.com/?q=gh"},
		{"go generics", Google, "https://www.google.com/search?q=go+generics"},
		{"ytx cats", Google, "https://www.google.com/search?q=ytx+cats"},
		{"maps.google.com", Google, "https://maps.google.com"},
		{"youtube cats", Google, "https://www.google.com/search?q=youtube+cats"},
	}
	for _, c := range cases {
		if got := Resolve(c.in, c.e); got != c.want {
			t.Errorf("Resolve(%q, %s) = %q, want %q", c.in, c.e, got, c.want)
		}
	}
}

func TestShortcut(t *testing.T) {
	if name, u, ok := Shortcut("Yt cats"); !ok || name != "YouTube" || u != "https://www.youtube.com/results?search_query=cats" {
		t.Errorf("Shortcut = %q %q %v", name, u, ok)
	}
	for _, in := range []string{"", "yt", "yt  ", "cats", "go generics", "github.com"} {
		if _, _, ok := Shortcut(in); ok {
			t.Errorf("Shortcut(%q) ok", in)
		}
	}
}
