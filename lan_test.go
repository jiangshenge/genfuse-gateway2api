package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type simulatedLANListener struct{ net.Listener }
type simulatedLANConn struct{ net.Conn }

func (l simulatedLANListener) Accept() (net.Conn, error) {
	c, e := l.Listener.Accept()
	if e != nil {
		return nil, e
	}
	return simulatedLANConn{c}, nil
}
func (c simulatedLANConn) RemoteAddr() net.Addr {
	return &net.TCPAddr{IP: net.ParseIP("192.168.50.44"), Port: 43210}
}

func TestLANShareTLSLifecycle(t *testing.T) {
	_, subnet, _ := net.ParseCIDR("192.168.50.0/24")
	var actual string
	mgr := &lanManager{
		addresses: func() []lanAddress { return []lanAddress{{"192.168.50.20", "test-network", subnet}} },
		listen: func(kind, addr string) (net.Listener, error) {
			if kind != "tcp4" || addr != "192.168.50.20:8788" {
				t.Fatalf("unsafe bind %s %s", kind, addr)
			}
			l, e := net.Listen("tcp4", "127.0.0.1:0")
			if e != nil {
				return nil, e
			}
			actual = l.Addr().String()
			return simulatedLANListener{l}, nil
		},
	}
	t.Cleanup(mgr.stop)
	var forwarded atomic.Int32
	targets := func() []lanTarget {
		return []lanTarget{{ID: "model", Name: "test-model", prefix: "/providers/custom-test", mode: "openai", secret: "host-only-internal-secret",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				forwarded.Add(1)
				if r.Header.Get("Authorization") != "Bearer host-only-internal-secret" || !strings.HasPrefix(r.URL.Path, "/providers/custom-test/v1/") {
					t.Errorf("incorrect internal request: %s", r.URL.Path)
					w.WriteHeader(500)
					return
				}
				io.WriteString(w, `{"ok":true}`)
			})}}
	}
	panel := func(method, body string, code int) string {
		t.Helper()
		r := httptest.NewRequest(method, "/panel/lan", strings.NewReader(body))
		w := httptest.NewRecorder()
		mgr.dispatch(w, r, targets)
		if w.Code != code {
			t.Fatalf("panel: got %d want %d: %s", w.Code, code, w.Body.String())
		}
		if strings.Contains(w.Body.String(), "host-only-internal-secret") {
			t.Fatal("internal key leaked in panel data shape")
		}
		return w.Body.String()
	}
	start := `{"action":"start","ip":"192.168.50.20","port":8788,"target":"model","minutes":5,"calls":2}`
	panel("POST", strings.Replace(start, "192.168.50.20", "0.0.0.0", 1), 400)
	var active struct {
		Share lanShareState `json:"share"`
		Key   string        `json:"key"`
	}
	if err := json.Unmarshal([]byte(panel("POST", start, 200)), &active); err != nil || len(active.Key) != 64 {
		t.Fatal(err, active)
	}
	panel("POST", start, 409)
	if strings.Contains(panel("GET", "", 200), active.Key) {
		t.Fatal("key returned more than once")
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM([]byte(active.Share.Cert)) {
		t.Fatal("missing share certificate")
	}
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}, DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, actual)
	}}
	t.Cleanup(transport.CloseIdleConnections)
	client := &http.Client{Transport: transport, Timeout: 2 * time.Second}
	base := strings.TrimSuffix(active.Share.Address, "/v1")
	call := func(method, path, key, origin string, code int) {
		t.Helper()
		r, _ := http.NewRequest(method, base+path, strings.NewReader("{}"))
		r.Header.Set("Authorization", "Bearer "+key)
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		res, e := client.Do(r)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		if res.StatusCode != code {
			t.Fatalf("%s: got %d want %d: %s", path, res.StatusCode, code, b)
		}
	}
	call("GET", "/", active.Key, "", 404)
	call("POST", "/panel/client-key", active.Key, "", 404)
	call("GET", "/v1/models", "host-only-internal-secret", "", 401)
	call("GET", "/v1/models", active.Key, "https://unknown.example", 403)
	call("POST", "/v1/images/generations", active.Key, "", 404)
	call("GET", "/v1/models", active.Key, "", 200)
	call("POST", "/v1/chat/completions", active.Key, "", 200)
	call("POST", "/v1/responses", active.Key, "", 429)
	if forwarded.Load() != 2 {
		t.Fatal(forwarded.Load())
	}
	panel("POST", `{"action":"stop"}`, 200)
	if res, e := client.Get(base + "/v1/models"); e == nil {
		res.Body.Close()
		t.Fatal("listener still active after revoke")
	}
}
func TestLANRejectsDifferentSubnetTLSMissingAndExpired(t *testing.T) {
	_, subnet, _ := net.ParseCIDR("192.168.0.0/24")
	s := &lanShare{state: lanShareState{Expires: time.Now().Add(-time.Second)}}
	s.remaining.Store(5)
	h := s.shareHandler("192.168.0.2:8788", subnet, "key", lanTarget{mode: "video", handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("access was not blocked") })})
	for _, addr := range []string{"192.168.7.4:32000", "8.8.8.8:32000", "192.168.0.4:32000"} {
		r := httptest.NewRequest("GET", "https://192.168.0.2:8788/v1/videos/job/content", nil)
		r.RemoteAddr = addr
		r.Header.Set("Authorization", "Bearer key")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatalf("not blocked: %s %d", addr, w.Code)
		}
	}
	r := httptest.NewRequest("GET", "http://192.168.0.2:8788/v1/videos/job/content", nil)
	r.RemoteAddr = "192.168.0.4:32000"
	r.Header.Set("Authorization", "Bearer key")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 || s.remaining.Load() != 5 {
		t.Fatalf("invalid request consumed quota: %d", w.Code)
	}
}
func TestLANPanelRequiresAdminToken(t *testing.T) {
	host := "127.0.0.1:8787"
	h, e := webHandler(host, config{key: "gateway-private"})
	if e != nil {
		t.Fatal(e)
	}
	for _, req := range []*http.Request{
		httptest.NewRequest("GET", "http://"+host+"/panel/lan", nil),
		httptest.NewRequest("POST", "http://"+host+"/panel/lan", strings.NewReader(`{"action":"stop"}`)),
	} {
		req.Header.Set("Authorization", "Bearer gateway-private")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != 403 {
			t.Fatal(w.Code)
		}
	}
}
