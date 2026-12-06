package adblock

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"time"
)

var Lists = []string{
	"https://easylist.to/easylist/easylist.txt",
	"https://easylist.to/easylist/easyprivacy.txt",
}

const (
	maxAge  = 7 * 24 * time.Hour
	maxList = 32 << 20
)

func Load(dir string) *Filter {
	f := New()
	for _, u := range Lists {
		file, err := os.Open(filepath.Join(dir, path.Base(u)))
		if err != nil {
			continue
		}
		f.Parse(file)
		file.Close()
	}
	return f
}

func Stale(dir string) bool {
	for _, u := range Lists {
		info, err := os.Stat(filepath.Join(dir, path.Base(u)))
		if err != nil || time.Since(info.ModTime()) > maxAge {
			return true
		}
	}
	return false
}

func Refresh(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	var first error
	for _, u := range Lists {
		dst := filepath.Join(dir, path.Base(u))
		if info, err := os.Stat(dst); err == nil && time.Since(info.ModTime()) < maxAge {
			continue
		}
		if err := download(u, dst); err != nil && first == nil {
			first = err
		}
	}
	return first
}

func download(u, dst string) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", u, resp.Status)
	}
	out, err := os.CreateTemp(filepath.Dir(dst), ".list-*")
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(resp.Body, maxList+1))
	if err == nil && n > maxList {
		err = fmt.Errorf("%s: list is too big", u)
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(out.Name())
		return err
	}
	return os.Rename(out.Name(), dst)
}
