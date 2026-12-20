package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

const openRouterKeyURL = "https://openrouter.ai/api/v1/auth/keys"

var printableAuthToken = regexp.MustCompile(`^[!-~]+$`)

// One in-flight authorization per local gateway. Use the documented
// no-callback flow so a browser on a different machine can authorize as well.
type openRouterAuth struct {
	mu           sync.Mutex
	id, verifier string
	expires      time.Time
	roundTripper http.RoundTripper
}

func oauthNonce() (string, error) {
	var data [32]byte
	if _, err := rand.Read(data[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data[:]), nil
}

func (a *openRouterAuth) handle(w http.ResponseWriter, r *http.Request, install func(string) error) {
	if r.Method != http.MethodPost {
		failure(w, http.StatusMethodNotAllowed, "method_not_allowed")
		return
	}
	var input struct{ Action, ID, Code string }
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	dec.DisallowUnknownFields()
	if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF {
		failure(w, http.StatusBadRequest, "invalid_provider_authorization")
		return
	}
	switch input.Action {
	case "start":
		if input.ID != "" || input.Code != "" {
			failure(w, http.StatusBadRequest, "invalid_provider_authorization")
			return
		}
		id, err := oauthNonce()
		verifier, err2 := oauthNonce()
		if err != nil || err2 != nil {
			failure(w, http.StatusInternalServerError, "provider_authorization_failed")
			return
		}
		challenge := sha256.Sum256([]byte(verifier))
		u := url.URL{Scheme: "https", Host: "openrouter.ai", Path: "/auth"}
		u.RawQuery = url.Values{"code_challenge": {base64.RawURLEncoding.EncodeToString(challenge[:])}, "code_challenge_method": {"S256"}, "key_label": {"GenFuse Gateway"}}.Encode()
		a.mu.Lock()
		a.id, a.verifier, a.expires = id, verifier, time.Now().Add(10*time.Minute)
		a.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"id": id, "url": u.String()})
	case "exchange":
		if len(input.ID) != 43 || len(input.Code) > 2048 || !printableAuthToken.MatchString(input.Code) {
			failure(w, http.StatusBadRequest, "invalid_provider_authorization")
			return
		}
		a.mu.Lock()
		if time.Now().After(a.expires) || subtle.ConstantTimeCompare([]byte(input.ID), []byte(a.id)) != 1 {
			a.mu.Unlock()
			failure(w, http.StatusBadRequest, "provider_authorization_expired")
			return
		}
		verifier := a.verifier
		a.id, a.verifier, a.expires = "", "", time.Time{}
		a.mu.Unlock()
		body, _ := json.Marshal(map[string]string{"code": input.Code, "code_verifier": verifier, "code_challenge_method": "S256"})
		req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, openRouterKeyURL, bytes.NewReader(body))
		if err != nil {
			failure(w, http.StatusBadGateway, "provider_authorization_failed")
			return
		}
		req.Header.Set("Content-Type", "application/json")
		client := &http.Client{Transport: a.roundTripper, Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		resp, err := client.Do(req)
		if err != nil {
			failure(w, http.StatusBadGateway, "provider_authorization_failed")
			return
		}
		defer resp.Body.Close()
		var output struct {
			Key string `json:"key"`
		}
		out := json.NewDecoder(io.LimitReader(resp.Body, 16384))
		if resp.StatusCode < 200 || resp.StatusCode >= 300 || out.Decode(&output) != nil || out.Decode(new(any)) != io.EOF ||
			len(output.Key) > 2048 || !strings.HasPrefix(output.Key, "sk-or-") || !printableAuthToken.MatchString(output.Key) || install(output.Key) != nil {
			failure(w, http.StatusBadGateway, "provider_authorization_failed")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"connected":true}`)
	default:
		failure(w, http.StatusBadRequest, "invalid_provider_authorization")
	}
}

func (a *agentConnections) installOpenRouter(key string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	p, ok := a.lookupLocked("openrouter")
	if !ok || p.Base != "https://openrouter.ai/api/v1" {
		return errors.New("OpenRouter preset is unavailable")
	}
	up, err := readUpstream(p.Base, key)
	if err != nil {
		return err
	}
	a.credentials[p.ID] = providerConnection{handler: proxyWithProtocol(up, p.Protocol)}
	return nil
}
