package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestGateway(t *testing.T) {
	var upstreamHits atomic.Int64
	upstreamFor := func(name string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			upstreamHits.Add(1)
			if r.Header.Get("Authorization") != "Bearer "+name {
				t.Error("upstream key mismatch")
			}
			if r.Header.Get("Cookie") != "" || r.Header.Get("X-Forwarded-For") != "" {
				t.Error("unexpected client header")
			}
			w.Header().Set("Set-Cookie", "example=1")
			if r.URL.Query().Get("test_quota") == "1" {
				w.Header().Set("Retry-After", "17")
				w.WriteHeader(429)
			}
			if r.URL.Query().Get("test_redirect") == "1" {
				http.Redirect(w, r, "https://example.org", 302)
				return
			}
			w.Write([]byte(name + " " + r.URL.Path + " " + r.Header.Get("Content-Type")))
		}))
	}
	primary, video := upstreamFor("primary"), upstreamFor("video")
	defer primary.Close()
	defer video.Close()
	p, err := readUpstream(primary.URL+"/v1", "primary")
	if err != nil {
		t.Fatal(err)
	}
	v, err := readUpstream(video.URL+"/gateway/v1", "video")
	if err != nil {
		t.Fatal(err)
	}
	h := handler(config{"gateway-key", p, v})
	for _, c := range []struct {
		method, path, auth, ctype, want string
		status                          int
	}{
		{"GET", "/healthz", "", "", "ok", 200},
		{"GET", "/v1/models", "wrong", "", "invalid_gateway_key", 401},
		{"GET", "/v1/models", "gateway-key", "", "primary /v1/models", 200},
		{"POST", "/v1/chat/completions", "gateway-key", "application/json", "primary /v1/chat/completions application/json", 200},
		{"POST", "/v1/images/generations", "gateway-key", "application/json", "primary /v1/images/generations application/json", 200},
		{"POST", "/v1/videos", "gateway-key", "application/json", "video /gateway/v1/videos application/json", 200},
		{"POST", "/v1/videos", "gateway-key", "multipart/form-data; boundary=x", "video /gateway/v1/videos multipart/form-data; boundary=x", 200},
		{"GET", "/v1/videos/job_1", "gateway-key", "", "video /gateway/v1/videos/job_1", 200},
		{"GET", "/v1/videos/job_1/content", "gateway-key", "", "video /gateway/v1/videos/job_1/content", 200},
		{"GET", "/v1/videos", "gateway-key", "", "method_not_allowed", 405},
		{"POST", "/v1/not-supported", "gateway-key", "", "unknown_route", 404},
		{"GET", "/v1/models?test_quota=1", "gateway-key", "", "primary", 429},
		{"GET", "/v1/models?test_redirect=1", "gateway-key", "", "upstream_unavailable", 502},
	} {
		t.Run(c.method+" "+c.path+" "+c.ctype, func(t *testing.T) {
			r := httptest.NewRequest(c.method, c.path, strings.NewReader("example"))
			if c.auth != "" {
				r.Header.Set("Authorization", "Bearer "+c.auth)
			}
			if c.ctype != "" {
				r.Header.Set("Content-Type", c.ctype)
			}
			r.Header.Set("Cookie", "client=secret")
			r.Header.Set("X-Forwarded-For", "192.0.2.2")
			w := httptest.NewRecorder()
			hitsBefore := upstreamHits.Load()
			h.ServeHTTP(w, r)
			if w.Code != c.status || !strings.Contains(w.Body.String(), c.want) {
				t.Fatalf("got %d: %s", w.Code, w.Body.String())
			}
			if w.Header().Get("Set-Cookie") != "" {
				t.Fatal("leaked cookie")
			}
			if c.status == 429 && (upstreamHits.Load()-hitsBefore != 1 || w.Header().Get("Retry-After") != "17") {
				t.Fatal("limited request retried or lost Retry-After")
			}
		})
	}
}
