package main

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestLocalMusePreset(t *testing.T) {
	const host = "127.0.0.1:8787"
	const key = "demo-muse-key"
	h, err := webHandler(host, config{key: "gateway-test-key"})
	if err != nil {
		t.Fatal(err)
	}
	call := func(method, path, token, body string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Host = host
		r.Header.Set("X-GenFuse-Panel", token)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	home := call("GET", "/", "", "").Body.String()
	token := regexp.MustCompile(`name="genfuse-panel" content="([a-f0-9]{64})"`).FindStringSubmatch(home)
	if len(token) != 2 || !strings.Contains(home, `id="muse-connect"`) {
		t.Fatal("missing Muse panel or panel token")
	}
	body := `{"service":"muse-local","key":"` + key + `"}`
	if call("POST", "/panel/settings", "", body).Code != http.StatusForbidden {
		t.Fatal("expected authentication for Muse settings")
	}
	for _, bad := range []string{
		`{"service":"muse-local","key":""}`,
		`{"service":"muse-local","key":"secret","base":"https://example.com/v1"}`,
	} {
		if call("POST", "/panel/settings", token[1], bad).Code != http.StatusBadRequest {
			t.Fatal("invalid Muse settings accepted")
		}
	}
	w := call("POST", "/panel/settings", token[1], body)
	if w.Code != 200 || strings.Contains(w.Body.String(), key) {
		t.Fatalf("failed to save settings safely: HTTP %d", w.Code)
	}
	var state map[string]bool
	if err := json.Unmarshal(w.Body.Bytes(), &state); err != nil ||
		!state["primary"] || !state["video"] || !state["musePrimary"] || !state["museVideo"] {
		t.Fatal("both services must be configured for Muse")
	}

	ln, err := net.Listen("tcp4", "127.0.0.1:18610")
	if err != nil {
		t.Skip("local Muse port in use; skipping routing fixture")
	}
	up := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key || r.Header.Get("X-GenFuse-Panel") != "" {
			t.Error("proxy must send only upstream credentials")
		}
		if r.URL.Path == "/v1/videos" && r.Method == "POST" {
			var in struct {
				Reference string `json:"reference_image"`
			}
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				t.Error(err)
			}
			if in.Reference != "" && in.Reference != "data:image/png;base64,c2FtcGxl" {
				t.Error("reference_image changed while forwarding")
			}
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"path":"`+r.URL.Path+`"}`)
	})}
	go up.Serve(ln)
	t.Cleanup(func() { _ = up.Close() })
	for _, trial := range []struct{ method, path, body string }{
		{"GET", "/v1/models", ""},
		{"POST", "/v1/chat/completions", `{"model":"muse-spark","messages":[{"role":"user","content":"hi"}]}`},
		{"POST", "/v1/images/generations", `{"model":"muse-image","prompt":"a tree","response_format":"b64_json"}`},
		{"POST", "/v1/videos", `{"model":"muse-video","prompt":"a moving tree"}`},
		{"POST", "/v1/videos", `{"model":"muse-video","prompt":"animate the image","reference_image":"data:image/png;base64,c2FtcGxl"}`},
		{"GET", "/v1/videos/vid_1", ""},
	} {
		w := call(trial.method, "/panel"+trial.path, token[1], trial.body)
		if w.Code != 200 || w.Body.String() != `{"path":"`+trial.path+`"}` {
			t.Errorf("%s %s: HTTP %d %s", trial.method, trial.path, w.Code, w.Body.String())
		}
	}
	if call("GET", "/panel/admin", token[1], "").Code != http.StatusNotFound {
		t.Error("Muse administration must not be forwarded")
	}
}
