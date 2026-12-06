package syncer

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

const (
	dirName    = "m82 Sync"
	configName = "sync.json"
	ext        = ".m82"
	iterations = 600_000
	checkText  = "m82-sync"
	tombstone  = 90 * 24 * time.Hour
	maxFile    = 32 << 20
	maxSkew    = 24 * time.Hour
)

var (
	ErrWrongPassphrase = errors.New("wrong passphrase")
	ErrNotSetUp        = errors.New("this folder has no m82 sync data")
)

type Record struct {
	V  json.RawMessage `json:"v,omitempty"`
	M  int64           `json:"m"`
	D  bool            `json:"d,omitempty"`
	By string          `json:"b,omitempty"`
}

type Records map[string]Record

type Tab struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

type Payload struct {
	Device  string  `json:"device"`
	Name    string  `json:"name"`
	Updated int64   `json:"updated"`
	Records Records `json:"records"`
	Tabs    []Tab   `json:"tabs,omitempty"`
}

type config struct {
	Version int    `json:"version"`
	Salt    []byte `json:"salt"`
	Check   []byte `json:"check"`
}

func Folder(dir string) string {
	if filepath.Base(dir) == dirName {
		return dir
	}
	return filepath.Join(dir, dirName)
}

func Exists(dir string) bool {
	if Remote(dir) {
		return false
	}
	_, err := os.Stat(filepath.Join(Folder(dir), configName))
	return err == nil
}

func derive(pass string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, pass, salt, iterations, 32)
}

func Create(dir, pass string) ([]byte, error) {
	if Remote(dir) {
		return createRemote(dir, pass)
	}
	if Exists(dir) {
		return Unlock(dir, pass)
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	key, err := derive(pass, salt)
	if err != nil {
		return nil, err
	}
	check, err := seal(key, []byte(checkText))
	if err != nil {
		return nil, err
	}
	b, err := json.Marshal(config{Version: 1, Salt: salt, Check: check})
	if err != nil {
		return nil, err
	}
	folder := Folder(dir)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return nil, err
	}
	return key, writeFile(filepath.Join(folder, configName), b)
}

func Unlock(dir, pass string) ([]byte, error) {
	if Remote(dir) {
		return unlockRemote(dir, pass)
	}
	b, err := os.ReadFile(filepath.Join(Folder(dir), configName))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotSetUp
	}
	if err != nil {
		return nil, err
	}
	var c config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	key, err := derive(pass, c.Salt)
	if err != nil {
		return nil, err
	}
	plain, err := open(key, c.Check)
	if err != nil || string(plain) != checkText {
		return nil, ErrWrongPassphrase
	}
	return key, nil
}

func seal(key, plain []byte) ([]byte, error) {
	gcm, err := aead(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plain, nil), nil
}

func open(key, b []byte) ([]byte, error) {
	gcm, err := aead(key)
	if err != nil {
		return nil, err
	}
	n := gcm.NonceSize()
	if len(b) < n {
		return nil, errors.New("corrupt sync data")
	}
	return gcm.Open(nil, b[:n], b[n:], nil)
}

func aead(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func Seal(key []byte, v any) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return seal(key, b)
}

func Open(key, b []byte, v any) error {
	plain, err := open(key, b)
	if err != nil {
		return err
	}
	return json.Unmarshal(plain, v)
}

func writeFile(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		_ = os.Remove(f.Name())
	}
	return err
}

func Write(dir string, key []byte, p Payload) error {
	if Remote(dir) {
		return writeRemote(dir, key, p)
	}
	b, err := Seal(key, p)
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(Folder(dir), p.Device+ext), b)
}

type cached struct {
	mod  time.Time
	size int64
	p    Payload
}

type Reader struct {
	cache map[string]cached
}

func (r *Reader) Read(dir string, key []byte, self string) ([]Payload, error) {
	if r.cache == nil {
		r.cache = map[string]cached{}
	}
	if Remote(dir) {
		return r.readRemote(dir, key, self)
	}
	folder := Folder(dir)
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	var out []Payload
	var errs []error
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") && strings.HasSuffix(name, ext+".icloud") {
			download(filepath.Join(folder, name))
			continue
		}
		if e.IsDir() || !strings.HasSuffix(name, ext) || strings.TrimSuffix(name, ext) == self {
			continue
		}
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() || info.Size() > maxFile {
			continue
		}
		path := filepath.Join(folder, name)
		if c, ok := r.cache[path]; ok && c.mod.Equal(info.ModTime()) && c.size == info.Size() {
			out = append(out, c.p)
			continue
		}
		b, err := os.ReadFile(path)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		var p Payload
		if err := Open(key, b, &p); err != nil {
			errs = append(errs, errors.New(name+": "+err.Error()))
			continue
		}
		r.cache[path] = cached{info.ModTime(), info.Size(), p}
		out = append(out, p)
	}
	return out, errors.Join(errs...)
}

func download(placeholder string) {
	if runtime.GOOS != "darwin" {
		return
	}
	if bin, err := exec.LookPath("brctl"); err == nil {
		cmd := exec.Command(bin, "download", placeholder)
		if cmd.Start() == nil {
			go cmd.Wait()
		}
	}
}

func wins(a, b Record) bool {
	return a.M > b.M || a.M == b.M && a.By > b.By
}

func (r Records) Update(local map[string]json.RawMessage, deletable func(string) bool, now int64, by string) bool {
	changed := false
	for k, v := range local {
		old, ok := r[k]
		if ok && !old.D && bytes.Equal(old.V, v) {
			continue
		}
		r[k] = Record{V: v, M: max(now, old.M+1), By: by}
		changed = true
	}
	for k, old := range r {
		if _, ok := local[k]; ok || old.D || !deletable(k) {
			continue
		}
		r[k] = Record{M: max(now, old.M+1), D: true, By: by}
		changed = true
	}
	return changed
}

func (r Records) Merge(other Records) bool {
	changed := false
	limit := time.Now().Add(maxSkew).UnixMilli()
	for k, o := range other {
		if o.M > limit {
			continue
		}
		if cur, ok := r[k]; !ok || wins(o, cur) {
			r[k] = o
			changed = true
		}
	}
	return changed
}

func (r Records) Live(prefix string) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	for k, v := range r {
		if !v.D && strings.HasPrefix(k, prefix) {
			out[strings.TrimPrefix(k, prefix)] = v.V
		}
	}
	return out
}

func (r Records) Deleted(prefix string) []string {
	var out []string
	for k, v := range r {
		if v.D && strings.HasPrefix(k, prefix) {
			out = append(out, strings.TrimPrefix(k, prefix))
		}
	}
	return out
}

func (r Records) Prune(now time.Time) {
	cutoff := now.Add(-tombstone).UnixMilli()
	for k, v := range r {
		if v.D && v.M < cutoff {
			delete(r, k)
		}
	}
}

func (r Records) Limit(prefix string, n int, rank func(json.RawMessage) int64) {
	var keys []string
	for k, v := range r {
		if !v.D && strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	if len(keys) <= n {
		return
	}
	score := make(map[string]int64, len(keys))
	for _, k := range keys {
		score[k] = rank(r[k].V)
	}
	slices.SortFunc(keys, func(a, b string) int {
		if score[a] != score[b] {
			if score[a] > score[b] {
				return -1
			}
			return 1
		}
		return strings.Compare(a, b)
	})
	for _, k := range keys[n:] {
		delete(r, k)
	}
}

func (r Records) Clone() Records {
	out := make(Records, len(r))
	for k, v := range r {
		out[k] = v
	}
	return out
}

func Fingerprint(v any) [32]byte {
	b, _ := json.Marshal(v)
	return sha256.Sum256(b)
}
