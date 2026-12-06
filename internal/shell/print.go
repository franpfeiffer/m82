package shell

import (
	"net/url"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/energye/cef/cef"
	"github.com/energye/lcl/lcl"
)

func (s *Shell) activeBrowser() cef.ICefBrowser {
	if s.active == nil || s.active.chromium == nil {
		return nil
	}
	b := s.active.chromium.Browser()
	if b == nil || !b.IsValid() {
		return nil
	}
	return b
}

func (s *Shell) print() {
	if b := s.activeBrowser(); b != nil {
		b.GetHost().Print()
	}
}

func (s *Shell) savePDF() {
	if s.activeBrowser() == nil {
		return
	}
	c := s.active.chromium
	path := unique(filepath.Join(downloadDir(), pdfName(s.active.Title, s.active.URL)))
	c.SetOnPdfPrintFinished(func(sender lcl.IObject, ok bool) {
		later(func() {
			release(path)
			if !ok {
				s.notify("Couldn't save the page as PDF.", "", nil, 10*time.Second)
				return
			}
			s.notify("Saved "+filepath.Base(path)+" to "+filepath.Base(filepath.Dir(path))+".", "Show", func() { openPath(path, true) }, 10*time.Second)
		})
	})
	c.PrintToPDF(path)
}

func pdfName(title, raw string) string {
	name := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || strings.ContainsRune(`/\:*?"<>|`, r) {
			return ' '
		}
		return r
	}, title)
	name = strings.Trim(strings.Join(strings.Fields(name), " "), ". ")
	if r := []rune(name); len(r) > 100 {
		name = strings.TrimSpace(string(r[:100]))
	}
	if name == "" {
		if u, err := url.Parse(raw); err == nil && u.Hostname() != "" {
			name = u.Hostname()
		} else {
			name = "Page"
		}
	}
	return name + ".pdf"
}
