package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"
)

// maxBody caps request bodies, so a runaway client cannot fill memory on the phone.
const maxBody = 1 << 20

// recordID reads {id} from the path; anything but a positive integer is the caller's fault (400).
func recordID(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	return id, err == nil && id > 0
}

// readBody decodes the request into one record. Unknown fields are rejected, so a typo like
// "wrod" fails loudly instead of silently storing an empty word.
func readBody[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var rec T
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.DisallowUnknownFields()
	err := dec.Decode(&rec)
	return rec, err
}

// writeStoreError maps data-layer errors to status codes; only our own validation text goes out.
// For 500 it records the cause and the stack here, at the origin, for the error log.
func writeStoreError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, errInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, errNotFound):
		writeError(w, http.StatusNotFound, "unknown id")
	default:
		noteError(r, err)
		writeError(w, http.StatusInternalServerError, "data not readable or writable")
	}
}

// The five handlers below serve every table the same way, so inventory, lyrics and tasks cannot drift apart.

func handleList[T any](tb *table[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		recs, err := tb.list()
		if err != nil {
			writeStoreError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, recs)
	}
}

func handleGet[T any](tb *table[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := recordID(r)
		if !ok {
			writeError(w, http.StatusBadRequest, "id is not a positive number")
			return
		}
		rec, err := tb.get(id)
		if err != nil {
			writeStoreError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, rec)
	}
}

// handleCreate answers 201 with the stored record and its Location, since the ID is assigned here.
func handleCreate[T any](tb *table[T], base string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		in, err := readBody[T](w, r)
		if err != nil {
			writeError(w, http.StatusBadRequest, "body is not a valid record")
			return
		}
		rec, err := tb.create(in)
		if err != nil {
			writeStoreError(w, r, err)
			return
		}
		w.Header().Set("Location", fmt.Sprintf("%s/%d", base, *tb.id(&rec)))
		writeJSON(w, http.StatusCreated, rec)
	}
}

// handleUpdate replaces the whole record (PUT); the ID comes from the path, not the body.
func handleUpdate[T any](tb *table[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := recordID(r)
		if !ok {
			writeError(w, http.StatusBadRequest, "id is not a positive number")
			return
		}
		in, err := readBody[T](w, r)
		if err != nil {
			writeError(w, http.StatusBadRequest, "body is not a valid record")
			return
		}
		rec, err := tb.update(id, in)
		if err != nil {
			writeStoreError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, rec)
	}
}

// handleDelete answers 204 without body; it is the only success response that is not JSON.
func handleDelete[T any](tb *table[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := recordID(r)
		if !ok {
			writeError(w, http.StatusBadRequest, "id is not a positive number")
			return
		}
		if err := tb.remove(id); err != nil {
			writeStoreError(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// --- error log: data/errors.jsonl, one JSON object per line, not in git ---

// maxPayload keeps one log line readable; a whole lyric text is not needed to rebuild the request.
const maxPayload = 4 << 10

// errorEntry is one line in the error log. Stack is only filled for 5xx and panics:
// expected client errors (4xx) are not logged at all, so no stack is walked for them.
type errorEntry struct {
	Time             string   `json:"time"`
	Method           string   `json:"method"`
	Path             string   `json:"path"`
	Status           int      `json:"status"`
	Error            string   `json:"error"`
	Panic            bool     `json:"panic"`
	Payload          string   `json:"payload"`
	PayloadTruncated bool     `json:"payload_truncated"`
	Stack            []string `json:"stack"`
	Snapshot         snapshot `json:"snapshot"`
}

// --- session snapshot: runtime state at the moment of the error ---

// recentRequest is one finished request in the ring buffer.
type recentRequest struct {
	Time   string `json:"time"`
	Method string `json:"method"`
	Path   string `json:"path"`
	Status int    `json:"status"`
	Millis int64  `json:"ms"`
}

// snapshot is exported with every log line: what the process was doing and what led up to the error.
type snapshot struct {
	UptimeSec  int64           `json:"uptime_s"`
	Goroutines int             `json:"goroutines"`
	HeapBytes  uint64          `json:"heap_bytes"`
	Recent     []recentRequest `json:"recent"`
}

// ringSize bounds the history, so recording every request costs fixed memory, never more.
const ringSize = 32

// recent records every request continuously; on an error it shows the requests that came before.
// mu guards buf and next, since requests finish concurrently.
var recent = struct {
	mu   sync.Mutex
	buf  [ringSize]recentRequest
	next int
	full bool
}{}

var started = time.Now()

func recordRequest(r recentRequest) {
	recent.mu.Lock()
	defer recent.mu.Unlock()
	recent.buf[recent.next] = r
	recent.next = (recent.next + 1) % ringSize
	recent.full = recent.full || recent.next == 0
}

// takeSnapshot copies the ring oldest first; ReadMemStats briefly stops the world, fine since it only runs on 5xx.
func takeSnapshot() snapshot {
	recent.mu.Lock()
	out := []recentRequest{}
	if recent.full {
		out = append(out, recent.buf[recent.next:]...)
	}
	out = append(out, recent.buf[:recent.next]...)
	recent.mu.Unlock()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return snapshot{
		UptimeSec: int64(time.Since(started).Seconds()), Goroutines: runtime.NumGoroutine(),
		HeapBytes: m.HeapAlloc, Recent: out,
	}
}

// errorLog serializes appends; path is a field so tests can point it at a temp dir.
var errorLog = struct {
	mu   sync.Mutex
	path string
}{path: filepath.Join(storeDir, "errors.jsonl")}

// errorNote is the context carrier: it travels in the request context, so the origin of a 500 can hand cause and stack to the middleware.
type errorNote struct {
	err   error
	stack []string
}

type noteKey struct{}

// stack returns the callers above skip as "func file:line", capped at 32 frames.
func stack(skip int) []string {
	pcs := make([]uintptr, 32)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(skip+1, pcs)])
	out := []string{}
	for {
		f, more := frames.Next()
		out = append(out, fmt.Sprintf("%s %s:%d", f.Function, filepath.Base(f.File), f.Line))
		if !more {
			return out
		}
	}
}

func noteError(r *http.Request, err error) {
	if n, ok := r.Context().Value(noteKey{}).(*errorNote); ok {
		n.err, n.stack = err, stack(2)
	}
}

// appendError writes one line with a single Write on an O_APPEND file: a temp file + rename
// would rewrite the whole log per error, while one small append is never split on disk.
// A failing log must never break the response, so errors only go to stderr.
func appendError(e errorEntry) {
	line, err := json.Marshal(e)
	if err != nil {
		log.Printf("error log: %v", err)
		return
	}
	errorLog.mu.Lock()
	defer errorLog.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(errorLog.path), 0o755); err != nil {
		log.Printf("error log: %v", err)
		return
	}
	f, err := os.OpenFile(errorLog.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Printf("error log: %v", err)
		return
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		log.Printf("error log: %v", err)
	}
}

// statusWriter remembers the status code, since http.ResponseWriter does not expose it.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

func (s *statusWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// withErrorLog wraps the router: it keeps a copy of the body as payload, turns a panic into a
// JSON 500 instead of a dropped connection, and logs every 5xx with method, path and payload.
func withErrorLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// One byte over maxBody, so readBody still sees an oversized body and answers 400.
		body, _ := io.ReadAll(io.LimitReader(r.Body, maxBody+1))
		r.Body = io.NopCloser(bytes.NewReader(body))
		note := &errorNote{}
		r = r.WithContext(context.WithValue(r.Context(), noteKey{}, note))
		sw := &statusWriter{ResponseWriter: w}
		begin := time.Now()
		// Recorded after the log line, so the snapshot shows what came before this request.
		finish := func(status int) {
			recordRequest(recentRequest{
				Time: begin.Format(time.RFC3339), Method: r.Method, Path: r.URL.Path,
				Status: status, Millis: time.Since(begin).Milliseconds(),
			})
		}

		entry := func(status int) errorEntry {
			p := body
			if len(p) > maxPayload {
				p = p[:maxPayload]
			}
			return errorEntry{
				Time: time.Now().Format(time.RFC3339), Method: r.Method, Path: r.URL.Path, Status: status,
				Payload: string(p), PayloadTruncated: len(body) > maxPayload, Stack: []string{},
				Snapshot: takeSnapshot(),
			}
		}
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			// Deferred during panicking, so the stack still holds the frames that panicked.
			e := entry(http.StatusInternalServerError)
			e.Error, e.Panic, e.Stack = fmt.Sprint(v), true, stack(2)
			appendError(e)
			if sw.status == 0 {
				writeError(sw, http.StatusInternalServerError, "internal error")
			}
			finish(http.StatusInternalServerError)
		}()

		next.ServeHTTP(sw, r)

		if sw.status < 500 {
			finish(sw.status)
			return
		}
		e := entry(sw.status)
		e.Error = fmt.Sprintf("status %d", sw.status)
		if note.err != nil {
			e.Error, e.Stack = note.err.Error(), note.stack
		}
		appendError(e)
		finish(sw.status)
	})
}
