package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func newItems(t *testing.T) *table[InventoryItem] {
	t.Helper()
	return &table[InventoryItem]{dir: t.TempDir(), file: "inventory.json", id: func(r *InventoryItem) *int { return &r.ID }, check: checkItem}
}

func readFile(t *testing.T, tb *table[InventoryItem]) string {
	t.Helper()
	b, err := os.ReadFile(tb.path())
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func tmpLeft(t *testing.T, dir string) []string {
	t.Helper()
	m, err := filepath.Glob(filepath.Join(dir, "*.tmp"))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestAddr(t *testing.T) {
	if got := Addr(State, Bravo, 0); got != 0x04 || got.String() != "State/Bravo/Zoom1" {
		t.Fatalf("Addr(State, Bravo, 0) = %#02x %q, want 0x04 State/Bravo/Zoom1", uint8(got), got)
	}
	for a := Address(0); a <= maxAddress; a++ {
		if Addr(a.Object(), a.Operator(), a.Zoom()) != a {
			t.Fatalf("round trip broken at %#02x", uint8(a))
		}
	}
	// Values above 3 are masked per layer, so they cannot spill into the next layer.
	if Addr(7, 7, 7) != Addr(3, 3, 3) {
		t.Fatal("layer overflow leaks into neighbour bits")
	}
	if err := checkAddress(maxAddress + 1); !errors.Is(err, errInvalid) {
		t.Fatalf("0x40 accepted: %v", err)
	}
}

func TestMissingFileIsEmpty(t *testing.T) {
	tb := newItems(t)
	recs, err := tb.list()
	if err != nil || recs == nil || len(recs) != 0 {
		t.Fatalf("list = %v, %v; want [] and no error", recs, err)
	}
	if _, err := os.Stat(tb.path()); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a read must not create the file")
	}
}

func TestCRUD(t *testing.T) {
	tb := newItems(t)
	a, err := tb.create(InventoryItem{ID: 99, Word: "Haus", SyllableCount: 1})
	if err != nil || a.ID != 1 {
		t.Fatalf("create = %+v, %v; want ID 1 (given ID ignored)", a, err)
	}
	b, _ := tb.create(InventoryItem{Word: "Maus"})
	u, err := tb.update(a.ID, InventoryItem{ID: b.ID, Word: "Haus", Category: "noun"})
	if err != nil || u.ID != a.ID {
		t.Fatalf("update = %+v, %v; want ID kept at %d", u, err, a.ID)
	}
	if got, _ := tb.get(a.ID); got.Category != "noun" {
		t.Fatalf("get after update = %+v", got)
	}
	if err := tb.remove(b.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := tb.get(b.ID); !errors.Is(err, errNotFound) {
		t.Fatalf("get deleted = %v, want errNotFound", err)
	}
	// The highest ID was deleted; it must not come back.
	if c, _ := tb.create(InventoryItem{Word: "raus"}); c.ID != 3 {
		t.Fatalf("ID after delete = %d, want 3", c.ID)
	}
}

func TestRejectedWritesLeaveFile(t *testing.T) {
	tb := newItems(t)
	tb.create(InventoryItem{Word: "Haus"})
	before := readFile(t, tb)
	cases := map[string]func() error{
		"invalid create":  func() error { _, err := tb.create(InventoryItem{}); return err },
		"invalid address": func() error { _, err := tb.create(InventoryItem{Word: "x", Address: 0x40}); return err },
		"invalid update":  func() error { _, err := tb.update(1, InventoryItem{}); return err },
		"unknown update":  func() error { _, err := tb.update(42, InventoryItem{Word: "x"}); return err },
		"unknown remove":  func() error { return tb.remove(42) },
	}
	for name, fn := range cases {
		if err := fn(); err == nil {
			t.Errorf("%s: no error", name)
		}
		if readFile(t, tb) != before {
			t.Errorf("%s: file changed", name)
		}
	}
}

func TestCorruptFileBlocksWrites(t *testing.T) {
	tb := newItems(t)
	os.WriteFile(tb.path(), []byte(`[{"id":1,"word":"Ha`), 0o644)
	if _, err := tb.create(InventoryItem{Word: "x"}); err == nil {
		t.Fatal("create on corrupt file succeeded")
	}
	if got := readFile(t, tb); got != `[{"id":1,"word":"Ha` {
		t.Fatalf("corrupt file overwritten: %q", got)
	}
}

func TestHandEditedFile(t *testing.T) {
	tb := newItems(t)
	// next_id missing and records null: both must be repaired on load.
	os.WriteFile(tb.path(), []byte(`{"records":[{"id":5,"word":"a"}]}`), 0o644)
	if c, err := tb.create(InventoryItem{Word: "b"}); err != nil || c.ID != 6 {
		t.Fatalf("create = %+v, %v; want ID 6", c, err)
	}
	os.WriteFile(tb.path(), []byte(`{"next_id":3,"records":null}`), 0o644)
	if recs, err := tb.list(); err != nil || recs == nil {
		t.Fatalf("null records = %v, %v; want []", recs, err)
	}
}

func TestNoTempFilesLeft(t *testing.T) {
	tb := newItems(t)
	// A crash leftover next to the file must be ignored by load.
	os.WriteFile(filepath.Join(tb.dir, "inventory.json.123.tmp"), []byte("garbage"), 0o644)
	for range 5 {
		tb.create(InventoryItem{Word: "x"})
	}
	if left := tmpLeft(t, tb.dir); len(left) != 1 {
		t.Fatalf("temp files = %v, want only the planted one", left)
	}

	// A failing rename (target is a folder) must return an error and clean up its temp file.
	broken := newItems(t)
	os.Mkdir(broken.path(), 0o755)
	if _, err := broken.create(InventoryItem{Word: "x"}); err == nil {
		t.Fatal("create succeeded although the target is a folder")
	}
	if left := tmpLeft(t, broken.dir); len(left) != 0 {
		t.Fatalf("temp files after failed save = %v", left)
	}
}

func TestJSONShape(t *testing.T) {
	tb := &table[LyricProject]{dir: t.TempDir(), file: "lyrics.json", id: func(r *LyricProject) *int { return &r.ID }, check: checkProject}
	tb.create(LyricProject{Title: "Fluch", Address: Addr(Information, Charlie, 2)})
	b, _ := os.ReadFile(tb.path())
	var raw struct {
		NextID  int              `json:"next_id"`
		Records []map[string]any `json:"records"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	r := raw.Records[0]
	if raw.NextID != 2 || r["inventory_item_ids"] == nil || r["address"] != float64(0x2a) {
		t.Fatalf("file = %s", b)
	}
	if strings.Contains(string(b), "null") {
		t.Fatalf("null in file: %s", b)
	}
}

func TestTaskStatus(t *testing.T) {
	tb := &table[KanbanTask]{dir: t.TempDir(), file: "kanban.json", id: func(r *KanbanTask) *int { return &r.ID }, check: checkTask}
	k, err := tb.create(KanbanTask{Title: "Hook"})
	if err != nil || k.Status != statusBacklog {
		t.Fatalf("default status = %q, %v", k.Status, err)
	}
	if _, err := tb.update(k.ID, KanbanTask{Title: "Hook", Status: "kaputt"}); !errors.Is(err, errInvalid) {
		t.Fatalf("unknown status accepted: %v", err)
	}
}

func TestFilter(t *testing.T) {
	tb := newItems(t)
	at := Addr(Information, Charlie, 2)
	tb.create(InventoryItem{Word: "Licht", Address: at})
	tb.create(InventoryItem{Word: "Tag"})
	tb.create(InventoryItem{Word: "Nacht", Address: at})
	got, err := tb.filter(func(r InventoryItem) bool { return r.Address == at })
	if err != nil || len(got) != 2 || got[0].Word != "Licht" || got[1].Word != "Nacht" {
		t.Fatalf("filter = %+v, %v", got, err)
	}
	none, _ := tb.filter(func(InventoryItem) bool { return false })
	if none == nil {
		t.Fatal("empty filter result is nil")
	}
}

// TestConcurrent runs writers and readers at once: every ID unique, every read sees a whole file.
func TestConcurrent(t *testing.T) {
	tb := newItems(t)
	var wg sync.WaitGroup
	errs := make(chan error, 200)
	for range 50 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			if _, err := tb.create(InventoryItem{Word: "x"}); err != nil {
				errs <- err
			}
		}()
		go func() {
			defer wg.Done()
			if _, err := tb.list(); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	recs, _ := tb.list()
	seen := map[int]bool{}
	for _, r := range recs {
		seen[r.ID] = true
	}
	if len(recs) != 50 || len(seen) != 50 {
		t.Fatalf("records %d, unique IDs %d; want 50/50", len(recs), len(seen))
	}
}

// TestTaskTimes: the store owns created/started/done; the client cannot set or wipe them.
func TestTaskTimes(t *testing.T) {
	clock := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	old := now
	now = func() time.Time { return clock }
	t.Cleanup(func() { now = old })
	at := func(h int) string { return time.Date(2026, 11, 28, h, 0, 0, 0, time.UTC).Format(time.RFC3339) }
	tb := &table[KanbanTask]{dir: t.TempDir(), file: "kanban.json", id: func(r *KanbanTask) *int { return &r.ID }, check: checkTask, stamp: stampTask}

	k, _ := tb.create(KanbanTask{Title: "Hook", CreatedAt: "gefälscht", DoneAt: "gefälscht"})
	if k.CreatedAt != at(10) || k.StartedAt != "" || k.DoneAt != "" {
		t.Fatalf("create = %+v", k)
	}
	steps := []struct {
		hour                   int
		status                 taskStatus
		created, started, done string
	}{
		{11, statusBacklog, at(10), "", ""},        // PUT without times keeps created_at
		{12, statusInProgress, at(10), at(12), ""}, // start
		{13, statusInProgress, at(10), at(12), ""}, // edit title only: start time stays
		{14, statusDone, at(10), at(12), at(14)},   // finish
		{15, statusInProgress, at(10), at(12), ""}, // reopened: done cleared, start kept
		{16, statusBacklog, at(10), "", ""},        // back to backlog: both cleared
		{17, statusDone, at(10), at(17), at(17)},   // backlog straight to done
	}
	for _, s := range steps {
		clock = time.Date(2026, 11, 28, s.hour, 0, 0, 0, time.UTC)
		got, err := tb.update(k.ID, KanbanTask{Title: "Hook", Status: s.status, StartedAt: "gefälscht"})
		if err != nil || got.CreatedAt != s.created || got.StartedAt != s.started || got.DoneAt != s.done {
			t.Fatalf("%d:00 %s = %+v, %v; want %s/%s/%s", s.hour, s.status, got, err, s.created, s.started, s.done)
		}
	}
}
