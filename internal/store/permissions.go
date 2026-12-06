package store

import (
	"maps"
	"sort"
	"sync"
)

type Permissions struct {
	mu    sync.Mutex
	store *Store
	sites map[string]map[string]bool
}

func (s *Store) Permissions() *Permissions {
	p := &Permissions{store: s, sites: map[string]map[string]bool{}}
	s.read("permissions.json", &p.sites)
	if p.sites == nil {
		p.sites = map[string]map[string]bool{}
	}
	return p
}

func (p *Permissions) Decide(origin string, kinds []string) (allow, known bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	site := p.sites[origin]
	if len(kinds) == 0 {
		return false, false
	}
	for _, k := range kinds {
		v, ok := site[k]
		if !ok {
			return false, false
		}
		if !v {
			return false, true
		}
	}
	return true, true
}

func (p *Permissions) Set(origin string, kinds []string, allow bool) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	site := p.sites[origin]
	if site == nil {
		site = map[string]bool{}
		p.sites[origin] = site
	}
	for _, k := range kinds {
		site[k] = allow
	}
	return p.store.write("permissions.json", p.sites)
}

func (p *Permissions) Site(origin string) map[string]bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make(map[string]bool, len(p.sites[origin]))
	for k, v := range p.sites[origin] {
		out[k] = v
	}
	return out
}

func (p *Permissions) Kinds(origin string) []string {
	site := p.Site(origin)
	out := make([]string, 0, len(site))
	for k := range site {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (p *Permissions) Reset(origin string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.sites[origin]; !ok {
		return nil
	}
	delete(p.sites, origin)
	return p.store.write("permissions.json", p.sites)
}

func (p *Permissions) All() map[string]map[string]bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make(map[string]map[string]bool, len(p.sites))
	for origin, site := range p.sites {
		out[origin] = maps.Clone(site)
	}
	return out
}

func (p *Permissions) Replace(sites map[string]map[string]bool) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if maps.EqualFunc(p.sites, sites, maps.Equal) {
		return false
	}
	p.sites = sites
	_ = p.store.write("permissions.json", p.sites)
	return true
}
