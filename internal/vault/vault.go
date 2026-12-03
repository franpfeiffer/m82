package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type Credential struct {
	Origin   string `json:"origin"`
	Username string `json:"username"`
	Password string `json:"password"`
	Used     int64  `json:"used"`
}

type contents struct {
	Credentials []Credential      `json:"credentials"`
	Never       map[string]bool   `json:"never"`
	Secrets     map[string][]byte `json:"secrets,omitempty"`
}

type Vault struct {
	mu     sync.Mutex
	path   string
	key    func() ([]byte, error)
	loaded bool
	data   contents
}

func Open(dir string, key func() ([]byte, error)) *Vault {
	return &Vault{path: filepath.Join(dir, "passwords.bin"), key: key}
}

func (v *Vault) load() error {
	if v.loaded {
		return nil
	}
	v.data = contents{Never: map[string]bool{}}
	raw, err := os.ReadFile(v.path)
	if errors.Is(err, os.ErrNotExist) {
		v.loaded = true
		return nil
	}
	if err != nil {
		return err
	}
	gcm, err := v.cipher()
	if err != nil {
		return err
	}
	n := gcm.NonceSize()
	if len(raw) < n {
		return errors.New("vault: corrupt file")
	}
	plain, err := gcm.Open(nil, raw[:n], raw[n:], nil)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(plain, &v.data); err != nil {
		return err
	}
	if v.data.Never == nil {
		v.data.Never = map[string]bool{}
	}
	v.loaded = true
	return nil
}

func (v *Vault) save() error {
	gcm, err := v.cipher()
	if err != nil {
		return err
	}
	plain, err := json.Marshal(v.data)
	if err != nil {
		return err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	tmp := v.path + ".tmp"
	if err := os.WriteFile(tmp, gcm.Seal(nonce, nonce, plain, nil), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, v.path)
}

func (v *Vault) cipher() (cipher.AEAD, error) {
	k, err := v.key()
	if err != nil {
		return nil, err
	}
	if len(k) != 32 {
		return nil, errors.New("vault: bad key")
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func (v *Vault) Lookup(origin string) ([]Credential, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.load(); err != nil {
		return nil, err
	}
	var out []Credential
	for _, c := range v.data.Credentials {
		if c.Origin == origin {
			out = append(out, c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Used > out[j].Used })
	return out, nil
}

func (v *Vault) Known(origin, username, password string) (same, never bool, err error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.load(); err != nil {
		return false, false, err
	}
	if v.data.Never[origin] {
		return false, true, nil
	}
	for _, c := range v.data.Credentials {
		if c.Origin == origin && c.Username == username {
			return c.Password == password, false, nil
		}
	}
	return false, false, nil
}

func (v *Vault) Save(c Credential) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.load(); err != nil {
		return err
	}
	c.Used = time.Now().Unix()
	for i, x := range v.data.Credentials {
		if x.Origin == c.Origin && x.Username == c.Username {
			v.data.Credentials[i] = c
			return v.save()
		}
	}
	v.data.Credentials = append(v.data.Credentials, c)
	delete(v.data.Never, c.Origin)
	return v.save()
}

func (v *Vault) Import(list []Credential) (int, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.load(); err != nil {
		return 0, err
	}
	added := 0
	for _, c := range list {
		known := false
		for i, x := range v.data.Credentials {
			if x.Origin == c.Origin && x.Username == c.Username {
				v.data.Credentials[i].Password = c.Password
				known = true
				break
			}
		}
		if !known {
			v.data.Credentials = append(v.data.Credentials, c)
			added++
		}
		delete(v.data.Never, c.Origin)
	}
	return added, v.save()
}

func (v *Vault) Touch(origin, username string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.load() != nil {
		return
	}
	for i, x := range v.data.Credentials {
		if x.Origin == origin && x.Username == username {
			v.data.Credentials[i].Used = time.Now().Unix()
			_ = v.save()
			return
		}
	}
}

func (v *Vault) Never(origin string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.load(); err != nil {
		return err
	}
	v.data.Never[origin] = true
	return v.save()
}

func (v *Vault) Forget(origin string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.load(); err != nil {
		return err
	}
	kept := v.data.Credentials[:0]
	for _, c := range v.data.Credentials {
		if c.Origin != origin {
			kept = append(kept, c)
		}
	}
	v.data.Credentials = kept
	delete(v.data.Never, origin)
	return v.save()
}

func (v *Vault) Has(origin string) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.loaded {
		if _, err := os.Stat(v.path); err != nil {
			return false
		}
		if v.load() != nil {
			return false
		}
	}
	for _, c := range v.data.Credentials {
		if c.Origin == origin {
			return true
		}
	}
	return v.data.Never[origin]
}

func (v *Vault) All() ([]Credential, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.load(); err != nil {
		return nil, err
	}
	return append([]Credential(nil), v.data.Credentials...), nil
}

func (v *Vault) Replace(want []Credential) (bool, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.load(); err != nil {
		return false, err
	}
	type key struct{ origin, username string }
	used := map[key]int64{}
	current := map[key]string{}
	for _, c := range v.data.Credentials {
		used[key{c.Origin, c.Username}] = c.Used
		current[key{c.Origin, c.Username}] = c.Password
	}
	changed := len(want) != len(current)
	next := make([]Credential, 0, len(want))
	for _, c := range want {
		k := key{c.Origin, c.Username}
		if p, ok := current[k]; !ok || p != c.Password {
			changed = true
		}
		c.Used = used[k]
		next = append(next, c)
	}
	if !changed {
		return false, nil
	}
	v.data.Credentials = next
	return true, v.save()
}

func (v *Vault) Secret(name string) ([]byte, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.load(); err != nil {
		return nil, err
	}
	return v.data.Secrets[name], nil
}

func (v *Vault) SetSecret(name string, value []byte) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.load(); err != nil {
		return err
	}
	if value == nil {
		delete(v.data.Secrets, name)
	} else {
		if v.data.Secrets == nil {
			v.data.Secrets = map[string][]byte{}
		}
		v.data.Secrets[name] = value
	}
	return v.save()
}

func FileKey(dir string, protect, unprotect func([]byte) ([]byte, error)) func() ([]byte, error) {
	var once sync.Once
	var key []byte
	var err error
	return func() ([]byte, error) {
		once.Do(func() {
			path := filepath.Join(dir, "passwords.key")
			var raw []byte
			raw, err = os.ReadFile(path)
			if err == nil {
				key, err = unprotect(raw)
				return
			}
			if !errors.Is(err, os.ErrNotExist) {
				return
			}
			key = make([]byte, 32)
			if _, err = rand.Read(key); err != nil {
				return
			}
			if raw, err = protect(key); err != nil {
				return
			}
			err = os.WriteFile(path, raw, 0o600)
		})
		return key, err
	}
}

func Plain(b []byte) ([]byte, error) {
	return b, nil
}
