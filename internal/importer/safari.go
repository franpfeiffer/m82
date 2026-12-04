package importer

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const safariTabsSQL = "SELECT t.url AS url, COALESCE(t.title, '') AS title, t.parent AS parent, COALESCE(p.title, '') AS ptitle FROM bookmarks t LEFT JOIN bookmarks p ON p.id = t.parent WHERE t.url IS NOT NULL AND trim(t.url) <> '' AND COALESCE(t.deleted, 0) = 0 AND COALESCE(t.date_closed, 0) = 0 ORDER BY t.parent, t.order_index, t.id"

func safariContainer(parts ...string) string {
	home, _ := os.UserHomeDir()
	return filepath.Join(append([]string{home, "Library", "Containers", "com.apple.Safari", "Data", "Library"}, parts...)...)
}

func (s Source) safariCookies() ([]Cookie, error) {
	home, _ := os.UserHomeDir()
	path := firstExisting(safariContainer("Cookies", "Cookies.binarycookies"), filepath.Join(home, "Library", "Cookies", "Cookies.binarycookies"))
	if path == "" {
		return nil, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, access(filepath.Join(home, "Library", "Safari"), err)
	}
	return ParseBinaryCookies(b, time.Now())
}

func cstring(b []byte, off uint32) string {
	if int(off) >= len(b) {
		return ""
	}
	rest := b[off:]
	if i := bytes.IndexByte(rest, 0); i >= 0 {
		rest = rest[:i]
	}
	return string(rest)
}

func ParseBinaryCookies(b []byte, now time.Time) ([]Cookie, error) {
	if len(b) < 8 || string(b[:4]) != "cook" {
		return nil, errors.New("not a Safari cookie file")
	}
	pages := int(binary.BigEndian.Uint32(b[4:]))
	off := 8 + 4*pages
	if pages < 0 || off > len(b) {
		return nil, errors.New("corrupt Safari cookie file")
	}
	var out []Cookie
	for p := range pages {
		size := int(binary.BigEndian.Uint32(b[8+4*p:]))
		if off+size > len(b) || size < 8 {
			break
		}
		page := b[off : off+size]
		off += size
		if !bytes.Equal(page[:4], []byte{0, 0, 1, 0}) {
			continue
		}
		n := int(binary.LittleEndian.Uint32(page[4:]))
		for i := range n {
			if 8+4*i+4 > len(page) {
				break
			}
			ro := binary.LittleEndian.Uint32(page[8+4*i:])
			if int(ro)+56 > len(page) {
				continue
			}
			rec := page[ro:]
			rsize := binary.LittleEndian.Uint32(rec)
			if rsize < 56 || int(rsize) > len(rec) {
				continue
			}
			rec = rec[:rsize]
			flags := binary.LittleEndian.Uint32(rec[8:])
			expires := math.Float64frombits(binary.LittleEndian.Uint64(rec[40:])) + 978307200
			if expires < float64(now.Unix()) {
				continue
			}
			c := Cookie{
				Host:     cstring(rec, binary.LittleEndian.Uint32(rec[16:])),
				Name:     cstring(rec, binary.LittleEndian.Uint32(rec[20:])),
				Path:     cstring(rec, binary.LittleEndian.Uint32(rec[24:])),
				Value:    cstring(rec, binary.LittleEndian.Uint32(rec[28:])),
				Expires:  expires,
				Secure:   flags&1 != 0,
				HTTPOnly: flags&4 != 0,
			}
			if c.Host == "" || c.Name == "" {
				continue
			}
			if c.Path == "" {
				c.Path = "/"
			}
			out = append(out, c)
		}
	}
	return out, nil
}

func (s Source) safariSession() (*Session, error) {
	home, _ := os.UserHomeDir()
	path := firstExisting(safariContainer("Safari", "SafariTabs.db"), filepath.Join(home, "Library", "Safari", "SafariTabs.db"))
	if path == "" {
		return nil, nil
	}
	out, err := sqliteJSON(path, safariTabsSQL)
	if err != nil || out == nil {
		return nil, err
	}
	return ParseSafariTabs(out)
}

var safariWindowTitles = map[string]bool{"": true, "local": true, "localprofile": true, "public": true}

func ParseSafariTabs(b []byte) (*Session, error) {
	var rows []struct {
		URL    string `json:"url"`
		Title  string `json:"title"`
		Parent int64  `json:"parent"`
		PTitle string `json:"ptitle"`
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, err
	}
	sess := &Session{}
	spaces := map[string]bool{}
	space := func(id, name string) string {
		if !spaces[id] {
			spaces[id] = true
			sess.Spaces = append(sess.Spaces, Space{ID: id, Name: name})
		}
		return id
	}
	for _, r := range rows {
		if !web(r.URL) {
			continue
		}
		kind := strings.ToLower(strings.TrimSpace(r.PTitle))
		t := Tab{URL: r.URL, Title: r.Title}
		switch {
		case kind == "private" || kind == "privatepinned":
			continue
		case kind == "pinned":
			t.Pinned, t.Essential = true, true
		case safariWindowTitles[kind]:
			t.Space = space("safari", "Safari")
		default:
			t.Space = space("group:"+r.PTitle, strings.TrimSpace(r.PTitle))
		}
		sess.Tabs = append(sess.Tabs, t)
	}
	return sess, nil
}
