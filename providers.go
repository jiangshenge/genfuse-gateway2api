package main

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"
)

type providerTemplate struct {
	Schema  int    `json:"schema"`
	ID      string `json:"id"`
	Name    string `json:"name"`
	Service string `json:"service"`
	Base    string `json:"base"`
	BuiltIn bool   `json:"built_in,omitempty"`
}

var providerID = regexp.MustCompile("^[a-z][a-z0-9-]{1,39}$")

type providerLibrary struct {
	mu    sync.RWMutex
	items map[string]providerTemplate
}

func newProviderLibrary() *providerLibrary {
	return &providerLibrary{items: map[string]providerTemplate{
		"deepseek": {1, "deepseek", "DeepSeek", "primary", "https://api.deepseek.com", true},
		"openai":   {1, "openai", "OpenAI", "primary", "https://api.openai.com/v1", true},
	}}
}

func (p *providerLibrary) get(id string) (providerTemplate, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	v, ok := p.items[id]
	return v, ok
}

func (p *providerLibrary) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		p.mu.RLock()
		items := make([]providerTemplate, 0, len(p.items))
		for _, v := range p.items {
			items = append(items, v)
		}
		p.mu.RUnlock()
		sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(items)
	case http.MethodPost:
		var item providerTemplate
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		d.DisallowUnknownFields()
		if d.Decode(&item) != nil || d.Decode(new(any)) != io.EOF || item.Schema != 1 ||
			item.BuiltIn || !providerID.MatchString(item.ID) || (item.Service != "primary" && item.Service != "video") ||
			strings.TrimSpace(item.Name) == "" || utf8.RuneCountInString(item.Name) > 80 || strings.ContainsAny(item.Name, "\r\n\t") {
			failure(w, 400, "invalid_provider_template")
			return
		}
		up, err := readUpstream(item.Base, "not-a-secret")
		if err != nil || up == nil || up.base.Scheme != "https" || up.base.Port() != "" && up.base.Port() != "443" {
			failure(w, 400, "invalid_provider_endpoint")
			return
		}
		p.mu.Lock()
		defer p.mu.Unlock()
		if _, exists := p.items[item.ID]; exists {
			failure(w, 409, "provider_already_exists")
			return
		}
		if len(p.items) >= 64 {
			failure(w, 409, "provider_catalog_full")
			return
		}
		p.items[item.ID] = item
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(item)
	default:
		w.Header().Set("Allow", "GET, POST")
		failure(w, 405, "method_not_allowed")
	}
}
