package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

// memStore: in-memory Store for CORE logic tests (no driver needed). failWrites simulates disk faults.
type memStore struct {
	mu          sync.Mutex
	meta        Meta
	events      []Event
	goals       map[string]Goal
	transitions []GoalTransition
	settings    map[string]string
	failWrites  bool
}

var errDisk = errors.New("disk I/O error (simulated)")

func newMemStore() *memStore {
	return &memStore{goals: map[string]Goal{}, settings: map[string]string{}}
}

func (m *memStore) Init(n Meta) (Meta, error) {
	if m.meta.SchemaVersion == 0 {
		m.meta = n
	}
	return m.meta, nil
}
func (m *memStore) AppendEvent(e Event) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failWrites {
		return 0, errDisk
	}
	e.ID = int64(len(m.events) + 1)
	m.events = append(m.events, e)
	return e.ID, nil
}
func (m *memStore) ListEvents(f EventFilter) ([]Event, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Event{}
	for i := len(m.events) - 1; i >= 0 && len(out) < f.Limit; i-- {
		e := m.events[i]
		if e.TimeMs >= f.SinceMs && (f.Status == "" || e.Status == f.Status) {
			out = append(out, e)
		}
	}
	return out, nil
}
func (m *memStore) SeedGoals(gs []Goal, ts int64) error {
	for _, g := range gs {
		if _, ok := m.goals[g.ID]; ok {
			continue
		}
		g.Status, g.CreatedMs = GoalOpen, ts
		m.goals[g.ID] = g
		m.transitions = append(m.transitions, GoalTransition{ID: int64(len(m.transitions) + 1), GoalID: g.ID, To: GoalOpen, TimeMs: ts, Evidence: "seed"})
	}
	return nil
}
func (m *memStore) Goals() ([]Goal, error) {
	out := []Goal{}
	for _, g := range m.goals {
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
func (m *memStore) Transitions() ([]GoalTransition, error) { return m.transitions, nil }
func (m *memStore) ApplyTransition(t GoalTransition) (int64, error) {
	if m.failWrites {
		return 0, errDisk
	}
	g, ok := m.goals[t.GoalID]
	if !ok {
		return 0, ErrUnknownGoal
	}
	if g.Status != t.From {
		return 0, ErrStaleStatus
	}
	g.Status = t.To
	m.goals[t.GoalID] = g
	t.ID = int64(len(m.transitions) + 1)
	m.transitions = append(m.transitions, t)
	return t.ID, nil
}
func (m *memStore) Setting(k string) (string, bool, error) { v, ok := m.settings[k]; return v, ok, nil }
func (m *memStore) SetSetting(k, v string) error {
	if m.failWrites {
		return errDisk
	}
	m.settings[k] = v
	return nil
}
func (m *memStore) Close() error { return nil }

// fixedClock advances 1ms per call: deterministic durations and timestamps.
func fixedClock(start time.Time) Clock {
	var mu sync.Mutex
	t := start
	return func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		t = t.Add(time.Millisecond)
		return t
	}
}

func seqIDs() IDGen {
	var mu sync.Mutex
	n := 0
	return func() string {
		mu.Lock()
		defer mu.Unlock()
		n++
		return fmt.Sprintf("id%04d", n)
	}
}

var testStart = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

func newTestCore(t *testing.T, s Store) *Core {
	t.Helper()
	c, err := NewCore(s, fixedClock(testStart), seqIDs(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func eventsByCorrelation(evs []Event, cid string) []string {
	out := []string{}
	for i := len(evs) - 1; i >= 0; i-- { // ListEvents is newest-first
		if evs[i].CorrelationID == cid {
			out = append(out, evs[i].Type)
		}
	}
	return out
}

func TestValidateSignal(t *testing.T) {
	cases := map[string]string{
		"hallo welt":                          "",
		"zeile1\nzeile2\t!":                   "",
		"":                                    ValEmpty,
		"   \n ":                              ValEmpty,
		strings.Repeat("a", maxSignalRunes+1): ValTooLong,
		"bad\x00byte":                         ValControlChars,
		string([]byte{0xff, 0xfe}):            ValInvalidUTF8,
	}
	for in, want := range cases {
		if got := validateSignal(in); got != want {
			t.Errorf("validateSignal(%q)=%q want %q", in, got, want)
		}
	}
}

func TestAnalyzeSignalDeterministic(t *testing.T) {
	in := "Tief in meiner Brust\r\nsie sind am Streiten"
	a, b := analyzeSignal(in), analyzeSignal(in)
	if a != b || a.Words != 8 || a.Lines != 2 {
		t.Fatalf("got %+v / %+v", a, b)
	}
}

func TestSignalSuccessPath(t *testing.T) {
	s := newMemStore()
	c := newTestCore(t, s)
	res, err := c.ProcessSignal("zwei Seelen in meiner Brust")
	if err != nil || !res.OK || res.Stats.Words != 5 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	evs, _ := s.ListEvents(EventFilter{Limit: 100})
	got := strings.Join(eventsByCorrelation(evs, res.CorrelationID), ",")
	want := "signal.received,signal.validated,signal.processed,signal.completed"
	if got != want {
		t.Fatalf("chain %s want %s", got, want)
	}
	for _, e := range evs {
		if strings.Contains(e.Detail, "Seelen") {
			t.Fatal("raw signal content leaked into event log")
		}
	}
}

func TestSignalInvalidPathCountsOnce(t *testing.T) {
	s := newMemStore()
	c := newTestCore(t, s)
	res, err := c.ProcessSignal("   ")
	if err != nil || res.OK || res.ErrorCode != ValEmpty {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	evs, _ := s.ListEvents(EventFilter{Limit: 100})
	got := strings.Join(eventsByCorrelation(evs, res.CorrelationID), ",")
	if got != "signal.received,signal.rejected,signal.failed" {
		t.Fatalf("chain %s", got)
	}
	m := computeUsage(evs, testStart.Add(time.Hour), 7, time.UTC, testStart.UnixMilli())
	if m.Failed != 1 || m.Completed != 0 {
		t.Fatalf("failed=%d completed=%d (must count operations, not log lines)", m.Failed, m.Completed)
	}
}

func TestStorageFailureIsVisible(t *testing.T) {
	s := newMemStore()
	c := newTestCore(t, s)
	s.failWrites = true
	res, err := c.ProcessSignal("hallo")
	if err == nil || res.OK {
		t.Fatal("write failure must not report success")
	}
	ok, lastErr, _ := c.StorageHealth()
	if ok || !strings.Contains(lastErr, "disk") {
		t.Fatalf("health ok=%v err=%q", ok, lastErr)
	}
	s.failWrites = false
	if _, err := c.ProcessSignal("hallo"); err != nil {
		t.Fatal(err)
	}
	if ok, _, _ := c.StorageHealth(); !ok {
		t.Fatal("health should recover after successful write")
	}
}

func TestUsageMetrics(t *testing.T) {
	day := func(d int) int64 { return testStart.AddDate(0, 0, d).UnixMilli() }
	f := func(v float64) *float64 { return &v }
	evs := []Event{
		{TimeMs: day(-10), Type: EvAppStart}, // outside 7d range
		{TimeMs: day(-1), Type: EvAppStart, DurationMs: f(120)},
		{TimeMs: day(0), Type: EvAppStart, DurationMs: f(90)},
		{TimeMs: day(0), Type: EvSignalCompleted},
		{TimeMs: day(0), Type: EvSignalProcessed, DurationMs: f(1)},
		{TimeMs: day(0), Type: EvSignalProcessed, DurationMs: f(3)},
		{TimeMs: day(0), Type: EvSignalRejected},
		{TimeMs: day(0), Type: EvSignalFailed},
	}
	m := computeUsage(evs, testStart.Add(time.Hour), 7, time.UTC, day(-3))
	if m.AppStarts != 2 || m.Completed != 1 || m.Failed != 1 {
		t.Fatalf("%+v", m)
	}
	if *m.StartupMs != 90 || *m.SignalP95Ms != 3 {
		t.Fatalf("startup=%v p95=%v", *m.StartupMs, *m.SignalP95Ms)
	}
	if len(m.Days) != 7 || m.Days[0].Recorded || !m.Days[6].Recorded {
		t.Fatalf("days=%+v", m.Days)
	}
	if percentile(nil, percentileP95) != nil {
		t.Fatal("no data must be UNKNOWN (nil), not 0")
	}
}

func TestGoalTransitions(t *testing.T) {
	s := newMemStore()
	c := newTestCore(t, s)
	if _, err := c.TransitionGoal("G-01", GoalVerified, "kurz"); !errors.Is(err, ErrEvidenceRequired) {
		t.Fatalf("want evidence error, got %v", err)
	}
	if _, err := c.TransitionGoal("G-01", GoalOpen, ""); !errors.Is(err, ErrSameStatus) {
		t.Fatalf("want same-status error, got %v", err)
	}
	if _, err := c.TransitionGoal("G-99", GoalImplemented, ""); !errors.Is(err, ErrUnknownGoal) {
		t.Fatalf("want unknown goal, got %v", err)
	}
	if _, err := c.TransitionGoal("G-01", GoalImplemented, ""); err != nil {
		t.Fatal(err)
	}
	tr, err := c.TransitionGoal("G-01", GoalVerified, "go test: TestSignalSuccessPath PASS")
	if err != nil || !tr.Manual {
		t.Fatalf("tr=%+v err=%v", tr, err)
	}
	ts, _ := s.Transitions()
	h := computeGoalHistory(ts)
	last := h[len(h)-1]
	total := len(seedGoals())
	if last.Verified != 1 || last.Open != total-1 || last.Implemented != 0 {
		t.Fatalf("history last=%+v", last)
	}
}

func TestSeedKeepsUserStatus(t *testing.T) {
	s := newMemStore()
	c := newTestCore(t, s)
	if _, err := c.TransitionGoal("G-02", GoalImplemented, ""); err != nil {
		t.Fatal(err)
	}
	_ = newTestCore(t, s) // simulated restart re-seeds
	gs, _ := s.Goals()
	g, _ := findGoal(gs, "G-02")
	if g.Status != GoalImplemented {
		t.Fatalf("restart reset goal: %s", g.Status)
	}
}

func TestThemePersistsAndValidates(t *testing.T) {
	s := newMemStore()
	c := newTestCore(t, s)
	if th, _ := c.Theme(); th != defaultTheme {
		t.Fatalf("default %s", th)
	}
	if err := c.SetTheme("PINK"); !errors.Is(err, ErrInvalidTheme) {
		t.Fatal("invalid theme accepted")
	}
	if err := c.SetTheme("GREEN"); err != nil {
		t.Fatal(err)
	}
	c2 := newTestCore(t, s)
	if th, _ := c2.Theme(); th != "GREEN" {
		t.Fatalf("theme after restart %s", th)
	}
}

func TestSanitizeDetailAndDataDir(t *testing.T) {
	d := sanitizeDetail("a\x1b[31mb\n" + strings.Repeat("x", 500))
	if strings.ContainsAny(d, "\x1b\n") || len([]rune(d)) > maxDetailRunes+1 {
		t.Fatalf("detail not sanitized: %q", d)
	}
	if got := resolveDataDir("", "", "/opt/lykos/LYKOS-OS.exe"); !strings.HasSuffix(got, dataDirName) {
		t.Fatalf("default data dir %s", got)
	}
	if got := resolveDataDir("/x", "/y", "/opt/a"); got != filepath.Clean("/x") {
		t.Fatalf("flag must win: %s", got)
	}
}

// --- HTTP interface ---

func newTestServer(t *testing.T) (*Server, *memStore) {
	s := newMemStore()
	srv := &Server{core: newTestCore(t, s), token: "tok", host: "127.0.0.1:1", loc: time.UTC}
	return srv, s
}

func doReq(h http.Handler, method, path, body string, authed bool) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://127.0.0.1:1"+path, strings.NewReader(body))
	r.Host = "127.0.0.1:1"
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if authed {
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: "tok"})
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestHTTPSecurityGuards(t *testing.T) {
	srv, _ := newTestServer(t)
	h := srv.Routes()
	if w := doReq(h, "GET", "/api/status", "", false); w.Code != http.StatusUnauthorized {
		t.Fatalf("no cookie -> %d", w.Code)
	}
	r := httptest.NewRequest("GET", "/api/status", nil)
	r.Host = "evil.example:1"
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: "tok"})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("foreign host -> %d", w.Code)
	}
	if w := doReq(h, "GET", launchPath+"?k=tok", "", false); w.Code != http.StatusSeeOther || !strings.Contains(w.Header().Get("Set-Cookie"), "HttpOnly") {
		t.Fatalf("launch -> %d %s", w.Code, w.Header().Get("Set-Cookie"))
	}
	if w := doReq(h, "POST", "/api/signal", `{"text":"a","extra":1}`, true); w.Code != http.StatusBadRequest {
		t.Fatalf("unknown field -> %d", w.Code)
	}
}

func TestHTTPSignalAndNoStartOnRefresh(t *testing.T) {
	srv, s := newTestServer(t)
	h := srv.Routes()
	if w := doReq(h, "POST", "/api/signal", `{"text":"hallo welt"}`, true); w.Code != http.StatusOK {
		t.Fatalf("valid -> %d %s", w.Code, w.Body)
	}
	if w := doReq(h, "POST", "/api/signal", `{"text":""}`, true); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid -> %d", w.Code)
	}
	doReq(h, "GET", "/", "", true)
	doReq(h, "GET", "/", "", true)
	evs, _ := s.ListEvents(EventFilter{Limit: 100})
	for _, e := range evs {
		if e.Type == EvAppStart {
			t.Fatal("frontend refresh must not create app.start")
		}
	}
	w := doReq(h, "GET", "/api/metrics/usage?days=7", "", true)
	var out struct{ Usage UsageMetrics }
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || out.Usage.Completed != 1 || out.Usage.Failed != 1 {
		t.Fatalf("usage %s", w.Body)
	}
	s.failWrites = true
	if w := doReq(h, "POST", "/api/signal", `{"text":"x"}`, true); w.Code != http.StatusInternalServerError {
		t.Fatalf("storage fail -> %d", w.Code)
	}
}

func TestHTTPDegradedMode(t *testing.T) {
	srv := &Server{fatal: "database integrity check failed", token: "tok", host: "127.0.0.1:1", loc: time.UTC}
	h := srv.Routes()
	if w := doReq(h, "GET", "/api/status", "", true); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "integrity") {
		t.Fatalf("status %d %s", w.Code, w.Body)
	}
	if w := doReq(h, "POST", "/api/signal", `{"text":"x"}`, true); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("degraded signal -> %d", w.Code)
	}
}
