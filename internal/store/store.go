package store

import (
	"encoding/json"
	"os"
	"path/filepath"

	"m82/internal/search"
)

type Settings struct {
	Engine           search.Engine `json:"engine"`
	UnloadMinutes    int           `json:"unloadMinutes"`
	SidebarWidth     int32         `json:"sidebarWidth"`
	SidebarCollapsed bool          `json:"sidebarCollapsed"`
	SkipVersion      string        `json:"skipVersion,omitempty"`
	AdBlockOff       bool          `json:"adBlockOff,omitempty"`
	AdAllow          []string      `json:"adAllow,omitempty"`
	SyncDir          string        `json:"syncDir,omitempty"`
	SyncDevice       string        `json:"syncDevice,omitempty"`
	Accent           string        `json:"accent,omitempty"`
	DownloadDir      string        `json:"downloadDir,omitempty"`
}

type SavedTab struct {
	URL       string `json:"url"`
	Title     string `json:"title"`
	Pinned    bool   `json:"pinned"`
	Home      string `json:"home,omitempty"`
	Workspace int    `json:"workspace,omitempty"`
	Folder    int    `json:"folder,omitempty"`
	Key       string `json:"key,omitempty"`
}

type Folder struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Space     int    `json:"space"`
	Collapsed bool   `json:"collapsed,omitempty"`
	SyncID    string `json:"syncId,omitempty"`
}

type Workspace struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Private bool   `json:"private,omitempty"`
	SyncID  string `json:"syncId,omitempty"`
}

type Session struct {
	Tabs       []SavedTab  `json:"tabs"`
	Active     int         `json:"active"`
	Closed     []SavedTab  `json:"closed,omitempty"`
	Workspaces []Workspace `json:"workspaces,omitempty"`
	Workspace  int         `json:"workspace,omitempty"`
	Folders    []Folder    `json:"folders,omitempty"`
}

type Store struct {
	Dir          string
	MockKeychain bool
}

func Open() (*Store, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(base, "m82")
	if v := os.Getenv("M82_PROFILE"); v != "" {
		dir = v
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Store{Dir: dir}, nil
}

func (s *Store) CacheDir() string {
	return filepath.Join(s.Dir, "profile")
}

func (s *Store) LoadSettings() Settings {
	v := Settings{Engine: search.Google, UnloadMinutes: 10, SidebarWidth: 260}
	s.read("settings.json", &v)
	if !v.Engine.Valid() {
		v.Engine = search.Google
	}
	if v.UnloadMinutes < 0 {
		v.UnloadMinutes = 0
	}
	if v.SidebarWidth < 180 || v.SidebarWidth > 600 {
		v.SidebarWidth = 260
	}
	return v
}

func (s *Store) SaveSettings(v Settings) error {
	return s.write("settings.json", v)
}

func (s *Store) LoadSession() Session {
	var v Session
	s.read("session.json", &v)
	if v.Active < 0 || v.Active >= len(v.Tabs) {
		v.Active = 0
	}
	return v
}

func (s *Store) SaveSession(v Session) error {
	return s.write("session.json", v)
}

func (s *Store) read(name string, v any) {
	path := filepath.Join(s.Dir, name)
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	if json.Unmarshal(b, v) != nil {
		_ = os.Rename(path, path+".corrupt")
	}
}

func (s *Store) write(name string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return WriteFile(filepath.Join(s.Dir, name), b)
}

func WriteFile(path string, b []byte) error {
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}
