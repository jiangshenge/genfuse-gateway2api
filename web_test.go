package main

import (
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestLocalWebWorkflow(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Bearer test-upstream" || r.Header.Get("X-GenFuse-Panel") != "" {
			t.Error("upstream authentication headers not isolated")
		}
		switch r.URL.Path {
		case "/v1/models":
			io.WriteString(w, `{"data":[{"id":"example"}]}`)
		case "/v1/chat/completions":
			var req struct{ Model string }
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Model != "example" {
				t.Errorf("wrong upstream chat model: %q", req.Model)
			}
			io.WriteString(w, `{"choices":[{"message":{"content":"reply"}}]}`)
		case "/v1/responses":
			io.WriteString(w, `{"object":"response"}`)
		case "/v1/images/edits":
			io.WriteString(w, `{"data":[{"url":"https://example.test/edited.png"}]}`)
		case "/v1/images/generations":
			io.WriteString(w, `{"data":[{"url":"https://example.test/image.png"}]}`)
		case "/v1/videos":
			if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
				f, _, err := r.FormFile("input_reference")
				if err != nil {
					t.Error(err)
				} else {
					defer f.Close()
					if got := r.FormValue("model"); got != "example" {
						t.Errorf("wrong upstream video model: %q", got)
					}
					if body, _ := io.ReadAll(f); string(body) != "sample" {
						t.Error("reference was not preserved")
					}
				}
			}
			io.WriteString(w, `{"id":"video_1"}`)
		case "/v1/videos/video_1":
			io.WriteString(w, `{"status":"completed"}`)
		case "/v1/videos/video_1/content":
			w.Header().Set("Content-Type", "video/mp4")
			io.WriteString(w, "sample bytes")
		default:
			t.Errorf("unexpected upstream path %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer up.Close()
	const host = "127.0.0.1:8787"
	const key = "internal_test_gateway_key_123"
	h, err := webHandler(host, config{key: key})
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, path, auth, body, ct string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Host = host
		if auth != "" {
			req.Header.Set("X-GenFuse-Panel", auth)
			req.Header.Set("Origin", "http://"+host)
		}
		if ct != "" {
			req.Header.Set("Content-Type", ct)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	page := request("GET", "/", "", "", "")
	token := regexp.MustCompile(`name="genfuse-panel" content="([a-f0-9]{64})"`).FindStringSubmatch(page.Body.String())
	if page.Code != 200 || len(token) != 2 || strings.Contains(page.Body.String(), key) || page.Header().Get("Content-Security-Policy") == "" {
		t.Fatalf("invalid home page: %d", page.Code)
	}
	if request("GET", "/panel/settings", "", "", "").Code != 403 || request("GET", "/v1/models", "", "", "").Code != 401 {
		t.Fatal("expected authentication for API and settings")
	}
	if request("GET", "/panel/providers", "", "", "").Code != 403 {
		t.Fatal("provider catalog must be protected")
	}
	preset := request("GET", "/panel/providers", token[1], "", "")
	if preset.Code != 200 || !strings.Contains(preset.Body.String(), "https://api.deepseek.com") {
		t.Fatal("missing built-in templates")
	}
	valid := `{"schema":1,"id":"test-provider","name":"Test","service":"primary","base":"https://api.example.com/v1"}`
	for _, tc := range []struct {
		body string
		code int
	}{
		{strings.Replace(valid, "https:", "http:", 1), 400},
		{strings.Replace(valid, "api.example.com", "api.example.com:9443", 1), 400},
		{strings.Replace(valid, "test-provider", "deepseek", 1), 409},
		{strings.TrimSuffix(valid, "}") + `,"key":"do-not-store"}`, 400},
		{valid + " {}", 400},
		{valid, 201},
		{valid, 409},
	} {
		res := request("POST", "/panel/providers", token[1], tc.body, "application/json")
		if res.Code != tc.code {
			t.Errorf("import status: got %d, want %d", res.Code, tc.code)
		}
	}
	for _, args := range []map[string]string{
		{"provider": "test-provider", "service": "video", "base": "https://api.example.com/v1", "key": "secret"},
		{"provider": "test-provider", "service": "primary", "base": "https://other.example.com/v1", "key": "secret"},
	} {
		body, _ := json.Marshal(args)
		if request("POST", "/panel/settings", token[1], string(body), "application/json").Code != 400 {
			t.Error("provider must be pinned to its endpoint and service")
		}
	}
	data, _ := json.Marshal(map[string]string{"provider": "test-provider", "service": "primary", "base": "https://api.example.com/v1", "key": "secret"})
	if w := request("POST", "/panel/settings", token[1], string(data), "application/json"); w.Code != 200 || strings.Contains(w.Body.String(), "secret") {
		t.Fatal("valid template could not be configured or disclosed key")
	}
	for _, service := range []string{"primary", "video"} {
		data, _ := json.Marshal(map[string]string{"service": service, "base": up.URL + "/v1", "key": "test-upstream"})
		w := request("POST", "/panel/settings", token[1], string(data), "application/json")
		if w.Code != 200 || strings.Contains(w.Body.String(), "test-upstream") {
			t.Fatalf("configuration failed or disclosed key: %d %s", w.Code, w.Body.String())
		}
	}
	if request("GET", "/panel/model-aliases", "", "", "").Code != 403 {
		t.Fatal("model aliases must be protected")
	}
	if !strings.Contains(page.Body.String(), version) {
		t.Fatal("missing program version from the page")
	}
	for _, alias := range []string{
		`{"kind":"chat","alias":"my-chat","model":"example"}`,
		`{"kind":"video","alias":"my-video","model":"example"}`,
	} {
		if got := request("POST", "/panel/model-aliases", token[1], alias, "application/json").Code; got != 200 {
			t.Errorf("saving alias: %d", got)
		}
	}
	if w := request("GET", "/panel/model-aliases", token[1], "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "my-video") {
		t.Fatal("model alias listing missing")
	}
	var parts strings.Builder
	m := multipart.NewWriter(&parts)
	_ = m.WriteField("model", "my-video")
	f, _ := m.CreateFormFile("input_reference", "ref.png")
	io.WriteString(f, "sample")
	m.Close()
	for _, tc := range []struct{ method, path, body, ct, want string }{
		{"GET", "/panel/v1/models", "", "", "example"},
		{"POST", "/panel/v1/chat/completions", `{"model":"my-chat"}`, "application/json", "reply"},
		{"POST", "/panel/v1/responses", `{"model":"example"}`, "application/json", "response"},
		{"POST", "/panel/v1/images/edits", parts.String(), m.FormDataContentType(), "edited.png"},
		{"POST", "/panel/v1/images/generations", `{"model":"example"}`, "application/json", "image.png"},
		{"POST", "/panel/v1/videos", `{"model":"example"}`, "application/json", "video_1"},
		{"POST", "/panel/v1/videos", parts.String(), m.FormDataContentType(), "video_1"},
		{"GET", "/panel/v1/videos/video_1", "", "", "completed"},
		{"GET", "/panel/v1/videos/video_1/content", "", "", "sample bytes"},
	} {
		r := request(tc.method, tc.path, token[1], tc.body, tc.ct)
		if r.Code != 200 || !strings.Contains(r.Body.String(), tc.want) {
			t.Errorf("%s: got %d %s", tc.path, r.Code, r.Body.String())
		}
	}
}

func TestProviderPanelChatUsesSelectedUpstream(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	calls := 0
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer only-upstream-secret" || r.Header.Get("X-GenFuse-Panel") != "" {
			t.Error("incorrect chat routing or authentication")
		}
		var req struct{ Model string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Model != "vendor/model-b" {
			t.Errorf("wrong model: %q", req.Model)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"message":{"content":"selected model reply"}}]}`)
	}))
	defer up.Close()
	const host = "127.0.0.1:8787"
	h, err := webHandler(host, config{key: "internal_panel_chat_key_123"})
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, path, token, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Host = host
		r.Header.Set("X-GenFuse-Panel", token)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	page := request("GET", "/", "", "")
	m := regexp.MustCompile(`name="genfuse-panel" content="([a-f0-9]{64})"`).FindStringSubmatch(page.Body.String())
	if len(m) != 2 {
		t.Fatal("missing panel token")
	}
	const target = "/panel/client-chat?id=custom-mock"
	const body = `{"model":"vendor/model-b","messages":[{"role":"user","content":"hello"}]}`
	if w := request("POST", target, "", body); w.Code != 403 {
		t.Fatalf("unauthenticated chat: %d", w.Code)
	}
	base := up.URL + "/v1"
	if w := request("POST", "/panel/custom-client-providers", m[1], `{"action":"add","id":"mock","name":"Mock","base":"`+base+`","protocol":"openai"}`); w.Code != 200 {
		t.Fatalf("register mock: %d %s", w.Code, w.Body.String())
	}
	if w := request("POST", "/panel/client-connections", m[1], `{"id":"custom-mock","base":"`+base+`","protocol":"openai","key":"only-upstream-secret"}`); w.Code != 200 {
		t.Fatalf("connect mock: %d %s", w.Code, w.Body.String())
	}
	if w := request("POST", target+"%2Fv1%2Fchat%2Fcompletions", m[1], body); w.Code != 404 {
		t.Fatalf("invalid id unexpectedly forwarded: %d", w.Code)
	}
	if w := request("POST", target, m[1], body); w.Code != 200 || !strings.Contains(w.Body.String(), "selected model reply") || calls != 1 {
		t.Fatalf("chat: %d %s (%d calls)", w.Code, w.Body.String(), calls)
	}
}
