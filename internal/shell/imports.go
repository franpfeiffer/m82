package shell

import (
	"fmt"
	"os"
	"strings"
	"time"

	"m82/internal/importer"
	"m82/internal/store"
	"m82/internal/vault"
)

func (s *Shell) importCommands() []command {
	var out []command
	for _, src := range importer.Sources() {
		out = append(out, command{"Import Bookmarks and History from " + src.Name, "import:" + src.Name})
	}
	return append(out, command{"Import Passwords from a CSV File", "passwords"})
}

func (s *Shell) importFrom(name string) {
	var src *importer.Source
	for _, x := range importer.Sources() {
		if x.Name == name {
			src = &x
		}
	}
	if src == nil {
		return
	}
	progress := s.notify("Importing from "+name+"…", "", nil, 0)
	go func() {
		marks, markErr := src.Bookmarks()
		visits, visitErr := src.History()
		later(func() {
			s.dismiss(progress)
			bm := make([]store.Bookmark, len(marks))
			for i, m := range marks {
				bm[i] = store.Bookmark{URL: m.URL, Title: m.Title}
			}
			hv := make([]store.Visit, len(visits))
			for i, v := range visits {
				hv[i] = store.Visit{URL: v.URL, Title: v.Title, Count: v.Count, Last: v.Last}
			}
			nb, _ := s.marks.Import(bm)
			nh := s.history.Import(hv)
			_ = s.history.Flush()
			msg := fmt.Sprintf("Imported %s and %s from %s.", plural(nb, "bookmark"), plural(nh, "history entry"), name)
			if err := firstErr(markErr, visitErr); err != nil {
				msg += " Some data couldn't be read: " + err.Error()
			}
			s.notify(msg, "", nil, 15*time.Second)
			s.push()
		})
	}()
}

func (s *Shell) pickPasswords() {
	pickFile("Choose a passwords CSV exported from another browser", "csv", func(path string) {
		later(func() { s.importPasswords(path) })
	})
}

func (s *Shell) importPasswords(path string) {
	logins, err := importer.Passwords(path)
	if err != nil {
		s.notify("Couldn't import passwords: "+err.Error(), "", nil, 15*time.Second)
		return
	}
	now := time.Now().Unix()
	creds := make([]vault.Credential, 0, len(logins))
	for _, l := range logins {
		creds = append(creds, vault.Credential{Origin: siteOf(l.URL), Username: l.Username, Password: l.Password, Used: now})
	}
	n, err := s.vault.Import(creds)
	if err != nil {
		s.notify("Couldn't save passwords: "+err.Error(), "", nil, 15*time.Second)
		return
	}
	msg := fmt.Sprintf("Imported %s. The CSV file still holds them in plain text.", plural(n, "new password"))
	if updated := len(creds) - n; updated > 0 {
		msg = fmt.Sprintf("Imported %s and updated %d. The CSV file still holds them in plain text.", plural(n, "new password"), updated)
	}
	s.notify(msg, "Delete file", func() { _ = os.Remove(path) }, 0)
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	if strings.HasSuffix(word, "entry") {
		return fmt.Sprintf("%d %sentries", n, strings.TrimSuffix(word, "entry"))
	}
	return fmt.Sprintf("%d %ss", n, word)
}

func firstErr(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}
