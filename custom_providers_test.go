package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCustomProviderLifecycle(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/models" || r.Header.Get("Authorization") != "Bearer upstream-dummy-key" {
			t.Errorf("wrong upstream path or credentials: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":[{"id":"sandbox-model"}]}`)
	}))
	defer upstream.Close()
	path := filepath.Join(t.TempDir(), "custom-providers.json")
	a := newAgentConnections("local-dummy-key")
	if err := a.loadCustom(path, "127.0.0.1:8787"); err != nil {
		t.Fatal(err)
	}
	request := func(h http.HandlerFunc, method, path, body string, code int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer local-dummy-key")
		w := httptest.NewRecorder()
		h(w, req)
		if w.Code != code {
			t.Fatalf("%s %s: %d want %d; %s", method, path, w.Code, code, w.Body.String())
		}
		return w.Body.String()
	}
	mutate := func(action string, p customProvider, code int) string {
		t.Helper()
		data, _ := json.Marshal(struct {
			Action string `json:"action"`
			customProvider
		}{action, p})
		return request(a.customSettings, "POST", "/panel/custom-client-providers", string(data), code)
	}
	p := customProvider{ID: "openai", Name: "我的 API", Base: upstream.URL + "/api", Protocol: "openai", Responses: true}
	response := mutate("add", p, 200)
	if !strings.Contains(response, `"id":"custom-openai"`) || !strings.Contains(response, `"id":"openai"`) || !strings.Contains(response, `"responses":true`) {
		t.Fatal(response)
	}
	mutate("add", p, 409)
	request(a.settings, "POST", "/panel/client-connections", `{"id":"custom-openai","key":"upstream-dummy-key","protocol":"openai","base":"https://wrong.example/v1"}`, 409)
	connect, _ := json.Marshal(map[string]any{"id": "custom-openai", "key": "upstream-dummy-key", "base": p.Base, "protocol": "openai", "backupKey": "dummy-standby", "authorizeBackup": true})
	result := request(a.settings, "POST", "/panel/client-connections", string(connect), 200)
	if strings.Contains(result, "upstream-dummy-key") || strings.Contains(result, "dummy-standby") || !strings.Contains(result, `"backup":true`) {
		t.Fatal(result)
	}
	modelRoute := "/providers/custom-openai/v1/models"
	if got := request(a.forward, "GET", modelRoute, "", 200); !strings.Contains(got, "sandbox-model") {
		t.Fatal(got)
	}
	request(a.forward, "POST", "/providers/custom-openai/v1/messages", "{}", 404)
	p.Name = "更名后"
	mutate("edit", p, 200)
	request(a.forward, "GET", modelRoute, "", 200)
	disk, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(disk), "dummy") {
		t.Fatalf("unexpected config data: %s %v", disk, err)
	}
	restarted := newAgentConnections("local-dummy-key")
	if err := restarted.loadCustom(path, "127.0.0.1:8787"); err != nil {
		t.Fatal(err)
	}
	if restarted.custom[p.ID] != p {
		t.Fatalf("profile not reloaded: %+v", restarted.custom)
	}
	request(restarted.forward, "GET", modelRoute, "", 503)
	p.Base = "https://other-trusted.example/v1"
	mutate("edit", p, 200)
	request(a.forward, "GET", modelRoute, "", 503)
	request(a.settings, "POST", "/panel/client-connections", string(connect), 409)
	mutate("delete", p, 200)
	request(a.forward, "GET", modelRoute, "", 404)
	if err := newAgentConnections("new-key").loadCustom(path, "127.0.0.1:8787"); err != nil {
		t.Fatal(err)
	}
}

func TestCustomProviderValidationAndPanel(t *testing.T) {
	host := "127.0.0.1:8787"
	p := customProvider{ID: "local-api", Name: "Local", Base: "http://127.0.0.1:11434/v1", Protocol: "anthropic"}
	if !validCustom(p, host) {
		t.Fatal("valid local provider denied")
	}
	for _, base := range []string{"http://external.example/v1", "http://127.0.0.2:8787/v1", "https://user:pass@api.example/v1", "https://api.example/v1?key=bad", "https://api.example/v1/../x", "https://api.example/v1#fragment"} {
		p.Base = base
		if validCustom(p, host) {
			t.Fatalf("accepted invalid URL: %s", base)
		}
	}
	h, err := webHandler(host, config{key: "gateway-key"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "http://"+host+"/panel/custom-client-providers", strings.NewReader(`{"action":"add"}`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("missing panel token was not denied: %d", w.Code)
	}
}
