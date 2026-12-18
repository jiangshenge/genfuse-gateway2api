package main

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync/atomic"
)

//go:embed web-index.html web-app.css web-app.js
var webAssets embed.FS

func webHandler(host string, initial config) (http.Handler, error) {
	return webHandlerWithProfiles(host, initial, "")
}

func webHandlerWithProfiles(host string, initial config, customPath string) (http.Handler, error) {
	token, err := newGatewayKey()
	if err != nil {
		return nil, err
	}
	clientKey, err := newGatewayKey()
	if err != nil {
		return nil, err
	}
	agents := newAgentConnections(clientKey)
	if err := agents.loadCustom(customPath, host); err != nil {
		return nil, err
	}
	var usagePath string
	if customPath != "" {
		usagePath = filepath.Join(filepath.Dir(customPath), "usage.json")
	}
	ledger := newUsage(usagePath)
	agents.ledger = ledger
	home, err := webAssets.ReadFile("web-index.html")
	if err != nil {
		return nil, err
	}
	css, err := webAssets.ReadFile("web-app.css")
	if err != nil {
		return nil, err
	}
	js, err := webAssets.ReadFile("web-app.js")
	if err != nil {
		return nil, err
	}
	home = []byte(strings.Replace(string(home), "__PANEL_TOKEN__", token, 1))
	home = []byte(strings.Replace(string(home), "__GATEWAY_VERSION__", version, 1))
	origin := "http://" + host
	aliases := newAliasBook()
	providers := newProviderLibrary()
	type state struct {
		cfg config
		api http.Handler
	}
	var current atomic.Pointer[state]
	current.Store(&state{initial, handlerWithAliases(initial, aliases)})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host || r.URL.IsAbs() || r.URL.RawPath != "" {
			failure(w, http.StatusForbidden, "local_address_required")
			return
		}
		if strings.HasPrefix(r.URL.Path, "/providers/") {
			agents.forward(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/v1/") || r.URL.Path == "/healthz" {
			current.Load().api.ServeHTTP(w, usageSourceRequest(r, ledger, "default-primary"))
			return
		}
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src data: https: blob:; media-src blob:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		var asset []byte
		switch r.URL.Path {
		case "/":
			asset = home
			h.Set("Content-Type", "text/html; charset=utf-8")
		case "/ui.css":
			asset = css
			h.Set("Content-Type", "text/css; charset=utf-8")
		case "/ui.js":
			asset = js
			h.Set("Content-Type", "text/javascript; charset=utf-8")
		}
		if asset != nil {
			if r.Method != http.MethodGet {
				failure(w, 405, "method_not_allowed")
				return
			}
			_, _ = w.Write(asset)
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/panel/") {
			failure(w, 404, "unknown_route")
			return
		}
		if (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != origin) ||
			(r.Header.Get("Sec-Fetch-Site") != "" && r.Header.Get("Sec-Fetch-Site") != "same-origin") ||
			subtle.ConstantTimeCompare([]byte(r.Header.Get("X-GenFuse-Panel")), []byte(token)) != 1 {
			failure(w, 403, "invalid_panel_session")
			return
		}
		if r.URL.Path == "/panel/usage" {
			ledger.list(w, r, func(id string) string {
				switch id {
				case "default-primary":
					return "主服务（/v1）"
				case "default-video":
					return "视频服务（/v1）"
				case "other":
					return "其他历史供应商"
				}
				agents.mu.RLock()
				p, ok := agents.lookupLocked(id)
				agents.mu.RUnlock()
				if ok {
					return p.Name
				}
				return id
			})
			return
		}
		if r.URL.Path == "/panel/provider-reference" {
			if r.Method != http.MethodGet {
				failure(w, 405, "method_not_allowed")
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(otherProviderReferences)
			return
		}
		if r.URL.Path == "/panel/custom-client-providers" {
			agents.customSettings(w, r)
			return
		}
		if r.URL.Path == "/panel/client-connections" || r.URL.Path == "/panel/client-key" {
			agents.settings(w, r)
			return
		}
		if r.URL.Path == "/panel/client-models" && r.Method == http.MethodGet {
			id := r.URL.Query().Get("id")
			req := r.Clone(r.Context())
			req.URL.RawQuery = ""
			req.URL.Path = "/providers/" + id + "/v1/models"
			req.Header.Set("Authorization", "Bearer "+clientKey)
			req.Header.Del("X-Api-Key")
			agents.forward(w, req)
			return
		}
		if r.URL.Path == "/panel/model-aliases" {
			aliases.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/panel/providers" {
			providers.ServeHTTP(w, r)
			return
		}
		snapshot := current.Load()
		if r.URL.Path == "/panel/settings" {
			if r.Method == http.MethodPost {
				var in struct{ Service, Base, Key, Provider string }
				dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10))
				if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
					failure(w, 400, "invalid_settings")
					return
				}
				in.Base, in.Key = strings.TrimSpace(in.Base), strings.TrimSpace(in.Key)
				switch in.Service {
				case "primary", "video":
				default:
					failure(w, 400, "unknown_service")
					return
				}
				if in.Provider != "" {
					tpl, ok := providers.get(in.Provider)
					if !ok || tpl.Service != in.Service || in.Base != tpl.Base || in.Key == "" {
						failure(w, 400, "provider_configuration_mismatch")
						return
					}
				}
				up, err := readUpstream(in.Base, in.Key)
				if err != nil {
					failure(w, 400, err.Error())
					return
				}
				if up != nil && up.base.Host == host {
					failure(w, 400, "gateway_cannot_use_itself")
					return
				}
				for {
					snapshot = current.Load()
					c := snapshot.cfg
					if in.Service == "primary" {
						c.primary = up
					} else {
						c.video = up
					}
					next := &state{c, handlerWithAliases(c, aliases)}
					if current.CompareAndSwap(snapshot, next) {
						snapshot = next
						break
					}
				}
			} else if r.Method != http.MethodGet {
				failure(w, 405, "method_not_allowed")
				return
			}
			h.Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]bool{"primary": snapshot.cfg.primary != nil, "video": snapshot.cfg.video != nil})
			return
		}
		target := strings.TrimPrefix(r.URL.Path, "/panel")
		switch target {
		case "/v1/models", "/v1/chat/completions", "/v1/responses", "/v1/images/generations", "/v1/images/edits", "/v1/videos":
		default:
			if !videoJob.MatchString(target) {
				failure(w, 404, "unknown_route")
				return
			}
		}
		r = r.Clone(r.Context())
		r.URL.Path = target
		r.Header.Set("Authorization", "Bearer "+snapshot.cfg.key)
		snapshot.api.ServeHTTP(w, usageSourceRequest(r, ledger, "default-primary"))
	}), nil
}
