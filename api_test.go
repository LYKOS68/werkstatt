package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LYKOS68/werkstatt/errlog"
)

// TestAPI drives the real router over HTTP; the tables point to a temp dir, so data/ stays untouched.
func TestAPI(t *testing.T) {
	dir := t.TempDir()
	for _, d := range []*string{&inventory.dir, &lyrics.dir, &tasks.dir, &layout.dir} {
		old := *d
		*d = dir
		t.Cleanup(func() { *d = old })
	}
	srv := httptest.NewServer(newMux())
	defer srv.Close()

	steps := []struct {
		name, method, path, body string
		status                   int
		contains                 string
	}{
		{"list empty", "GET", "/api/inventory", "", 200, "[]"},
		{"create", "POST", "/api/inventory", `{"word":"Licht","syllable_count":1,"category":"noun","address":42}`, 201, `"id":1`},
		{"create second", "POST", "/api/inventory", `{"word":"Nacht"}`, 201, `"id":2`},
		{"create without word", "POST", "/api/inventory", `{"category":"x"}`, 400, "word is empty"},
		{"create typo field", "POST", "/api/inventory", `{"wrod":"x"}`, 400, "not a valid record"},
		{"create broken json", "POST", "/api/inventory", `{"word":`, 400, "not a valid record"},
		{"create address 64", "POST", "/api/inventory", `{"word":"x","address":64}`, 400, "address"},
		{"create body too large", "POST", "/api/inventory", `{"word":"` + strings.Repeat("a", maxBody) + `"}`, 400, "not a valid record"},
		{"get", "GET", "/api/inventory/1", "", 200, `"word":"Licht"`},
		{"get not a number", "GET", "/api/inventory/abc", "", 400, "positive number"},
		{"get zero", "GET", "/api/inventory/0", "", 400, "positive number"},
		{"get unknown", "GET", "/api/inventory/99", "", 404, "unknown id"},
		{"update keeps path id", "PUT", "/api/inventory/1", `{"id":7,"word":"Licht","category":"nomen"}`, 200, `"id":1`},
		{"update unknown", "PUT", "/api/inventory/99", `{"word":"x"}`, 404, "unknown id"},
		{"delete", "DELETE", "/api/inventory/2", "", 204, ""},
		{"delete again", "DELETE", "/api/inventory/2", "", 404, "unknown id"},
		{"wrong method", "PATCH", "/api/inventory/1", "", 405, "method not allowed"},
		{"lyrics create", "POST", "/api/lyrics", `{"title":"Fluch","inventory_item_ids":[1]}`, 201, `"inventory_item_ids":[1]`},
		{"lyrics list", "GET", "/api/lyrics", "", 200, `"title":"Fluch"`},
		{"task create", "POST", "/api/tasks", `{"title":"Hook","lyric_project_id":1}`, 201, `"status":"backlog"`},
		{"task move", "PUT", "/api/tasks/1", `{"title":"Hook","status":"in_progress","lyric_project_id":1}`, 200, `"status":"in_progress"`},
		{"task bad status", "PUT", "/api/tasks/1", `{"title":"Hook","status":"kaputt"}`, 400, "unknown status"},
		{"task delete", "DELETE", "/api/tasks/1", "", 204, ""},
		{"unknown endpoint", "GET", "/api/nix", "", 404, "unknown endpoint"},
		{"old route wrong method", "POST", "/api/vowels", "", 405, "method not allowed"},
		{"layout empty", "GET", "/api/layout", "", 200, `{"pos":{},"groups":[]}`},
		{"layout save sorts groups", "PUT", "/api/layout", `{"pos":{"u":[10,0],"a":[0,0],"e":[100.5,0]},"groups":[["e","a"]]}`, 200, `"groups":[["a","e"]]`},
		{"layout reload", "GET", "/api/layout", "", 200, `"e":[100.5,0]`},
		{"layout group of one", "PUT", "/api/layout", `{"pos":{"a":[0,0]},"groups":[["a"]]}`, 400, "fewer than 2"},
		{"layout window in two groups", "PUT", "/api/layout", `{"pos":{"a":[0,0],"e":[1,0],"i":[2,0]},"groups":[["a","e"],["a","i"]]}`, 400, "more than one group"},
		{"layout group without position", "PUT", "/api/layout", `{"pos":{"a":[0,0]},"groups":[["a","x"]]}`, 400, "no position"},
		{"layout typo field", "PUT", "/api/layout", `{"poss":{}}`, 400, "not a valid layout"},
		{"layout kept after bad put", "GET", "/api/layout", "", 200, `"groups":[["a","e"]]`},
		{"layout wrong method", "POST", "/api/layout", "", 405, "method not allowed"},
	}
	for _, s := range steps {
		req, _ := http.NewRequest(s.method, srv.URL+s.path, strings.NewReader(s.body))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		// Responses are indented; compacting keeps the expectations independent of whitespace.
		var flat bytes.Buffer
		if json.Compact(&flat, b) == nil {
			b = flat.Bytes()
		}
		if res.StatusCode != s.status || !strings.Contains(string(b), s.contains) {
			t.Errorf("%s: %s %s = %d %s; want %d containing %q", s.name, s.method, s.path, res.StatusCode, b, s.status, s.contains)
		}
		if s.status == 201 && !strings.HasPrefix(res.Header.Get("Location"), s.path+"/") {
			t.Errorf("%s: Location = %q", s.name, res.Header.Get("Location"))
		}
		if s.status == 204 && len(b) != 0 {
			t.Errorf("%s: 204 with body %q", s.name, b)
		}
		if s.status != 204 && res.Header.Get("Content-Type") != "application/json" {
			t.Errorf("%s: Content-Type = %q", s.name, res.Header.Get("Content-Type"))
		}
	}
}

func readLog(t *testing.T, path string) []errlog.Entry {
	t.Helper()
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []errlog.Entry
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var e errlog.Entry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			t.Fatalf("line is not JSON: %q", sc.Text())
		}
		out = append(out, e)
	}
	return out
}

// TestErrorLog: 5xx and panics land in the JSONL file with payload and stack, 4xx do not.
func TestErrorLog(t *testing.T) {
	dir := t.TempDir()
	oldLog, oldInv := errlog.File, inventory.dir
	errlog.File = filepath.Join(dir, "errors.jsonl")
	// A file where the table folder should be makes every save fail with a real 500.
	inventory.dir = filepath.Join(dir, "blocked")
	os.WriteFile(inventory.dir, nil, 0o644)
	t.Cleanup(func() { errlog.File, inventory.dir = oldLog, oldInv })

	srv := httptest.NewServer(newMux())
	defer srv.Close()
	http.Get(srv.URL + "/api/nix")                                           // 404: must not be logged
	http.Post(srv.URL+"/api/inventory", "", strings.NewReader(`{"wrod":1}`)) // 400: must not be logged
	big := `{"word":"Licht","category":"` + strings.Repeat("x", errlog.MaxPayload) + `"}`
	res, err := http.Post(srv.URL+"/api/inventory", "application/json", strings.NewReader(big))
	if err != nil || res.StatusCode != 500 {
		t.Fatalf("blocked save = %v, %v; want 500", res, err)
	}

	panicky := withErrorLog(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic("boom") }))
	rec := httptest.NewRecorder()
	panicky.ServeHTTP(rec, httptest.NewRequest("PUT", "/api/tasks/1", strings.NewReader(`{"title":"x"}`)))
	if rec.Code != 500 || !strings.Contains(rec.Body.String(), "internal error") {
		t.Fatalf("panic answered %d %q; want JSON 500", rec.Code, rec.Body)
	}

	log := readLog(t, errlog.File)
	if len(log) != 2 {
		t.Fatalf("log has %d lines, want 2 (500 + panic): %+v", len(log), log)
	}
	e := log[0]
	if e.Source != "web" || e.Status != 500 || e.Method != "POST" || e.Path != "/api/inventory" || e.Panic ||
		!e.PayloadTruncated || len(e.Payload) != errlog.MaxPayload || !strings.Contains(e.Error, "blocked") ||
		len(e.Stack) == 0 || !strings.Contains(e.Stack[0], "writeStoreError") {
		t.Fatalf("500 entry = %+v", e)
	}
	// The ring saw the 404 and the 400 before the 500; the 500 itself is recorded after its line.
	paths := []string{}
	for _, r := range e.Snapshot.Recent {
		paths = append(paths, r.Result+" "+r.What)
	}
	tail := strings.Join(paths, ",")
	if !strings.HasSuffix(tail, "404 GET /api/nix,400 POST /api/inventory") || e.Snapshot.Goroutines == 0 || e.Snapshot.HeapBytes == 0 {
		t.Fatalf("snapshot = %+v", e.Snapshot)
	}
	p := log[1]
	if !p.Panic || p.Error != "boom" || p.Payload != `{"title":"x"}` || p.PayloadTruncated ||
		!strings.Contains(strings.Join(p.Stack, "\n"), "TestErrorLog") {
		t.Fatalf("panic entry = %+v", p)
	}
}

// TestHealth: the dashboard payload is complete, and polling it does not fill the ring.
func TestHealth(t *testing.T) {
	oldLog := errlog.File
	errlog.File = filepath.Join(t.TempDir(), "errors.jsonl")
	t.Cleanup(func() { errlog.File = oldLog })
	errlog.Append(errlog.Entry{Source: "agent", Error: "x"})
	errlog.Append(errlog.Entry{Source: "web", Error: "y"})

	srv := httptest.NewServer(newMux())
	defer srv.Close()
	before := len(recent.Events())
	var h health
	for range 5 {
		res, err := http.Get(srv.URL + "/api/health")
		if err != nil || res.StatusCode != 200 {
			t.Fatalf("GET /api/health = %v, %v", res, err)
		}
		h = health{}
		json.NewDecoder(res.Body).Decode(&h)
		res.Body.Close()
	}
	if h.Errors.Total != 2 || h.Errors.Web != 1 || h.Errors.Agent != 1 || h.Errors.Last == "" {
		t.Fatalf("errors = %+v", h.Errors)
	}
	if h.Runtime.Goroutines == 0 || h.Coverage.Packages == nil {
		t.Fatalf("health = %+v", h)
	}
	if after := len(recent.Events()); after != before && after != 32 {
		t.Fatalf("ring grew from %d to %d by polling health", before, after)
	}
}
