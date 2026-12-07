//go:build linux

package shell

import (
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type procStat struct {
	mem uint64
	cpu float64
}

var cpuSeen struct {
	sync.Mutex
	at    time.Time
	ticks map[int]uint64
}

func procStats(pids []int) map[int]procStat {
	cpuSeen.Lock()
	defer cpuSeen.Unlock()
	now := time.Now()
	dt := now.Sub(cpuSeen.at).Seconds()
	ticks := map[int]uint64{}
	out := map[int]procStat{}
	self := os.Getpid()
	for _, pid := range pids {
		if _, done := out[pid]; done {
			continue
		}
		raw, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
		if err != nil {
			continue
		}
		ppid, used, ok := parseStat(string(raw))
		if !ok || ppid != self {
			continue
		}
		st := procStat{mem: memOf(pid)}
		if prev, seen := cpuSeen.ticks[pid]; seen && dt > 0 && used >= prev {
			st.cpu = float64(used-prev) / dt
		}
		ticks[pid] = used
		out[pid] = st
	}
	cpuSeen.at, cpuSeen.ticks = now, ticks
	return out
}

func parseStat(raw string) (ppid int, ticks uint64, ok bool) {
	i := strings.LastIndexByte(raw, ')')
	if i < 0 {
		return 0, 0, false
	}
	f := strings.Fields(raw[i+1:])
	if len(f) < 13 {
		return 0, 0, false
	}
	ppid, err1 := strconv.Atoi(f[1])
	utime, err2 := strconv.ParseUint(f[11], 10, 64)
	stime, err3 := strconv.ParseUint(f[12], 10, 64)
	return ppid, utime + stime, err1 == nil && err2 == nil && err3 == nil
}

func memOf(pid int) uint64 {
	dir := "/proc/" + strconv.Itoa(pid)
	if raw, err := os.ReadFile(dir + "/smaps_rollup"); err == nil {
		if pss := parsePss(string(raw)); pss > 0 {
			return pss
		}
	}
	raw, err := os.ReadFile(dir + "/statm")
	if f := strings.Fields(string(raw)); err == nil && len(f) > 1 {
		pages, _ := strconv.ParseUint(f[1], 10, 64)
		return pages * uint64(os.Getpagesize())
	}
	return 0
}

func parsePss(raw string) uint64 {
	for line := range strings.Lines(raw) {
		if f := strings.Fields(line); len(f) >= 2 && f[0] == "Pss:" {
			kb, _ := strconv.ParseUint(f[1], 10, 64)
			return kb * 1024
		}
	}
	return 0
}
