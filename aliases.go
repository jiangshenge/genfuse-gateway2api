package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"regexp"
	"sort"
	"sync"
)

// A model alias only changes the model field, never the destination or credentials.
type modelAlias struct {
	Alias string `json:"alias"`
	Model string `json:"model"`
	Kind  string `json:"kind"`
}

type aliasKey struct{ kind, name string }
type aliasBook struct {
	mu    sync.RWMutex
	items map[aliasKey]string
}

func newAliasBook() *aliasBook { return &aliasBook{items: make(map[aliasKey]string)} }

var modelToken = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:/@+-]{0,179}$`)

func (a *aliasBook) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		list := make([]modelAlias, 0, len(a.items))
		for k, model := range a.items {
			list = append(list, modelAlias{k.name, model, k.kind})
		}
		a.mu.RUnlock()
		sort.Slice(list, func(i, j int) bool {
			if list[i].Kind != list[j].Kind {
				return list[i].Kind < list[j].Kind
			}
			return list[i].Alias < list[j].Alias
		})
		_ = json.NewEncoder(w).Encode(list)
	case http.MethodPost, http.MethodDelete:
		var change modelAlias
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		d.DisallowUnknownFields()
		if d.Decode(&change) != nil || d.Decode(new(any)) != io.EOF ||
			!modelToken.MatchString(change.Alias) ||
			(change.Kind != "chat" && change.Kind != "image" && change.Kind != "video") ||
			(r.Method == http.MethodPost && !modelToken.MatchString(change.Model)) {
			failure(w, 400, "invalid_model_alias")
			return
		}
		key := aliasKey{change.Kind, change.Alias}
		a.mu.Lock()
		defer a.mu.Unlock()
		if r.Method == http.MethodDelete {
			delete(a.items, key)
		} else {
			if _, exists := a.items[key]; !exists && len(a.items) >= 256 {
				failure(w, 409, "model_alias_limit")
				return
			}
			a.items[key] = change.Model
		}
		_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	default:
		w.Header().Set("Allow", "GET, POST, DELETE")
		failure(w, 405, "method_not_allowed")
	}
}

func requestKind(path string) string {
	switch path {
	case "/v1/chat/completions", "/v1/responses":
		return "chat"
	case "/v1/images/generations", "/v1/images/edits":
		return "image"
	case "/v1/videos":
		return "video"
	}
	return ""
}

func (a *aliasBook) resolve(r *http.Request) error {
	kind := requestKind(r.URL.Path)
	if a == nil || kind == "" || r.Body == nil {
		return nil
	}

	a.mu.RLock()
	lookup := make(map[string]string)
	for k, v := range a.items {
		if k.kind == kind {
			lookup[k.name] = v
		}
	}
	a.mu.RUnlock()
	if len(lookup) == 0 {
		return nil
	}

	ct, params, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	switch ct {
	case "application/json", "":
		body, err := io.ReadAll(r.Body)
		r.Body.Close()
		if err != nil {
			return err
		}
		var data map[string]json.RawMessage
		var model string
		if json.Unmarshal(body, &data) == nil && json.Unmarshal(data["model"], &model) == nil {
			if dest, found := lookup[model]; found && dest != model {
				data["model"], _ = json.Marshal(dest)
				body, err = json.Marshal(data)
				if err != nil {
					return err
				}
			}
		}
		setModelBody(r, body)
	case "multipart/form-data":
		if params["boundary"] == "" {
			return errors.New("missing multipart boundary")
		}
		body, err := io.ReadAll(r.Body)
		r.Body.Close()
		if err != nil {
			return err
		}
		read := multipart.NewReader(bytes.NewReader(body), params["boundary"])
		var ptr int
		var out bytes.Buffer
		write := multipart.NewWriter(&out)
		for {
			part, err := read.NextRawPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}
			f, err := write.CreatePart(part.Header)
			if err != nil {
				return err
			}
			if part.FormName() == "model" && part.FileName() == "" && part.Header.Get("Content-Transfer-Encoding") == "" {
				raw, err := io.ReadAll(part)
				if err != nil {
					return err
				}
				if dest, ok := lookup[string(raw)]; ok && dest != string(raw) {
					raw = []byte(dest)
					ptr++
				}
				if _, err := f.Write(raw); err != nil {
					return err
				}
			} else if _, err := io.Copy(f, part); err != nil {
				return err
			}
		}
		if ptr == 0 {
			setModelBody(r, body)
			return nil
		}
		if err := write.Close(); err != nil {
			return err
		}
		r.Header.Set("Content-Type", write.FormDataContentType())
		setModelBody(r, out.Bytes())
	}
	return nil
}

func setModelBody(r *http.Request, body []byte) {
	r.Body = io.NopCloser(bytes.NewReader(body))
	r.ContentLength = int64(len(body))
	r.TransferEncoding = nil
	r.Header.Del("Content-Length")
}
