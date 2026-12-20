package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type lanAddress struct {
	IP        string `json:"ip"`
	Interface string `json:"interface"`
	network   *net.IPNet
}

func lanAddresses() []lanAddress {
	list := make([]lanAddress, 0)
	interfaces, e := net.Interfaces()
	if e != nil {
		return list
	}
	seen := map[string]bool{}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, e := iface.Addrs()
		if e != nil {
			continue
		}
		for _, a := range addrs {
			ip, netmask, e := net.ParseCIDR(a.String())
			if e != nil || ip.To4() == nil || !ip.IsPrivate() || seen[ip.String()] {
				continue
			}
			list = append(list, lanAddress{ip.String(), iface.Name, netmask})
			seen[ip.String()] = true
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].IP < list[j].IP })
	return list
}

type lanTarget struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	prefix  string
	secret  string
	handler http.Handler
	mode    string
}
type lanOptions struct {
	Action  string `json:"action"`
	IP      string `json:"ip"`
	Port    int    `json:"port"`
	Target  string `json:"target"`
	Minutes int    `json:"minutes"`
	Calls   int64  `json:"calls"`
}
type lanShareState struct {
	Address     string    `json:"base_url"`
	Target      string    `json:"target"`
	Cert        string    `json:"certificate"`
	Fingerprint string    `json:"fingerprint"`
	Expires     time.Time `json:"expires"`
	Remaining   int64     `json:"remaining"`
}
type lanShare struct {
	server    *http.Server
	timer     *time.Timer
	state     lanShareState
	remaining atomic.Int64
}
type lanManager struct {
	mu        sync.Mutex
	share     *lanShare
	addresses func() []lanAddress
	listen    func(string, string) (net.Listener, error)
}

func (m *lanManager) stopLocked() {
	if old := m.share; old != nil {
		m.share = nil
		old.timer.Stop()
		_ = old.server.Close()
	}
}
func (m *lanManager) stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stopLocked()
}
func lanCertificate(ip net.IP, expires time.Time) (tls.Certificate, string, string, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, "", "", err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return tls.Certificate{}, "", "", err
	}
	if serial.Sign() == 0 {
		serial.SetInt64(1)
	}
	tmpl := x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "GenFuse LAN Share"},
		NotBefore: time.Now().Add(-time.Minute), NotAfter: expires, IPAddresses: []net.IP{ip},
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, "", "", err
	}
	sum := sha256.Sum256(der)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})), hex.EncodeToString(sum[:]), nil
}

func lanRoute(mode, method, path string) bool {
	if mode == "video" {
		return method == http.MethodPost && path == "/v1/videos" || method == http.MethodGet && videoJob.MatchString(path)
	}
	if method == http.MethodGet {
		return path == "/v1/models"
	}
	if method != http.MethodPost {
		return false
	}
	if mode == "anthropic" {
		return path == "/v1/messages" || path == "/v1/messages/count_tokens"
	}
	if mode == "image" {
		return path == "/v1/images/generations" || path == "/v1/images/edits"
	}
	return path == "/v1/chat/completions" || path == "/v1/responses"
}

func (s *lanShare) shareHandler(host string, network *net.IPNet, secret string, target lanTarget) http.Handler {
	expected := sha256.Sum256([]byte(secret))
	concurrent := make(chan struct{}, 2)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Host != host || r.URL.IsAbs() || r.URL.RawPath != "" || r.TLS == nil || r.Header.Get("Origin") != "" || r.Header.Get("Upgrade") != "" {
			failure(w, 403, "lan_access_denied")
			return
		}
		addr, _, e := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(addr)
		if e != nil || ip == nil || !ip.IsPrivate() || !network.Contains(ip) {
			failure(w, 403, "lan_access_denied")
			return
		}
		if !lanRoute(target.mode, r.Method, r.URL.Path) {
			failure(w, 404, "lan_route_not_shared")
			return
		}
		supplied := r.Header.Get("Authorization")
		raw := supplied
		if supplied == "" && target.mode == "anthropic" {
			raw = r.Header.Get("X-Api-Key")
		} else {
			var ok bool
			raw, ok = strings.CutPrefix(supplied, "Bearer ")
			if !ok || r.Header.Get("X-Api-Key") != "" {
				raw = ""
			}
		}
		got := sha256.Sum256([]byte(raw))
		if raw == "" || subtle.ConstantTimeCompare(got[:], expected[:]) != 1 {
			failure(w, 401, "invalid_lan_share_key")
			return
		}
		if !time.Now().Before(s.state.Expires) {
			failure(w, 403, "lan_share_expired")
			return
		}
		if r.ContentLength > 8<<20 {
			failure(w, 413, "request_too_large")
			return
		}
		select {
		case concurrent <- struct{}{}:
			defer func() { <-concurrent }()
		default:
			failure(w, 429, "lan_share_busy")
			return
		}
		for {
			n := s.remaining.Load()
			if n <= 0 {
				failure(w, 429, "lan_share_limit")
				return
			}
			if s.remaining.CompareAndSwap(n, n-1) {
				break
			}
		}
		forwarded := r.Clone(r.Context())
		forwarded.URL.Path = target.prefix + r.URL.Path
		if forwarded.Body != nil {
			forwarded.Body = http.MaxBytesReader(w, forwarded.Body, 8<<20)
		}
		forwarded.Header.Del("Authorization")
		forwarded.Header.Del("X-Api-Key")
		forwarded.Header.Set("Authorization", "Bearer "+target.secret)
		target.handler.ServeHTTP(w, forwarded)
	})
}

func (m *lanManager) dispatch(w http.ResponseWriter, r *http.Request, targets func() []lanTarget) {
	var addresses []lanAddress
	var targetList []lanTarget
	var shareKey string
	findAddresses := m.addresses
	if findAddresses == nil {
		findAddresses = lanAddresses
	}
	listen := m.listen
	if listen == nil {
		listen = net.Listen
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	switch r.Method {
	case http.MethodGet:
	case http.MethodPost:
		var in lanOptions
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		d.DisallowUnknownFields()
		if d.Decode(&in) != nil || d.Decode(new(any)) != io.EOF {
			failure(w, 400, "invalid_lan_settings")
			return
		}
		if in.Action == "stop" {
			m.stopLocked()
			break
		}
		if in.Action != "start" || in.Port < 1024 || in.Port > 65535 || in.Minutes < 5 || in.Minutes > 120 || in.Calls < 1 || in.Calls > 500 {
			failure(w, 400, "invalid_lan_settings")
			return
		}
		if m.share != nil {
			failure(w, 409, "lan_already_active")
			return
		}
		addresses = findAddresses()
		var selected lanAddress
		for _, a := range addresses {
			if a.IP == in.IP {
				selected = a
				break
			}
		}
		if selected.network == nil {
			failure(w, 400, "lan_address_required")
			return
		}
		targetList = targets()
		var target lanTarget
		for _, t := range targetList {
			if t.ID == in.Target {
				target = t
				break
			}
		}
		if target.handler == nil {
			failure(w, 400, "lan_target_required")
			return
		}
		key, e := newGatewayKey()
		if e != nil {
			failure(w, 500, "lan_start_failed")
			return
		}
		expires := time.Now().Add(time.Duration(in.Minutes) * time.Minute)
		cert, public, fingerprint, e := lanCertificate(net.ParseIP(selected.IP), expires)
		if e != nil {
			failure(w, 500, "lan_start_failed")
			return
		}
		host := net.JoinHostPort(selected.IP, strconv.Itoa(in.Port))
		listener, e := listen("tcp4", host)
		if e != nil {
			failure(w, 409, "lan_port_unavailable")
			return
		}
		share := &lanShare{state: lanShareState{Address: "https://" + host + "/v1", Target: target.Name, Cert: public, Fingerprint: fingerprint, Expires: expires}}
		share.remaining.Store(in.Calls)
		share.server = &http.Server{Addr: host, Handler: share.shareHandler(host, selected.network, key, target),
			TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{cert}},
			ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 90 * time.Second, IdleTimeout: 45 * time.Second, MaxHeaderBytes: 16 << 10}
		share.timer = time.AfterFunc(time.Until(expires), func() {
			m.mu.Lock()
			defer m.mu.Unlock()
			if m.share == share {
				m.stopLocked()
			}
		})
		m.share, shareKey = share, key
		go func() {
			_ = share.server.ServeTLS(listener, "", "")
			m.mu.Lock()
			defer m.mu.Unlock()
			if m.share == share {
				m.stopLocked()
			}
		}()
	default:
		failure(w, 405, "method_not_allowed")
		return
	}
	if addresses == nil {
		addresses = findAddresses()
	}
	if targetList == nil {
		targetList = targets()
	}
	var state *lanShareState
	if m.share != nil {
		snapshot := m.share.state
		snapshot.Remaining = m.share.remaining.Load()
		state = &snapshot
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(struct {
		Status    *lanShareState `json:"share"`
		Key       string         `json:"key,omitempty"`
		Addresses []lanAddress   `json:"addresses"`
		Targets   []lanTarget    `json:"targets"`
	}{state, shareKey, addresses, targetList})
}
