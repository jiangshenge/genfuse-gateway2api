package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
)

type officialProvider struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Base     string `json:"base"`
	Protocol string `json:"protocol"`
	Docs     string `json:"docs"`
}

var officialProviders = []officialProvider{
	{"openai", "OpenAI", "https://api.openai.com/v1", "openai", "https://developers.openai.com/api/reference/overview"},
	{"anthropic", "Anthropic Claude", "https://api.anthropic.com/v1", "anthropic", "https://platform.claude.com/docs/en/api/messages"},
	{"deepseek", "DeepSeek", "https://api.deepseek.com", "openai", "https://api-docs.deepseek.com/"},
	{"kimi", "月之暗面 Kimi", "https://api.moonshot.cn/v1", "openai", "https://platform.kimi.com/docs/get-api-key"},
	{"gemini", "Google Gemini", "https://generativelanguage.googleapis.com/v1beta/openai", "openai", "https://ai.google.dev/gemini-api/docs/openai"},
	{"grok", "Grok", "https://api.grok.com/v1", "openai", "https://docs.grok.com/developers/quickstart"},
	{"minimax", "MiniMax（中国站）", "https://api.minimax.cn/v1", "openai", "https://platform.minimax.cn/docs/api-reference/text-openai-api"},
	{"doubao", "火山方舟 · 豆包", "https://ark.cn-beijing.volces.com/api/v3", "openai", "https://docs.volcengine.com/docs/ark/compatible-with-openai-sdk?lang=zh"},
	{"glm", "智谱 GLM", "https://open.bigmodel.cn/api/paas/v4", "openai", "https://docs.bigmodel.cn/cn/guide/start/quick-start"},
}

type providerConnection struct {
	handler http.Handler
	standby *standbyTransport
}

type agentConnections struct {
	mu          sync.RWMutex
	key         string
	credentials map[string]providerConnection
	catalog     []officialProvider
}

func newAgentConnections(key string) *agentConnections {
	return &agentConnections{key: key, credentials: make(map[string]providerConnection), catalog: officialProviders}
}
func (a *agentConnections) lookup(id string) (officialProvider, bool) {
	for _, p := range a.catalog {
		if p.ID == id {
			return p, true
		}
	}
	return officialProvider{}, false
}
func (a *agentConnections) settings(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/panel/client-key" {
		if r.Method != http.MethodPost {
			failure(w, 405, "method_not_allowed")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"key": a.key})
		return
	}
	switch r.Method {
	case http.MethodGet:
	case http.MethodPost:
		var in struct {
			ID              string
			Key             string
			BackupKey       string
			AuthorizeBackup bool
			Disconnect      bool
		}
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
		d.DisallowUnknownFields()
		if d.Decode(&in) != nil || d.Decode(new(any)) != io.EOF || (in.Disconnect && (in.Key != "" || in.BackupKey != "" || in.AuthorizeBackup)) {
			failure(w, 400, "invalid_provider_credentials")
			return
		}
		p, ok := a.lookup(in.ID)
		if !ok {
			failure(w, 404, "unknown_provider")
			return
		}
		var conn providerConnection
		if !in.Disconnect {
			up, err := readUpstream(p.Base, strings.TrimSpace(in.Key))
			if err != nil || up == nil {
				failure(w, 400, "invalid_provider_credentials")
				return
			}
			key := strings.TrimSpace(in.BackupKey)
			if key != "" {
				if !in.AuthorizeBackup || key == up.key {
					failure(w, 400, "backup_authorization_required")
					return
				}
				if _, err := readUpstream(p.Base, key); err != nil {
					failure(w, 400, "invalid_provider_credentials")
					return
				}
				conn.standby = &standbyTransport{base: transport, key: key, protocol: p.Protocol}
				conn.handler = proxyWithTransport(up, p.Protocol, conn.standby)
			} else {
				if in.AuthorizeBackup {
					failure(w, 400, "invalid_provider_credentials")
					return
				}
				conn.handler = proxyWithProtocol(up, p.Protocol)
			}
		}
		a.mu.Lock()
		if in.Disconnect {
			delete(a.credentials, in.ID)
		} else {
			a.credentials[in.ID] = conn
		}
		a.mu.Unlock()
	default:
		failure(w, 405, "method_not_allowed")
		return
	}
	type display struct {
		officialProvider
		Connected bool   `json:"connected"`
		Backup    bool   `json:"backup"`
		Switches  uint64 `json:"switches"`
	}
	out := make([]display, 0, len(a.catalog))
	a.mu.RLock()
	for _, p := range a.catalog {
		conn := a.credentials[p.ID]
		var count uint64
		if conn.standby != nil {
			count = conn.standby.switches.Load()
		}
		out = append(out, display{p, conn.handler != nil, conn.standby != nil, count})
	}
	a.mu.RUnlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func (a *agentConnections) forward(w http.ResponseWriter, r *http.Request) {
	auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if r.Header.Get("Authorization") == auth {
		if auth != "" {
			failure(w, 401, "invalid_gateway_key")
			return
		}
		auth = r.Header.Get("X-Api-Key")
	} else if r.Header.Get("X-Api-Key") != "" {
		failure(w, 401, "invalid_gateway_key")
		return
	}
	got, want := sha256.Sum256([]byte(auth)), sha256.Sum256([]byte(a.key))
	if a.key == "" || subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
		failure(w, 401, "invalid_gateway_key")
		return
	}
	if r.Header.Get("Upgrade") != "" {
		failure(w, 400, "unsupported_request")
		return
	}
	id, path, ok := strings.Cut(strings.TrimPrefix(r.URL.Path, "/providers/"), "/")
	p, exists := a.lookup(id)
	if !ok || !exists {
		failure(w, 404, "unknown_provider")
		return
	}
	method := http.MethodPost
	switch path {
	case "v1/models":
		method = http.MethodGet
	case "v1/messages", "v1/messages/count_tokens":
		if p.Protocol != "anthropic" {
			failure(w, 404, "unsupported_provider_route")
			return
		}
	case "v1/chat/completions", "v1/responses", "v1/images/generations", "v1/images/edits":
		if p.Protocol != "openai" {
			failure(w, 404, "unsupported_provider_route")
			return
		}
	default:
		failure(w, 404, "unknown_route")
		return
	}
	if method != r.Method {
		w.Header().Set("Allow", method)
		failure(w, 405, "method_not_allowed")
		return
	}
	a.mu.RLock()
	h := a.credentials[id].handler
	a.mu.RUnlock()
	if h == nil {
		failure(w, 503, "upstream_not_configured")
		return
	}
	const limit = 64 << 20
	if r.ContentLength > limit {
		failure(w, 413, "request_too_large")
		return
	}
	local := r.Clone(r.Context())
	local.URL.Path = "/" + path
	if local.Body != nil {
		local.Body = http.MaxBytesReader(w, local.Body, limit)
	}
	h.ServeHTTP(w, local)
}
