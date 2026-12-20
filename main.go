package main

import (
	"bufio"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

type upstream struct {
	base *url.URL
	key  string
}
type config struct {
	key            string
	primary, video *upstream
}

var videoJob = regexp.MustCompile("^/v1/videos/[A-Za-z0-9_-]{1,128}(/content)?$")
var transport = &http.Transport{
	DialContext:  (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
	MaxIdleConns: 32, MaxIdleConnsPerHost: 8, IdleConnTimeout: 60 * time.Second,
	TLSHandshakeTimeout: 10 * time.Second, ResponseHeaderTimeout: 3 * time.Minute,
	ExpectContinueTimeout: time.Second,
}

func loopback(host string) bool {
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func readUpstream(raw, key string) (*upstream, error) {
	if raw == "" && key == "" {
		return nil, nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.Opaque != "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawPath != "" || strings.ContainsAny(u.Path, "%\\") {
		return nil, errors.New("invalid upstream base URL")
	}
	for _, segment := range strings.Split(u.Path, "/") {
		if segment == "." || segment == ".." {
			return nil, errors.New("invalid upstream path")
		}
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && loopback(u.Hostname())) {
		return nil, errors.New("upstream requires HTTPS or loopback HTTP")
	}
	if key == "" || strings.ContainsAny(key, "\r\n") {
		return nil, errors.New("missing or invalid upstream key")
	}
	return &upstream{u, key}, nil
}

func failure(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"message": code, "type": "gateway_error", "code": code}})
}

func proxy(up *upstream) http.Handler { return proxyWithProtocol(up, "openai") }

func proxyWithProtocol(up *upstream, protocol string) http.Handler {
	return proxyWithTransport(up, protocol, transport)
}

func proxyWithTransport(up *upstream, protocol string, rt http.RoundTripper) http.Handler {
	if up == nil {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { failure(w, 503, "upstream_not_configured") })
	}
	return observeProxy(&httputil.ReverseProxy{
		Transport: rt, FlushInterval: -1, ErrorLog: log.New(io.Discard, "", 0),
		Rewrite: func(p *httputil.ProxyRequest) {
			p.SetURL(up.base)
			p.Out.URL.Path = strings.TrimRight(up.base.Path, "/") + strings.TrimPrefix(p.In.URL.Path, "/v1")
			p.Out.URL.RawPath = ""
			p.Out.Header = make(http.Header)
			// Never forward the client gateway key, cookies, or identity headers.
			for _, h := range []string{"Accept", "Content-Type", "Range", "Idempotency-Key"} {
				for _, value := range p.In.Header.Values(h) {
					p.Out.Header.Add(h, value)
				}
			}
			if protocol == "anthropic" {
				p.Out.Header.Set("X-Api-Key", up.key)
				for _, h := range []string{"Anthropic-Version", "Anthropic-Beta"} {
					for _, v := range p.In.Header.Values(h) {
						p.Out.Header.Add(h, v)
					}
				}
				if p.Out.Header.Get("Anthropic-Version") == "" {
					p.Out.Header.Set("Anthropic-Version", "2023-06-01")
				}
			} else if up.key != "" {
				p.Out.Header.Set("Authorization", "Bearer "+up.key)
			}
		},
		ModifyResponse: func(r *http.Response) error {
			r.Header.Del("Set-Cookie")
			r.Header.Del("Set-Cookie2")
			r.Header.Del("Clear-Site-Data")
			r.Header.Del("Refresh")
			r.Header.Set("X-Content-Type-Options", "nosniff")
			r.Header.Set("Content-Security-Policy", "sandbox; default-src 'none'; frame-ancestors 'none'")
			if r.StatusCode >= 300 && r.StatusCode < 400 && r.Header.Get("Location") != "" {
				return errors.New("upstream redirect not supported")
			}
			r.Header.Del("Alt-Svc")
			r.Header.Del("Location")
			r.Header.Set("Cache-Control", "no-store")
			usageResponse(r, protocol)
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) { failure(w, 502, "upstream_unavailable") },
	})
}

func handler(c config) http.Handler { return handlerWithAliases(c, nil) }

func handlerWithAliases(c config, aliases *aliasBook) http.Handler {
	primary := proxy(c.primary)
	video := proxy(c.video)
	expected := sha256.Sum256([]byte("Bearer " + c.key))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" && r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			_, _ = io.WriteString(w, "{\"status\":\"ok\"}\n")
			return
		}
		supplied := sha256.Sum256([]byte(r.Header.Get("Authorization")))
		if c.key == "" || subtle.ConstantTimeCompare(expected[:], supplied[:]) != 1 {
			failure(w, 401, "invalid_gateway_key")
			return
		}
		if r.URL.RawPath != "" || r.Header.Get("Upgrade") != "" || r.URL.IsAbs() {
			failure(w, 400, "unsupported_request")
			return
		}
		target := primary
		var allowed string
		switch r.URL.Path {
		case "/v1/models":
			allowed = http.MethodGet
		case "/v1/chat/completions", "/v1/responses", "/v1/images/generations", "/v1/images/edits":
			allowed = http.MethodPost
		case "/v1/videos":
			allowed = http.MethodPost
			target = video
		default:
			if !videoJob.MatchString(r.URL.Path) {
				failure(w, 404, "unknown_route")
				return
			}
			allowed = http.MethodGet
			target = video
		}
		if r.Method != allowed {
			w.Header().Set("Allow", allowed)
			failure(w, 405, "method_not_allowed")
			return
		}
		const limit = 64 << 20
		if r.ContentLength > limit {
			failure(w, 413, "request_too_large")
			return
		}
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, limit)
		}
		if r.Method == http.MethodPost {
			if err := aliases.resolve(r); err != nil {
				var max *http.MaxBytesError
				if errors.As(err, &max) {
					failure(w, 413, "request_too_large")
					return
				}
				failure(w, 400, "invalid_model_request")
				return
			}
		}
		if src, ok := r.Context().Value(usageContextKey{}).(usageSource); ok && (r.URL.Path == "/v1/videos" || videoJob.MatchString(r.URL.Path)) {
			r = usageSourceRequest(r, src.ledger, "default-video")
		}
		target.ServeHTTP(w, r)
	})
}

const version = "v0.4.0-preview.13"

func main() {
	webMode := (len(os.Args) == 2 && os.Args[1] == "--web") ||
		(len(os.Args) == 1 && runtime.GOOS == "windows" && consoleAvailable() && os.Getenv("GATEWAY_KEY") == "")
	interactive := !webMode && consoleAvailable() && (os.Getenv("GATEWAY_KEY") == "" || len(os.Args) == 2 && os.Args[1] == "--setup")
	if len(os.Args) > 1 {
		switch {
		case webMode:
		// Start the local control panel without the console wizard.
		case len(os.Args) == 2 && os.Args[1] == "--version":
			fmt.Println("GenFuse Gateway " + version)
			return
		case len(os.Args) == 2 && os.Args[1] == "--setup":
			if !interactive {
				log.Fatal("Setup requires an interactive Windows console")
			}
		default:
			log.Fatal("Usage: unified-gateway [--setup | --web | --version]")
		}
	}
	input := bufio.NewReader(os.Stdin)
	if err := run(interactive, webMode, input); err != nil {
		fmt.Fprintln(os.Stderr, "Startup error:", err)
		if interactive {
			fmt.Fprint(os.Stderr, "Press Enter to close this window...")
			_, _ = input.ReadString('\n')
		}
		os.Exit(1)
	}
}

func run(interactive, webMode bool, input *bufio.Reader) error {
	key := os.Getenv("GATEWAY_KEY")
	pURL, pKey := os.Getenv("PRIMARY_BASE_URL"), os.Getenv("PRIMARY_API_KEY")
	showKey := false
	if interactive {
		fmt.Println("GenFuse Gateway " + version)
		fmt.Println("1. DeepSeek chat  2. Custom compatible API  3. Health check only")
		var err error
		pURL, pKey, err = promptPrimary(input, os.Stdout, readSecret)
		if err != nil {
			return err
		}
		if key == "" {
			key, err = newGatewayKey()
			if err != nil {
				return err
			}
			showKey = true
		}
	}
	if webMode && key == "" {
		var err error
		key, err = newGatewayKey()
		if err != nil {
			return err
		}
	}
	if len(key) < 24 || strings.ContainsAny(key, " \t\r\n") {
		return errors.New("GATEWAY_KEY must be at least 24 characters with no whitespace. On Windows, run Start-GenFuse.cmd for setup.")
	}
	primary, err := readUpstream(pURL, pKey)
	if err != nil {
		return fmt.Errorf("primary upstream: %w", err)
	}
	video, err := readUpstream(os.Getenv("VIDEO_BASE_URL"), os.Getenv("VIDEO_API_KEY"))
	if err != nil {
		return fmt.Errorf("video upstream: %w", err)
	}
	bind := os.Getenv("GATEWAY_LISTEN")
	if bind == "" {
		bind = "127.0.0.1:8787"
	}
	host, port, err := net.SplitHostPort(bind)
	if err != nil || !loopback(host) || port == "" || port == "0" {
		return errors.New("GATEWAY_LISTEN must use a loopback IP and nonzero port")
	}
	listener, err := net.Listen("tcp", bind)
	if err != nil {
		return fmt.Errorf("cannot listen on %s: %w", bind, err)
	}
	defer listener.Close()
	if interactive {
		fmt.Printf("Health check: http://%s/healthz\nAPI Base URL: http://%s/v1\n", bind, bind)
		if showKey {
			fmt.Printf("Gateway key for this session (keep private): %s\n", key)
		} else {
			fmt.Println("Using GATEWAY_KEY from the environment.")
		}
		if primary == nil {
			fmt.Println("No chat upstream. Only the health check is available unless a video upstream is configured.")
		}
		fmt.Println("Keep this window open while using the gateway. Press Ctrl+C to stop.")
	}
	var routes http.Handler = handler(config{key, primary, video})
	if webMode {
		host := listener.Addr().String()
		var customPath string
		if dir, e := os.UserConfigDir(); e == nil {
			customPath = filepath.Join(dir, "GenFuse", "custom-providers.json")
		} else {
			log.Printf("自定义供应商仅本次运行有效：%v", e)
		}
		routes, err = webHandlerWithProfiles(host, config{key, primary, video}, customPath)
		if err != nil {
			return err
		}
		address := "http://" + host + "/"
		fmt.Printf("Open GenFuse in your browser: %s\nKeep this window open. Ctrl+C stops the gateway.\n", address)
		if runtime.GOOS == "windows" {
			cmd := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", address)
			if err := cmd.Start(); err == nil {
				go func() { _ = cmd.Wait() }()
			}
		}
	}
	s := &http.Server{Addr: bind, Handler: routes, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 2 * time.Minute, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32 << 10}
	log.Printf("local gateway listening on %s", bind)
	return s.Serve(listener)
}
