package shell

import "testing"

func TestNewer(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"0.3.0", "0.2.0", true},
		{"0.2.0", "0.2.0", false},
		{"0.2.1", "0.2.0", true},
		{"0.10.0", "0.9.9", true},
		{"0.2.0", "0.10.0", false},
		{"1.0.0", "0.99.99", true},
		{"0.3.0", "0.0.0-dev", true},
		{"garbage", "0.2.0", false},
	}
	for _, c := range cases {
		if got := newer(c.a, c.b); got != c.want {
			t.Errorf("newer(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
