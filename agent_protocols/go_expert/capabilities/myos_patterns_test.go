package capabilities

import (
	"bytes"
	"encoding/json"
	"errors"
	"sync"
	"testing"
)

func TestDispatcher(t *testing.T) {
	d := NewDispatcher[string, int]()
	if err := d.Dispatch("missing", 1); !errors.Is(err, ErrUnknownKind) {
		t.Fatalf("want ErrUnknownKind, got %v", err)
	}
	got := 0
	if err := d.Register("add", func(v int) error { got += v; return nil }); err != nil {
		t.Fatal(err)
	}
	if err := d.Dispatch("add", 3); err != nil || got != 3 {
		t.Fatalf("dispatch: got=%d err=%v", got, err)
	}
}

func TestEventRingWraps(t *testing.T) {
	r := NewEventRing[int](3)
	for _, v := range []int{1, 2, 3, 4} {
		r.Add(v)
	}
	got := r.Snapshot()
	want := []int{2, 3, 4}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}

func TestSnapshotStoreConcurrentUpdates(t *testing.T) {
	type state struct{ Count int }
	s := NewSnapshotStore(&state{})
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				s.Update(func(current *state) *state {
					return &state{Count: current.Count + 1}
				})
			}
		}()
	}
	wg.Wait()
	if got := s.Load().Count; got != 1000 {
		t.Fatalf("got count %d want 1000", got)
	}
}

func TestRectHalfOpenGeometry(t *testing.T) {
	a := Rect{Left: 0, Top: 0, Right: 10, Bottom: 10}
	if !a.Contains(Point{X: 0, Y: 0}) || a.Contains(Point{X: 10, Y: 9}) {
		t.Fatal("half-open containment violated")
	}
	b := Rect{Left: 5, Top: 5, Right: 15, Bottom: 15}
	got, ok := a.Intersection(b)
	if !ok || got != (Rect{Left: 5, Top: 5, Right: 10, Bottom: 10}) {
		t.Fatalf("intersection=%v ok=%v", got, ok)
	}
	clamped, ok := (Rect{Left: -5, Top: 2, Right: 5, Bottom: 12}).Clamp(a)
	if !ok || clamped != (Rect{Left: 0, Top: 0, Right: 10, Bottom: 10}) {
		t.Fatalf("clamp=%v ok=%v", clamped, ok)
	}
}

func TestSnapshotCellPublishesPointer(t *testing.T) {
	var cell SnapshotCell[int]
	if cell.Load() != nil {
		t.Fatal("expected empty cell")
	}
	value := 42
	cell.Store(&value)
	if got := cell.Load(); got == nil || *got != 42 {
		t.Fatalf("got %v", got)
	}
}

func TestRectClampKeepsSizeWhenPossible(t *testing.T) {
	bounds := Rect{Left: 0, Top: 0, Right: 100, Bottom: 80}
	input := Rect{Left: 90, Top: -10, Right: 110, Bottom: 10}
	got, ok := input.Clamp(bounds)
	want := Rect{Left: 80, Top: 0, Right: 100, Bottom: 20}
	if !ok || got != want {
		t.Fatalf("clamp=%v ok=%v want=%v", got, ok, want)
	}
}

func TestJSONLoggerWritesStructuredLine(t *testing.T) {
	var buf bytes.Buffer
	logger := NewJSONLoggerWithRunID(&buf, "run-test-01")
	if err := logger.LogErr("info", "build", "started", "pipeline started", map[string]any{"commit": "abc"}); err != nil {
		t.Fatal(err)
	}
	line := bytes.TrimSpace(buf.Bytes())
	var got LogRecord
	if err := json.Unmarshal(line, &got); err != nil {
		t.Fatal(err)
	}
	if got.Level != "info" || got.RunID != "run-test-01" || got.Component != "build" || got.Event != "started" || got.Fields["commit"] != "abc" {
		t.Fatalf("unexpected record: %+v", got)
	}
}
