package main

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const customProviderLimit = 32

var customProviderID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

type customProvider struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Base      string `json:"base"`
	Protocol  string `json:"protocol"`
	Responses bool   `json:"responses,omitempty"`
}

func (p customProvider) public() officialProvider {
	return officialProvider{ID: "custom-" + p.ID, Name: p.Name + "（自定义）", Base: p.Base, Protocol: p.Protocol}
}

func validCustom(p customProvider, localHost string) bool {
	if !customProviderID.MatchString(p.ID) || p.Name == "" || strings.TrimSpace(p.Name) != p.Name ||
		utf8.RuneCountInString(p.Name) > 60 || strings.IndexFunc(p.Name, unicode.IsControl) >= 0 || len(p.Base) > 400 ||
		strings.ContainsAny(p.Base, "\r\n\t ") || !(p.Protocol == "openai" || p.Protocol == "anthropic" && !p.Responses) {
		return false
	}
	up, err := readUpstream(p.Base, "validation-only")
	if err != nil || up == nil {
		return false
	}
	return !isOwnProvider(up.base.Host, up.base.Hostname(), up.base.Port(), localHost)
}
func isOwnProvider(host, hostname, port, localHost string) bool {
	if localHost == "" {
		return false
	}
	_, localPort, _ := net.SplitHostPort(localHost)
	return strings.EqualFold(host, localHost) ||
		localPort != "" && port == localPort && (loopback(hostname) || strings.EqualFold(hostname, "localhost"))
}

func (a *agentConnections) loadCustom(path, host string) error {
	a.customPath, a.localHost = path, host
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	var rows []customProvider
	d := json.NewDecoder(io.LimitReader(f, 256<<10))
	d.DisallowUnknownFields()
	if d.Decode(&rows) != nil || d.Decode(new(any)) != io.EOF || len(rows) > customProviderLimit {
		return errors.New("invalid custom-providers.json")
	}
	for _, p := range rows {
		if _, exists := a.custom[p.ID]; exists || !validCustom(p, host) {
			return errors.New("invalid custom-providers.json entry")
		}
		a.custom[p.ID] = p
	}
	return nil
}

func saveCustom(path string, rows map[string]customProvider) error {
	if path == "" {
		return nil
	}
	ordered := make([]customProvider, 0, len(rows))
	for _, p := range rows {
		ordered = append(ordered, p)
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].ID < ordered[j].ID })
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".custom-providers-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	d := json.NewEncoder(f)
	d.SetIndent("", "  ")
	err = d.Encode(ordered)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func (a *agentConnections) customSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		failure(w, 405, "method_not_allowed")
		return
	}
	var in struct {
		Action string `json:"action"`
		customProvider
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	d.DisallowUnknownFields()
	if d.Decode(&in) != nil || d.Decode(new(any)) != io.EOF || !customProviderID.MatchString(in.ID) {
		failure(w, 400, "invalid_custom_provider")
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	in.Base = strings.TrimRight(strings.TrimSpace(in.Base), "/")
	id := "custom-" + in.ID
	a.mu.Lock()
	old, exists := a.custom[in.ID]
	next := make(map[string]customProvider, len(a.custom)+1)
	for k, p := range a.custom {
		next[k] = p
	}
	switch in.Action {
	case "add":
		if exists {
			a.mu.Unlock()
			failure(w, 409, "custom_provider_exists")
			return
		}
		if len(next) >= customProviderLimit {
			a.mu.Unlock()
			failure(w, 409, "custom_provider_limit")
			return
		}
		fallthrough
	case "edit":
		if in.Action == "edit" && !exists {
			a.mu.Unlock()
			failure(w, 404, "unknown_provider")
			return
		}
		if !validCustom(in.customProvider, a.localHost) {
			a.mu.Unlock()
			failure(w, 400, "invalid_custom_provider")
			return
		}
		next[in.ID] = in.customProvider
	case "delete":
		if !exists {
			a.mu.Unlock()
			failure(w, 404, "unknown_provider")
			return
		}
		delete(next, in.ID)
	default:
		a.mu.Unlock()
		failure(w, 400, "invalid_custom_provider")
		return
	}
	if err := saveCustom(a.customPath, next); err != nil {
		a.mu.Unlock()
		failure(w, 500, "custom_provider_save_failed")
		return
	}
	a.custom = next
	if in.Action == "delete" || old.Base != in.Base || old.Protocol != in.Protocol {
		delete(a.credentials, id)
	}
	a.mu.Unlock()
	a.list(w)
}
