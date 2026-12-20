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

func TestUsageCountsForwardedCallsAndReportedTokens(t *testing.T) {
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("variant") {
		case "stream":
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, ": heartbeat\r\n\r\ndata: {\"usage\":{\"prompt_tokens\":7,\"completion_tokens\":1}}\r\n\r\n")
			w.(http.Flusher).Flush()
			io.WriteString(w, "data: {\"usage\":{\"prompt_tokens\":7,\"completion_tokens\":3,\"total_tokens\":10}}\n\ndata: [DONE]\n\n")
		case "responses":
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, "event: response.completed\ndata: {\n"+"data: \"response\":{\"usage\":{\"input_tokens\":5,\"output_tokens\":2,\"total_tokens\":7}}}\n\n")
		case "429":
			w.WriteHeader(429)
		case "missing":
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"data":[{"response_text":"DO NOT STORE ME"}]}`)
		case "media":
			w.Header().Set("Content-Type", "application/octet-stream")
			io.WriteString(w, "media")
		default:
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"choices":[],"usage":{"prompt_tokens":2,"completion_tokens":4,"total_tokens":6}}`)
		}
	}))
	defer mock.Close()
	u, _ := readUpstream(mock.URL, "fake-upstream")
	c := config{key: "local-secret", primary: u, video: u}
	h := handler(c)
	path := filepath.Join(t.TempDir(), "usage.json")
	l := newUsage(path)
	call := func(method, path, key string, code int) string {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader("{}"))
		r.Header.Set("Authorization", "Bearer "+key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, usageSourceRequest(r, l, "default-primary"))
		if w.Code != code {
			t.Fatalf("%s: got %d want %d %s", path, w.Code, code, w.Body.String())
		}
		return w.Body.String()
	}
	call("GET", "/healthz", "", 200)
	call("POST", "/v1/chat/completions", "bad-key", 401)
	if got := call("POST", "/v1/chat/completions?variant=stream", c.key, 200); !strings.Contains(got, "[DONE]") {
		t.Fatal(got)
	}
	call("POST", "/v1/responses?variant=responses", c.key, 200)
	call("POST", "/v1/chat/completions", c.key, 200)
	call("POST", "/v1/images/generations?variant=missing", c.key, 200)
	call("POST", "/v1/responses?variant=429", c.key, 429)
	call("GET", "/v1/models?variant=missing", c.key, 200)
	call("GET", "/v1/videos/abc/content?variant=media", c.key, 200)
	l.flush()
	restored := newUsage(path)
	expected := usageCount{Calls: 6, Failed: 1, Reported: 3, Missing: 2, Input: 14, Output: 9, Total: 23, InputReported: 3, OutputReported: 3}
	if actual := restored.all["default-primary"]; actual != expected {
		t.Fatalf("got %+v, want %+v", actual, expected)
	}
	if v := restored.all["default-video"]; v.Calls != 1 || v.Missing != 0 || v.Reported != 0 {
		t.Fatal(v)
	}
	disk, e := os.ReadFile(path)
	if e != nil || strings.Contains(string(disk), "STORE ME") || strings.Contains(string(disk), "secret") {
		t.Fatal(string(disk), e)
	}
}
func TestUsageAnthropicStreamingCumulativeAndZero(t *testing.T) {
	var u tokenReport
	u.merge([]byte(`{"message":{"usage":{"input_tokens":3,"cache_read_input_tokens":4,"cache_creation_input_tokens":5,"output_tokens":1}}}`), true)
	u.merge([]byte(`{"usage":{"output_tokens":6}}`), true)
	if u.input != 12 || u.output != 6 || !u.known() {
		t.Fatal(u)
	}
	var z tokenReport
	z.merge([]byte(`{"usage":{"total_tokens":0}}`), false)
	if !z.known() || z.total != 0 || z.hasInput {
		t.Fatal(z)
	}
}
func TestUsagePanelAuthAndCatalog(t *testing.T) {
	const host = "127.0.0.1:8787"
	h, err := webHandler(host, config{})
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://"+host+"/panel/usage", nil))
	if w.Code != 403 {
		t.Fatalf("panel auth status: %d", w.Code)
	}
	ids := map[string]bool{}
	for _, p := range append(append([]officialProvider(nil), officialProviders...), extraProviderPresets...) {
		if ids[p.ID] || p.Name == "" || !validUsageID(p.ID) {
			t.Fatalf("bad preset: %+v", p)
		}
		if up, e := readUpstream(p.Base, "dummy-key"); up == nil || e != nil {
			t.Fatalf("bad upstream for %q", p.ID)
		}
		ids[p.ID] = true
	}
	if len(ids) != 66 || !ids["meta"] || !ids["ollama"] || !ids["openrouter"] {
		t.Fatal(len(ids), ids)
	}
	a := newAgentConnections("fake-client-key")
	w = httptest.NewRecorder()
	a.list(w)
	var rows []struct {
		ID          string
		OptionalKey bool
	}
	if err = json.Unmarshal(w.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	for _, p := range rows {
		if p.ID == "ollama" && !p.OptionalKey {
			t.Fatal("local key should be optional")
		}
	}
}
