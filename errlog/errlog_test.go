package errlog

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func lines(t *testing.T) []Entry {
	t.Helper()
	f, err := os.Open(File)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []Entry
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		var e Entry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			t.Fatalf("broken line (overlapping writes?): %.80q", sc.Text())
		}
		out = append(out, e)
	}
	return out
}

func useTemp(t *testing.T) {
	old := File
	File = filepath.Join(t.TempDir(), "data", "errors.jsonl")
	t.Cleanup(func() { File = old })
}

func TestRingWraps(t *testing.T) {
	r := NewRing(32)
	if got := r.Events(); got == nil || len(got) != 0 {
		t.Fatalf("empty ring = %v, want []", got)
	}
	for i := range 37 {
		r.Add(time.Now(), strconv.Itoa(i), "ok")
	}
	got := r.Events()
	if len(got) != 32 || got[0].What != "5" || got[31].What != "36" {
		t.Fatalf("ring = %d entries, first %q, last %q; want 32, 5, 36", len(got), got[0].What, got[31].What)
	}
}

func TestSetPayload(t *testing.T) {
	var e Entry
	e.SetPayload([]byte(strings.Repeat("a", MaxPayload+1)))
	if len(e.Payload) != MaxPayload || !e.PayloadTruncated {
		t.Fatalf("payload %d bytes, truncated %v", len(e.Payload), e.PayloadTruncated)
	}
	e.SetPayload([]byte("kurz"))
	if e.Payload != "kurz" || e.PayloadTruncated {
		t.Fatalf("short payload = %q, %v", e.Payload, e.PayloadTruncated)
	}
}

func TestStackStartsAtCaller(t *testing.T) {
	if s := Stack(0); !strings.Contains(s[0], "TestStackStartsAtCaller") {
		t.Fatalf("Stack(0)[0] = %q, want this test", s[0])
	}
}

func TestAppendCreatesFolderAndFillsDefaults(t *testing.T) {
	useTemp(t)
	Append(Entry{Source: "web", Error: "x"})
	got := lines(t)
	if len(got) != 1 || got[0].Time == "" || got[0].Stack == nil {
		t.Fatalf("entry = %+v", got)
	}
}

// TestConcurrentGoroutines: 8 goroutines x 50 lines, each line about 6 KiB, all must stay whole.
func TestConcurrentGoroutines(t *testing.T) {
	useTemp(t)
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 50 {
				e := Entry{Source: "web", Error: fmt.Sprint(g, "-", i), Snapshot: Take(NewRing(1))}
				e.SetPayload([]byte(strings.Repeat("p", 6<<10)))
				Append(e)
			}
		}()
	}
	wg.Wait()
	if got := lines(t); len(got) != 400 {
		t.Fatalf("%d lines, want 400", len(got))
	}
}

// TestHelperWriter is not a test of its own: TestTwoProcesses starts the test binary twice with
// ERRLOG_HELPER set, so two real processes append to the same file at the same time.
func TestHelperWriter(t *testing.T) {
	file, src := os.Getenv("ERRLOG_HELPER"), os.Getenv("ERRLOG_SOURCE")
	if file == "" {
		t.Skip("only runs as child of TestTwoProcesses")
	}
	File = file
	for i := range 300 {
		e := Entry{Source: src, Error: strconv.Itoa(i), Context: map[string]string{"backend": "claude"}}
		e.SetPayload([]byte(strings.Repeat(src[:1], 3<<10)))
		Append(e)
	}
}

func TestTwoProcesses(t *testing.T) {
	useTemp(t)
	os.MkdirAll(filepath.Dir(File), 0o755)
	var cmds []*exec.Cmd
	for _, src := range []string{"web", "agent"} {
		c := exec.Command(os.Args[0], "-test.run=^TestHelperWriter$", "-test.count=1")
		c.Env = append(os.Environ(), "ERRLOG_HELPER="+File, "ERRLOG_SOURCE="+src)
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		cmds = append(cmds, c)
	}
	for _, c := range cmds {
		if err := c.Wait(); err != nil {
			t.Fatal(err)
		}
	}
	count := map[string]int{}
	for _, e := range lines(t) {
		// A line mixed from both processes would carry the other source's payload letter.
		if !strings.HasPrefix(e.Payload, e.Source[:1]) || strings.Contains(e.Payload, map[string]string{"web": "a", "agent": "w"}[e.Source]) {
			t.Fatalf("mixed line: source %s, payload %.20q", e.Source, e.Payload)
		}
		count[e.Source]++
	}
	if count["web"] != 300 || count["agent"] != 300 {
		t.Fatalf("lines per process = %v, want 300 each", count)
	}
}
