//go:build linux

package shell

import "testing"

func TestParseProc(t *testing.T) {
	ppid, ticks, ok := parseStat("4242 (m82 (x) y) S 100 4242 4242 0 -1 4194560 1 0 0 0 250 50 0 0 20 0 1 0 1 1 1")
	if !ok || ppid != 100 || ticks != 300 {
		t.Fatal(ppid, ticks, ok)
	}
	if _, _, ok := parseStat("garbage"); ok {
		t.Fatal("parsed garbage")
	}
	if got := parsePss("55d0-7ffd ---p 00000000 00:00 0 [rollup]\nRss: 2048 kB\nPss: 1500 kB\nPss_Anon: 900 kB\n"); got != 1500*1024 {
		t.Fatal(got)
	}
}
