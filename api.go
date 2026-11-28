package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/LYKOS68/werkstatt/errlog"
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

// health is the dashboard payload: runtime of this server, error log counts and the last coverage run.
type health struct {
	Runtime  errlog.Snapshot `json:"runtime"`
	Errors   errorCounts     `json:"errors"`
	Coverage coverageReport  `json:"coverage"`
}

// handleLayoutGet returns the stored canvas layout; without a file it is empty, never 404.
func handleLayoutGet(w http.ResponseWriter, r *http.Request) {
	l, err := layout.load()
	if err != nil {
		writeStoreError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, l)
}

// handleLayoutPut replaces the whole layout and answers with the normalized state as stored.
func handleLayoutPut(w http.ResponseWriter, r *http.Request) {
	in, err := readBody[Layout](w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "body is not a valid layout")
		return
	}
	l, err := layout.save(in)
	if err != nil {
		writeStoreError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, l)
}

// healthPath is polled every few seconds; it stays out of the ring, or it would push out the requests that matter.
const healthPath = "/api/health"

func handleHealth(w http.ResponseWriter, r *http.Request) {
	errs, err := countErrors()
	if err != nil {
		writeStoreError(w, r, err)
		return
	}
	cov, err := readCoverage()
	if err != nil {
		writeStoreError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, health{Runtime: errlog.Take(recent), Errors: errs, Coverage: cov})
}

// --- error log: data/errors.jsonl via errlog, shared with the agent bridge ---

// recent records every request continuously (session snapshot); 32 entries in fixed memory.
var recent = errlog.NewRing(32)

// errorNote is the context carrier: it travels in the request context, so the origin of a 500
// can hand cause and stack to withErrorLog.
type errorNote struct {
	err   error
	stack []string
}

type noteKey struct{}

// noteError keeps the stack from writeStoreError up, i.e. where the 500 is decided.
func noteError(r *http.Request, err error) {
	if n, ok := r.Context().Value(noteKey{}).(*errorNote); ok {
		n.err, n.stack = err, errlog.Stack(1)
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
// 4xx are expected client errors and never logged, so no stack is walked for them.
func withErrorLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// One byte over maxBody, so readBody still sees an oversized body and answers 400.
		body, _ := io.ReadAll(io.LimitReader(r.Body, maxBody+1))
		r.Body = io.NopCloser(bytes.NewReader(body))
		note := &errorNote{}
		r = r.WithContext(context.WithValue(r.Context(), noteKey{}, note))
		sw := &statusWriter{ResponseWriter: w}
		begin := time.Now()
		what := r.Method + " " + r.URL.Path

		entry := func(status int) errlog.Entry {
			e := errlog.Entry{Source: "web", Method: r.Method, Path: r.URL.Path, Status: status, Snapshot: errlog.Take(recent)}
			e.SetPayload(body)
			return e
		}
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			// Deferred during panicking, so the stack still holds the frames that panicked.
			e := entry(http.StatusInternalServerError)
			e.Error, e.Panic, e.Stack = fmt.Sprint(v), true, errlog.Stack(1)
			errlog.Append(e)
			if sw.status == 0 {
				writeError(sw, http.StatusInternalServerError, "internal error")
			}
			// Recorded after the log line, so the snapshot shows what came before this request.
			recent.Add(begin, what, "500")
		}()

		next.ServeHTTP(sw, r)

		if sw.status >= 500 {
			e := entry(sw.status)
			e.Error = fmt.Sprintf("status %d", sw.status)
			if note.err != nil {
				e.Error, e.Stack = note.err.Error(), note.stack
			}
			errlog.Append(e)
		}
		if r.URL.Path != healthPath {
			recent.Add(begin, what, strconv.Itoa(sw.status))
		}
	})
}
