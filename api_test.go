package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestAPI drives the real router over HTTP; the tables point to a temp dir, so data/ stays untouched.
func TestAPI(t *testing.T) {
	dir := t.TempDir()
	for _, d := range []*string{&inventory.dir, &lyrics.dir, &tasks.dir} {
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
	}
	for _, s := range steps {
		req, _ := http.NewRequest(s.method, srv.URL+s.path, strings.NewReader(s.body))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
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
