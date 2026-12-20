package main

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/http/httptrace"
	"strings"
	"sync/atomic"
)

// standbyTransport preserves one primary request. A backup attempt is allowed
// only when dialing failed before any upstream connection was assigned.
type standbyTransport struct {
	base     http.RoundTripper
	key      string
	protocol string
	switches atomic.Uint64
}

const standbyReplayLimit = 4 << 20

func failoverRoute(r *http.Request) bool {
	if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/models") && (r.Body == nil || r.Body == http.NoBody) {
		return true
	}
	if r.Method != http.MethodPost || r.ContentLength < 0 || r.ContentLength > standbyReplayLimit ||
		r.Header.Get("Content-Encoding") != "" {
		return false
	}
	kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || kind != "application/json" {
		return false
	}
	for _, p := range []string{"/chat/completions", "/responses", "/messages", "/messages/count_tokens"} {
		if strings.HasSuffix(r.URL.Path, p) {
			return true
		}
	}
	return false
}

func (s *standbyTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if !failoverRoute(r) {
		return s.base.RoundTrip(r)
	}
	var replay []byte
	var err error
	if r.Body != nil && r.Body != http.NoBody {
		replay, err = io.ReadAll(io.LimitReader(r.Body, standbyReplayLimit+1))
		_ = r.Body.Close()
		if err != nil {
			return nil, err
		}
		if int64(len(replay)) != r.ContentLength || len(replay) > standbyReplayLimit {
			return nil, errors.New("request not replayable")
		}
	}
	var connected atomic.Bool
	trace := &httptrace.ClientTrace{
		GotConn:      func(httptrace.GotConnInfo) { connected.Store(true) },
		WroteHeaders: func() { connected.Store(true) },
	}
	first := r.Clone(httptrace.WithClientTrace(r.Context(), trace))
	first.GetBody = nil
	if len(replay) > 0 {
		first.Body = io.NopCloser(bytes.NewReader(replay))
	}
	res, err := s.base.RoundTrip(first)
	// A response, an acquired connection, a TLS validation error or a
	// cancelled request is not a signal that it is safe to try another key.
	var dial *net.OpError
	if res != nil || err == nil || connected.Load() || r.Context().Err() != nil ||
		!errors.As(err, &dial) || dial.Op != "dial" {
		return res, err
	}
	retry := r.Clone(r.Context())
	retry.GetBody = nil
	if len(replay) > 0 {
		retry.Body = io.NopCloser(bytes.NewReader(replay))
	}
	if s.protocol == "anthropic" {
		retry.Header.Set("X-Api-Key", s.key)
	} else {
		retry.Header.Set("Authorization", "Bearer "+s.key)
	}
	s.switches.Add(1)
	return s.base.RoundTrip(retry)
}
