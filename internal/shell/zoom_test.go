package shell

import "testing"

func TestNextZoom(t *testing.T) {
	cases := []struct{ pct, dir, want int }{
		{100, 1, 110}, {100, -1, 90}, {125, -1, 110}, {125, 1, 150},
		{117, 1, 125}, {117, -1, 110}, {500, 1, 500}, {25, -1, 25}, {175, 0, 100},
	}
	for _, c := range cases {
		if got := zoomPct(nextZoom(c.pct, c.dir)); got != c.want {
			t.Errorf("nextZoom(%d, %d) = %d%%, want %d%%", c.pct, c.dir, got, c.want)
		}
	}
}
