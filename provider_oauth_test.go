package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type authTestTransport func(*http.Request) (*http.Response, error)

func (f authTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestOpenRouterAuthorization(t *testing.T) {
	auth := &openRouterAuth{}
	installed := ""
	call := func(method, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		auth.handle(w, httptest.NewRequest(method, "/panel/openrouter-authorization", strings.NewReader(body)), func(key string) error { installed = key; return nil })
		return w
	}
	if w := call("GET", ""); w.Code != 405 {
		t.Fatal(w.Code)
	}
	start := call("POST", `{"action":"start"}`)
	var reply map[string]string
	if start.Code != 200 || json.Unmarshal(start.Body.Bytes(), &reply) != nil {
		t.Fatal(start.Code, start.Body.String())
	}
	link, err := url.Parse(reply["url"])
	if err != nil || link.Host != "openrouter.ai" || link.Path != "/auth" || link.Query().Get("code_challenge_method") != "S256" || link.Query().Get("callback_url") != "" || len(reply["id"]) != 43 {
		t.Fatal("bad authorization start")
	}
	if strings.Contains(start.Body.String(), auth.verifier) {
		t.Fatal("verifier disclosed")
	}
	expectedChallenge := link.Query().Get("code_challenge")
	hits := 0
	auth.roundTripper = authTestTransport(func(r *http.Request) (*http.Response, error) {
		hits++
		var got map[string]string
		err := json.NewDecoder(r.Body).Decode(&got)
		challenge := sha256.Sum256([]byte(got["code_verifier"]))
		if err != nil || r.URL.String() != openRouterKeyURL || r.Method != "POST" ||
			r.Header.Get("Authorization") != "" || got["code"] != "mock-one-time-code" || got["code_challenge_method"] != "S256" ||
			base64.RawURLEncoding.EncodeToString(challenge[:]) != expectedChallenge {
			t.Error("incorrect key exchange")
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"key":"sk-or-v1-test-only"}`))}, nil
	})
	bad := call("POST", `{"action":"exchange","id":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA","code":"mock-one-time-code"}`)
	if bad.Code != 400 || hits != 0 || installed != "" {
		t.Fatal("unexpected exchange with wrong transaction")
	}
	request := `{"action":"exchange","id":"` + reply["id"] + `","code":"mock-one-time-code"}`
	done := call("POST", request)
	if done.Code != 200 || installed != "sk-or-v1-test-only" || hits != 1 || strings.Contains(done.Body.String(), installed) {
		t.Fatal("exchange did not keep key private")
	}
	if again := call("POST", request); again.Code != 400 || hits != 1 {
		t.Fatal("replay was allowed")
	}
	a := newAgentConnections("local-test")
	if err := a.installOpenRouter(installed); err != nil || a.credentials["openrouter"].handler == nil {
		t.Fatal("authorized OpenRouter key not installed")
	}
}
