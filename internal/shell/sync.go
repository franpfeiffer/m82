package shell

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"m82/internal/search"
	"m82/internal/store"
	"m82/internal/syncer"
	"m82/internal/vault"
)

const (
	syncHistory   = 5000
	syncOpenTabs  = 100
	syncStateFile = "sync.bin"
	syncSecret    = "sync"
)

type syncSession struct {
	dir      string
	name     string
	key      []byte
	records  syncer.Records
	reader   syncer.Reader
	others   []syncer.Payload
	written  [32]byte
	writing  bool
	joining  bool
	waits    int
	busy     bool
	soon     bool
	failed   string
	vaultErr bool
}

type syncBookmark struct {
	T string `json:"t"`
}

type syncVisit struct {
	T string `json:"t"`
	C int    `json:"c"`
	L int64  `json:"l"`
}

type syncPassword struct {
	P string `json:"p"`
}

type syncSpace struct {
	N string `json:"n"`
}

type syncFolderTab struct {
	U   string `json:"u"`
	T   string `json:"t"`
	key string
}

type syncFolder struct {
	N string `json:"n"`
	S string `json:"s"`
}

type syncSettings struct {
	Engine  search.Engine `json:"e"`
	AdOff   bool          `json:"a,omitempty"`
	AdAllow []string      `json:"w,omitempty"`
	Accent  string        `json:"c,omitempty"`
}

func (s *Shell) syncCommands() []command {
	if s.settings.SyncDir == "" {
		return []command{{"Set Up Sync with a Server…", "sync:server"}, {"Set Up Sync with a Folder…", "sync:setup"}}
	}
	if s.sync == nil {
		return []command{{"Unlock Sync…", "sync:unlock"}, {"Turn Off Sync", "sync:off"}}
	}
	return []command{{"Sync Now", "sync:now"}, {"Turn Off Sync", "sync:off"}}
}

func (s *Shell) syncCommand(arg string) {
	switch arg {
	case "setup", "server":
		if s.settings.SyncDir != "" {
			s.notify("Sync is on, using "+s.settings.SyncDir+".", "Turn Off", s.stopSync, 15*time.Second)
			return
		}
		if arg == "server" {
			s.setupServer()
			return
		}
		s.setupSync()
	case "unlock":
		s.unlockSync()
	case "now":
		if s.sync == nil {
			s.syncCommand("setup")
			return
		}
		s.syncRound()
	case "off":
		s.stopSync()
	}
}

func (s *Shell) startSync() {
	if s.settings.SyncDir == "" {
		return
	}
	key, err := s.vault.Secret(syncSecret)
	if err != nil || key == nil {
		s.notify("Sync is paused until you enter your sync passphrase.", "Enter Passphrase", s.unlockSync, 0)
		return
	}
	s.beginSync(s.settings.SyncDir, key)
}

func (s *Shell) setupSync() {
	pickFolder("Choose a folder in iCloud Drive, Dropbox, Google Drive or Syncthing. m82 keeps its encrypted sync files there.", func(dir string) {
		later(func() {
			if syncer.Exists(dir) {
				s.askSyncPassphrase(dir, "Enter the sync passphrase you chose on your other computer.")
				return
			}
			askSecret("Choose a sync passphrase", "Your other computers need it to read your data. It can't be recovered if you forget it.", func(pass string) {
				askSecret("Confirm the passphrase", "Type the same passphrase again.", func(again string) {
					later(func() {
						switch {
						case len(pass) < 8:
							s.notify("Use a sync passphrase of at least 8 characters.", "Try Again", s.setupSync, 0)
						case pass != again:
							s.notify("The passphrases didn't match.", "Try Again", s.setupSync, 0)
						default:
							s.deriveSync(dir, pass, syncer.Create)
						}
					})
				})
			})
		})
	})
}

func (s *Shell) setupServer() {
	askText("Sync server", "Paste the address of your m82 sync server.", func(addr string) {
		later(func() {
			server, err := syncer.Server(addr)
			if err != nil {
				s.notify("Couldn't use that address: "+err.Error()+".", "Try Again", s.setupServer, 0)
				return
			}
			askSecret("Sync passphrase", "Enter the passphrase you use on your other computers, or choose a new one of at least 8 characters.", func(pass string) {
				later(func() { s.joinServer(server, pass) })
			})
		})
	})
}

func (s *Shell) joinServer(server, pass string) {
	progress := s.notify("Connecting to the sync server…", "", nil, 0)
	go func() {
		key, err := syncer.Unlock(server, pass)
		later(func() {
			s.dismiss(progress)
			switch {
			case errors.Is(err, syncer.ErrWrongPassphrase) && len(pass) < 8:
				s.notify("Nothing is synced with that passphrase yet. A new one needs at least 8 characters.", "Try Again", s.setupServer, 0)
			case errors.Is(err, syncer.ErrWrongPassphrase):
				askSecret("Confirm the passphrase", "Nothing is synced with this passphrase yet. Type it again to start syncing with it.", func(again string) {
					later(func() {
						if again != pass {
							s.notify("The passphrases didn't match.", "Try Again", s.setupServer, 0)
							return
						}
						s.enableSync(server, key, false)
					})
				})
			case err != nil:
				s.notify("Couldn't reach the sync server: "+err.Error(), "Try Again", s.setupServer, 15*time.Second)
			default:
				s.enableSync(server, key, true)
			}
		})
	}()
}

func (s *Shell) unlockSync() {
	if s.settings.SyncDir == "" {
		s.setupSync()
		return
	}
	s.askSyncPassphrase(s.settings.SyncDir, "Enter your m82 sync passphrase.")
}

func (s *Shell) askSyncPassphrase(dir, message string) {
	askSecret("Sync passphrase", message, func(pass string) {
		later(func() { s.deriveSync(dir, pass, syncer.Unlock) })
	})
}

func (s *Shell) deriveSync(dir, pass string, derive func(string, string) ([]byte, error)) {
	progress := s.notify("Unlocking sync…", "", nil, 0)
	joining := syncer.Exists(dir) || syncer.Remote(dir)
	go func() {
		key, err := derive(dir, pass)
		later(func() {
			s.dismiss(progress)
			if errors.Is(err, syncer.ErrWrongPassphrase) {
				s.notify("That isn't your sync passphrase.", "Try Again", func() { s.askSyncPassphrase(dir, "Enter the sync passphrase you chose on your other computer.") }, 0)
				return
			}
			if err != nil {
				s.notify("Couldn't set up sync: "+err.Error(), "", nil, 15*time.Second)
				return
			}
			s.enableSync(dir, key, joining)
		})
	}()
}

func (s *Shell) enableSync(dir string, key []byte, joining bool) {
	if err := s.vault.SetSecret(syncSecret, key); err != nil {
		s.notify("Couldn't store the sync key: "+err.Error(), "", nil, 15*time.Second)
		return
	}
	if s.settings.SyncDir != dir {
		_ = os.Remove(filepath.Join(s.store.Dir, syncStateFile))
	}
	s.settings.SyncDir = dir
	if s.settings.SyncDevice == "" {
		s.settings.SyncDevice = randomID()
	}
	_ = s.store.SaveSettings(s.settings)
	s.beginSync(dir, key)
	s.sync.joining = joining
	s.notify("Sync is on. Your bookmarks, history, passwords, spaces, pinned tabs and settings sync through "+dir+".", "", nil, 15*time.Second)
}

func (s *Shell) beginSync(dir string, key []byte) {
	ss := &syncSession{dir: dir, name: deviceName(), key: key, records: syncer.Records{}}
	if b, err := os.ReadFile(filepath.Join(s.store.Dir, syncStateFile)); err == nil {
		var r syncer.Records
		if syncer.Open(key, b, &r) == nil && r != nil {
			ss.records = r
		}
	}
	s.sync = ss
	s.syncRound()
}

func (s *Shell) stopSync() {
	s.sync = nil
	s.settings.SyncDir = ""
	_ = s.store.SaveSettings(s.settings)
	_ = s.vault.SetSecret(syncSecret, nil)
	_ = os.Remove(filepath.Join(s.store.Dir, syncStateFile))
	s.notify("Sync is off. The data already on this computer stays here.", "", nil, 10*time.Second)
}

func (s *Shell) syncSoon() {
	ss := s.sync
	if ss == nil || ss.soon {
		return
	}
	ss.soon = true
	time.AfterFunc(3*time.Second, func() {
		later(func() {
			ss.soon = false
			if s.sync == ss {
				s.syncRound()
			}
		})
	})
}

func (s *Shell) syncRound() {
	ss := s.sync
	if ss == nil || ss.busy || s.closing {
		return
	}
	ss.busy = true
	device := s.settings.SyncDevice
	go func() {
		others, err := ss.reader.Read(ss.dir, ss.key, device)
		later(func() {
			ss.busy = false
			if s.sync == ss {
				s.syncMerge(ss, others, err)
			}
		})
	}()
}

func (s *Shell) syncMerge(ss *syncSession, others []syncer.Payload, readErr error) {
	device := s.settings.SyncDevice
	if ss.joining && len(ss.records) == 0 && (readErr != nil || len(others) == 0 && ss.waits < 5) {
		ss.waits++
		if readErr != nil {
			s.syncFailed(ss, "Couldn't read sync data: "+readErr.Error())
		}
		return
	}
	now := time.Now().UnixMilli()
	if len(ss.records) == 0 && (ss.joining || len(others) > 0) {
		now = 1
	}
	ss.joining = false
	local, deletable := s.syncSnapshot(ss)
	ss.records.Update(local, deletable, now, device)
	for _, p := range others {
		ss.records.Merge(p.Records)
	}
	ss.records.Limit("h:", syncHistory, func(v json.RawMessage) int64 {
		var x syncVisit
		_ = json.Unmarshal(v, &x)
		return x.L
	})
	ss.records.Prune(time.Now())
	ss.others = others
	s.syncApply(ss)

	payload := syncer.Payload{Device: device, Name: ss.name, Records: ss.records.Clone(), Tabs: s.syncTabs()}
	if fp := syncer.Fingerprint([]any{payload.Records, payload.Tabs}); fp != ss.written && !ss.writing {
		ss.written, ss.writing = fp, true
		payload.Updated = time.Now().UnixMilli()
		state := filepath.Join(s.store.Dir, syncStateFile)
		go func() {
			err := syncer.Write(ss.dir, ss.key, payload)
			if b, e := syncer.Seal(ss.key, payload.Records); e == nil {
				_ = store.WriteFile(state, b)
			}
			later(func() {
				ss.writing = false
				if err != nil {
					ss.written = [32]byte{}
					s.syncFailed(ss, "Couldn't save sync data: "+err.Error())
				}
			})
		}()
	} else if ss.writing {
		s.syncSoon()
	}
	if readErr != nil {
		s.syncFailed(ss, "Couldn't read some sync data: "+readErr.Error())
	} else {
		ss.failed = ""
	}
}

func (s *Shell) syncFailed(ss *syncSession, msg string) {
	if ss.failed == msg {
		return
	}
	ss.failed = msg
	s.notify(msg, "Retry", s.syncRound, 0)
}

func marshal(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

func passwordKey(origin, username string) string {
	return origin + "\n" + username
}

func (s *Shell) syncSnapshot(ss *syncSession) (map[string]json.RawMessage, func(string) bool) {
	local := map[string]json.RawMessage{}
	for _, b := range s.marks.All() {
		local["b:"+b.URL] = marshal(syncBookmark{b.Title})
	}
	for _, v := range s.history.All() {
		local["h:"+v.URL] = marshal(syncVisit{v.Title, v.Count, v.Last})
	}
	cleared := map[string]bool{}
	for _, u := range s.history.TakeCleared() {
		cleared[u] = true
	}
	creds, err := s.vault.All()
	ss.vaultErr = err != nil
	for _, c := range creds {
		local["p:"+passwordKey(c.Origin, c.Username)] = marshal(syncPassword{c.Password})
	}
	s.ensureSyncIDs()
	for _, w := range s.spaces {
		if !w.Private {
			local["s:"+w.SyncID] = marshal(syncSpace{w.Name})
		}
	}
	for _, t := range s.tabs {
		if !t.Pinned || t.Private || !webURL(t.pinKey()) {
			continue
		}
		keep(local, ss.records, "n:"+t.pinKey(), t.Title)
	}
	for _, f := range s.folders {
		w := s.spaceIndex(f.Space)
		if w < 0 || s.spaces[w].Private {
			continue
		}
		local["f:"+f.SyncID] = marshal(syncFolder{f.Name, s.spaces[w].SyncID})
		for _, t := range s.tabs {
			if t.Folder != f.ID {
				continue
			}
			k := "t:" + f.SyncID + "\n" + t.Key
			r, ok := ss.records[k]
			live := t.Key != "" && ok && !r.D
			if live && (t.URL == t.syncURL || !webURL(t.URL)) {
				local[k] = r.V
				continue
			}
			if !webURL(t.URL) {
				continue
			}
			if t.Key == "" {
				t.Key = randomID()
				k = "t:" + f.SyncID + "\n" + t.Key
			}
			local[k] = marshal(syncFolderTab{U: t.URL, T: t.Title})
			t.syncURL = t.URL
		}
	}
	for origin, site := range s.perms.All() {
		if len(site) > 0 {
			local["x:"+origin] = marshal(site)
		}
	}
	allow := slices.Clone(s.settings.AdAllow)
	slices.Sort(allow)
	local["settings"] = marshal(syncSettings{s.settings.Engine, s.settings.AdBlockOff, allow, s.settings.Accent})
	deletable := func(k string) bool {
		switch {
		case strings.HasPrefix(k, "h:"):
			return cleared[k[2:]]
		case strings.HasPrefix(k, "p:"):
			return !ss.vaultErr
		}
		return true
	}
	return local, deletable
}

func randomID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func keep(local map[string]json.RawMessage, records syncer.Records, k, title string) {
	if r, ok := records[k]; ok && !r.D {
		local[k] = r.V
	} else {
		local[k] = marshal(syncBookmark{title})
	}
}

func (s *Shell) ensureSyncIDs() {
	taken := map[string]bool{}
	for _, w := range s.spaces {
		taken[w.SyncID] = true
	}
	for i, w := range s.spaces {
		if w.SyncID != "" || w.Private {
			continue
		}
		id := "name:" + strings.ToLower(strings.TrimSpace(w.Name))
		if taken[id] {
			id += "#" + strconv.Itoa(w.ID)
		}
		taken[id] = true
		s.spaces[i].SyncID = id
	}
	for i, f := range s.folders {
		w := s.spaceIndex(f.Space)
		if f.SyncID != "" || w < 0 || s.spaces[w].Private {
			continue
		}
		id := "name:" + s.spaces[w].SyncID + "/" + strings.ToLower(strings.TrimSpace(f.Name))
		if taken[id] {
			id += "#" + strconv.Itoa(f.ID)
		}
		taken[id] = true
		s.folders[i].SyncID = id
	}
}

func (s *Shell) syncApply(ss *syncSession) {
	r := ss.records
	changed := false

	marks := map[string]string{}
	for url, v := range r.Live("b:") {
		var x syncBookmark
		if webURL(url) && json.Unmarshal(v, &x) == nil {
			marks[url] = x.T
		}
	}
	if s.marks.Replace(marks) {
		changed = true
	}

	visits := map[string]store.Visit{}
	for url, v := range r.Live("h:") {
		var x syncVisit
		if webURL(url) && json.Unmarshal(v, &x) == nil {
			visits[url] = store.Visit{URL: url, Title: x.T, Count: x.C, Last: x.L}
		}
	}
	if s.history.Replace(visits) {
		_ = s.history.Flush()
	}

	if !ss.vaultErr {
		var creds []vault.Credential
		for k, v := range r.Live("p:") {
			origin, username, _ := strings.Cut(k, "\n")
			var x syncPassword
			if json.Unmarshal(v, &x) == nil {
				creds = append(creds, vault.Credential{Origin: origin, Username: username, Password: x.P})
			}
		}
		_, _ = s.vault.Replace(creds)
	}

	if s.syncSpaces(r) {
		changed = true
	}
	if s.syncPins(r) {
		changed = true
	}
	if s.syncFolders(r) {
		changed = true
	}
	sites := map[string]map[string]bool{}
	for origin, v := range r.Live("x:") {
		var site map[string]bool
		if json.Unmarshal(v, &site) == nil && len(site) > 0 {
			sites[origin] = site
		}
	}
	s.perms.Replace(sites)
	if rec, ok := r["settings"]; ok && !rec.D {
		var x syncSettings
		if json.Unmarshal(rec.V, &x) == nil {
			allow := slices.Clone(s.settings.AdAllow)
			slices.Sort(allow)
			if x.Accent != "" && !hexColor.MatchString(x.Accent) {
				x.Accent = s.settings.Accent
			}
			if x.Engine != "" && (x.Engine != s.settings.Engine || x.AdOff != s.settings.AdBlockOff || !slices.Equal(x.AdAllow, allow) || x.Accent != s.settings.Accent) {
				s.settings.Engine, s.settings.AdBlockOff, s.settings.AdAllow, s.settings.Accent = x.Engine, x.AdOff, x.AdAllow, x.Accent
				s.blocker.off.Store(x.AdOff)
				s.syncAllowed()
				_ = s.store.SaveSettings(s.settings)
				s.syncMenu()
				changed = true
			}
		}
	}
	if changed {
		s.changed()
	}
}

func (s *Shell) syncSpaces(r syncer.Records) bool {
	changed := false
	next := 0
	for _, w := range s.spaces {
		next = max(next, w.ID)
	}
	live := r.Live("s:")
	ids := make([]string, 0, len(live))
	for id := range live {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		var x syncSpace
		if json.Unmarshal(live[id], &x) != nil || x.N == "" {
			continue
		}
		i := slices.IndexFunc(s.spaces, func(w store.Workspace) bool { return w.SyncID == id })
		switch {
		case i < 0:
			next++
			s.spaces = append(s.spaces, store.Workspace{ID: next, Name: x.N, SyncID: id})
			changed = true
		case s.spaces[i].Name != x.N:
			s.spaces[i].Name = x.N
			changed = true
		}
	}
	for _, id := range r.Deleted("s:") {
		if i := slices.IndexFunc(s.spaces, func(w store.Workspace) bool { return w.SyncID == id }); i >= 0 && len(s.spaces) > 1 {
			s.deleteSpace(s.spaces[i].ID)
			changed = true
		}
	}
	return changed
}

func (s *Shell) syncPins(r syncer.Records) bool {
	changed := false
	live := r.Live("n:")
	gone := map[string]bool{}
	for _, u := range r.Deleted("n:") {
		gone[u] = true
	}
	have := map[string]bool{}
	var doomed []*Tab
	for _, t := range s.tabs {
		if !t.Pinned || t.Private {
			continue
		}
		have[t.pinKey()] = true
		if _, ok := live[t.pinKey()]; !ok && gone[t.pinKey()] {
			doomed = append(doomed, t)
		}
	}
	for _, t := range doomed {
		s.close(t)
		changed = true
	}
	urls := make([]string, 0, len(live))
	for u := range live {
		urls = append(urls, u)
	}
	slices.Sort(urls)
	for _, u := range urls {
		if have[u] || !webURL(u) {
			continue
		}
		var x syncBookmark
		_ = json.Unmarshal(live[u], &x)
		t := s.newTab(u, x.T, true)
		t.Private = false
		t.Space = s.lastNormal
		s.tabs = append(s.tabs, t)
		changed = true
	}
	return changed
}

func (s *Shell) syncFolders(r syncer.Records) bool {
	changed := false
	gone := map[string]bool{}
	for _, k := range r.Deleted("t:") {
		gone[k] = true
	}
	var doomed []*Tab
	for _, t := range s.tabs {
		if i := s.folderIndex(t.Folder); i >= 0 && t.Key != "" && s.folders[i].SyncID != "" && gone[s.folders[i].SyncID+"\n"+t.Key] {
			if t == s.active {
				t.Folder, t.Key = 0, ""
				changed = true
				continue
			}
			doomed = append(doomed, t)
		}
	}
	for _, t := range doomed {
		s.close(t)
		changed = true
	}

	want := map[string][]syncFolderTab{}
	for k, v := range r.Live("t:") {
		id, key, _ := strings.Cut(k, "\n")
		var x syncFolderTab
		if json.Unmarshal(v, &x) == nil && webURL(x.U) {
			x.key = key
			want[id] = append(want[id], x)
		}
	}
	live := r.Live("f:")
	ids := make([]string, 0, len(live))
	for id := range live {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		var x syncFolder
		if json.Unmarshal(live[id], &x) != nil || x.N == "" {
			continue
		}
		space := s.lastNormal
		if w := slices.IndexFunc(s.spaces, func(w store.Workspace) bool { return w.SyncID == x.S && !w.Private }); w >= 0 {
			space = s.spaces[w].ID
		}
		i := slices.IndexFunc(s.folders, func(f store.Folder) bool { return f.SyncID == id })
		if i < 0 {
			if len(want[id]) == 0 {
				continue
			}
			fid := 0
			for _, f := range s.folders {
				fid = max(fid, f.ID)
			}
			s.folders = append(s.folders, store.Folder{ID: fid + 1, Name: x.N, Space: space, SyncID: id, Collapsed: true})
			i = len(s.folders) - 1
			changed = true
		}
		f := &s.folders[i]
		if f.Name != x.N || f.Space != space {
			f.Name, f.Space = x.N, space
			for _, t := range s.tabs {
				if t.Folder == f.ID {
					t.Space = space
				}
			}
			changed = true
		}
		if s.fillFolder(*f, want[id]) {
			changed = true
		}
	}
	for _, id := range r.Deleted("f:") {
		if i := slices.IndexFunc(s.folders, func(f store.Folder) bool { return f.SyncID == id }); i >= 0 {
			for _, t := range s.tabs {
				if t.Folder == s.folders[i].ID {
					t.Folder = 0
				}
			}
			s.folders = slices.Delete(s.folders, i, i+1)
			changed = true
		}
	}
	return changed
}

func (s *Shell) fillFolder(f store.Folder, want []syncFolderTab) bool {
	changed := false
	have := map[string]*Tab{}
	first := map[string]string{}
	pick := func(u, k string) {
		if k != "" && (first[u] == "" || k < first[u]) {
			first[u] = k
		}
	}
	at := len(s.tabs)
	for i, t := range s.tabs {
		if t.Folder == f.ID {
			pick(t.URL, t.Key)
			at = i + 1
		}
	}
	for _, x := range want {
		pick(x.U, x.key)
	}
	for _, t := range s.tabs {
		if t.Folder == f.ID && t.Key != "" {
			if k := first[t.URL]; k < t.Key && have[k] == nil {
				t.Key = k
			}
			have[t.Key] = t
		}
	}
	slices.SortFunc(want, func(a, b syncFolderTab) int { return strings.Compare(a.key, b.key) })
	for _, x := range want {
		if t := have[x.key]; t != nil {
			if t.chromium == nil && t.URL != x.U {
				t.URL, t.Title = x.U, x.T
				changed = true
			}
			t.syncURL = t.URL
			continue
		}
		if first[x.U] != x.key {
			continue
		}
		t := s.newTab(x.U, x.T, false)
		t.Private, t.Space, t.Folder, t.Key, t.syncURL = false, f.Space, f.ID, x.key, x.U
		s.tabs = slices.Insert(s.tabs, at, t)
		at++
		changed = true
	}
	return changed
}

func (s *Shell) syncTabs() []syncer.Tab {
	var out []syncer.Tab
	for _, t := range s.tabs {
		if !t.Private && !t.Pinned && webURL(t.URL) && len(out) < syncOpenTabs {
			out = append(out, syncer.Tab{URL: t.URL, Title: t.Title})
		}
	}
	return out
}

func (s *Shell) remoteTabItems(q string, n int) []item {
	if s.sync == nil {
		return nil
	}
	var out []item
	for _, p := range s.sync.others {
		for _, t := range p.Tabs {
			if len(out) >= n {
				return out
			}
			if webURL(t.URL) && (strings.Contains(strings.ToLower(t.Title), q) || strings.Contains(strings.ToLower(t.URL), q)) {
				out = append(out, item{Kind: "remote", Title: t.Title, URL: t.URL, Label: "On " + p.Name})
			}
		}
	}
	return out
}

func deviceName() string {
	if runtime.GOOS == "darwin" {
		if out, err := exec.Command("scutil", "--get", "ComputerName").Output(); err == nil {
			if name := strings.TrimSpace(string(out)); name != "" {
				return name
			}
		}
	}
	name, _ := os.Hostname()
	name = strings.TrimSuffix(name, ".local")
	if name == "" {
		return "another computer"
	}
	return name
}
