package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const usageMax = (1 << 53) - 1
const usageMaxBuckets = 256

type usageCount struct {
	Calls          uint64 `json:"calls"`
	Failed         uint64 `json:"failed"`
	Reported       uint64 `json:"reported"`
	InputReported  uint64 `json:"input_reported"`
	OutputReported uint64 `json:"output_reported"`
	Missing        uint64 `json:"missing"`
	Input          uint64 `json:"input"`
	Output         uint64 `json:"output"`
	Total          uint64 `json:"total"`
}

func countAdd(a, b uint64) uint64 {
	if b > usageMax || a > usageMax-b {
		return usageMax
	}
	return a + b
}
func (c *usageCount) merge(x usageCount) {
	c.Calls = countAdd(c.Calls, x.Calls)
	c.Failed = countAdd(c.Failed, x.Failed)
	c.Reported = countAdd(c.Reported, x.Reported)
	c.InputReported = countAdd(c.InputReported, x.InputReported)
	c.OutputReported = countAdd(c.OutputReported, x.OutputReported)
	c.Missing = countAdd(c.Missing, x.Missing)
	c.Input = countAdd(c.Input, x.Input)
	c.Output = countAdd(c.Output, x.Output)
	c.Total = countAdd(c.Total, x.Total)
}

type usageLedger struct {
	mu        sync.Mutex
	all       map[string]usageCount
	path      string
	pending   bool
	saveError bool
}

func newUsage(path string) *usageLedger {
	l := &usageLedger{all: make(map[string]usageCount), path: path}
	if path == "" {
		return l
	}
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return l
	}
	if err == nil {
		defer f.Close()
		var fromDisk map[string]usageCount
		d := json.NewDecoder(io.LimitReader(f, 128<<10))
		err = d.Decode(&fromDisk)
		if err == nil && fromDisk != nil && len(fromDisk) <= usageMaxBuckets+1 && d.Decode(new(any)) == io.EOF {
			for id, c := range fromDisk {
				if (validUsageID(id)) && c.Calls > 0 && c.Failed <= c.Calls && c.Reported <= c.Calls && c.Missing <= c.Calls {
					var bound usageCount
					bound.merge(c)
					l.all[id] = bound
				}
			}
			return l
		}
	}
	// Preserve unreadable history rather than overwriting it with an empty file.
	l.path = ""
	l.saveError = true
	log.Print("GenFuse usage history unreadable; using session-only counters")
	return l
}
func validUsageID(id string) bool {
	return id == "other" || id == "default-primary" || id == "default-video" || customProviderID.MatchString(strings.TrimPrefix(id, "custom-"))
}
func (l *usageLedger) record(id string, c usageCount) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, known := l.all[id]; !known && len(l.all) >= usageMaxBuckets {
		id = "other"
	}
	current := l.all[id]
	current.merge(c)
	l.all[id] = current
	if l.path != "" && !l.pending {
		l.pending = true
		time.AfterFunc(350*time.Millisecond, l.flush)
	}
}
func (l *usageLedger) flush() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.pending || l.path == "" {
		return
	}
	l.pending = false
	l.saveError = writeUsage(l.path, l.all) != nil
}
func writeUsage(path string, rows map[string]usageCount) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".usage-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(rows)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func (l *usageLedger) list(w http.ResponseWriter, r *http.Request, name func(string) string) {
	if r.Method != http.MethodGet {
		failure(w, 405, "method_not_allowed")
		return
	}
	type row struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		usageCount
	}
	var totals usageCount
	l.mu.Lock()
	rows := make([]row, 0, len(l.all))
	for id, c := range l.all {
		rows = append(rows, row{id, name(id), c})
		totals.merge(c)
	}
	persist, saveError := l.path != "", l.saveError
	l.mu.Unlock()
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Calls == rows[j].Calls {
			return rows[i].ID < rows[j].ID
		}
		return rows[i].Calls > rows[j].Calls
	})
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"totals": totals, "providers": rows, "persistent": persist, "save_error": saveError})
}

type usageContextKey struct{}
type usageSource struct {
	ledger *usageLedger
	id     string
}
type usageCallKey struct{}
type usageCall struct {
	status       int
	result       tokenReport
	expectTokens bool
}

func usageSourceRequest(r *http.Request, l *usageLedger, id string) *http.Request {
	if l == nil {
		return r
	}
	return r.WithContext(context.WithValue(r.Context(), usageContextKey{}, usageSource{l, id}))
}
func observeProxy(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		source, ok := r.Context().Value(usageContextKey{}).(usageSource)
		if !ok {
			h.ServeHTTP(w, r)
			return
		}
		call := &usageCall{expectTokens: r.Method == http.MethodPost && !strings.HasSuffix(r.URL.Path, "/count_tokens")}
		defer func() {
			c := usageCount{Calls: 1}
			if call.status < 200 || call.status >= 300 {
				c.Failed = 1
			}
			if call.result.known() {
				c.Reported = 1
				if call.result.hasInput {
					c.InputReported = 1
				}
				if call.result.hasOutput {
					c.OutputReported = 1
				}
				c.Input, c.Output, c.Total = call.result.input, call.result.output, call.result.total
				if !call.result.hasTotal {
					c.Total = countAdd(c.Input, c.Output)
				}
			} else if call.expectTokens {
				c.Missing = 1
			}
			source.ledger.record(source.id, c)
		}()
		h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), usageCallKey{}, call)))
	})
}
func usageResponse(r *http.Response, protocol string) {
	if r.Request == nil {
		return
	}
	c, ok := r.Request.Context().Value(usageCallKey{}).(*usageCall)
	if !ok {
		return
	}
	c.status = r.StatusCode
	if !c.expectTokens || c.status < 200 || c.status >= 300 || r.Body == nil || r.Header.Get("Content-Encoding") != "" {
		return
	}
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if media != "text/event-stream" && media != "application/json" && !strings.HasSuffix(media, "+json") {
		return
	}
	r.Body = &usageBody{ReadCloser: r.Body, call: c, sse: media == "text/event-stream", anthropic: protocol == "anthropic"}
}

type tokenReport struct {
	input, output, total          uint64
	hasInput, hasOutput, hasTotal bool
}

func (t tokenReport) known() bool { return t.hasInput || t.hasOutput || t.hasTotal }

type upstreamTokenUsage struct {
	Prompt     *uint64 `json:"prompt_tokens"`
	Completion *uint64 `json:"completion_tokens"`
	Input      *uint64 `json:"input_tokens"`
	Output     *uint64 `json:"output_tokens"`
	Total      *uint64 `json:"total_tokens"`
	CacheRead  *uint64 `json:"cache_read_input_tokens"`
	CacheWrite *uint64 `json:"cache_creation_input_tokens"`
}
type usageEnvelope struct {
	Usage    *upstreamTokenUsage   `json:"usage"`
	Response *usageEnvelopeShallow `json:"response"`
	Message  *usageEnvelopeShallow `json:"message"`
	Type     string                `json:"type"`
}
type usageEnvelopeShallow struct {
	Usage *upstreamTokenUsage `json:"usage"`
}

func (t *tokenReport) merge(data []byte, anthropic bool) bool {
	var e usageEnvelope
	if json.Unmarshal(data, &e) != nil {
		return false
	}
	u := e.Usage
	if u == nil && e.Response != nil {
		u = e.Response.Usage
	}
	if u == nil && e.Message != nil {
		u = e.Message.Usage
	}
	if u != nil {
		set := func(dst *uint64, present *bool, value *uint64) {
			if value != nil && *value <= usageMax {
				*dst = *value
				*present = true
			}
		}
		inp, out := u.Input, u.Output
		if inp == nil {
			inp = u.Prompt
		}
		if out == nil {
			out = u.Completion
		}
		if anthropic && inp != nil && *inp <= usageMax {
			full := *inp
			for _, n := range []*uint64{u.CacheRead, u.CacheWrite} {
				if n != nil && *n <= usageMax {
					full = countAdd(full, *n)
				}
			}
			inp = &full
		}
		set(&t.input, &t.hasInput, inp)
		set(&t.output, &t.hasOutput, out)
		set(&t.total, &t.hasTotal, u.Total)
	}
	return e.Type == "error" || e.Type == "response.failed" || e.Type == "response.incomplete"
}

type usageBody struct {
	io.ReadCloser
	call                                  *usageCall
	sse, anthropic, overflow, lineTooLong bool
	line, event                           []byte
}

const jsonUsageLimit = 2 << 20
const sseUsageLimit = 256 << 10

func (b *usageBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if b.sse {
		data := p[:n]
		for len(data) > 0 {
			i := bytes.IndexByte(data, '\n')
			if i < 0 {
				b.sseLinePart(data)
				break
			}
			b.sseLinePart(data[:i])
			b.sseLineEnd()
			data = data[i+1:]
		}
		if err == io.EOF && len(b.line) > 0 {
			b.sseLineEnd()
		}
		if err == io.EOF {
			b.sseEventEnd()
		}
	} else if !b.overflow {
		if len(b.event)+n > jsonUsageLimit {
			b.overflow = true
			b.event = nil
		} else {
			b.event = append(b.event, p[:n]...)
			if err == io.EOF && b.call.result.merge(b.event, b.anthropic) {
				b.call.status = 502
			}
		}
	}
	if err != nil && err != io.EOF {
		b.call.status = 502
	}
	return n, err
}
func (b *usageBody) sseLinePart(p []byte) {
	if b.lineTooLong {
		return
	}
	if len(b.line)+len(p) > sseUsageLimit {
		b.line = nil
		b.lineTooLong = true
		return
	}
	b.line = append(b.line, p...)
}
func (b *usageBody) sseLineEnd() {
	line := bytes.TrimSuffix(b.line, []byte{'\r'})
	if b.lineTooLong {
		b.overflow = true
	} else if len(line) == 0 {
		b.sseEventEnd()
	} else if p, ok := bytes.CutPrefix(line, []byte("data:")); ok && !b.overflow {
		p = bytes.TrimPrefix(p, []byte{' '})
		if len(b.event)+len(p)+1 > sseUsageLimit {
			b.overflow = true
			b.event = nil
		} else {
			b.event = append(b.event, p...)
			b.event = append(b.event, '\n')
		}
	}
	b.line = b.line[:0]
	b.lineTooLong = false
}
func (b *usageBody) sseEventEnd() {
	if !b.overflow && len(b.event) > 0 && b.call.result.merge(b.event, b.anthropic) {
		b.call.status = 502
	}
	b.event = b.event[:0]
	b.overflow = false
}
