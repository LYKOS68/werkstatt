package main

import (
	"strings"
	"testing"
)

func TestCountWords(t *testing.T) {
	for _, c := range []struct {
		in  string
		n   int
		bad bool
	}{{"eins zwei", 2, false}, {"\t\r\n", 0, true}, {strings.Repeat("x", maxSignalBytes+1), 0, true}} {
		n, e := countWords(c.in)
		if n != c.n || (e != nil) != c.bad {
			t.Fatalf("unexpected %d %v", n, e)
		}
	}
}
func TestPersistence(t *testing.T) {
	p := t.TempDir()
	c, e := openCore(p)
	if e != nil {
		t.Fatal(e)
	}
	a, e := c.Signal("eins zwei")
	if e != nil || a.Words != 2 {
		t.Fatal(a, e)
	}
	b, e := c.Signal("")
	if e != nil || b.Status != statusError {
		t.Fatal(b, e)
	}
	if e = c.SetTheme("blue"); e != nil {
		t.Fatal(e)
	}
	if e = c.SetGoal("G01", "geprüft", "manual evidence"); e != nil {
		t.Fatal(e)
	}
	s, e := c.Snapshot()
	if e != nil {
		t.Fatal(e)
	}
	c.db.Close()
	c, e = openCore(p)
	if e != nil {
		t.Fatal(e)
	}
	defer c.db.Close()
	r, e := c.Snapshot()
	if e != nil {
		t.Fatal(e)
	}
	if r.SystemID != s.SystemID || r.Starts != 2 || r.Success != 1 || r.Failures != 1 || r.Theme != "blue" || len(r.History) != 1 {
		t.Fatalf("unexpected state %+v", r)
	}
	n := 0
	for _, event := range r.Events {
		if event.CorrelationID == a.CorrelationID {
			n++
		}
	}
	if n != 4 {
		t.Fatal(n)
	}
}
func TestWriteFailure(t *testing.T) {
	c, e := openCore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	c.db.Close()
	if _, e = c.Signal("test"); e == nil {
		t.Fatal("false success")
	}
}
