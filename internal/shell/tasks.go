package shell

import (
	"cmp"
	"slices"
	"time"

	cefTypes "github.com/energye/cef/cef/types"
)

type taskRow struct {
	ID     int     `json:"id"`
	Title  string  `json:"title"`
	Host   string  `json:"host"`
	Pid    int     `json:"pid"`
	Mem    uint64  `json:"mem"`
	CPU    float64 `json:"cpu"`
	Shared int     `json:"shared"`
	Active bool    `json:"active"`
}

func (s *Shell) openTasks() {
	s.closePalette(false)
	s.closeSettings()
	if s.tasksUI == nil {
		s.tasksUI = s.newUIView(s.page("tasks"), s.onTasks)
		s.tasksOV = s.win.AddOverlayView(s.tasksUI.view.BrowserView(), cefTypes.CEF_DOCKING_MODE_CUSTOM, true)
		show(s.tasksOV, false)
	}
	if !s.tasksOn {
		s.tasksOn = true
		s.tasksGen++
		s.pollTasks(s.tasksGen)
	}
	s.place()
	later(func() {
		if s.tasksOn && s.mayFocus() {
			s.tasksUI.focus()
		}
	})
}

func (s *Shell) closeTasks() {
	if !s.tasksOn {
		return
	}
	s.tasksOn = false
	s.place()
	s.focusContent()
}

func (s *Shell) placeTasks() {
	if s.tasksOV == nil {
		return
	}
	s.tasksOV.SetBounds(s.dialogBounds())
	show(s.tasksOV, s.tasksOn)
}

func (s *Shell) pollTasks(gen int) {
	if !s.tasksOn || gen != s.tasksGen {
		return
	}
	s.pushTasks()
	time.AfterFunc(2*time.Second, func() { later(func() { s.pollTasks(gen) }) })
}

func (s *Shell) pushTasks() {
	rows := []taskRow{}
	var pids []int
	for _, t := range s.tabs {
		if t.chromium == nil {
			continue
		}
		rows = append(rows, taskRow{ID: t.ID, Title: t.Title, Host: displayHost(t.URL), Pid: t.pid, Active: t == s.active})
		if t.pid > 0 {
			pids = append(pids, t.pid)
		}
	}
	go func() {
		stats := procStats(pids)
		later(func() {
			n := map[int]int{}
			for i := range rows {
				st, ok := stats[rows[i].Pid]
				if !ok {
					rows[i].Pid = 0
				}
				rows[i].Mem, rows[i].CPU = st.mem, st.cpu
				n[rows[i].Pid]++
			}
			for i := range rows {
				if rows[i].Pid > 0 {
					rows[i].Shared = n[rows[i].Pid]
				}
			}
			slices.SortStableFunc(rows, func(a, b taskRow) int { return cmp.Compare(b.Mem, a.Mem) })
			if s.tasksOn {
				s.tasksUI.emit("tasks", rows)
			}
		})
	}()
}

func (s *Shell) onTasks(m message) {
	switch m.Op {
	case "ready", "refresh":
		s.pushTasks()
	case "close":
		s.closeTasks()
	case "unload":
		for _, t := range s.tabs {
			if t.ID == m.ID && t.chromium != nil {
				s.unload(t)
				break
			}
		}
		s.pushTasks()
	}
}
