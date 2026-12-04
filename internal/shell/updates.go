package shell

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const releasesURL = "https://api.github.com/repos/franpfeiffer/m82/releases/latest"

func (s *Shell) checkUpdate() {
	if s.version == "" || s.updateShown || time.Since(s.updateChecked) < 6*time.Hour {
		return
	}
	s.updateChecked = time.Now()
	current, skip := s.version, s.settings.SkipVersion
	go func() {
		tag, page, err := latestRelease()
		if err != nil {
			return
		}
		latest := strings.TrimPrefix(tag, "v")
		if !newer(latest, current) || latest == skip {
			return
		}
		later(func() {
			if s.updateShown {
				return
			}
			s.updateShown = true
			id := s.notify("m82 "+latest+" is available.", "What's new", func() { s.open(page, true) }, 0)
			s.noticeCode(id, upgradeCommand())
			s.onDismiss(id, func() {
				s.settings.SkipVersion = latest
				_ = s.store.SaveSettings(s.settings)
			})
		})
	}()
}

func upgradeCommand() string {
	switch runtime.GOOS {
	case "darwin":
		return "brew upgrade --cask m82"
	case "windows":
		return "scoop update m82"
	}
	return "brew upgrade m82"
}

func latestRelease() (tag, page string, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releasesURL, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", errors.New(resp.Status)
	}
	var r struct {
		Tag  string `json:"tag_name"`
		Page string `json:"html_url"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&r); err != nil {
		return "", "", err
	}
	if !strings.HasPrefix(r.Page, "https://github.com/franpfeiffer/m82/") {
		return "", "", errors.New("unexpected release page")
	}
	return r.Tag, r.Page, nil
}

func newer(a, b string) bool {
	pa, pb := parts(a), parts(b)
	if pa == nil || pb == nil {
		return false
	}
	for i := range 3 {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	return false
}

func parts(v string) []int {
	v, _, _ = strings.Cut(v, "-")
	f := strings.Split(v, ".")
	if len(f) != 3 {
		return nil
	}
	out := make([]int, 3)
	for i, x := range f {
		n, err := strconv.Atoi(x)
		if err != nil {
			return nil
		}
		out[i] = n
	}
	return out
}
