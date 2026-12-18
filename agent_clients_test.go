package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestScopedClientConnections(t *testing.T) {
	mock := func(id, header string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if got := r.Header.Get(header); got != id {
				t.Errorf("provider authorization: got %q; want %q", got, id)
			}
			for _, h := range []string{"Cookie", "X-GenFuse-Panel"} {
				if r.Header.Get(h) != "" {
					t.Errorf("unexpected header %s", h)
				}
			}
			if header == "X-Api-Key" && (r.Header.Get("Authorization") != "" || r.Header.Get("Anthropic-Version") != "2023-06-01") {
				t.Error("Anthropic headers incorrectly forwarded")
			}
			if r.URL.Path == "/v1/models" {
				io.WriteString(w, `{"data":[{"id":"mock-capable"}]}`)
				return
			}
			if r.URL.Path != "/v1/responses" && r.URL.Path != "/v1/chat/completions" &&
				r.URL.Path != "/v1/messages" && r.URL.Path != "/v1/messages/count_tokens" {
				t.Errorf("wrong path %s", r.URL.Path)
			}
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, "data: mock event\n\n")
		}))
	}
	o := mock("Bearer open-secret", "Authorization")
	defer o.Close()
	a := mock("anthropic-secret", "X-Api-Key")
	defer a.Close()
	agents := newAgentConnections("only-a-client-key")
	agents.catalog = []officialProvider{
		{"chat", "Mock Chat", o.URL + "/v1", "openai", ""},
		{"claude", "Mock Claude", a.URL + "/v1", "anthropic", ""},
	}
	settings := func(body string) *httptest.ResponseRecorder {
		out := httptest.NewRecorder()
		agents.settings(out, httptest.NewRequest("POST", "/panel/client-connections", strings.NewReader(body)))
		return out
	}
	for _, value := range []string{
		`{"id":"chat","key":"open-secret"}`,
		`{"id":"claude","key":"anthropic-secret"}`,
	} {
		out := settings(value)
		if out.Code != 200 || strings.Contains(out.Body.String(), "-secret") {
			t.Fatalf("unexpected result saving credentials: %d %s", out.Code, out.Body.String())
		}
	}
	if status := settings(`{"id":"chat","key":"new-secret","base":"https://irrelevant.example"}`).Code; status != 400 {
		t.Error("official endpoint must not accept caller overrides")
	}
	request := func(method, path, header, key string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(`{"model":"mock-capable","stream":true}`))
		if header != "" {
			r.Header.Set(header, key)
		}
		r.Header.Set("X-GenFuse-Panel", "private-panel-token")
		r.Header.Set("Cookie", "private=true")
		w := httptest.NewRecorder()
		agents.forward(w, r)
		return w
	}
	for _, tc := range []struct {
		method, path, header, key string
		code                      int
		contains                  string
	}{
		{"POST", "/providers/chat/v1/responses", "Authorization", "Bearer only-a-client-key", 200, "data: mock event"},
		{"POST", "/providers/chat/v1/chat/completions", "Authorization", "Bearer only-a-client-key", 200, "data: mock event"},
		{"POST", "/providers/claude/v1/messages", "X-Api-Key", "only-a-client-key", 200, "data: mock event"},
		{"POST", "/providers/claude/v1/messages/count_tokens", "Authorization", "Bearer only-a-client-key", 200, "data: mock event"},
		{"GET", "/providers/claude/v1/models", "Authorization", "Bearer only-a-client-key", 200, "mock-capable"},
		{"POST", "/providers/claude/v1/responses", "Authorization", "Bearer only-a-client-key", 404, "unsupported_provider_route"},
		{"POST", "/providers/chat/v1/messages", "Authorization", "Bearer only-a-client-key", 404, "unsupported_provider_route"},
		{"POST", "/providers/claude/v1/messages", "X-Api-Key", "anthropic-secret", 401, "invalid_gateway_key"},
		{"POST", "/providers/chat/v1/responses", "Authorization", "only-a-client-key", 401, "invalid_gateway_key"},
	} {
		w := request(tc.method, tc.path, tc.header, tc.key)
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.contains) {
			t.Errorf("%s: %d %s", tc.path, w.Code, w.Body.String())
		}
	}
	if w := settings(`{"id":"chat","disconnect":true}`); w.Code != 200 {
		t.Fatal("disconnect failed")
	}
	if w := request("GET", "/providers/chat/v1/models", "Authorization", "Bearer only-a-client-key"); w.Code != 503 {
		t.Error("removed provider remained callable")
	}
	if w := request("GET", "/providers/claude/v1/models", "Authorization", "Bearer only-a-client-key"); w.Code != 200 {
		t.Error("disconnect affected another provider")
	}
}

func TestClientPanelIsLocal(t *testing.T) {
	const host = "127.0.0.1:8787"
	h, err := webHandler(host, config{key: "do-not-disclose-env-key"})
	if err != nil {
		t.Fatal(err)
	}
	for index, path := range []string{"/panel/client-connections", "/panel/client-key", "/panel/client-models?id=openai"} {
		method := "GET"
		if index == 1 {
			method = "POST"
		}
		r := httptest.NewRequest(method, path, nil)
		r.Host = host
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Errorf("unprotected %s: %d", path, w.Code)
		}
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.Host = host
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	page := w.Body.String()
	marker := `name="genfuse-panel" content="`
	_, tail, ok := strings.Cut(page, marker)
	if !ok {
		t.Fatal("missing panel token")
	}
	token, _, _ := strings.Cut(tail, `"`)
	r = httptest.NewRequest("POST", "/panel/client-key", nil)
	r.Host = host
	r.Header.Set("X-GenFuse-Panel", token)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var out map[string]string
	err = json.Unmarshal(w.Body.Bytes(), &out)
	if err != nil || w.Code != 200 || len(out["key"]) != 64 || strings.Contains(page, out["key"]) {
		t.Fatal("invalid generated key or credential exposure")
	}
}
