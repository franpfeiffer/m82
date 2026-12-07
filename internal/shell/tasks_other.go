//go:build !linux

package shell

type procStat struct {
	mem uint64
	cpu float64
}

func procStats(pids []int) map[int]procStat {
	out := map[int]procStat{}
	for _, pid := range pids {
		out[pid] = procStat{}
	}
	return out
}
