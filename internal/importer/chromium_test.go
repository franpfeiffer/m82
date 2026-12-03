package importer

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
	"unicode/utf16"
)

func encryptCBC(key, plain []byte) []byte {
	pad := aes.BlockSize - len(plain)%aes.BlockSize
	plain = append(append([]byte{}, plain...), bytes.Repeat([]byte{byte(pad)}, pad)...)
	block, _ := aes.NewCipher(key)
	out := make([]byte, len(plain))
	cipher.NewCBCEncrypter(block, bytes.Repeat([]byte{' '}, 16)).CryptBlocks(out, plain)
	return append([]byte("v10"), out...)
}

func TestChromiumCookiesAndLogins(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("sqlite3 not installed")
	}
	key := cbcKey([]byte("keychain secret"), 1003)
	dec := cbcDecryptor(map[string][][]byte{"v10": {key}}, true)
	hash := sha256.Sum256([]byte(".example.com"))
	sid := hex.EncodeToString(encryptCBC(key, append(hash[:], "s3cret"...)))
	future := (time.Now().Add(24*time.Hour).Unix() + 11644473600) * 1_000_000
	dir := t.TempDir()
	db := filepath.Join(dir, "Cookies")
	sql := fmt.Sprintf(`CREATE TABLE meta (key TEXT, value TEXT); INSERT INTO meta VALUES ('version', '24');
CREATE TABLE cookies (host_key TEXT, name TEXT, value TEXT, encrypted_value BLOB, path TEXT, expires_utc INTEGER, is_secure INTEGER, is_httponly INTEGER, samesite INTEGER);
INSERT INTO cookies VALUES ('.example.com', 'sid', '', X'%s', '/', %d, 1, 1, 1);
INSERT INTO cookies VALUES ('plain.example', 'p', 'visible', X'', '', 0, 0, 0, -1);
INSERT INTO cookies VALUES ('old.example', 'o', 'x', X'', '/', 1000, 0, 0, 0);
INSERT INTO cookies VALUES ('bad.example', 'b', '', X'763130DEADBEEF', '/', 0, 0, 0, 0);`, sid, future)
	if out, err := exec.Command("sqlite3", db, sql).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	out, err := sqliteJSON(db, chromiumCookiesSQL)
	if err != nil {
		t.Fatal(err)
	}
	cookies, err := ParseChromiumCookies(out, 24, dec, time.Now())
	if err == nil {
		t.Fatal("undecryptable cookie not reported")
	}
	if len(cookies) != 2 {
		t.Fatalf("cookies %+v", cookies)
	}
	c := cookies[0]
	if c.Value != "s3cret" || !c.Secure || !c.HTTPOnly || c.SameSite != "Lax" || c.Expires < float64(time.Now().Unix()) {
		t.Fatalf("decrypted cookie %+v", c)
	}
	if cookies[1].Value != "visible" || cookies[1].Path != "/" || cookies[1].SameSite != "" {
		t.Fatalf("plain cookie %+v", cookies[1])
	}

	logins := filepath.Join(dir, "Login Data")
	sql = fmt.Sprintf(`CREATE TABLE logins (origin_url TEXT, username_value TEXT, password_value BLOB, blacklisted_by_user INTEGER);
INSERT INTO logins VALUES ('https://example.com/login', 'fran', X'%s', 0);
INSERT INTO logins VALUES ('https://never.example/', '', X'', 1);
INSERT INTO logins VALUES ('android://app', 'x', X'%s', 0);`, hex.EncodeToString(encryptCBC(key, []byte("hunter2"))), hex.EncodeToString(encryptCBC(key, []byte("y"))))
	if out, err := exec.Command("sqlite3", logins, sql).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	out, err = sqliteJSON(logins, chromiumLoginsSQL)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseChromiumLogins(out, dec)
	if err != nil || len(got) != 1 || got[0] != (Login{URL: "https://example.com/login", Username: "fran", Password: "hunter2"}) {
		t.Fatalf("logins %+v %v", got, err)
	}
}

func TestDecryptGCM(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	block, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(block)
	nonce := bytes.Repeat([]byte{1}, 12)
	sealed := gcm.Seal(append([]byte{}, nonce...), nonce, []byte("value"), nil)
	if out, err := decryptGCM(key, sealed); err != nil || string(out) != "value" {
		t.Fatalf("%q %v", out, err)
	}
	if _, err := decryptGCM(key, sealed[:10]); err == nil {
		t.Fatal("short input accepted")
	}
}

type snss struct{ b []byte }

func newSNSS() *snss {
	return &snss{b: []byte("SNSS\x03\x00\x00\x00")}
}

func (s *snss) cmd(id byte, payload []byte) {
	s.b = binary.LittleEndian.AppendUint16(s.b, uint16(len(payload)+1))
	s.b = append(append(s.b, id), payload...)
}

func ints(v ...int32) []byte {
	var b []byte
	for _, x := range v {
		b = binary.LittleEndian.AppendUint32(b, uint32(x))
	}
	return b
}

func align(b []byte) []byte {
	for len(b)%4 != 0 {
		b = append(b, 0)
	}
	return b
}

func pickleOf(fields ...[]byte) []byte {
	var body []byte
	for _, f := range fields {
		body = append(body, f...)
	}
	return append(binary.LittleEndian.AppendUint32(nil, uint32(len(body))), body...)
}

func pstr(s string) []byte {
	return align(append(ints(int32(len(s))), s...))
}

func pstr16(s string) []byte {
	u := utf16.Encode([]rune(s))
	b := ints(int32(len(u)))
	for _, c := range u {
		b = binary.LittleEndian.AppendUint16(b, c)
	}
	return align(b)
}

func (s *snss) nav(tab, index int32, url, title string) {
	s.cmd(6, pickleOf(ints(tab, index), pstr(url), pstr16(title), pstr("state")))
}

func TestParseSNSS(t *testing.T) {
	s := newSNSS()
	s.cmd(0, ints(1, 10))
	s.cmd(2, ints(10, 1))
	s.nav(10, 0, "https://old.example/", "Old")
	s.nav(10, 1, "https://news.example/", "News ✓")
	s.cmd(7, ints(10, 1))
	s.cmd(0, ints(1, 11))
	s.cmd(2, ints(11, 0))
	s.nav(11, 0, "https://mail.example/", "Mail")
	s.cmd(12, append(ints(11), 1, 0, 0, 0))
	s.cmd(0, ints(1, 12))
	s.cmd(2, ints(12, 2))
	s.nav(12, 0, "https://a.example/", "A")
	s.nav(12, 1, "https://b.example/", "B")
	s.nav(12, 2, "https://c.example/", "C")
	s.cmd(7, ints(12, 2))
	s.cmd(24, ints(12, 1, 1))
	group := append(append(ints(12, 0), binary.LittleEndian.AppendUint64(binary.LittleEndian.AppendUint64(nil, 0xAB), 0xCD)...), 1, 0, 0, 0, 0, 0, 0, 0)
	s.cmd(25, group)
	s.cmd(27, pickleOf(binary.LittleEndian.AppendUint64(binary.LittleEndian.AppendUint64(nil, 0xAB), 0xCD), pstr16("Research"), ints(3), ints(1)))
	s.cmd(0, ints(1, 13))
	s.nav(13, 0, "https://closed.example/", "Closed")
	s.cmd(16, append(ints(13), make([]byte, 12)...))
	s.cmd(0, ints(2, 14))
	s.nav(14, 0, "https://gone.example/", "Gone window")
	s.cmd(17, append(ints(2), make([]byte, 12)...))
	s.cmd(0, ints(1, 15))
	s.cmd(2, ints(15, 3))
	s.nav(15, 0, "chrome://settings", "Settings")

	sess, err := ParseSNSS(s.b)
	if err != nil {
		t.Fatal(err)
	}
	want := []Tab{
		{URL: "https://mail.example/", Title: "Mail", Pinned: true, Essential: true},
		{URL: "https://news.example/", Title: "News ✓"},
		{URL: "https://c.example/", Title: "C", Folder: "00000000000000ab00000000000000cd"},
	}
	if len(sess.Tabs) != len(want) {
		t.Fatalf("tabs %+v", sess.Tabs)
	}
	for i := range want {
		if sess.Tabs[i] != want[i] {
			t.Errorf("tab %d = %+v, want %+v", i, sess.Tabs[i], want[i])
		}
	}
	if len(sess.Folders) != 1 || sess.Folders[0].Name != "Research" || !sess.Folders[0].Collapsed {
		t.Fatalf("folders %+v", sess.Folders)
	}
	if _, err := ParseSNSS([]byte("SNSS\x05\x00\x00\x00")); err != errSessionEncrypted {
		t.Fatalf("encrypted file: %v", err)
	}
	if _, err := ParseSNSS(append(s.b[:len(s.b)-3], 0xff)); err != nil {
		t.Fatalf("truncated file should parse what it can: %v", err)
	}
}

const arcSidebar = `{"sidebar": {"containers": [
  {"global": {}},
  {
    "topAppsContainerIDs": [{"default": {}}, "top"],
    "spaces": ["s1", {"id": "s1", "title": "Work", "containerIDs": ["pinned", "p1", "unpinned", "u1"]},
               "s2", {"id": "s2", "title": "", "containerIDs": ["pinned", "p2"]}],
    "items": [
      "top", {"id": "top", "childrenIds": ["fav"]},
      "fav", {"id": "fav", "parentID": "top", "data": {"tab": {"savedURL": "https://mail.example/", "savedTitle": "Mail"}}},
      "p1", {"id": "p1", "childrenIds": ["t1", "f1"]},
      "t1", {"id": "t1", "parentID": "p1", "title": "Renamed", "data": {"tab": {"savedURL": "https://docs.example/", "savedTitle": "Docs"}}},
      "f1", {"id": "f1", "parentID": "p1", "title": "Projects", "childrenIds": ["f2", "split"], "data": {"list": {}}},
      "f2", {"id": "f2", "parentID": "f1", "title": "Inner", "childrenIds": ["t2"], "data": {"list": {}}},
      "t2", {"id": "t2", "parentID": "f2", "data": {"tab": {"savedURL": "https://deep.example/", "savedTitle": "Deep"}}},
      "split", {"id": "split", "parentID": "f1", "childrenIds": ["t3"], "data": {"splitView": {}}},
      "t3", {"id": "t3", "parentID": "split", "data": {"tab": {"savedURL": "https://split.example/", "savedTitle": "Split"}}},
      "u1", {"id": "u1"},
      "t4", {"id": "t4", "parentID": "u1", "data": {"tab": {"savedURL": "https://open.example/", "savedTitle": "Open"}}},
      "p2", {"id": "p2", "childrenIds": []}
    ]
  },
  {"littleBrowser": {}}, {"items": []}
]}}`

func TestParseArcSidebar(t *testing.T) {
	sess, err := ParseArcSidebar([]byte(arcSidebar))
	if err != nil {
		t.Fatal(err)
	}
	if len(sess.Spaces) != 2 || sess.Spaces[0].Name != "Work" || sess.Spaces[1].Name != "Space 2" {
		t.Fatalf("spaces %+v", sess.Spaces)
	}
	want := []Tab{
		{URL: "https://mail.example/", Title: "Mail", Pinned: true, Essential: true},
		{URL: "https://docs.example/", Title: "Renamed", Space: "s1", Pinned: true},
		{URL: "https://deep.example/", Title: "Deep", Space: "s1", Folder: "f1", Pinned: true},
		{URL: "https://split.example/", Title: "Split", Space: "s1", Folder: "f1", Pinned: true},
		{URL: "https://open.example/", Title: "Open", Space: "s1"},
	}
	if len(sess.Tabs) != len(want) {
		t.Fatalf("tabs %+v", sess.Tabs)
	}
	for i := range want {
		if sess.Tabs[i] != want[i] {
			t.Errorf("tab %d = %+v, want %+v", i, sess.Tabs[i], want[i])
		}
	}
	if len(sess.Folders) != 1 || sess.Folders[0] != (Folder{ID: "f1", Name: "Projects", Space: "s1"}) {
		t.Fatalf("folders %+v", sess.Folders)
	}
}

func binaryCookie(domain, name, path, value string, flags uint32, expires float64) []byte {
	head := 56
	strs := []string{domain, name, path, value}
	offsets := make([]uint32, 4)
	off := uint32(head)
	for i, s := range strs {
		offsets[i] = off
		off += uint32(len(s) + 1)
	}
	b := binary.LittleEndian.AppendUint32(nil, off)
	b = binary.LittleEndian.AppendUint32(b, 0)
	b = binary.LittleEndian.AppendUint32(b, flags)
	b = binary.LittleEndian.AppendUint32(b, 0)
	for _, o := range offsets {
		b = binary.LittleEndian.AppendUint32(b, o)
	}
	b = append(b, make([]byte, 8)...)
	b = binary.LittleEndian.AppendUint64(b, math.Float64bits(expires-978307200))
	b = binary.LittleEndian.AppendUint64(b, math.Float64bits(0))
	for _, s := range strs {
		b = append(append(b, s...), 0)
	}
	return b
}

func TestParseBinaryCookies(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	recs := [][]byte{
		binaryCookie(".example.com", "sid", "/", "abc", 1|4, 1_900_000_000),
		binaryCookie("old.example", "o", "/", "x", 0, 1_000_000_000),
		binaryCookie("host.example", "h", "", "v", 0, 1_900_000_000),
	}
	page := []byte{0, 0, 1, 0}
	page = binary.LittleEndian.AppendUint32(page, uint32(len(recs)))
	off := 8 + 4*len(recs) + 4
	for _, r := range recs {
		page = binary.LittleEndian.AppendUint32(page, uint32(off))
		off += len(r)
	}
	page = append(page, 0, 0, 0, 0)
	for _, r := range recs {
		page = append(page, r...)
	}
	file := append([]byte("cook"), binary.BigEndian.AppendUint32(nil, 1)...)
	file = binary.BigEndian.AppendUint32(file, uint32(len(page)))
	file = append(file, page...)
	got, err := ParseBinaryCookies(file, now)
	if err != nil {
		t.Fatal(err)
	}
	want := []Cookie{
		{Name: "sid", Value: "abc", Host: ".example.com", Path: "/", Expires: 1_900_000_000, Secure: true, HTTPOnly: true},
		{Name: "h", Value: "v", Host: "host.example", Path: "/", Expires: 1_900_000_000},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %+v", got)
	}
	if _, err := ParseBinaryCookies([]byte("nope"), now); err == nil {
		t.Fatal("bad magic accepted")
	}
}

func TestParseSafariTabs(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("sqlite3 not installed")
	}
	db := filepath.Join(t.TempDir(), "SafariTabs.db")
	sql := `CREATE TABLE bookmarks (id INTEGER PRIMARY KEY, parent INTEGER, type INTEGER, subtype INTEGER, title TEXT, url TEXT, order_index INTEGER, deleted INTEGER, date_closed REAL);
INSERT INTO bookmarks VALUES (1, 0, 1, 2, 'LocalProfile', '', 0, 0, NULL), (2, 1, 1, 0, 'Trip', '', 1, 0, NULL), (3, 1, 1, 0, 'pinned', '', 2, 0, NULL), (4, 1, 1, 0, 'private', '', 3, 0, NULL), (5, 1, 1, 0, 'Local', '', 4, 0, NULL);
INSERT INTO bookmarks VALUES (10, 2, 0, 0, 'Flights', 'https://flights.example/', 1, 0, NULL), (11, 2, 0, 0, 'Hotel', 'https://hotel.example/', 0, 0, NULL), (12, 3, 0, 0, 'Mail', 'https://mail.example/', 0, 0, NULL), (13, 4, 0, 0, 'Secret', 'https://secret.example/', 0, 0, NULL), (14, 5, 0, 0, 'News', 'https://news.example/', 0, 0, NULL), (15, 5, 0, 0, 'Closed', 'https://closed.example/', 1, 0, 700000000), (16, 5, 0, 0, 'Deleted', 'https://deleted.example/', 2, 1, NULL);`
	if out, err := exec.Command("sqlite3", db, sql).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	out, err := sqliteJSON(db, safariTabsSQL)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := ParseSafariTabs(out)
	if err != nil {
		t.Fatal(err)
	}
	want := []Tab{
		{URL: "https://hotel.example/", Title: "Hotel", Space: "group:Trip"},
		{URL: "https://flights.example/", Title: "Flights", Space: "group:Trip"},
		{URL: "https://mail.example/", Title: "Mail", Pinned: true, Essential: true},
		{URL: "https://news.example/", Title: "News", Space: "safari"},
	}
	if len(sess.Tabs) != len(want) {
		t.Fatalf("tabs %+v", sess.Tabs)
	}
	for i := range want {
		if sess.Tabs[i] != want[i] {
			t.Errorf("tab %d = %+v, want %+v", i, sess.Tabs[i], want[i])
		}
	}
	if len(sess.Spaces) != 2 || sess.Spaces[0].Name != "Trip" || sess.Spaces[1].Name != "Safari" {
		t.Fatalf("spaces %+v", sess.Spaces)
	}
}
