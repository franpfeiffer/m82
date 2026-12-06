package shell

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/energye/cef/cef"
	"github.com/energye/lcl/lcl"
)

const maxDownloads = 6

type download struct {
	ID       uint32 `json:"id"`
	Name     string `json:"name"`
	Path     string `json:"path"`
	Received int64  `json:"received"`
	Total    int64  `json:"total"`
	Speed    int64  `json:"speed"`
	State    string `json:"state"`
}

func (s *Shell) trackDownloads(c cef.IChromium_150) {
	c.SetOnBeforeDownload(func(sender lcl.IObject, browser cef.ICefBrowser, item cef.ICefDownloadItem, suggested string, callback cef.ICefBeforeDownloadCallback, result *bool) {
		name := filepath.Base(strings.TrimSpace(suggested))
		if name == "." || name == "/" || name == "" {
			name = "download"
		}
		callback.Cont(unique(filepath.Join(downloadDir(), name)), false)
		*result = true
		if owns(c, browser) && !browser.CanGoBack() {
			u, orig := item.GetUrl(), item.GetOriginalUrl()
			later(func() {
				if t := s.tabOf(c); t != nil && (t.URL == u || t.URL == orig) {
					s.close(t)
				}
			})
		}
	})
	c.SetOnDownloadUpdated(func(sender lcl.IObject, browser cef.ICefBrowser, item cef.ICefDownloadItem, callback cef.ICefDownloadItemCallback) {
		if !item.IsValid() {
			return
		}
		d := download{
			ID:       item.GetId(),
			Path:     item.GetFullPath(),
			Received: item.GetReceivedBytes(),
			Total:    item.GetTotalBytes(),
			Speed:    item.GetCurrentSpeed(),
			State:    "progress",
		}
		switch {
		case item.IsComplete():
			d.State = "done"
		case item.IsCanceled():
			d.State = "canceled"
		}
		if d.State != "progress" {
			release(d.Path)
		}
		cancel := s.cancels[d.ID]
		later(func() { s.updateDownload(d) })
		if cancel && d.State == "progress" {
			callback.Cancel()
		}
	})
}

func (s *Shell) download(id uint32) *download {
	for _, d := range s.downloads {
		if d.ID == id {
			return d
		}
	}
	return nil
}

func (s *Shell) updateDownload(d download) {
	x := s.download(d.ID)
	if d.Path == "" {
		if x == nil {
			return
		}
		d.Path, d.Received, d.Total = x.Path, x.Received, x.Total
	}
	d.Name = filepath.Base(d.Path)
	if d.State != "progress" {
		delete(s.cancels, d.ID)
	}
	if x == nil {
		x = &download{}
		s.downloads = append([]*download{x}, s.downloads...)
		if len(s.downloads) > maxDownloads {
			for i := len(s.downloads) - 1; i >= 0 && len(s.downloads) > maxDownloads; i-- {
				if s.downloads[i].State != "progress" {
					s.downloads = append(s.downloads[:i], s.downloads[i+1:]...)
				}
			}
		}
	}
	changed := x.State != d.State
	*x = d
	if changed {
		s.emitDownloads()
		return
	}
	if !s.downloadsDue {
		s.downloadsDue = true
		time.AfterFunc(250*time.Millisecond, func() {
			later(func() {
				s.downloadsDue = false
				s.emitDownloads()
			})
		})
	}
}

var riskyExt = map[string]bool{
	".app": true, ".bat": true, ".cmd": true, ".com": true, ".command": true, ".cpl": true, ".dmg": true,
	".exe": true, ".hta": true, ".jar": true, ".js": true, ".jse": true, ".lnk": true, ".msi": true,
	".pkg": true, ".ps1": true, ".scr": true, ".sh": true, ".terminal": true, ".url": true, ".vbe": true,
	".vbs": true, ".workflow": true, ".wsf": true, ".appimage": true, ".deb": true, ".rpm": true, ".run": true,
	".pif": true, ".reg": true, ".msc": true, ".application": true, ".appx": true, ".msix": true, ".appinstaller": true,
	".chm": true, ".iso": true, ".vhd": true, ".vhdx": true, ".scf": true, ".msixbundle": true, ".appxbundle": true,
}

func risky(path string) bool {
	return riskyExt[strings.ToLower(filepath.Ext(path))]
}

func (s *Shell) emitDownloads() {
	s.side.emit("downloads", s.downloads)
}

func (s *Shell) onDownload(op string, id uint32) {
	d := s.download(id)
	if d == nil {
		return
	}
	switch op {
	case "open":
		if d.State == "done" {
			openPath(d.Path, risky(d.Path))
		}
	case "reveal":
		openPath(d.Path, true)
	case "cancel":
		if d.State == "progress" {
			s.cancels[d.ID] = true
		}
	case "remove":
		if d.State == "progress" {
			return
		}
		for i, x := range s.downloads {
			if x == d {
				s.downloads = append(s.downloads[:i], s.downloads[i+1:]...)
				break
			}
		}
		s.emitDownloads()
	}
}

var downloadFolder atomic.Pointer[string]

func downloadDir() string {
	if p := downloadFolder.Load(); p != nil && *p != "" {
		if info, err := os.Stat(*p); err == nil && info.IsDir() {
			return *p
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return os.TempDir()
	}
	dir := filepath.Join(home, "Downloads")
	if os.MkdirAll(dir, 0o755) != nil {
		return home
	}
	return dir
}

var reserved = struct {
	sync.Mutex
	paths map[string]bool
}{paths: map[string]bool{}}

func taken(p string) bool {
	_, err := os.Stat(p)
	return err == nil || reserved.paths[p]
}

func unique(path string) string {
	reserved.Lock()
	defer reserved.Unlock()
	p := path
	for i := 1; taken(p); i++ {
		p = numbered(path, i)
	}
	reserved.paths[p] = true
	return p
}

func release(p string) {
	reserved.Lock()
	delete(reserved.paths, p)
	reserved.Unlock()
}

func numbered(path string, i int) string {
	dir, file := filepath.Split(path)
	ext := filepath.Ext(file)
	stem := strings.TrimSuffix(file, ext)
	if strings.HasSuffix(strings.ToLower(stem), ".tar") {
		ext = stem[len(stem)-4:] + ext
		stem = stem[:len(stem)-4]
	}
	return filepath.Join(dir, stem+" ("+strconv.Itoa(i)+")"+ext)
}
