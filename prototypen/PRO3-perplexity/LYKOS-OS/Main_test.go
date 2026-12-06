package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestCore(t *testing.T) *Core {
	t.Helper()
	s, err := OpenStore(filepath.Join(t.TempDir(), DBFileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	n := 0
	id := func() string { n++; return "id" + string(rune('a'+n%26)) + time.Duration(n).String() }
	fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return NewCore(s, "test", func() time.Time { return fixed }, id)
}

func TestValidateSignal(t *testing.T) {
	cases := map[string]bool{"": false, "   ": false, "a": true, strings.Repeat("x", SignalMaxLen): true, strings.Repeat("x", SignalMaxLen+1): false}
	for in, want := range cases {
		_, err := validateSignal(in)
		if (err == nil) != want {
			t.Errorf("len %d: want ok=%v got err=%v", len(in), want, err)
		}
	}
}

func TestSubmitSignalOK(t *testing.T) {
	c := newTestCore(t)
	r, err := c.SubmitSignal("hallo lykos welt")
	if err != nil || !r.Accepted || r.WordCount != 3 {
		t.Fatalf("unexpected %+v %v", r, err)
	}
	ev, _ := c.ListEvents(10)
	if len(ev) != 2 || ev[0].EventType != EvSignalDone || ev[1].EventType != EvSignalRecv {
		t.Fatalf("events %+v", ev)
	}
	if ev[0].CorrelationID != ev[1].CorrelationID || ev[0].DurationMs == nil {
		t.Fatal("correlation/duration")
	}
}

func TestSubmitSignalError(t *testing.T) {
	c := newTestCore(t)
	r, err := c.SubmitSignal("  ")
	if err != nil || r.Accepted {
		t.Fatal("must be rejected without Go error")
	}
	u, _ := c.Usage()
	if u.SignalErrors != 1 || u.SignalsOK != 0 {
		t.Fatalf("usage %+v", u)
	}
}

func TestListOrderAndNavigation(t *testing.T) {
	c := newTestCore(t)
	_ = c.RecordNavigation("a")
	_ = c.RecordNavigation("b")
	ev, _ := c.ListEvents(0)
	if len(ev) != 2 || ev[0].Message != "area=b" {
		t.Fatalf("%+v", ev)
	}
}

func TestPersistence(t *testing.T) {
	p := filepath.Join(t.TempDir(), DBFileName)
	s, _ := OpenStore(p)
	c := NewCore(s, p, time.Now, randomID)
	_ = c.RecordNavigation("x")
	s.Close()
	s2, err := OpenStore(p)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	ev, _ := s2.List(5)
	if len(ev) != 1 {
		t.Fatal("not persisted")
	}
}
