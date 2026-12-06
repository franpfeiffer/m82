package shell

import (
	"net/url"
	"path/filepath"
	"slices"
	"sync/atomic"
	"time"

	"github.com/energye/cef/cef"
	cefTypes "github.com/energye/cef/cef/types"
	"github.com/energye/lcl/lcl"

	"m82/internal/adblock"
)

type blocker struct {
	filter  atomic.Pointer[adblock.Filter]
	off     atomic.Bool
	allowed atomic.Pointer[map[string]bool]
	checked time.Time
}

func (b *blocker) blocks(request, page string) bool {
	if b.off.Load() {
		return false
	}
	f := b.filter.Load()
	if f == nil {
		return false
	}
	if a := b.allowed.Load(); a != nil && (*a)[siteKey(page)] {
		return false
	}
	return f.Blocks(request, page)
}

func siteKey(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return ""
	}
	return adblock.Site(u.Hostname())
}

func (s *Shell) filterDir() string {
	return filepath.Join(s.store.Dir, "filters")
}

func (s *Shell) startBlocker() {
	s.blocker.off.Store(s.settings.AdBlockOff)
	s.syncAllowed()
	dir := s.filterDir()
	s.blocker.checked = time.Now()
	go func() {
		s.blocker.filter.Store(adblock.Load(dir))
		if adblock.Stale(dir) {
			_ = adblock.Refresh(dir)
			s.blocker.filter.Store(adblock.Load(dir))
		}
	}()
}

func (s *Shell) refreshBlocker() {
	if time.Since(s.blocker.checked) < 12*time.Hour {
		return
	}
	s.blocker.checked = time.Now()
	dir := s.filterDir()
	go func() {
		if adblock.Stale(dir) {
			_ = adblock.Refresh(dir)
			s.blocker.filter.Store(adblock.Load(dir))
		}
	}()
}

func (s *Shell) syncAllowed() {
	m := make(map[string]bool, len(s.settings.AdAllow))
	for _, site := range s.settings.AdAllow {
		m[site] = true
	}
	s.blocker.allowed.Store(&m)
}

func (s *Shell) blockAds(c cef.IChromium_150) {
	c.SetOnBeforeResourceLoad(func(sender lcl.IObject, browser cef.ICefBrowser, frame cef.ICefFrame, request cef.ICefRequest, callback cef.ICefCallback, result *cefTypes.TCefReturnValue) {
		if request == nil || request.GetResourceType() == cefTypes.RT_MAIN_FRAME {
			return
		}
		page := ""
		if browser != nil {
			if f := browser.GetMainFrame(); f != nil {
				page = f.GetUrl()
			}
		}
		if s.blocker.blocks(request.GetUrl(), page) {
			*result = cefTypes.RV_CANCEL
		}
	})
}

func (s *Shell) adCommands() []command {
	if s.settings.AdBlockOff {
		return []command{{"Turn On Ad Blocking", "ads:on"}}
	}
	out := []command{{"Turn Off Ad Blocking", "ads:off"}}
	if s.active != nil {
		if site := siteKey(s.active.URL); site != "" && webURL(s.active.URL) {
			if slices.Contains(s.settings.AdAllow, site) {
				out = append(out, command{"Block Ads on " + site, "ads:block"})
			} else {
				out = append(out, command{"Allow Ads on " + site, "ads:allow"})
			}
		}
	}
	return out
}

func (s *Shell) adCommand(arg string) {
	switch arg {
	case "on", "off":
		s.settings.AdBlockOff = arg == "off"
		s.blocker.off.Store(s.settings.AdBlockOff)
	case "allow", "block":
		if s.active == nil {
			return
		}
		site := siteKey(s.active.URL)
		s.settings.AdAllow = slices.DeleteFunc(s.settings.AdAllow, func(x string) bool { return x == site })
		if arg == "allow" {
			s.settings.AdAllow = append(s.settings.AdAllow, site)
		}
		s.syncAllowed()
	}
	_ = s.store.SaveSettings(s.settings)
	s.reload()
}

func webURL(u string) bool {
	p, err := url.Parse(u)
	return err == nil && (p.Scheme == "http" || p.Scheme == "https")
}
