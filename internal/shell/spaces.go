package shell

import (
	"strconv"
	"strings"

	"m82/internal/store"
)

func (s *Shell) spaceIndex(id int) int {
	for i, w := range s.spaces {
		if w.ID == id {
			return i
		}
	}
	return -1
}

func (s *Shell) inSpace(t *Tab) bool {
	return t.Pinned || t.Space == s.space
}

func (s *Shell) visible() []*Tab {
	var pinned, rest []*Tab
	for _, t := range s.tabs {
		switch {
		case t.Pinned:
			pinned = append(pinned, t)
		case t.Space == s.space:
			rest = append(rest, t)
		}
	}
	return append(pinned, rest...)
}

func (s *Shell) switchSpace(id int) {
	if s.spaceIndex(id) < 0 {
		return
	}
	if id == s.space && s.active != nil {
		s.closePalette(true)
		return
	}
	if id != privateSpace {
		s.lastNormal = id
	}
	s.space = id
	if t := s.lastActive[id]; t != nil && s.index(t) >= 0 && s.inSpace(t) {
		s.activate(t)
		return
	}
	for _, t := range s.tabs {
		if !t.Pinned && t.Space == id {
			s.activate(t)
			return
		}
	}
	s.blank()
}

func (s *Shell) cycleSpace(delta int) {
	if len(s.spaces) < 2 {
		return
	}
	i := (s.spaceIndex(s.space) + delta + len(s.spaces)) % len(s.spaces)
	s.switchSpace(s.spaces[i].ID)
}

func (s *Shell) nthSpace(n int) {
	if n < len(s.spaces) {
		s.switchSpace(s.spaces[n].ID)
	}
}

func (s *Shell) newSpace() {
	id := 0
	for _, w := range s.spaces {
		id = max(id, w.ID)
	}
	id++
	s.spaces = append(s.spaces, store.Workspace{ID: id, Name: "Space " + strconv.Itoa(len(s.spaces)+1)})
	s.switchSpace(id)
}

func (s *Shell) renameSpace(id int, name string) {
	name = strings.TrimSpace(name)
	i := s.spaceIndex(id)
	if i < 0 || name == "" {
		s.push()
		return
	}
	if r := []rune(name); len(r) > 32 {
		name = string(r[:32])
	}
	s.spaces[i].Name = name
	s.changed()
}

func (s *Shell) deleteSpace(id int) {
	if id == privateSpace {
		s.closePrivate()
		return
	}
	i := s.spaceIndex(id)
	if i < 0 {
		return
	}
	heir := 0
	for j, w := range s.spaces {
		if j != i && !w.Private && (heir == 0 || j < i) {
			heir = w.ID
		}
	}
	if heir == 0 {
		return
	}
	s.spaces = append(s.spaces[:i], s.spaces[i+1:]...)
	if s.lastNormal == id {
		s.lastNormal = heir
	}
	for _, t := range s.tabs {
		if t.Space == id {
			t.Space = heir
		}
	}
	delete(s.lastActive, id)
	if s.space == id {
		s.space = 0
		s.switchSpace(heir)
		return
	}
	s.changed()
}

func (s *Shell) togglePin(t *Tab) {
	if t.Private {
		return
	}
	t.Pinned = !t.Pinned
	t.Home = ""
	if t.Pinned {
		t.Home = t.URL
	} else {
		t.Space = s.normalSpace()
	}
	s.changed()
}

func (s *Shell) normalSpace() int {
	if s.space == privateSpace {
		return s.lastNormal
	}
	return s.space
}

func (s *Shell) moveToSpace(t *Tab, id int) {
	if s.spaceIndex(id) < 0 || t.Space == id && !t.Pinned || t.Private != (id == privateSpace) {
		return
	}
	if s.inPair(t) {
		s.pair = [2]*Tab{}
	}
	t.Space, t.Pinned, t.Home = id, false, ""
	s.activate(t)
}
