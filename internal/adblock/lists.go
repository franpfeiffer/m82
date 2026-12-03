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

const maxAge = 7 * 24 * time.Hour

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
	tmp := dst + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, io.LimitReader(resp.Body, 32<<20)); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}
