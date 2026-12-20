package main

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"strings"
	"sync/atomic"
	"testing"
)

func TestBackupOnlyAfterUnsentDialFailure(t *testing.T) {
	var served atomic.Int64
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		served.Add(1)
		if r.Header.Get("Authorization") != "Bearer backup-test-key" {
			t.Error("backup authorization not selected")
		}
		data, err := io.ReadAll(r.Body)
		if err != nil || string(data) != `{"model":"same-model","stream":true}` {
			t.Errorf("request changed: %s %v", data, err)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, "data: response\n\n")
	}))
	defer s.Close()
	var attempts atomic.Int64
	rt := (&http.Transport{}).Clone()
	defer rt.CloseIdleConnections()
	rt.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if attempts.Add(1) == 1 {
			return nil, &net.OpError{Op: "dial", Net: network, Err: errors.New("mock pre-connection failure")}
		}
		return (&net.Dialer{}).DialContext(ctx, network, addr)
	}
	up, err := readUpstream(s.URL, "primary-test-key")
	if err != nil {
		t.Fatal(err)
	}
	pool := &standbyTransport{base: rt, key: "backup-test-key", protocol: "openai"}
	h := proxyWithTransport(up, "openai", pool)
	r := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"same-model","stream":true}`))
	r.Header.Set("Content-Type", "application/json")
	out := httptest.NewRecorder()
	h.ServeHTTP(out, r)
	if out.Code != 200 || !strings.Contains(out.Body.String(), "data: response") ||
		served.Load() != 1 || attempts.Load() != 2 || pool.switches.Load() != 1 {
		t.Fatalf("expected one delivered request, one backup attempt: code %d, dials %d, served %d, switches %d", out.Code, attempts.Load(), served.Load(), pool.switches.Load())
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDoNotSwitchOnResponseOrUncertainDelivery(t *testing.T) {
	for _, tc := range []struct {
		name, path string
		status     int
		gotConn    bool
		err        error
	}{
		{"rate limit", "/v1/responses", 429, false, nil},
		{"denied", "/v1/chat/completions", 401, false, nil},
		{"server error", "/v1/messages", 503, false, nil},
		{"accepted", "/v1/responses", 200, false, nil},
		{"already has connection", "/v1/responses", 0, true, &net.OpError{Op: "dial", Err: errors.New("test after connect")}},
		{"TLS error", "/v1/responses", 0, false, errors.New("test TLS error")},
		{"image upload", "/v1/images/edits", 0, false, &net.OpError{Op: "dial", Err: errors.New("not a pool route")}},
		{"video generation", "/v1/videos", 0, false, &net.OpError{Op: "dial", Err: errors.New("not a pool route")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			attempts := 0
			rt := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
				attempts++
				if tc.gotConn {
					trace := httptrace.ContextClientTrace(r.Context())
					if trace == nil {
						t.Fatal("no trace")
					}
					trace.GotConn(httptrace.GotConnInfo{})
				}
				if tc.err != nil {
					return nil, tc.err
				}
				h := make(http.Header)
				h.Set("Retry-After", "60")
				return &http.Response{StatusCode: tc.status, Header: h, Body: http.NoBody}, nil
			})
			pool := &standbyTransport{base: rt, key: "backup-test-key", protocol: "openai"}
			r, _ := http.NewRequest(http.MethodPost, "https://localhost"+tc.path, strings.NewReader(`{"model":"same-model"}`))
			r.Header.Set("Content-Type", "application/json")
			res, _ := pool.RoundTrip(r)
			if attempts != 1 || pool.switches.Load() != 0 {
				t.Error("unexpected backup attempt")
			}
			if tc.status != 0 && (res == nil || res.StatusCode != tc.status || res.Header.Get("Retry-After") != "60") {
				t.Error("upstream status or Retry-After changed")
			}
		})
	}
}

func TestBackupRequiresAuthorizationAndDoesNotExposeKeys(t *testing.T) {
	a := newAgentConnections("client-test-key")
	for _, tc := range []struct {
		json       string
		code       int
		backupFlag string
	}{
		{`{"id":"openai","key":"main-mock","backupKey":"standby-mock"}`, 400, ""},
		{`{"id":"openai","key":"main-mock","backupKey":"main-mock","authorizeBackup":true}`, 400, ""},
		{`{"id":"openai","key":"main-mock","backupKey":"standby-mock","authorizeBackup":true}`, 200, `"backup":true`},
		{`{"id":"openai","key":"main-mock"}`, 200, `"backup":false`},
	} {
		w := httptest.NewRecorder()
		a.settings(w, httptest.NewRequest("POST", "/panel/client-connections", strings.NewReader(tc.json)))
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.backupFlag) ||
			strings.Contains(w.Body.String(), "main-mock") || strings.Contains(w.Body.String(), "standby-mock") {
			t.Fatalf("unexpected account pool response %d", w.Code)
		}
	}
}

func TestAnthropicBackupUsesOnlyNativeHeaderAndStops(t *testing.T) {
	attempts := 0
	dialErr := &net.OpError{Op: "dial", Err: errors.New("temporary dial error")}
	rt := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		attempts++
		if attempts == 2 && (r.Header.Get("X-Api-Key") != "standby-test" || r.Header.Get("Authorization") != "") {
			t.Error("used wrong backup header")
		}
		return nil, dialErr
	})
	pool := &standbyTransport{base: rt, key: "standby-test", protocol: "anthropic"}
	r, _ := http.NewRequest("POST", "https://localhost/v1/messages", strings.NewReader(`{"model":"claude-mock"}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Api-Key", "primary-test")
	if _, err := pool.RoundTrip(r); !errors.Is(err, dialErr) || attempts != 2 || pool.switches.Load() != 1 {
		t.Error("expected exactly one backup attempt when both dials fail")
	}
}
