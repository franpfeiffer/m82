package syncer

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	maxRemote = 1_900_000
	remoteAPI = "/v1/"
)

var client = &http.Client{Timeout: 30 * time.Second}

func Remote(dir string) bool {
	return strings.HasPrefix(dir, "https://") || strings.HasPrefix(dir, "http://")
}

func Server(addr string) (string, error) {
	addr = strings.TrimSpace(addr)
	if !strings.Contains(addr, "://") {
		addr = "https://" + addr
	}
	u, err := url.Parse(addr)
	if err != nil || u.Host == "" {
		return "", errors.New("that isn't a server address")
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && local(u.Hostname())) {
		return "", errors.New("the server address must start with https://")
	}
	return u.Scheme + "://" + u.Host + strings.TrimRight(u.Path, "/"), nil
}

func local(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || ip != nil && ip.IsLoopback()
}

func remoteKey(server, pass string) ([]byte, error) {
	u, err := url.Parse(server)
	if err != nil {
		return nil, err
	}
	return derive(pass, []byte("m82 sync v1|"+strings.ToLower(u.Host)))
}

func tag(key []byte, label string) string {
	h := sha256.Sum256(append(append([]byte{}, key...), label...))
	return hex.EncodeToString(h[:])
}

type member struct {
	D string `json:"d"`
	U int64  `json:"u"`
}

func call(method, server string, key []byte, path string, body []byte) ([]byte, error) {
	req, err := http.NewRequest(method, server+remoteAPI+tag(key, "space")+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tag(key, "auth"))
	res, err := client.Do(req)
	if err != nil {
		return nil, errors.New("check the address and your connection")
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, maxFile))
	if err != nil {
		return nil, err
	}
	switch res.StatusCode {
	case http.StatusOK:
		return b, nil
	case http.StatusForbidden:
		return nil, ErrWrongPassphrase
	}
	msg := strings.TrimSpace(string(b))
	if len(msg) > 200 || msg == "" {
		msg = res.Status
	}
	return nil, fmt.Errorf("sync server: %s", msg)
}

func devices(server string, key []byte) ([]member, error) {
	b, err := call(http.MethodGet, server, key, "", nil)
	if err != nil {
		return nil, err
	}
	var out []member
	return out, json.Unmarshal(b, &out)
}

func createRemote(server, pass string) ([]byte, error) {
	key, err := remoteKey(server, pass)
	if err != nil {
		return nil, err
	}
	_, err = devices(server, key)
	return key, err
}

func unlockRemote(server, pass string) ([]byte, error) {
	key, err := remoteKey(server, pass)
	if err != nil {
		return nil, err
	}
	d, err := devices(server, key)
	if err == nil && len(d) == 0 {
		err = ErrWrongPassphrase
	}
	return key, err
}

func writeRemote(server string, key []byte, p Payload) error {
	var z bytes.Buffer
	w := gzip.NewWriter(&z)
	if err := json.NewEncoder(w).Encode(p); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	b, err := seal(key, z.Bytes())
	if err != nil {
		return err
	}
	if len(b) > maxRemote {
		return errors.New("sync data is too big for the sync server")
	}
	_, err = call(http.MethodPut, server, key, "/"+p.Device, b)
	return err
}

func (r *Reader) readRemote(server string, key []byte, self string) ([]Payload, error) {
	list, err := devices(server, key)
	if err != nil {
		return nil, err
	}
	var out []Payload
	var errs []error
	for _, d := range list {
		if d.D == self {
			continue
		}
		path := server + "#" + d.D
		if c, ok := r.cache[path]; ok && c.size == d.U {
			out = append(out, c.p)
			continue
		}
		b, err := call(http.MethodGet, server, key, "/"+d.D, nil)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		var p Payload
		if err := openRemote(key, b, &p); err != nil {
			errs = append(errs, errors.New(d.D+": "+err.Error()))
			continue
		}
		r.cache[path] = cached{size: d.U, p: p}
		out = append(out, p)
	}
	return out, errors.Join(errs...)
}

func openRemote(key, b []byte, v any) error {
	plain, err := open(key, b)
	if err != nil {
		return err
	}
	z, err := gzip.NewReader(bytes.NewReader(plain))
	if err != nil {
		return err
	}
	return json.NewDecoder(io.LimitReader(z, maxFile)).Decode(v)
}
