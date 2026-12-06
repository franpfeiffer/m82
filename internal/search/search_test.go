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
	}
	for _, c := range cases {
		if got := Resolve(c.in, c.e); got != c.want {
			t.Errorf("Resolve(%q, %s) = %q, want %q", c.in, c.e, got, c.want)
		}
	}
}
