package shell

import (
	"strings"

	"m82/internal/store"
)

func (s *Shell) folderIndex(id int) int {
	for i, f := range s.folders {
		if f.ID == id {
			return i
		}
	}
	return -1
}

func (s *Shell) newFolder(t *Tab) {
	id := 0
	for _, f := range s.folders {
		id = max(id, f.ID)
	}
	id++
	if t.Pinned {
		t.Pinned, t.Home = false, ""
		t.Space = s.normalSpace()
	}
	f := store.Folder{ID: id, Name: "New Folder", Space: t.Space}
	if s.sync != nil && t.Space != privateSpace {
		f.SyncID = randomID()
	}
	s.folders = append(s.folders, f)
	t.Folder = id
	s.changed()
	s.side.emit("renameFolder", id)
}

func (s *Shell) addToFolder(t *Tab, id int) {
	i := s.folderIndex(id)
	if i < 0 || t.Folder == id || t.Private != (s.folders[i].Space == privateSpace) {
		return
	}
	if s.inPair(t) && s.folders[i].Space != t.Space {
		s.pair = [2]*Tab{}
	}
	t.Pinned, t.Home = false, ""
	t.Space = s.folders[i].Space
	t.Folder = id
	last := -1
	for j, x := range s.tabs {
		if x != t && x.Folder == id {
			last = j
		}
	}
	if from := s.index(t); last >= 0 {
		to := last
		if from > last {
			to = last + 1
		}
		s.shift(from, to)
	}
	s.folders[i].Collapsed = false
	s.changed()
}

func (s *Shell) shift(from, to int) {
	if from == to || from < 0 || to < 0 || from >= len(s.tabs) || to >= len(s.tabs) {
		return
	}
	t := s.tabs[from]
	s.tabs = append(s.tabs[:from], s.tabs[from+1:]...)
	s.tabs = append(s.tabs[:to], append([]*Tab{t}, s.tabs[to:]...)...)
}

func (s *Shell) leaveFolder(t *Tab) {
	if t.Folder == 0 {
		return
	}
	id := t.Folder
	t.Folder = 0
	last := -1
	for j, x := range s.tabs {
		if x.Folder == id {
			last = j
		}
	}
	if from := s.index(t); last > from {
		s.shift(from, last)
	}
	s.changed()
}

func (s *Shell) renameFolder(id int, name string) {
	name = strings.TrimSpace(name)
	i := s.folderIndex(id)
	if i < 0 || name == "" {
		s.push()
		return
	}
	if r := []rune(name); len(r) > 40 {
		name = string(r[:40])
	}
	s.folders[i].Name = name
	s.changed()
}

func (s *Shell) toggleFolder(id int) {
	if i := s.folderIndex(id); i >= 0 {
		s.folders[i].Collapsed = !s.folders[i].Collapsed
		s.changed()
	}
}

func (s *Shell) ungroup(id int) {
	for _, t := range s.tabs {
		if t.Folder == id {
			t.Folder = 0
		}
	}
	s.changed()
}

func (s *Shell) closeFolder(id int) {
	var doomed []*Tab
	for _, t := range s.tabs {
		if t.Folder == id {
			doomed = append(doomed, t)
		}
	}
	for _, t := range doomed {
		s.close(t)
	}
}

func (s *Shell) pruneFolders() {
	used := map[int]bool{}
	for _, t := range s.tabs {
		if t.Folder != 0 {
			if t.Pinned {
				t.Folder = 0
				continue
			}
			used[t.Folder] = true
		}
	}
	kept := s.folders[:0]
	for _, f := range s.folders {
		if used[f.ID] {
			kept = append(kept, f)
		}
	}
	s.folders = kept
	for _, t := range s.tabs {
		if i := s.folderIndex(t.Folder); t.Folder != 0 && (i < 0 || s.folders[i].Space != t.Space) {
			t.Folder = 0
		}
	}
}
