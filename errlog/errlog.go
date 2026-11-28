// Package errlog appends unexpected errors to data/errors.jsonl, one JSON object per line.
// The web server (main.go serve) and the agent bridge (main.go agent) are two processes
// that share this file, so the writing rules live here once.
package errlog

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

// File is relative to the repo root; both processes are started there (go run . serve / agent).
var File = filepath.Join("data", "errors.jsonl")

// MaxPayload keeps one line readable; a whole lyric or prompt is not needed to rebuild the case.
const MaxPayload = 4 << 10

// Entry is one line. Source tells the process ("web" or "agent"); the HTTP fields stay empty for
// the agent, Context carries the agent's run state. Stack is only filled where the error is
// unexpected (5xx, panic, a run that could not start); expected failures are not walked.
type Entry struct {
	Time             string            `json:"time"`
	Source           string            `json:"source"`
	Method           string            `json:"method,omitempty"`
	Path             string            `json:"path,omitempty"`
	Status           int               `json:"status,omitempty"`
	Error            string            `json:"error"`
	Panic            bool              `json:"panic"`
	Context          map[string]string `json:"context,omitempty"`
	Payload          string            `json:"payload"`
	PayloadTruncated bool              `json:"payload_truncated"`
	Output           []string          `json:"output,omitempty"`
	Stack            []string          `json:"stack"`
	Snapshot         Snapshot          `json:"snapshot"`
}

// SetPayload stores at most MaxPayload bytes and marks the cut.
func (e *Entry) SetPayload(b []byte) {
	e.PayloadTruncated = len(b) > MaxPayload
	if e.PayloadTruncated {
		b = b[:MaxPayload]
	}
	e.Payload = string(b)
}

// Event is one finished step in a Ring: a request ("GET /api/inventory", "404") or an agent run ("prompt claude", "failed").
type Event struct {
	Time   string `json:"time"`
	What   string `json:"what"`
	Result string `json:"result"`
	Millis int64  `json:"ms"`
}

// Snapshot is the runtime state at the moment of the error: how the process is doing and what led up to it.
type Snapshot struct {
	UptimeSec  int64   `json:"uptime_s"`
	Goroutines int     `json:"goroutines"`
	HeapBytes  uint64  `json:"heap_bytes"`
	Recent     []Event `json:"recent"`
}

// Ring records events continuously in fixed memory; mu guards it, since requests and runs finish concurrently.
type Ring struct {
	mu   sync.Mutex
	buf  []Event
	next int
	full bool
}

func NewRing(size int) *Ring { return &Ring{buf: make([]Event, size)} }

// Add records one step that started at begin.
func (r *Ring) Add(begin time.Time, what, result string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.buf[r.next] = Event{Time: begin.Format(time.RFC3339), What: what, Result: result, Millis: time.Since(begin).Milliseconds()}
	r.next = (r.next + 1) % len(r.buf)
	r.full = r.full || r.next == 0
}

// Events returns a copy, oldest first; never nil.
func (r *Ring) Events() []Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []Event{}
	if r.full {
		out = append(out, r.buf[r.next:]...)
	}
	return append(out, r.buf[:r.next]...)
}

var started = time.Now()

// Take builds the snapshot; ReadMemStats briefly stops the world, fine since it only runs on errors.
func Take(r *Ring) Snapshot {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return Snapshot{
		UptimeSec: int64(time.Since(started).Seconds()), Goroutines: runtime.NumGoroutine(),
		HeapBytes: m.HeapAlloc, Recent: r.Events(),
	}
}

// Stack returns the callers above skip (0 = the caller of Stack) as "func file:line", capped at 32 frames.
func Stack(skip int) []string {
	pcs := make([]uintptr, 32)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(skip+2, pcs)])
	out := []string{}
	for {
		f, more := frames.Next()
		out = append(out, fmt.Sprintf("%s %s:%d", f.Function, filepath.Base(f.File), f.Line))
		if !more {
			return out
		}
	}
}

var mu sync.Mutex

// Append writes e as one line with a single Write on an O_APPEND file.
//
// Why not temp file + rename: that rewrites the whole log per error, and two processes doing it
// at once would drop each other's lines. With O_APPEND the kernel moves to the end and writes in
// one step (Linux and Windows), so lines of both processes never overlap or overwrite each other.
// mu additionally orders the goroutines of one process. A failing log must never break the
// caller, so errors only go to stderr.
func Append(e Entry) {
	if e.Time == "" {
		e.Time = time.Now().Format(time.RFC3339)
	}
	if e.Stack == nil {
		e.Stack = []string{}
	}
	line, err := json.Marshal(e)
	if err != nil {
		log.Printf("errlog: %v", err)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(File), 0o755); err != nil {
		log.Printf("errlog: %v", err)
		return
	}
	f, err := os.OpenFile(File, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Printf("errlog: %v", err)
		return
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		log.Printf("errlog: %v", err)
	}
}
