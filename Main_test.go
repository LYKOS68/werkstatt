package main

import (
	"bytes"
	cryptorand "crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Test sources are race-safe and deterministic; a scheduled ID failure happens once.
type testIDSource struct {
	mu       sync.Mutex
	sequence int
	failAt   int
}

func (s *testIDSource) next() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sequence++
	if s.sequence == s.failAt {
		return "", errors.New("injected ID failure")
	}
	return fmt.Sprintf("%032x", s.sequence), nil
}

func (s *testIDSource) failAfter(offset int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failAt = s.sequence + offset
}

type testClock struct{ nanoseconds atomic.Int64 }

func (c *testClock) now() time.Time   { return time.Unix(0, c.nanoseconds.Load()).UTC() }
func (c *testClock) set(at time.Time) { c.nanoseconds.Store(at.UnixNano()) }

type testFixture struct {
	core      *core
	app       *App
	ids       *testIDSource
	clock     *testClock
	directory string
}

func newTestFixture(t *testing.T) *testFixture {
	t.Helper()
	clock := &testClock{}
	clock.set(time.Date(2026, time.December, 6, 10, 0, 17, 0, time.UTC))
	ids := &testIDSource{}
	directory := t.TempDir()
	c := openTestCore(t, directory, clock.now, ids.next)
	return &testFixture{c, &App{core: c}, ids, clock, directory}
}

// Every successfully opened core is registered for cleanup, even when closed early.
func openTestCore(t *testing.T, directory string, clock func() time.Time, id func() (string, error)) *core {
	t.Helper()
	c, err := openCore(directory, clock, id)
	if err != nil {
		t.Fatalf("openCore: %v", err)
	}
	t.Cleanup(func() {
		if err := c.close(); err != nil {
			t.Errorf("core cleanup: %v", err)
		}
	})
	return c
}

func openTestDatabase(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("database cleanup: %v", err)
		}
	})
	return db
}

// Reading through the private transaction helper does not invent a UI audit event.
func storedSnapshot(t *testing.T, c *core) Snapshot {
	t.Helper()
	var result Snapshot
	err := c.transact(func(tx *sql.Tx) error {
		var err error
		result, err = c.snapshot(tx)
		return err
	})
	if err != nil {
		t.Fatalf("stored snapshot: %v", err)
	}
	return result
}

func storedEvents(t *testing.T, c *core, query EventQuery) []Event {
	t.Helper()
	if query.Limit == 0 {
		query.Limit = maxEventLimit
	}
	var events []Event
	err := c.transact(func(tx *sql.Tx) error {
		var err error
		events, err = readEvents(tx, query)
		return err
	})
	if err != nil {
		t.Fatalf("read stored events: %v", err)
	}
	return events
}

func databaseCount(t *testing.T, db *sql.DB, query string, args ...any) int64 {
	t.Helper()
	var count int64
	if err := db.QueryRow(query, args...).Scan(&count); err != nil {
		t.Fatalf("count query: %v", err)
	}
	return count
}

func requireMetrics(t *testing.T, actual Metrics, starts, success, rejected, events int64) {
	t.Helper()
	want := Metrics{AppStarts: starts, SignalsOK: success, SignalsError: rejected, EventsTotal: events}
	if actual != want {
		t.Errorf("metrics = %+v, want %+v", actual, want)
	}
}

func requireUserError(t *testing.T, err error) {
	t.Helper()
	var validation userError
	if err == nil || !errors.As(err, &validation) {
		t.Fatalf("error = %v, want userError", err)
	}
}

func TestEvaluateSignalDeterministicUnicodeAndValidation(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		normalized     string
		classification string
		words          int
		characters     int
		invalid        bool
	}{
		{name: "UnicodeWhitespace", input: "\u00a0LYKOS\u2003世界\u3000🐺\t\r\n", normalized: "LYKOS 世界 🐺", classification: "text", words: 3, characters: 10},
		{name: "WindowsLineEndings", input: "one\r\ntwo\tthree", normalized: "one two three", classification: "text", words: 3, characters: 13},
		{name: "CombiningCharactersCountAsRunes", input: "e\u0301", normalized: "e\u0301", classification: "text", words: 1, characters: 2},
		{name: "ZeroWidthSpaceIsNotWhitespace", input: "a\u200bb", normalized: "a\u200bb", classification: "text", words: 1, characters: 3},
		{name: "CommandText", input: " \t/status  now\r\n", normalized: "/status now", classification: "command-text", words: 2, characters: 11},
		{name: "Exactly500UnicodeRunes", input: strings.Repeat("界", 500), normalized: strings.Repeat("界", 500), classification: "text", words: 1, characters: 500},
		{name: "Exactly500ASCIIRunes", input: strings.Repeat("x", 500), normalized: strings.Repeat("x", 500), classification: "text", words: 1, characters: 500},
		{name: "501UnicodeRunes", input: strings.Repeat("🐺", 501), invalid: true},
		{name: "501ASCIIRunes", input: strings.Repeat("x", 501), invalid: true},
		{name: "LimitAppliesBeforeNormalization", input: " " + strings.Repeat("界", 500), invalid: true},
		{name: "Empty", input: "", invalid: true},
		{name: "WhitespaceOnly", input: " \t\r\n\u00a0\u2003\u3000", invalid: true},
		{name: "InvalidUTF8Byte", input: "\xff", invalid: true},
		{name: "InvalidUTF8Sequence", input: "\xc3(", invalid: true},
		{name: "TruncatedUTF8", input: "\xe2\x82", invalid: true},
		{name: "NULControl", input: "a\x00b", invalid: true},
		{name: "EscapeControl", input: "a\x1bb", invalid: true},
		{name: "DeleteControl", input: "a\x7fb", invalid: true},
		{name: "C1Control", input: "a\u0085b", invalid: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			first, err := evaluateSignal(test.input)
			second, repeatedErr := evaluateSignal(test.input)
			if first != second || (err == nil) != (repeatedErr == nil) {
				t.Fatalf("repeated input produced different results")
			}
			if test.invalid {
				requireUserError(t, err)
				if first != (SignalResult{}) {
					t.Errorf("invalid input returned partial result: %+v", first)
				}
				if err.Error() != repeatedErr.Error() {
					t.Errorf("validation error is not deterministic")
				}
				return
			}
			if err != nil {
				t.Fatalf("evaluateSignal: %v", err)
			}
			digest := sha256.Sum256([]byte(test.normalized))
			want := SignalResult{test.normalized, test.classification, test.words, test.characters, hex.EncodeToString(digest[:])}
			if first != want {
				t.Errorf("result = %+v, want %+v", first, want)
			}
		})
	}
}

func TestEvaluateSignalDigestConsistency(t *testing.T) {
	inputs := []string{"LYKOS Software CORE", "  LYKOS\tSoftware\r\nCORE ", "LYKOS\u2003Software\u00a0CORE"}
	var baseline SignalResult
	for index, input := range inputs {
		result, err := evaluateSignal(input)
		if err != nil {
			t.Fatalf("evaluateSignal: %v", err)
		}
		if index == 0 {
			baseline = result
		}
		if result != baseline {
			t.Errorf("equivalent whitespace changed result: %+v", result)
		}
		decoded, err := hex.DecodeString(result.Digest)
		if err != nil || len(decoded) != sha256.Size {
			t.Errorf("invalid SHA256 digest: %q", result.Digest)
		}
	}
	different, err := evaluateSignal("lykos Software CORE")
	if err != nil {
		t.Fatal(err)
	}
	if different.Digest == baseline.Digest {
		t.Error("different normalized input retained digest")
	}
}

func TestCommandTextDoesNotExecuteShell(t *testing.T) {
	fixture := newTestFixture(t)
	marker := filepath.Join(t.TempDir(), "must not be created.txt")
	command := fmt.Sprintf("/bin/sh -c 'printf shell-executed > \"%s\"'", marker)
	if runtime.GOOS == "windows" {
		command = fmt.Sprintf("/cmd /c echo shell-executed > \"%s\"", marker)
	}
	result, err := evaluateSignal(command)
	if err != nil {
		t.Fatalf("evaluate command text: %v", err)
	}
	reply, err := fixture.app.SubmitSignal(SignalInput{Text: command})
	if err != nil {
		t.Fatalf("submit command text: %v", err)
	}
	if result.Classification != "command-text" || reply.Signal != result {
		t.Errorf("command-text classification/result mismatch")
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("command text created a shell side effect: %v", err)
	}
	for _, event := range reply.Snapshot.Events {
		if strings.Contains(event.Message, marker) || strings.Contains(event.Message, "shell-executed") {
			t.Errorf("raw command body leaked into audit event %s", event.EventType)
		}
	}
}

func TestEventExactJSONContract(t *testing.T) {
	mandatory := []string{"id", "timestamp", "session_id", "correlation_id", "source", "event_type", "status", "message"}
	zero := int64(0)
	nonzero := int64(12)
	for _, test := range []struct {
		name     string
		duration *int64
	}{{"WithoutDuration", nil}, {"ExplicitZeroDuration", &zero}, {"WithDuration", &nonzero}} {
		t.Run(test.name, func(t *testing.T) {
			event := Event{ID: "event", Timestamp: "2026-12-06T10:00:00Z", SessionID: "session", CorrelationID: "correlation", Source: sourceCore, EventType: "signal_processed", Status: statusOK, DurationMS: test.duration, Message: "safe audit"}
			data, err := json.Marshal(event)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(data, &fields); err != nil {
				t.Fatal(err)
			}
			wantCount := len(mandatory)
			if test.duration != nil {
				wantCount++
			}
			if len(fields) != wantCount {
				t.Errorf("JSON has %d keys, want %d: %s", len(fields), wantCount, data)
			}
			for _, key := range mandatory {
				value, exists := fields[key]
				if !exists || string(value) == "null" {
					t.Errorf("mandatory key %q missing/null", key)
				}
			}
			value, exists := fields["duration_ms"]
			if exists != (test.duration != nil) {
				t.Errorf("duration_ms presence = %v", exists)
			}
			if test.duration != nil && string(value) != fmt.Sprint(*test.duration) {
				t.Errorf("duration_ms = %s", value)
			}
			var decoded Event
			if err := json.Unmarshal(data, &decoded); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(decoded, event) {
				t.Errorf("JSON round trip changed event")
			}
		})
	}
	data, err := json.Marshal(Event{})
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if len(fields) != len(mandatory) {
		t.Errorf("mandatory fields were omitted from zero event: %s", data)
	}
}

func TestFreshDatabaseSnapshotHasRealSessionAndUIAudit(t *testing.T) {
	fixture := newTestFixture(t)
	before := storedSnapshot(t, fixture.core)
	requireMetrics(t, before.Metrics, 1, 0, 0, 1)
	if len(before.Events) != 1 || before.Events[0].EventType != "session_started" {
		t.Fatalf("fresh core must persist its real start event: %+v", before.Events)
	}
	snapshot, err := fixture.app.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	requireMetrics(t, snapshot.Metrics, 1, 0, 0, 2)
	if snapshot.AppName != "LYKOS-OS" || snapshot.Anchor != "LYKOS" || snapshot.Owner != "Roman" || snapshot.Version != appVersion {
		t.Errorf("unexpected application identity: %+v", snapshot)
	}
	if schemaVersion != 2 || databaseCount(t, fixture.core.db, "PRAGMA user_version") != 2 {
		t.Error("PRO5 database must use schema version 2")
	}
	if snapshot.Theme != defaultTheme || snapshot.ActiveStation != defaultStation || snapshot.CoreStatus != statusOK {
		t.Errorf("unexpected default state")
	}
	if snapshot.DataPath != filepath.Join(fixture.directory, databaseName) || snapshot.StartedAt != timestamp(fixture.clock.now()) || snapshot.UptimeSeconds != 0 {
		t.Errorf("snapshot path/time not from actual core")
	}
	if len(snapshot.Sessions) != 1 {
		t.Fatalf("sessions = %+v", snapshot.Sessions)
	}
	session := snapshot.Sessions[0]
	if session.SessionID != fixture.core.sessionID || session.Status != "ACTIVE" || session.EndedAt != nil || session.StartedAt != snapshot.StartedAt {
		t.Errorf("fresh session = %+v", session)
	}
	if len(snapshot.Events) != 2 || snapshot.Events[0].EventType != "ui_snapshot" || snapshot.Events[0].Source != sourceDesktop || snapshot.Events[0].Status != statusOK {
		t.Errorf("snapshot lacks real UI audit: %+v", snapshot.Events)
	}
	if snapshot.Events[0].CorrelationID == "" || snapshot.Events[0].SessionID != session.SessionID {
		t.Error("UI audit lacks correlation/session")
	}
	if len(snapshot.Stations) < 2 || len(snapshot.Activity) != activityMinutes {
		t.Errorf("manifest/activity missing")
	}
	for _, bucket := range snapshot.Activity {
		if bucket.Received != 0 || bucket.Processed != 0 || bucket.Rejected != 0 {
			t.Errorf("fresh database invented activity: %+v", bucket)
		}
	}
	fixture.clock.set(fixture.clock.now().Add(3 * time.Second))
	later, err := fixture.app.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if later.UptimeSeconds != 3 {
		t.Errorf("uptime = %d, want 3", later.UptimeSeconds)
	}
	requireMetrics(t, later.Metrics, 1, 0, 0, 3)
}

func TestSubmitSignalSuccessPersistsThreeCorrelatedEvents(t *testing.T) {
	fixture := newTestFixture(t)
	input := " secret-payload\t世界 "
	reply, err := fixture.app.SubmitSignal(SignalInput{Text: input})
	if err != nil {
		t.Fatal(err)
	}
	want, err := evaluateSignal(input)
	if err != nil {
		t.Fatal(err)
	}
	if reply.Signal != want {
		t.Errorf("facade result = %+v, want %+v", reply.Signal, want)
	}
	requireMetrics(t, reply.Snapshot.Metrics, 1, 1, 0, 4)
	if len(reply.Snapshot.Events) != 4 {
		t.Fatalf("events = %+v", reply.Snapshot.Events)
	}
	correlation := reply.Snapshot.Events[0].CorrelationID
	events := storedEvents(t, fixture.core, EventQuery{CorrelationID: correlation})
	if len(events) != 3 {
		t.Fatalf("correlated events = %d, want 3", len(events))
	}
	types := []string{"signal_processed", "signal_validation", "signal_received"}
	sources := []string{sourceCore, sourceCore, sourceSignal}
	seen := make(map[string]bool)
	for index, event := range events {
		if event.EventType != types[index] || event.Source != sources[index] || event.Status != statusOK {
			t.Errorf("event %d = %+v", index, event)
		}
		if event.SessionID != fixture.core.sessionID || event.CorrelationID != correlation || event.Timestamp != timestamp(fixture.clock.now()) {
			t.Errorf("event lost session/correlation/time")
		}
		if event.ID == "" || seen[event.ID] {
			t.Error("event IDs are empty or reused")
		}
		seen[event.ID] = true
		if strings.Contains(event.Message, "secret-payload") || strings.Contains(event.Message, "世界") {
			t.Error("raw signal body leaked into event log")
		}
		if index == 0 {
			if event.DurationMS == nil || *event.DurationMS != 0 || !strings.Contains(event.Message, want.Digest) {
				t.Errorf("processed event lacks actual duration/digest")
			}
		} else if event.DurationMS != nil {
			t.Error("duration attached to non-processing event")
		}
	}
}

func TestSubmitSignalInvalidPersistsTwoEventsBeforeReturningError(t *testing.T) {
	fixture := newTestFixture(t)
	reply, err := fixture.app.SubmitSignal(SignalInput{Text: "\x00private-payload"})
	requireUserError(t, err)
	if !reflect.DeepEqual(reply, SignalReply{}) {
		t.Errorf("invalid signal returned success state: %+v", reply)
	}
	snapshot := storedSnapshot(t, fixture.core)
	requireMetrics(t, snapshot.Metrics, 1, 0, 1, 3)
	if len(snapshot.Events) != 3 {
		t.Fatalf("events = %+v", snapshot.Events)
	}
	validation, received := snapshot.Events[0], snapshot.Events[1]
	if validation.EventType != "signal_validation" || validation.Status != statusError || received.EventType != "signal_received" || received.Status != statusOK {
		t.Errorf("invalid signal audit path is incomplete")
	}
	if validation.CorrelationID == "" || validation.CorrelationID != received.CorrelationID || validation.SessionID != received.SessionID {
		t.Error("invalid signal events are not correlated")
	}
	if validation.DurationMS != nil || received.DurationMS != nil {
		t.Error("rejected signal invented processing duration")
	}
	for _, event := range snapshot.Events {
		if event.EventType == "signal_processed" || strings.Contains(event.Message, "private-payload") {
			t.Errorf("invalid signal was processed or leaked")
		}
	}
	valid, err := fixture.app.SubmitSignal(SignalInput{Text: "recovered"})
	if err != nil {
		t.Fatal(err)
	}
	requireMetrics(t, valid.Snapshot.Metrics, 1, 1, 1, 6)
}

func TestFindEventsParameterizedInjectionAndFilters(t *testing.T) {
	fixture := newTestFixture(t)
	reply, err := fixture.app.SubmitSignal(SignalInput{Text: "one signal"})
	if err != nil {
		t.Fatal(err)
	}
	correlation := reply.Snapshot.Events[0].CorrelationID
	filtered, err := fixture.app.FindEvents(EventQuery{CorrelationID: correlation, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if filtered.Total != 3 || len(filtered.Events) != 2 {
		t.Errorf("filtered total/page = %d/%d, want 3/2", filtered.Total, len(filtered.Events))
	}
	if len(filtered.Events) == 2 && (filtered.Events[0].EventType != "signal_processed" || filtered.Events[1].EventType != "signal_validation") {
		t.Error("event order is not newest first")
	}
	for _, injection := range []string{"' OR 1=1 --", "';DROP TABLE events;--"} {
		before := databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM events")
		page, err := fixture.app.FindEvents(EventQuery{CorrelationID: injection})
		if err != nil {
			t.Fatalf("parameterized injection filter rejected unexpectedly: %v", err)
		}
		if page.Total != 0 || len(page.Events) != 0 || page.Events == nil {
			t.Errorf("injection filter returned rows/non-array: %+v", page)
		}
		if databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM events") != before+1 {
			t.Error("query did not persist exactly its own audit event")
		}
		if databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name IN ('events','sessions','settings','checks')") != 4 {
			t.Error("injection damaged the schema")
		}
	}
	_, err = fixture.app.SetTheme("invalid")
	requireUserError(t, err)
	errorsPage, err := fixture.app.FindEvents(EventQuery{Status: statusError})
	if err != nil {
		t.Fatal(err)
	}
	if errorsPage.Total != 1 || len(errorsPage.Events) != 1 || errorsPage.Events[0].Status != statusError {
		t.Errorf("ERROR filter = %+v", errorsPage)
	}
	for _, limit := range []int{0, 1, maxEventLimit} {
		page, err := fixture.app.FindEvents(EventQuery{Status: statusOK, Limit: limit})
		if err != nil {
			t.Fatal(err)
		}
		if page.Total == 0 || len(page.Events) == 0 {
			t.Errorf("valid limit %d returned empty page", limit)
		}
		if limit == 1 && len(page.Events) != 1 {
			t.Error("limit 1 was not honored")
		}
		for _, event := range page.Events {
			if event.Status != statusOK {
				t.Errorf("OK filter returned %s", event.Status)
			}
		}
	}
}

func TestFindEventsInvalidLimitsAndStatusAreAudited(t *testing.T) {
	fixture := newTestFixture(t)
	queries := []struct {
		name  string
		query EventQuery
	}{
		{"NegativeLimit", EventQuery{Limit: -1}},
		{"ExcessiveLimit", EventQuery{Limit: maxEventLimit + 1}},
		{"UnknownStatus", EventQuery{Status: statusUnknown}},
		{"CriticalStatus", EventQuery{Status: statusCritical}},
		{"LowercaseStatus", EventQuery{Status: "ok"}},
		{"InjectionStatus", EventQuery{Status: "' OR 1=1 --"}},
		{"LongCorrelation", EventQuery{CorrelationID: strings.Repeat("a", 33)}},
	}
	for _, test := range queries {
		t.Run(test.name, func(t *testing.T) {
			before := databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM events")
			page, err := fixture.app.FindEvents(test.query)
			requireUserError(t, err)
			if !reflect.DeepEqual(page, EventPage{}) {
				t.Errorf("invalid query returned a page: %+v", page)
			}
			if databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM events") != before+1 {
				t.Error("invalid query was not persisted exactly once")
			}
			latest := storedEvents(t, fixture.core, EventQuery{Limit: 1})[0]
			if latest.EventType != "events_queried" || latest.Status != statusError || latest.Source != sourceDesktop {
				t.Errorf("rejection event = %+v", latest)
			}
		})
	}
	requireMetrics(t, storedSnapshot(t, fixture.core).Metrics, 1, 0, 0, int64(1+len(queries)))
}

func TestOnlyCockpitNavigatesAndAllOtherStationsArePlaceholders(t *testing.T) {
	fixture := newTestFixture(t)
	stations, err := loadStations()
	if err != nil {
		t.Fatal(err)
	}
	var placeholderIDs []string
	seen := make(map[string]bool)
	live := 0
	for _, station := range stations {
		if station.ID == "" || seen[station.ID] {
			t.Errorf("empty/duplicate station ID: %q", station.ID)
		}
		seen[station.ID] = true
		if station.Name == "" || station.Purpose == "" || station.Columns == nil || station.Fields == nil {
			t.Errorf("incomplete station: %+v", station)
		}
		if station.ID == "cockpit" {
			live++
			if station.Kind != "live" {
				t.Errorf("cockpit is not live: %+v", station)
			}
		} else {
			placeholderIDs = append(placeholderIDs, station.ID)
			if station.Kind != "planned" || !strings.HasPrefix(station.Ticket, "PH-") {
				t.Errorf("non-cockpit station must be a ticketed placeholder: %+v", station)
			}
		}
	}
	if live != 1 || len(placeholderIDs) == 0 {
		t.Fatalf("manifest requires one cockpit and placeholders, got %+v", stations)
	}
	snapshot, err := fixture.app.OpenStation("cockpit")
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.ActiveStation != "cockpit" || snapshot.Events[0].EventType != "ui_navigation" || snapshot.Events[0].Status != statusOK {
		t.Error("cockpit navigation was not confirmed and audited")
	}
	for _, invalid := range append(placeholderIDs, "", "COCKPIT", "missing", "';DROP TABLE settings;--") {
		before := databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM events")
		reply, err := fixture.app.OpenStation(invalid)
		requireUserError(t, err)
		if !reflect.DeepEqual(reply, Snapshot{}) {
			t.Errorf("placeholder %q returned a successful view", invalid)
		}
		stored := storedSnapshot(t, fixture.core)
		if stored.ActiveStation != "cockpit" {
			t.Errorf("invalid navigation changed active station to %s", stored.ActiveStation)
		}
		if stored.Metrics.EventsTotal != before+1 || stored.Events[0].EventType != "ui_navigation" || stored.Events[0].Status != statusError {
			t.Error("invalid navigation lacks ERROR audit")
		}
	}
}

func TestFourThemesPersistAcrossReopenInUnicodeDirectoryWithSpaces(t *testing.T) {
	for _, theme := range []string{"red", "green", "blue", "purple"} {
		t.Run(theme, func(t *testing.T) {
			directory := filepath.Join(t.TempDir(), "Roman 世界 ä data with spaces")
			clock := func() time.Time { return time.Date(2026, time.December, 6, 10, 0, 0, 0, time.UTC) }
			ids := &testIDSource{}
			first := openTestCore(t, directory, clock, ids.next)
			app := &App{core: first}
			snapshot, err := app.SetTheme(theme)
			if err != nil {
				t.Fatal(err)
			}
			if snapshot.Theme != theme || snapshot.Events[0].EventType != "theme_changed" || snapshot.Events[0].Status != statusOK {
				t.Errorf("theme was not confirmed and audited")
			}
			if _, err := app.OpenStation("cockpit"); err != nil {
				t.Fatal(err)
			}
			if _, err := app.SubmitSignal(SignalInput{Text: "persisted signal"}); err != nil {
				t.Fatal(err)
			}
			if err := first.close(); err != nil {
				t.Fatal(err)
			}
			second := openTestCore(t, directory, clock, ids.next)
			reopened := storedSnapshot(t, second)
			if reopened.Theme != theme || reopened.ActiveStation != "cockpit" || reopened.DataPath != filepath.Join(directory, databaseName) {
				t.Errorf("settings/path did not persist: %+v", reopened)
			}
			requireMetrics(t, reopened.Metrics, 2, 1, 0, 8)
			if len(reopened.Sessions) != 2 || reopened.Sessions[0].Status != "ACTIVE" || reopened.Sessions[1].Status != "CLOSED" || reopened.Sessions[1].EndedAt == nil {
				t.Errorf("reopened sessions = %+v", reopened.Sessions)
			}
			if _, err := os.Stat(filepath.Join(directory, databaseName)); err != nil {
				t.Errorf("Unicode database missing: %v", err)
			}
		})
	}
}

func TestInvalidThemesRetainPersistedTheme(t *testing.T) {
	fixture := newTestFixture(t)
	if _, err := fixture.app.SetTheme("blue"); err != nil {
		t.Fatal(err)
	}
	for _, theme := range []string{"", "RED", "orange", "';DROP TABLE settings;--"} {
		_, err := fixture.app.SetTheme(theme)
		requireUserError(t, err)
		snapshot := storedSnapshot(t, fixture.core)
		if snapshot.Theme != "blue" || snapshot.Events[0].EventType != "theme_changed" || snapshot.Events[0].Status != statusError {
			t.Errorf("invalid theme changed state or lacks audit")
		}
	}
}

func TestCloseIsIdempotentAndClosedFacadeActionsFail(t *testing.T) {
	fixture := newTestFixture(t)
	if err := fixture.core.close(); err != nil {
		t.Fatal(err)
	}
	if err := fixture.core.close(); err != nil {
		t.Fatalf("second close: %v", err)
	}
	actions := []struct {
		name string
		run  func() error
	}{
		{"Snapshot", func() error { _, err := fixture.app.Snapshot(); return err }},
		{"OpenStation", func() error { _, err := fixture.app.OpenStation("cockpit"); return err }},
		{"InvalidStation", func() error { _, err := fixture.app.OpenStation("invalid"); return err }},
		{"SetTheme", func() error { _, err := fixture.app.SetTheme("red"); return err }},
		{"InvalidTheme", func() error { _, err := fixture.app.SetTheme("invalid"); return err }},
		{"SubmitSignal", func() error { _, err := fixture.app.SubmitSignal(SignalInput{Text: "valid"}); return err }},
		{"InvalidSignal", func() error { _, err := fixture.app.SubmitSignal(SignalInput{}); return err }},
		{"FindEvents", func() error { _, err := fixture.app.FindEvents(EventQuery{}); return err }},
		{"InvalidQuery", func() error { _, err := fixture.app.FindEvents(EventQuery{Limit: -1}); return err }},
		{"RunChecks", func() error { _, err := fixture.app.RunChecks(); return err }},
		{"MeasureCode", func() error { _, err := fixture.app.MeasureCode(CodeInput{Root: t.TempDir()}); return err }},
		{"SetTarget", func() error {
			_, err := fixture.app.SetTarget(TargetInput{Metric: "signals_ok", Target: 1, Operator: "gte"})
			return err
		}},
		{"VerifyChain", func() error { _, err := fixture.app.VerifyChain(); return err }},
		{"ExportHead", func() error { _, err := fixture.app.ExportHead(); return err }},
	}
	for _, action := range actions {
		t.Run(action.name, func(t *testing.T) {
			if err := action.run(); err == nil || !strings.Contains(err.Error(), "closed") {
				t.Errorf("closed action error = %v", err)
			}
		})
	}
	db := openTestDatabase(t, fixture.core.dataPath)
	if databaseCount(t, db, "SELECT COUNT(*) FROM events") != 2 || databaseCount(t, db, "SELECT COUNT(*) FROM events WHERE event_type='session_ended'") != 1 {
		t.Error("idempotent close or closed actions changed event count")
	}
	if databaseCount(t, db, "SELECT COUNT(*) FROM sessions WHERE ended_at IS NOT NULL") != 1 {
		t.Error("orderly close did not persist session end")
	}
}

func TestIncompleteHistoricSessionIsUnknownNotAssumedCrash(t *testing.T) {
	fixture := newTestFixture(t)
	if _, err := fixture.core.db.Exec("INSERT INTO sessions(session_id,started_at) VALUES(?,?)", "historic-incomplete", "2026-12-05T10:00:00Z"); err != nil {
		t.Fatal(err)
	}
	snapshot := storedSnapshot(t, fixture.core)
	found := false
	for _, session := range snapshot.Sessions {
		if session.SessionID != "historic-incomplete" {
			continue
		}
		found = true
		if session.Status != statusUnknown || session.EndedAt != nil {
			t.Errorf("incomplete historic session = %+v", session)
		}
	}
	if !found {
		t.Error("historic session omitted")
	}
	requireMetrics(t, snapshot.Metrics, 2, 0, 0, 1)
}

func TestIDFailureRollsBackActionMutationAndAudit(t *testing.T) {
	tests := []struct {
		name   string
		offset int
		action func(*App) error
	}{
		{"SnapshotCorrelation", 1, func(app *App) error { _, err := app.Snapshot(); return err }},
		{"SnapshotAudit", 2, func(app *App) error { _, err := app.Snapshot(); return err }},
		{"ThemeAfterMutation", 2, func(app *App) error { _, err := app.SetTheme("purple"); return err }},
		{"NavigationAfterMutation", 2, func(app *App) error { _, err := app.OpenStation("cockpit"); return err }},
		{"ChecksAfterMutation", 2, func(app *App) error { _, err := app.RunChecks(); return err }},
		{"QueryAudit", 2, func(app *App) error { _, err := app.FindEvents(EventQuery{}); return err }},
		{"RejectedActionAudit", 2, func(app *App) error { _, err := app.SetTheme("invalid"); return err }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := newTestFixture(t)
			before := storedSnapshot(t, fixture.core)
			fixture.ids.failAfter(test.offset)
			if err := test.action(fixture.app); err == nil || !strings.Contains(err.Error(), "injected ID failure") {
				t.Fatalf("action error = %v", err)
			}
			after := storedSnapshot(t, fixture.core)
			if !reflect.DeepEqual(before, after) {
				t.Errorf("failed action left partial state or audit")
			}
			if databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM checks") != 0 {
				t.Error("failed checks partially persisted")
			}
			if _, err := fixture.app.Snapshot(); err != nil {
				t.Errorf("core unusable after rollback: %v", err)
			}
		})
	}
}

func TestIDFailureRollsBackSignalWithoutPartialEvents(t *testing.T) {
	for _, test := range []struct {
		name   string
		input  string
		offset int
	}{
		{"Correlation", "valid", 1}, {"ReceivedEvent", "valid", 2}, {"ValidationEvent", "valid", 3}, {"ProcessedEvent", "valid", 4}, {"RejectedValidationEvent", "", 3},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := newTestFixture(t)
			fixture.ids.failAfter(test.offset)
			reply, err := fixture.app.SubmitSignal(SignalInput{Text: test.input})
			if err == nil || !strings.Contains(err.Error(), "injected ID failure") {
				t.Fatalf("submit error = %v", err)
			}
			if !reflect.DeepEqual(reply, SignalReply{}) {
				t.Errorf("failed transaction returned a partial reply")
			}
			snapshot := storedSnapshot(t, fixture.core)
			requireMetrics(t, snapshot.Metrics, 1, 0, 0, 1)
			if len(snapshot.Events) != 1 || snapshot.Events[0].EventType != "session_started" {
				t.Errorf("partial signal audit survived rollback: %+v", snapshot.Events)
			}
		})
	}
}

func TestInitializationIDFailureDoesNotLeavePartialSession(t *testing.T) {
	for _, failAt := range []int{1, 2} {
		t.Run(fmt.Sprintf("ID%d", failAt), func(t *testing.T) {
			directory := t.TempDir()
			ids := &testIDSource{failAt: failAt}
			clock := func() time.Time { return time.Date(2026, time.December, 6, 10, 0, 0, 0, time.UTC) }
			c, err := openCore(directory, clock, ids.next)
			if c != nil {
				t.Cleanup(func() { _ = c.close() })
			}
			if err == nil || c != nil {
				t.Fatalf("failed initialization returned core=%v, error=%v", c, err)
			}
			db := openTestDatabase(t, filepath.Join(directory, databaseName))
			if databaseCount(t, db, "PRAGMA user_version") != 0 || databaseCount(t, db, "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name IN ('sessions','events','settings','checks')") != 0 {
				t.Error("initialization ID failure left partial schema/session")
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			reopened := openTestCore(t, directory, clock, ids.next)
			requireMetrics(t, storedSnapshot(t, reopened).Metrics, 1, 0, 0, 1)
		})
	}
}

func TestCheckpointsAreUnknownUntilRealChecksRunAndPersist(t *testing.T) {
	fixture := newTestFixture(t)
	before := storedSnapshot(t, fixture.core)
	if len(before.Checks) != 3 {
		t.Fatalf("checks = %+v", before.Checks)
	}
	for _, check := range before.Checks {
		if check.Status != statusUnknown {
			t.Errorf("unexecuted check %s claims %s", check.ID, check.Status)
		}
	}
	if databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM checks") != 0 {
		t.Error("unexecuted checks were stored as results")
	}
	after, err := fixture.app.RunChecks()
	if err != nil {
		t.Fatal(err)
	}
	requireMetrics(t, after.Metrics, 1, 0, 0, 2)
	for _, check := range after.Checks {
		if check.Status != statusOK || check.Message == "" || check.Message == "Noch nicht ausgeführt." {
			t.Errorf("executed check = %+v", check)
		}
		var status, message string
		if err := fixture.core.db.QueryRow("SELECT status,message FROM checks WHERE id=?", check.ID).Scan(&status, &message); err != nil {
			t.Fatal(err)
		}
		if status != check.Status || message != check.Message {
			t.Errorf("check %s was not stored", check.ID)
		}
	}
	if after.Checks[0].Message != "SQLite meldet: ok" || !strings.Contains(after.Checks[1].Message, "0 Datensätze") {
		t.Errorf("checks do not reflect actual database results: %+v", after.Checks)
	}
	if after.Events[0].EventType != "checks_completed" || after.Events[0].Status != statusOK {
		t.Error("checks lack persisted completion audit")
	}
	if err := fixture.core.close(); err != nil {
		t.Fatal(err)
	}
	reopened := openTestCore(t, fixture.directory, fixture.clock.now, fixture.ids.next)
	if !reflect.DeepEqual(storedSnapshot(t, reopened).Checks, after.Checks) {
		t.Error("confirmed checks did not survive reopen")
	}
}

func TestRunChecksReportsActualEventContractViolation(t *testing.T) {
	fixture := newTestFixture(t)
	err := fixture.core.transact(func(tx *sql.Tx) error {
		return fixture.core.appendEvent(tx, "contract-fixture", sourceCore, "test_contract_violation", statusOK, "", nil)
	})
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := fixture.app.RunChecks()
	if err != nil {
		t.Fatal(err)
	}
	for _, check := range snapshot.Checks {
		want := statusOK
		if check.ID == "events" {
			want = statusCritical
			if !strings.Contains(check.Message, "1 Datensätze") {
				t.Errorf("event violation count not measured: %s", check.Message)
			}
		}
		if check.Status != want {
			t.Errorf("check %s = %s, want %s", check.ID, check.Status, want)
		}
	}
}

func TestActivityCountsExactMinuteBoundariesAndFractionalTimestamps(t *testing.T) {
	for _, test := range []struct {
		name string
		now  time.Time
	}{
		{"ModernTimestamp", time.Date(2026, time.December, 6, 10, 0, 17, 0, time.UTC)},
		{"ZeroTimeTimestamp", time.Time{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := newTestFixture(t)
			last := test.now.UTC().Truncate(time.Minute)
			first := last.Add(-time.Duration(activityMinutes-1) * time.Minute)
			entries := []struct {
				at     time.Time
				kind   string
				status string
			}{
				{first.Add(-time.Nanosecond), "signal_received", statusOK},
				{first.Add(-time.Minute), "signal_processed", statusOK},
				{first, "signal_received", statusOK},
				{first.Add(100 * time.Millisecond), "signal_received", statusOK},
				{first.Add(time.Nanosecond), "signal_processed", statusOK},
				{first.Add(59*time.Second + 999999999*time.Nanosecond), "signal_validation", statusError},
				{first.Add(time.Minute), "signal_received", statusOK},
				{first.Add(time.Minute + time.Nanosecond), "signal_processed", statusError},
				{first.Add(time.Minute + time.Second), "signal_validation", statusOK},
				{last, "signal_received", statusOK},
				{last.Add(time.Millisecond), "signal_processed", statusOK},
				{last.Add(time.Second), "signal_validation", statusError},
				{last.Add(time.Minute), "signal_received", statusOK},
				{last.Add(time.Minute), "signal_processed", statusOK},
				{last, "ui_snapshot", statusOK},
				{last.In(time.FixedZone("offset", 3600)), "signal_received", statusOK},
			}
			err := fixture.core.transact(func(tx *sql.Tx) error {
				for _, entry := range entries {
					id, err := fixture.ids.next()
					if err != nil {
						return err
					}
					// Retain a non-UTC offset on one row to test parsing as well as SQL selection.
					stamp := entry.at.Format(time.RFC3339Nano)
					if _, err := tx.Exec("INSERT INTO events(id,timestamp,session_id,correlation_id,source,event_type,status,message) VALUES(?,?,?,?,?,?,?,?)", id, stamp, fixture.core.sessionID, "activity-fixture", sourceCore, entry.kind, entry.status, "activity fixture"); err != nil {
						return err
					}
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			var actual []ActivityBucket
			err = fixture.core.transact(func(tx *sql.Tx) error {
				var err error
				actual, err = readActivity(tx, test.now)
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
			want := make([]ActivityBucket, activityMinutes)
			for index := range want {
				want[index].Timestamp = timestamp(first.Add(time.Duration(index) * time.Minute))
			}
			want[0].Received, want[0].Processed, want[0].Rejected = 2, 1, 1
			want[1].Received = 1
			want[activityMinutes-1].Received, want[activityMinutes-1].Processed, want[activityMinutes-1].Rejected = 2, 1, 1
			if !reflect.DeepEqual(actual, want) {
				for index := range want {
					if index >= len(actual) || actual[index] != want[index] {
						t.Errorf("bucket %d: actual=%v, want=%+v", index, actual, want[index])
					}
				}
			}
		})
	}
}

func TestConcurrentFacadeCallsAreSerializedAndMetricsAreExact(t *testing.T) {
	fixture := newTestFixture(t)
	const workers = 12
	start := make(chan struct{})
	failures := make(chan error, workers*6)
	var wait sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wait.Add(1)
		go func(worker int) {
			defer wait.Done()
			<-start
			actions := []func() error{
				func() error { _, err := fixture.app.Snapshot(); return err },
				func() error { _, err := fixture.app.OpenStation("cockpit"); return err },
				func() error { _, err := fixture.app.SetTheme("blue"); return err },
				func() error {
					_, err := fixture.app.SubmitSignal(SignalInput{Text: fmt.Sprintf("worker %d", worker)})
					return err
				},
				func() error { _, err := fixture.app.FindEvents(EventQuery{Limit: 7}); return err },
				func() error { _, err := fixture.app.RunChecks(); return err },
			}
			for _, action := range actions {
				if err := action(); err != nil {
					failures <- err
				}
			}
		}(worker)
	}
	close(start)
	wait.Wait()
	close(failures)
	for err := range failures {
		t.Errorf("concurrent facade call: %v", err)
	}
	snapshot := storedSnapshot(t, fixture.core)
	requireMetrics(t, snapshot.Metrics, 1, workers, 0, 1+workers*8)
	if snapshot.Theme != "blue" || snapshot.ActiveStation != "cockpit" {
		t.Error("concurrent confirmed settings lost")
	}
	if databaseCount(t, fixture.core.db, "SELECT COUNT(DISTINCT id) FROM events") != snapshot.Metrics.EventsTotal {
		t.Error("concurrent events reused IDs")
	}
	if databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM (SELECT correlation_id FROM events WHERE event_type LIKE 'signal_%' GROUP BY correlation_id HAVING COUNT(*) != 3)") != 0 {
		t.Error("concurrent signals lost atomic correlation")
	}
}

func TestUnsupportedFutureSchemaIsRefusedWithoutDroppingData(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, databaseName)
	db := openTestDatabase(t, path)
	if _, err := db.Exec("CREATE TABLE sentinel(payload TEXT NOT NULL); INSERT INTO sentinel VALUES('retain future data'); PRAGMA user_version=99;"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	ids := &testIDSource{}
	c, err := openCore(directory, time.Now, ids.next)
	if c != nil {
		t.Cleanup(func() { _ = c.close() })
	}
	if err == nil || c != nil || !strings.Contains(err.Error(), "unsupported schema version 99") {
		t.Fatalf("future schema open: core=%v error=%v", c, err)
	}
	retained := openTestDatabase(t, path)
	if databaseCount(t, retained, "PRAGMA user_version") != 99 {
		t.Error("future schema version was overwritten")
	}
	var payload string
	if err := retained.QueryRow("SELECT payload FROM sentinel").Scan(&payload); err != nil || payload != "retain future data" {
		t.Errorf("future data was destroyed: %q, %v", payload, err)
	}
	if databaseCount(t, retained, "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name IN ('events','sessions','settings','checks')") != 0 {
		t.Error("refused schema received partial application migration")
	}
}

func TestSymlinkDataPathsAreRefused(t *testing.T) {
	for _, kind := range []string{"Directory", "DatabaseFile"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			directory := filepath.Join(root, "data")
			var target, link string
			if kind == "Directory" {
				target, link = filepath.Join(root, "target directory"), directory
				if err := os.Mkdir(target, 0700); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.Mkdir(directory, 0700); err != nil {
					t.Fatal(err)
				}
				target, link = filepath.Join(root, "protected target.sqlite"), filepath.Join(directory, databaseName)
				if err := os.WriteFile(target, []byte("protected target bytes"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(target, link); err != nil {
				if runtime.GOOS == "windows" || errors.Is(err, os.ErrPermission) {
					t.Skipf("symlink privilege unavailable: %v", err)
				}
				t.Fatalf("create symlink: %v", err)
			}
			ids := &testIDSource{}
			c, err := openCore(directory, time.Now, ids.next)
			if c != nil {
				t.Cleanup(func() { _ = c.close() })
			}
			if err == nil || c != nil || !strings.Contains(err.Error(), "symlink") {
				t.Fatalf("symlink accepted: core=%v error=%v", c, err)
			}
			if kind == "DatabaseFile" {
				data, err := os.ReadFile(target)
				if err != nil || string(data) != "protected target bytes" {
					t.Errorf("symlink target changed: %q, %v", data, err)
				}
			} else if _, err := os.Stat(filepath.Join(target, databaseName)); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("database created through directory symlink: %v", err)
			}
		})
	}
}

func TestOpenCoreRejectsRelativePathAndMissingDependencies(t *testing.T) {
	directory := t.TempDir()
	ids := &testIDSource{}
	for _, test := range []struct {
		name      string
		directory string
		clock     func() time.Time
		id        func() (string, error)
	}{
		{"RelativeDirectory", "relative-data-directory", time.Now, ids.next},
		{"MissingClock", directory, nil, ids.next},
		{"MissingIDSource", directory, time.Now, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			c, err := openCore(test.directory, test.clock, test.id)
			if c != nil {
				t.Cleanup(func() { _ = c.close() })
			}
			if err == nil || c != nil {
				t.Errorf("invalid open returned core=%v error=%v", c, err)
			}
		})
	}
	if _, err := os.Stat(filepath.Join(directory, databaseName)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("invalid dependency open touched data: %v", err)
	}
}

func TestSecureAssetMiddlewareSetsHeadersAndPreservesHandler(t *testing.T) {
	called := false
	handler := secureAssets(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		called = true
		if request.URL.Path != "/stations.json" {
			t.Errorf("request changed: %s", request.URL.Path)
		}
		if response.Header().Get("Content-Security-Policy") != contentPolicy {
			t.Error("security headers were not set before handler")
		}
		response.Header().Set("Content-Type", "application/json")
		response.WriteHeader(http.StatusAccepted)
		_, _ = response.Write([]byte("asset body"))
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/stations.json", nil))
	if !called || response.Code != http.StatusAccepted || response.Body.String() != "asset body" {
		t.Error("middleware did not preserve downstream handler")
	}
	for key, want := range map[string]string{"Content-Security-Policy": contentPolicy, "X-Content-Type-Options": "nosniff", "Referrer-Policy": "no-referrer", "Content-Type": "application/json"} {
		if actual := response.Header().Get(key); actual != want {
			t.Errorf("%s = %q, want %q", key, actual, want)
		}
	}
	for _, directive := range []string{"default-src 'self'", "connect-src 'self'", "object-src 'none'", "base-uri 'none'", "form-action 'none'", "frame-src 'none'"} {
		if !strings.Contains(contentPolicy, directive) {
			t.Errorf("CSP missing %q", directive)
		}
	}
	if strings.Contains(contentPolicy, "https:") || strings.Contains(contentPolicy, "http:") {
		t.Error("CSP permits external network origins")
	}
}

func TestFormatErrorDoesNotLeakInternalDetails(t *testing.T) {
	const internal = "secret-token sqlite failure /private/roman/lykos.sqlite SELECT password FROM settings"
	first := formatError(errors.New(internal))
	second := formatError(fmt.Errorf("wrapped: %w", errors.New("different internal details")))
	message, ok := first.(string)
	if !ok || message == "" || strings.Contains(message, "secret-token") || strings.Contains(message, "lykos.sqlite") || strings.Contains(message, "SELECT") || first != second {
		t.Errorf("internal error was exposed: %#v / %#v", first, second)
	}
	const validationMessage = "Signal darf nicht leer sein."
	if actual := formatError(userError{validationMessage}); actual != validationMessage {
		t.Errorf("user validation = %#v", actual)
	}
	if actual := formatError(fmt.Errorf("private wrapper: %w", userError{validationMessage})); actual != validationMessage {
		t.Errorf("wrapped user validation = %#v", actual)
	}
}

func TestTimestampUsesUTCAndRoundTripsNanoseconds(t *testing.T) {
	at := time.Date(2026, time.December, 6, 15, 30, 7, 123456789, time.FixedZone("offset", 19800))
	stamp := timestamp(at)
	if stamp != "2026-12-06T10:00:07.123456789Z" {
		t.Errorf("timestamp = %q", stamp)
	}
	parsed, err := time.Parse(time.RFC3339Nano, stamp)
	if err != nil || !parsed.Equal(at) {
		t.Errorf("timestamp round trip: %v, %v", parsed, err)
	}
	if timestamp(time.Time{}) != "0001-01-01T00:00:00Z" {
		t.Error("zero time timestamp changed")
	}
}

// This verifies the single-file production rule without depending on handoff documents.
// Structure is explicit: each production file has one responsibility.
// Main.go = core/ledger/measurement; explorer.go = explorer bridge; internal/workspace = filesystem only.
func TestProductionGoFilesMatchDeclaredStructure(t *testing.T) {
	var productionFiles []string
	err := filepath.WalkDir(".", func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() && path != "." && (strings.HasPrefix(entry.Name(), ".") || entry.Name() == "vendor" || entry.Name() == "node_modules" || entry.Name() == "build") {
			return filepath.SkipDir
		}
		if !entry.IsDir() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			productionFiles = append(productionFiles, filepath.ToSlash(path))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(productionFiles)
	wantFiles := []string{"Main.go", "explorer.go", "internal/workspace/workspace.go"}
	if !reflect.DeepEqual(productionFiles, wantFiles) {
		t.Errorf("production Go files = %v, want %v", productionFiles, wantFiles)
	}
	var methods []string
	for _, file := range []string{"Main.go", "explorer.go"} {
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		if parsed.Name.Name != "main" {
			t.Errorf("%s package = %s", file, parsed.Name.Name)
		}
		for _, declaration := range parsed.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Recv == nil || !ast.IsExported(function.Name.Name) {
				continue
			}
			for _, receiver := range function.Recv.List {
				if pointer, ok := receiver.Type.(*ast.StarExpr); ok {
					if name, ok := pointer.X.(*ast.Ident); ok && name.Name == "App" {
						methods = append(methods, function.Name.Name)
					}
				}
			}
		}
	}
	want := []string{"Snapshot", "OpenStation", "SetTheme", "SubmitSignal", "FindEvents", "RunChecks", "MeasureCode", "SetTarget", "VerifyChain", "ExportHead",
		"Workspace", "SetWorkspace", "PickWorkspace", "ListDir", "ReadFile", "WriteFile", "CreateEntry", "MoveEntry", "TrashEntry"}
	sort.Strings(methods)
	sort.Strings(want)
	if !reflect.DeepEqual(methods, want) {
		t.Errorf("exported App bridge methods = %v, want %v", methods, want)
	}
}

// Canonical vectors deliberately use literal field order and literal UTF-8, not json.Marshal as the oracle.
func TestCanonicalJSONGoldenUnicodeFieldOrderAndHash(t *testing.T) {
	duration := int64(7)
	event := Event{ID: "e1", Timestamp: "2026-12-06T10:00:00Z", SessionID: "s1", CorrelationID: "c1", Source: "HAWKING", EventType: "unicode", Status: "OK", DurationMS: &duration, Message: "ä 世界 🐺 <&> \"quoted\"\nline"}
	goldenEvent := `{"id":"e1","timestamp":"2026-12-06T10:00:00Z","session_id":"s1","correlation_id":"c1","source":"HAWKING","event_type":"unicode","status":"OK","duration_ms":7,"message":"ä 世界 🐺 <&> \"quoted\"\nline"}`
	point := Measurement{ID: "m1", Timestamp: "2026-12-06T10:00:00Z", SessionID: "s1", Metric: "errors", Value: 0, Unit: "count", Source: "sqlite", Detail: "ä 世界 <&>"}
	goldenMeasurement := `{"id":"m1","timestamp":"2026-12-06T10:00:00Z","session_id":"s1","metric":"errors","value":0,"unit":"count","source":"sqlite","detail":"ä 世界 <&>"}`
	for _, test := range []struct {
		name   string
		value  any
		golden string
	}{
		{"Event", event, goldenEvent},
		{"Measurement", point, goldenMeasurement},
		{"Envelope", ledgerEntry{Sequence: 1, Kind: "event", Payload: json.RawMessage(goldenEvent)}, `{"sequence":1,"kind":"event","payload":` + goldenEvent + `}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			actual, err := canonicalJSON(test.value)
			if err != nil {
				t.Fatal(err)
			}
			if string(actual) != test.golden {
				t.Errorf("canonical JSON = %s, want %s", actual, test.golden)
			}
			if !json.Valid(actual) || bytes.Contains(actual, []byte("\\u003c")) || bytes.HasSuffix(actual, []byte("\n")) {
				t.Error("canonical UTF-8/no-HTML/no-newline contract violated")
			}
		})
	}
	entry := []byte(`{"sequence":1,"kind":"event","payload":` + goldenEvent + `}`)
	genesis := strings.Repeat("0", 64)
	if chainGenesis != genesis || canonicalFormat != "LYKOS-CJSON-1" {
		t.Fatal("canonical format/genesis changed")
	}
	independent := sha256.New()
	_, _ = independent.Write([]byte(genesis)) // 64 ASCII zeroes, NOT 32 decoded zero bytes.
	_, _ = independent.Write(entry)
	want := hex.EncodeToString(independent.Sum(nil))
	if want != "1c39c0d1dd8535d2177f9d3efd716d6067106030ec7c2991f6ab687bb4c0f615" || chainHash(genesis, entry) != want {
		t.Fatal("SHA256(previous ASCII || canonical bytes) golden mismatch")
	}
	if _, err := canonicalJSON(make(chan int)); err == nil {
		t.Error("unsupported canonical value did not fail")
	}
}

type testLedgerRow struct {
	sequence                      int64
	kind, id, raw, previous, hash string
}

func ledgerRows(t *testing.T, c *core) []testLedgerRow {
	t.Helper()
	rows, err := c.db.Query("SELECT sequence,kind,record_id,entry_json,prev_hash,hash FROM ledger ORDER BY sequence")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	result := make([]testLedgerRow, 0)
	for rows.Next() {
		var row testLedgerRow
		if err := rows.Scan(&row.sequence, &row.kind, &row.id, &row.raw, &row.previous, &row.hash); err != nil {
			t.Fatal(err)
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return result
}

func ledgerHead(t *testing.T, c *core) ChainHead {
	t.Helper()
	rows := ledgerRows(t, c)
	if len(rows) == 0 {
		return ChainHead{Hash: strings.Repeat("0", 64)}
	}
	last := rows[len(rows)-1]
	return ChainHead{Sequence: last.sequence, Hash: last.hash}
}

func verifyStoredChain(t *testing.T, c *core) ChainReport {
	t.Helper()
	var report ChainReport
	if err := c.transact(func(tx *sql.Tx) error { var err error; report, err = verifyLedger(tx); return err }); err != nil {
		t.Fatal(err)
	}
	return report
}

func requireIntactChain(t *testing.T, c *core) ChainReport {
	t.Helper()
	report := verifyStoredChain(t, c)
	if !report.Intact || report.FirstBroken != nil || report.Checked != report.Head.Sequence || report.Head != ledgerHead(t, c) || report.Reason == "" {
		t.Fatalf("unexpected intact report: %+v", report)
	}
	return report
}

func requireBrokenAt(t *testing.T, report ChainReport, sequence int64) {
	t.Helper()
	if report.Intact || report.FirstBroken == nil || *report.FirstBroken != sequence || report.Checked != sequence-1 || report.Reason == "" {
		t.Fatalf("report = %+v, want FIRST break at %d after %d checked records", report, sequence, sequence-1)
	}
}

// Attack simulations may remove guards ONLY from this fixture's freshly allocated temporary database.
func dropTestGuards(t *testing.T, fixture *testFixture, names ...string) {
	t.Helper()
	if fixture.directory == "" || fixture.core.dataPath != filepath.Join(fixture.directory, databaseName) {
		t.Fatal("refusing trigger mutation outside isolated test database")
	}
	allowed := map[string]bool{"events_no_update": true, "events_no_delete": true, "measurements_no_update": true, "measurements_no_delete": true, "ledger_no_update": true, "ledger_no_delete": true}
	for _, name := range names {
		if !allowed[name] {
			t.Fatalf("unapproved test trigger %q", name)
		}
		if _, err := fixture.core.db.Exec("DROP TRIGGER " + name); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLedgerCoversEveryEventAndMeasurementWithIndependentHashes(t *testing.T) {
	fixture := newTestFixture(t)
	if _, err := fixture.app.SubmitSignal(SignalInput{Text: "chain coverage"}); err != nil {
		t.Fatal(err)
	}
	if _, err := fixture.app.RunChecks(); err != nil {
		t.Fatal(err)
	}
	if _, err := fixture.app.SetTarget(TargetInput{Metric: "signals_ok", Target: 1, Operator: "gte"}); err != nil {
		t.Fatal(err)
	}
	rows := ledgerRows(t, fixture.core)
	previous := strings.Repeat("0", 64)
	counts := map[string]int64{}
	for index, row := range rows {
		if row.sequence != int64(index+1) || row.previous != previous {
			t.Fatalf("linkage at %d: %+v", index+1, row)
		}
		digest := sha256.New()
		_, _ = digest.Write([]byte(previous))
		_, _ = digest.Write([]byte(row.raw))
		if row.hash != hex.EncodeToString(digest.Sum(nil)) {
			t.Fatalf("independent hash mismatch at %d", row.sequence)
		}
		var envelope struct {
			Sequence int64  `json:"sequence"`
			Kind     string `json:"kind"`
			Payload  struct {
				ID string `json:"id"`
			} `json:"payload"`
		}
		if err := json.Unmarshal([]byte(row.raw), &envelope); err != nil {
			t.Fatal(err)
		}
		if envelope.Sequence != row.sequence || envelope.Kind != row.kind || envelope.Payload.ID != row.id {
			t.Fatalf("ledger/source identity mismatch: %+v", row)
		}
		if row.kind != "event" && row.kind != "measurement" {
			t.Fatalf("unknown ledger kind %q", row.kind)
		}
		counts[row.kind]++
		previous = row.hash
	}
	for kind, table := range map[string]string{"event": "events", "measurement": "measurements"} {
		if counts[kind] == 0 || counts[kind] != databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM "+table) {
			t.Fatalf("%s coverage missing", kind)
		}
		if databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM "+table+" s LEFT JOIN ledger l ON l.kind=? AND l.record_id=s.id WHERE l.sequence IS NULL", kind) != 0 {
			t.Errorf("unchained %s source row", kind)
		}
	}
	requireIntactChain(t, fixture.core)
}

func TestSQLiteGuardsAbortUpdatesAndDeletesOnImmutableTables(t *testing.T) {
	for _, table := range []string{"events", "measurements", "ledger"} {
		for _, action := range []string{"UPDATE", "DELETE"} {
			t.Run(table+action, func(t *testing.T) {
				fixture := newTestFixture(t)
				before := ledgerRows(t, fixture.core)
				count := databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM "+table)
				query := "DELETE FROM " + table
				if action == "UPDATE" {
					column := "id"
					if table == "ledger" {
						column = "hash"
					}
					query = "UPDATE " + table + " SET " + column + "=" + column
				}
				if _, err := fixture.core.db.Exec(query); err == nil || !strings.Contains(err.Error(), "append-only "+table) {
					t.Fatalf("unguarded %s: %v", query, err)
				}
				if databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM "+table) != count || !reflect.DeepEqual(before, ledgerRows(t, fixture.core)) {
					t.Error("rejected mutation changed immutable rows")
				}
				requireIntactChain(t, fixture.core)
			})
		}
	}
}

func TestLedgerTamperDetectsExactFirstBrokenSequenceAndAuditsBrokenCheck(t *testing.T) {
	for _, attack := range []string{"EntryRaw", "PreviousHash", "StoredHash", "SourceEventMessage", "SourceMeasurementValue", "DeleteInterior"} {
		t.Run(attack, func(t *testing.T) {
			fixture := newTestFixture(t)
			if _, err := fixture.app.SubmitSignal(SignalInput{Text: "ensure later records"}); err != nil {
				t.Fatal(err)
			}
			rows := ledgerRows(t, fixture.core)
			target := rows[2]
			if attack == "SourceEventMessage" {
				target = rows[0]
				if target.kind != "event" {
					t.Fatal("first ledger entry must be the real session event")
				}
			}
			if attack == "SourceMeasurementValue" {
				for _, row := range rows {
					if row.kind == "measurement" {
						target = row
						break
					}
				}
			}
			var query string
			var args []any
			switch attack {
			case "EntryRaw":
				dropTestGuards(t, fixture, "ledger_no_update")
				query = "UPDATE ledger SET entry_json=entry_json||' ' WHERE sequence=?"
				args = []any{target.sequence}
			case "PreviousHash":
				dropTestGuards(t, fixture, "ledger_no_update")
				query = "UPDATE ledger SET prev_hash=? WHERE sequence=?"
				args = []any{strings.Repeat("a", 64), target.sequence}
			case "StoredHash":
				dropTestGuards(t, fixture, "ledger_no_update")
				query = "UPDATE ledger SET hash=? WHERE sequence=?"
				args = []any{strings.Repeat("b", 64), target.sequence}
			case "SourceEventMessage":
				dropTestGuards(t, fixture, "events_no_update")
				query = "UPDATE events SET message='attacker changed actual source event' WHERE id=?"
				args = []any{target.id}
			case "SourceMeasurementValue":
				dropTestGuards(t, fixture, "measurements_no_update")
				query = "UPDATE measurements SET value=value+99 WHERE id=?"
				args = []any{target.id}
			case "DeleteInterior":
				dropTestGuards(t, fixture, "ledger_no_delete")
				query = "DELETE FROM ledger WHERE sequence=?"
				args = []any{target.sequence}
			}
			if _, err := fixture.core.db.Exec(query, args...); err != nil {
				t.Fatal(err)
			}
			requireBrokenAt(t, verifyStoredChain(t, fixture.core), target.sequence)
			beforeHead := ledgerHead(t, fixture.core)
			beforeEvents := databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM events")
			report, err := fixture.app.VerifyChain()
			if err != nil {
				t.Fatal(err)
			}
			requireBrokenAt(t, report, target.sequence)
			if report.Head != beforeHead || ledgerHead(t, fixture.core).Sequence <= report.Head.Sequence {
				t.Error("VerifyChain returned its newly appended audit head instead of the checked prefix head")
			}
			latest := storedEvents(t, fixture.core, EventQuery{Limit: 1})[0]
			if databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM events") != beforeEvents+1 || latest.EventType != "chain_verified" || latest.Status != statusError {
				t.Errorf("broken check was not audited: %+v", latest)
			}
			exported, err := fixture.app.ExportHead()
			requireUserError(t, err)
			if exported != (HeadExport{}) {
				t.Error("broken chain returned an export")
			}
			if files, err := filepath.Glob(filepath.Join(fixture.directory, "exports", "*")); err != nil || len(files) != 0 {
				t.Errorf("broken export created files: %v %v", files, err)
			}
		})
	}
}

func TestVerifyChainIntactReportDescribesPreAuditHead(t *testing.T) {
	fixture := newTestFixture(t)
	before := ledgerHead(t, fixture.core)
	report, err := fixture.app.VerifyChain()
	if err != nil {
		t.Fatal(err)
	}
	if !report.Intact || report.FirstBroken != nil || report.Checked != before.Sequence || report.Head != before {
		t.Fatalf("verified report not the checked pre-audit prefix: %+v", report)
	}
	latest := storedEvents(t, fixture.core, EventQuery{Limit: 1})[0]
	if latest.EventType != "chain_verified" || latest.Status != statusOK || ledgerHead(t, fixture.core).Sequence <= before.Sequence {
		t.Error("successful verification lacks appended audit")
	}
	requireIntactChain(t, fixture.core)
}

func TestExportHeadCreatesUniqueNonemptyAnchorsWithoutOverwriting(t *testing.T) {
	fixture := newTestFixture(t)
	saved := map[string][]byte{}
	for index := 0; index < 3; index++ {
		result, err := fixture.app.ExportHead()
		if err != nil {
			t.Fatal(err)
		}
		if result.Path == "" || filepath.Dir(result.Path) != filepath.Join(fixture.directory, "exports") || filepath.Ext(result.Path) != ".txt" {
			t.Fatalf("export outside fixture path: %+v", result)
		}
		if _, exists := saved[result.Path]; exists {
			t.Fatal("reused export filename")
		}
		body, err := os.ReadFile(result.Path)
		if err != nil || len(body) == 0 {
			t.Fatalf("empty/missing export: %v", err)
		}
		verified := requireIntactChain(t, fixture.core)
		if result.Sequence != verified.Head.Sequence || result.Hash != verified.Head.Hash {
			t.Fatalf("export is not a verifiable head: %+v %+v", result, verified)
		}
		for _, line := range []string{"LYKOS-OS HEAD ANCHOR v1", "canonical_format=LYKOS-CJSON-1", fmt.Sprintf("sequence=%d", result.Sequence), "hash=" + result.Hash, "no signature", "outside this database"} {
			if !strings.Contains(string(body), line) {
				t.Errorf("anchor missing %q: %s", line, body)
			}
		}
		saved[result.Path] = body
		for path, previous := range saved {
			current, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(current, previous) {
				t.Errorf("existing export overwritten: %s: %v", path, err)
			}
		}
	}
}

func TestMatchingTailTruncationIsLocallyConsistentButNeedsExternalAnchor(t *testing.T) {
	fixture := newTestFixture(t)
	if _, err := fixture.app.SubmitSignal(SignalInput{Text: "external anchor demonstration"}); err != nil {
		t.Fatal(err)
	}
	anchor, err := fixture.app.ExportHead()
	if err != nil {
		t.Fatal(err)
	}
	anchorBytes, err := os.ReadFile(anchor.Path)
	if err != nil {
		t.Fatal(err)
	}
	rows := ledgerRows(t, fixture.core)
	cut := rows[len(rows)/2].sequence
	if cut <= 1 || cut >= anchor.Sequence {
		t.Fatal("invalid test truncation point")
	}
	dropTestGuards(t, fixture, "events_no_delete", "measurements_no_delete", "ledger_no_delete")
	// Keep sessions (the FK parents); remove matching source rows before deleting ledger references.
	if err := fixture.core.transact(func(tx *sql.Tx) error {
		for _, statement := range []string{"DELETE FROM events WHERE id IN (SELECT record_id FROM ledger WHERE kind='event' AND sequence>?)", "DELETE FROM measurements WHERE id IN (SELECT record_id FROM ledger WHERE kind='measurement' AND sequence>?)", "DELETE FROM ledger WHERE sequence>?"} {
			if _, err := tx.Exec(statement, cut); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	report := requireIntactChain(t, fixture.core)
	if report.Head.Sequence != cut || report.Head.Sequence >= anchor.Sequence || report.Head.Hash == anchor.Hash {
		t.Fatal("test did not demonstrate a consistent shorter history disagreeing with external anchor")
	}
	retained, err := os.ReadFile(anchor.Path)
	if err != nil || !bytes.Equal(retained, anchorBytes) {
		t.Fatal("external anchor changed with local truncation")
	}
	// This is an explicit LIMITATION: without the independent saved anchor, a valid matching tail removal is not detectable locally.
}

func latestMeasurement(t *testing.T, c *core, metric string) Measurement {
	t.Helper()
	var point Measurement
	if err := c.db.QueryRow("SELECT id,timestamp,session_id,metric,value,unit,source,detail FROM measurements WHERE metric=? ORDER BY sequence DESC LIMIT 1", metric).Scan(&point.ID, &point.Timestamp, &point.SessionID, &point.Metric, &point.Value, &point.Unit, &point.Source, &point.Detail); err != nil {
		t.Fatalf("latest %s: %v", metric, err)
	}
	return point
}

func targetNamed(t *testing.T, snapshot Snapshot, metric string) Target {
	t.Helper()
	for _, target := range snapshot.Targets {
		if target.Metric == metric {
			return target
		}
	}
	t.Fatalf("target %q missing: %+v", metric, snapshot.Targets)
	return Target{}
}

func TestMeasurementHistoryContainsOnlyActualSamplesAndPersistsTemporalOrder(t *testing.T) {
	fixture := newTestFixture(t)
	before := storedSnapshot(t, fixture.core)
	if before.History == nil || before.Targets == nil || before.CodeChanges == nil || len(before.Targets) != 0 || len(before.CodeChanges) != 0 {
		t.Fatal("fresh measurement arrays must be real empty arrays, not fabricated data/null")
	}
	for _, metric := range []string{"maturity", "checks_passed", "checks_result", "files_scanned", "code_changes", "scan_manifest"} {
		if databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM measurements WHERE metric=?", metric) != 0 {
			t.Errorf("fresh core fabricated %s", metric)
		}
	}
	initialStamp := timestamp(fixture.clock.now())
	for metric, value := range map[string]int64{"app_starts": 1, "signals_in": 0, "signals_ok": 0, "signals_error": 0, "errors": 0} {
		point := latestMeasurement(t, fixture.core, metric)
		if point.Value != value || point.Timestamp != initialStamp || point.SessionID != fixture.core.sessionID {
			t.Errorf("initial actual %s: %+v", metric, point)
		}
	}
	firstID := latestMeasurement(t, fixture.core, "signals_ok").ID
	fixture.clock.set(fixture.clock.now().Add(time.Minute))
	if _, err := fixture.app.Snapshot(); err != nil {
		t.Fatal(err)
	}
	repeated := latestMeasurement(t, fixture.core, "signals_ok")
	if repeated.ID == firstID || repeated.Value != 0 || repeated.Timestamp == initialStamp {
		t.Error("equal-valued later sample was not appended with its real timestamp")
	}
	fixture.clock.set(fixture.clock.now().Add(time.Minute))
	if _, err := fixture.app.SubmitSignal(SignalInput{Text: "actual temporal signal"}); err != nil {
		t.Fatal(err)
	}
	if point := latestMeasurement(t, fixture.core, "signals_ok"); point.Value != 1 || point.Timestamp != timestamp(fixture.clock.now()) {
		t.Errorf("success sample not actual: %+v", point)
	}
	fixture.clock.set(fixture.clock.now().Add(time.Minute))
	_, err := fixture.app.SubmitSignal(SignalInput{Text: ""})
	requireUserError(t, err)
	for metric, value := range map[string]int64{"signals_in": 2, "signals_ok": 1, "signals_error": 1, "errors": 1} {
		if point := latestMeasurement(t, fixture.core, metric); point.Value != value || point.Timestamp != timestamp(fixture.clock.now()) {
			t.Errorf("invalid signal sample %s: %+v", metric, point)
		}
	}
	if databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM measurements WHERE metric='maturity'") != 0 {
		t.Error("maturity was invented without configured targets")
	}
	confirmed := storedSnapshot(t, fixture.core)
	lastSequence := int64(0)
	for _, point := range confirmed.History {
		var sequence int64
		if err := fixture.core.db.QueryRow("SELECT sequence FROM measurements WHERE id=?", point.ID).Scan(&sequence); err != nil {
			t.Fatal(err)
		}
		if sequence <= lastSequence {
			t.Fatal("history is not append-sequence chronological")
		}
		lastSequence = sequence
	}
	oldPoints := make(map[string]Measurement)
	for _, point := range confirmed.History {
		oldPoints[point.ID] = point
	}
	if err := fixture.core.close(); err != nil {
		t.Fatal(err)
	}
	fixture.clock.set(fixture.clock.now().Add(time.Hour))
	reopened := openTestCore(t, fixture.directory, fixture.clock.now, fixture.ids.next)
	after := storedSnapshot(t, reopened)
	found := 0
	for _, point := range after.History {
		if previous, ok := oldPoints[point.ID]; ok {
			found++
			if point != previous {
				t.Errorf("historic sample rewritten: %+v -> %+v", previous, point)
			}
		}
	}
	if found != len(oldPoints) || latestMeasurement(t, reopened, "app_starts").Value != 2 {
		t.Error("historic samples or actual reopened start count lost")
	}
	requireIntactChain(t, reopened)
}

func TestTargetComparisonsUseRealActualsAndLatestAppendOnlyRevision(t *testing.T) {
	for _, test := range []struct {
		name, operator, status string
		threshold              int64
	}{
		{"GTEEqual", "gte", "PASS", 1}, {"GTEMissingThreshold", "gte", "FAIL", 2}, {"LTEEqual", "lte", "PASS", 1}, {"LTEBelowActual", "lte", "FAIL", 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := newTestFixture(t)
			snapshot, err := fixture.app.SetTarget(TargetInput{Metric: "app_starts", Target: test.threshold, Operator: test.operator})
			if err != nil {
				t.Fatal(err)
			}
			target := targetNamed(t, snapshot, "app_starts")
			if target.Target != test.threshold || target.Operator != test.operator || target.Status != test.status || target.Actual == nil || *target.Actual != 1 || target.MeasuredAt == nil || *target.MeasuredAt != timestamp(fixture.clock.now()) {
				t.Errorf("target not based on measured Ist: %+v", target)
			}
			want := int64(0)
			if test.status == "PASS" {
				want = 100
			}
			if latestMeasurement(t, fixture.core, "maturity").Value != want {
				t.Error("maturity not the configured criteria pass percentage")
			}
		})
	}
	fixture := newTestFixture(t)
	first, err := fixture.app.SetTarget(TargetInput{Metric: "files_scanned", Target: 0, Operator: "lte"})
	if err != nil {
		t.Fatal(err)
	}
	unmeasured := targetNamed(t, first, "files_scanned")
	if unmeasured.Status != "OPEN" || unmeasured.Actual != nil || unmeasured.MeasuredAt != nil || latestMeasurement(t, fixture.core, "maturity").Value != 0 {
		t.Errorf("unmeasured is not unknown/open: %+v", unmeasured)
	}
	original := latestMeasurement(t, fixture.core, "target.files_scanned")
	second, err := fixture.app.SetTarget(TargetInput{Metric: "files_scanned", Target: 7, Operator: "gte"})
	if err != nil {
		t.Fatal(err)
	}
	if targetNamed(t, second, "files_scanned").Target != 7 || databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM measurements WHERE metric='target.files_scanned'") != 2 {
		t.Error("target revision was overwritten or not selected by append sequence")
	}
	var oldValue int64
	var oldDetail string
	if err := fixture.core.db.QueryRow("SELECT value,detail FROM measurements WHERE id=?", original.ID).Scan(&oldValue, &oldDetail); err != nil || oldValue != 0 || oldDetail != "lte" {
		t.Error("older target revision changed")
	}
	if err := fixture.core.close(); err != nil {
		t.Fatal(err)
	}
	reopened := openTestCore(t, fixture.directory, fixture.clock.now, fixture.ids.next)
	if actual := targetNamed(t, storedSnapshot(t, reopened), "files_scanned"); actual.Target != 7 || actual.Operator != "gte" || actual.Status != "OPEN" {
		t.Errorf("target revision not restored: %+v", actual)
	}
	requireIntactChain(t, reopened)
}

func TestInvalidTargetInputsAreAuditedWithoutPartialTargetRevision(t *testing.T) {
	fixture := newTestFixture(t)
	for _, input := range []TargetInput{
		{Metric: "unknown", Target: 1, Operator: "gte"}, {Metric: "maturity", Target: 50, Operator: "gte"}, {Metric: "signals_ok", Target: -1, Operator: "gte"}, {Metric: "signals_ok", Target: 1_000_000_000_001, Operator: "gte"}, {Metric: "signals_ok", Target: 1, Operator: "eq"}, {Metric: "signals_ok", Target: 1, Operator: "GTE"},
	} {
		before := databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM measurements WHERE metric LIKE 'target.%'")
		result, err := fixture.app.SetTarget(input)
		requireUserError(t, err)
		if !reflect.DeepEqual(result, Snapshot{}) || databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM measurements WHERE metric LIKE 'target.%'") != before {
			t.Errorf("invalid target partially persisted: %+v", input)
		}
		latest := storedEvents(t, fixture.core, EventQuery{Limit: 1})[0]
		if latest.EventType != "target_rejected" || latest.Status != statusError {
			t.Errorf("invalid target lacks persisted ERROR: %+v", latest)
		}
	}
	requireIntactChain(t, fixture.core)
}

func TestMeasureCodeReadOnlyBaselineAndActualChangedAddedDeletedHistory(t *testing.T) {
	fixture := newTestFixture(t)
	root := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	beforeA := "package example\r\n// PRIVATE-SOURCE-DO-NOT-STORE-2468\r\n"
	beforeB := "console.log('baseline');\n"
	write("a.go", beforeA)
	write("b.js", beforeB)
	write(".git/ignored.go", "ignored git metadata")
	write("build/ignored.go", "ignored build output")
	write("skip.bin", "ignored binary")
	write("private.sqlite", "ignored database")
	beforeInfo, err := os.Stat(filepath.Join(root, "a.go"))
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := fixture.app.MeasureCode(CodeInput{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	if len(baseline.CodeChanges) != 2 || latestMeasurement(t, fixture.core, "files_scanned").Value != 2 || latestMeasurement(t, fixture.core, "code_changes").Value != 0 {
		t.Fatalf("baseline fabricated changes or scanned ignored files: %+v", baseline.CodeChanges)
	}
	for _, change := range baseline.CodeChanges {
		if change.Change != "BASELINE" || change.BeforeHash != "" || len(change.AfterHash) != 64 || change.Timestamp != timestamp(fixture.clock.now()) {
			t.Errorf("baseline record: %+v", change)
		}
	}
	actualA, err := os.ReadFile(filepath.Join(root, "a.go"))
	if err != nil || string(actualA) != beforeA {
		t.Fatal("read-only scan changed source bytes")
	}
	afterInfo, err := os.Stat(filepath.Join(root, "a.go"))
	if err != nil || !afterInfo.ModTime().Equal(beforeInfo.ModTime()) || afterInfo.Mode() != beforeInfo.Mode() {
		t.Fatal("read-only scan changed source metadata")
	}
	if databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM measurements WHERE detail LIKE '%PRIVATE-SOURCE-DO-NOT-STORE-2468%'") != 0 {
		t.Error("scan persisted raw source content")
	}
	fixture.clock.set(fixture.clock.now().Add(time.Minute))
	unchanged, err := fixture.app.MeasureCode(CodeInput{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	if len(unchanged.CodeChanges) != 2 || databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM measurements WHERE metric='code_change'") != 2 {
		t.Error("unchanged re-scan fabricated a change")
	}
	afterA := "package example\n// actual changed bytes\n"
	addedC := "{\"new\":true}\n"
	write("a.go", afterA)
	if err := os.Remove(filepath.Join(root, "b.js")); err != nil {
		t.Fatal(err)
	}
	write("c.json", addedC)
	fixture.clock.set(fixture.clock.now().Add(time.Minute))
	changed, err := fixture.app.MeasureCode(CodeInput{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	if len(changed.CodeChanges) != 5 || latestMeasurement(t, fixture.core, "code_changes").Value != 3 || latestMeasurement(t, fixture.core, "files_scanned").Value != 2 {
		t.Fatalf("actual diff counts: %+v", changed.CodeChanges)
	}
	digest := func(text string) string { sum := sha256.Sum256([]byte(text)); return hex.EncodeToString(sum[:]) }
	wanted := []CodeChange{
		{Root: root, Path: "a.go", Change: "CHANGED", BeforeHash: digest(beforeA), AfterHash: digest(afterA), Timestamp: timestamp(fixture.clock.now())},
		{Root: root, Path: "b.js", Change: "DELETED", BeforeHash: digest(beforeB), Timestamp: timestamp(fixture.clock.now())},
		{Root: root, Path: "c.json", Change: "ADDED", AfterHash: digest(addedC), Timestamp: timestamp(fixture.clock.now())},
	}
	if !reflect.DeepEqual(changed.CodeChanges[2:], wanted) {
		t.Errorf("raw-byte independent diff = %+v, want %+v", changed.CodeChanges[2:], wanted)
	}
	if err := fixture.core.close(); err != nil {
		t.Fatal(err)
	}
	reopened := openTestCore(t, fixture.directory, fixture.clock.now, fixture.ids.next)
	if !reflect.DeepEqual(storedSnapshot(t, reopened).CodeChanges, changed.CodeChanges) {
		t.Error("real code history did not persist across reopen")
	}
	requireIntactChain(t, reopened)
}

func TestMeasureCodeInvalidRootsDoNotPersistPartialScan(t *testing.T) {
	for _, kind := range []string{"Relative", "Missing", "PrivateData", "Oversized", "SymlinkFile", "SymlinkRoot"} {
		t.Run(kind, func(t *testing.T) {
			fixture := newTestFixture(t)
			root := t.TempDir()
			switch kind {
			case "Relative":
				root = "relative-project"
			case "Missing":
				root = filepath.Join(root, "missing")
			case "PrivateData":
				root = fixture.directory
			case "Oversized":
				if err := os.WriteFile(filepath.Join(root, "too-big.go"), bytes.Repeat([]byte("x"), int(measurementFileBytes)+1), 0600); err != nil {
					t.Fatal(err)
				}
			case "SymlinkFile":
				target := filepath.Join(t.TempDir(), "external.go")
				if err := os.WriteFile(target, []byte("protected source"), 0600); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(target, filepath.Join(root, "link.go")); err != nil {
					if runtime.GOOS == "windows" {
						t.Skip(err)
					}
					t.Fatal(err)
				}
			case "SymlinkRoot":
				link := filepath.Join(t.TempDir(), "root-link")
				if err := os.Symlink(root, link); err != nil {
					if runtime.GOOS == "windows" {
						t.Skip(err)
					}
					t.Fatal(err)
				}
				root = link
			}
			result, err := fixture.app.MeasureCode(CodeInput{Root: root})
			requireUserError(t, err)
			if !reflect.DeepEqual(result, Snapshot{}) || databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM measurements WHERE metric IN ('scan_manifest','code_change','files_scanned','code_changes')") != 0 {
				t.Error("rejected scan persisted partial measurements")
			}
			latest := storedEvents(t, fixture.core, EventQuery{Limit: 1})[0]
			if latest.EventType != "code_scan_rejected" || latest.Status != statusError {
				t.Error("scan refusal lacks persisted ERROR event")
			}
			requireIntactChain(t, fixture.core)
		})
	}
}

func TestChecksDisplayReconstructsImmutableResultsNotMutableCache(t *testing.T) {
	fixture := newTestFixture(t)
	confirmed, err := fixture.app.RunChecks()
	if err != nil {
		t.Fatal(err)
	}
	if databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM measurements WHERE metric='checks_result'") != 1 {
		t.Fatal("confirmed checks lack an immutable measurement result")
	}
	if _, err := fixture.core.db.Exec("UPDATE checks SET status='CRITICAL',message='attacker mutated cache'"); err != nil {
		t.Fatal(err)
	}
	displayed := storedSnapshot(t, fixture.core)
	if !reflect.DeepEqual(displayed.Checks, confirmed.Checks) {
		t.Errorf("UI trusted mutable checks cache: %+v", displayed.Checks)
	}
	requireIntactChain(t, fixture.core)
}

func TestEveryActionIDFailureRollsBackEventsMeasurementsAndLedger(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "sample.go"), []byte("package sample\n"), 0600); err != nil {
		t.Fatal(err)
	}
	actions := []struct {
		name     string
		rejected bool
		run      func(*App) error
	}{
		{"Snapshot", false, func(a *App) error { _, err := a.Snapshot(); return err }},
		{"Theme", false, func(a *App) error { _, err := a.SetTheme("purple"); return err }},
		{"Navigation", false, func(a *App) error { _, err := a.OpenStation("cockpit"); return err }},
		{"ValidSignal", false, func(a *App) error { _, err := a.SubmitSignal(SignalInput{Text: "rollback coverage"}); return err }},
		{"InvalidSignal", true, func(a *App) error { _, err := a.SubmitSignal(SignalInput{}); return err }},
		{"Checks", false, func(a *App) error { _, err := a.RunChecks(); return err }},
		{"Target", false, func(a *App) error {
			_, err := a.SetTarget(TargetInput{Metric: "signals_ok", Target: 1, Operator: "gte"})
			return err
		}},
		{"CodeScan", false, func(a *App) error { _, err := a.MeasureCode(CodeInput{Root: root}); return err }},
		{"FindEvents", false, func(a *App) error { _, err := a.FindEvents(EventQuery{}); return err }},
		{"RejectedTheme", true, func(a *App) error { _, err := a.SetTheme("invalid"); return err }},
		{"VerifyChain", false, func(a *App) error { _, err := a.VerifyChain(); return err }},
		{"ExportHead", false, func(a *App) error { _, err := a.ExportHead(); return err }},
	}
	for _, action := range actions {
		t.Run(action.name, func(t *testing.T) {
			probe := newTestFixture(t)
			beforeIDs := probe.ids.sequence
			err := action.run(probe.app)
			if action.rejected {
				requireUserError(t, err)
			} else if err != nil {
				t.Fatal(err)
			}
			used := probe.ids.sequence - beforeIDs
			if used < 2 {
				t.Fatal("action did not generate correlation/audit IDs")
			}
			for offset := 1; offset <= used; offset++ {
				t.Run(fmt.Sprintf("ID%dof%d", offset, used), func(t *testing.T) {
					fixture := newTestFixture(t)
					before := storedSnapshot(t, fixture.core)
					beforeLedger := ledgerRows(t, fixture.core)
					beforeMeasurements := databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM measurements")
					fixture.ids.failAfter(offset)
					if err := action.run(fixture.app); err == nil || !strings.Contains(err.Error(), "injected ID failure") {
						t.Fatalf("ID failure action error: %v", err)
					}
					if !reflect.DeepEqual(storedSnapshot(t, fixture.core), before) || !reflect.DeepEqual(ledgerRows(t, fixture.core), beforeLedger) || databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM measurements") != beforeMeasurements || databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM checks") != 0 {
						t.Error("failure left a partial source, measurement, target, check, setting, or ledger mutation")
					}
					if files, _ := filepath.Glob(filepath.Join(fixture.directory, "exports", "*")); len(files) != 0 {
						t.Error("rolled-back export created anchor file")
					}
					requireIntactChain(t, fixture.core)
					if _, err := fixture.app.Snapshot(); err != nil {
						t.Fatalf("core unusable after rollback: %v", err)
					}
				})
			}
		})
	}
}

func TestInitializationFailureAtEveryIDIncludesMeasurementRollback(t *testing.T) {
	probe := newTestFixture(t)
	used := probe.ids.sequence
	if used < 3 {
		t.Fatal("initialization did not use real measurement IDs")
	}
	for failAt := 1; failAt <= used; failAt++ {
		t.Run(fmt.Sprintf("ID%dof%d", failAt, used), func(t *testing.T) {
			directory := t.TempDir()
			ids := &testIDSource{failAt: failAt}
			c, err := openCore(directory, probe.clock.now, ids.next)
			if c != nil {
				t.Cleanup(func() { _ = c.close() })
			}
			if err == nil || c != nil || !strings.Contains(err.Error(), "injected ID failure") {
				t.Fatalf("initialization accepted injected ID failure: %v", err)
			}
			db := openTestDatabase(t, filepath.Join(directory, databaseName))
			if databaseCount(t, db, "PRAGMA user_version") != 0 || databaseCount(t, db, "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name IN ('events','measurements','ledger','sessions','settings','checks')") != 0 {
				t.Error("initialization failure left partial schema/source/ledger")
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			reopened := openTestCore(t, directory, probe.clock.now, ids.next)
			requireIntactChain(t, reopened)
		})
	}
}

func TestHistoryDisplayBoundDoesNotPruneStoredImmutableSamples(t *testing.T) {
	fixture := newTestFixture(t)
	const samples = 1003
	if err := fixture.core.transact(func(tx *sql.Tx) error {
		for index := 0; index < samples; index++ {
			if err := fixture.core.appendMeasurement(tx, "checks_passed", int64(index%4), "count", "test", "bounded history fixture"); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	snapshot := storedSnapshot(t, fixture.core)
	points := make([]Measurement, 0)
	for _, point := range snapshot.History {
		if point.Metric == "checks_passed" {
			points = append(points, point)
		}
	}
	if len(points) != 1000 || databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM measurements WHERE metric='checks_passed'") != samples {
		t.Fatal("display bound pruned persisted history or failed to bound UI")
	}
	var oldestDisplayed string
	if err := fixture.core.db.QueryRow("SELECT id FROM measurements WHERE metric='checks_passed' ORDER BY sequence LIMIT 1 OFFSET 3").Scan(&oldestDisplayed); err != nil {
		t.Fatal(err)
	}
	if points[0].ID != oldestDisplayed || points[len(points)-1].ID != latestMeasurement(t, fixture.core, "checks_passed").ID {
		t.Error("bounded history is not the latest per-metric chronological window")
	}
	requireIntactChain(t, fixture.core)
}

func TestLedgerDetectsUnchainedSourceRecordCoverage(t *testing.T) {
	for _, kind := range []string{"event", "measurement"} {
		t.Run(kind, func(t *testing.T) {
			fixture := newTestFixture(t)
			before := ledgerHead(t, fixture.core)
			var err error
			if kind == "event" {
				_, err = fixture.core.db.Exec("INSERT INTO events(id,timestamp,session_id,correlation_id,source,event_type,status,message) VALUES(?,?,?,?,?,?,?,?)", "unchained-event", timestamp(fixture.clock.now()), fixture.core.sessionID, "unchained", sourceCore, "test_unchained", statusOK, "outside chain")
			} else {
				_, err = fixture.core.db.Exec("INSERT INTO measurements(id,timestamp,session_id,metric,value,unit,source,detail) VALUES(?,?,?,?,?,?,?,?)", "unchained-measurement", timestamp(fixture.clock.now()), fixture.core.sessionID, "errors", 0, "count", "test", "outside chain")
			}
			if err != nil {
				t.Fatal(err)
			}
			report := verifyStoredChain(t, fixture.core)
			requireBrokenAt(t, report, before.Sequence+1)
			if report.Head != before {
				t.Error("coverage report changed the checked head")
			}
		})
	}
}

func TestExportHeadExclusiveCreateRefusesExistingFilename(t *testing.T) {
	fixture := newTestFixture(t)
	directory := filepath.Join(fixture.directory, "exports")
	if err := os.MkdirAll(directory, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, appName+"-head-"+strings.Repeat("0", randomIDBytes*2)+".txt")
	const sentinel = "pre-existing independently saved anchor: MUST NOT BE OVERWRITTEN\n"
	if err := os.WriteFile(path, []byte(sentinel), 0600); err != nil {
		t.Fatal(err)
	}
	// This test is intentionally nonparallel. Restore the process-wide entropy reader before returning.
	original := cryptorand.Reader
	cryptorand.Reader = bytes.NewReader(make([]byte, randomIDBytes))
	defer func() { cryptorand.Reader = original }()
	result, err := fixture.app.ExportHead()
	if !errors.Is(err, os.ErrExist) || result != (HeadExport{}) {
		t.Fatalf("existing export was not refused with O_EXCL: %+v %v", result, err)
	}
	retained, err := os.ReadFile(path)
	if err != nil || string(retained) != sentinel {
		t.Fatalf("existing anchor overwritten: %q %v", retained, err)
	}
	requireIntactChain(t, fixture.core)
}

func TestEveryAuditedActionSamplesActualCountersAfterItsFinalEvent(t *testing.T) {
	fixture := newTestFixture(t)
	actions := []struct {
		name     string
		rejected bool
		run      func() error
	}{
		{"Snapshot", false, func() error { _, err := fixture.app.Snapshot(); return err }},
		{"NavigationRejected", true, func() error { _, err := fixture.app.OpenStation("not-cockpit"); return err }},
		{"ThemeRejected", true, func() error { _, err := fixture.app.SetTheme("invalid"); return err }},
		{"Query", false, func() error { _, err := fixture.app.FindEvents(EventQuery{}); return err }},
		{"QueryRejected", true, func() error { _, err := fixture.app.FindEvents(EventQuery{Limit: -1}); return err }},
		{"Signal", false, func() error { _, err := fixture.app.SubmitSignal(SignalInput{Text: "real sample"}); return err }},
		{"SignalRejected", true, func() error { _, err := fixture.app.SubmitSignal(SignalInput{}); return err }},
		{"Verify", false, func() error { _, err := fixture.app.VerifyChain(); return err }},
		{"Export", false, func() error { _, err := fixture.app.ExportHead(); return err }},
	}
	for _, action := range actions {
		t.Run(action.name, func(t *testing.T) {
			fixture.clock.set(fixture.clock.now().Add(time.Second))
			before := latestMeasurement(t, fixture.core, "errors").ID
			err := action.run()
			if action.rejected {
				requireUserError(t, err)
			} else if err != nil {
				t.Fatal(err)
			}
			actuals := map[string]int64{
				"app_starts":    databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM sessions"),
				"signals_in":    databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM events WHERE event_type='signal_received'"),
				"signals_ok":    databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM events WHERE event_type='signal_processed' AND status='OK'"),
				"signals_error": databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM events WHERE event_type='signal_validation' AND status='ERROR'"),
				"errors":        databaseCount(t, fixture.core.db, "SELECT COUNT(*) FROM events WHERE status='ERROR'"),
			}
			for metric, want := range actuals {
				point := latestMeasurement(t, fixture.core, metric)
				if point.Value != want || point.Timestamp != timestamp(fixture.clock.now()) {
					t.Errorf("%s final actual = %+v, want %d now", metric, point, want)
				}
			}
			if latestMeasurement(t, fixture.core, "errors").ID == before {
				t.Error("action reused an earlier error-counter sample")
			}
		})
	}
	requireIntactChain(t, fixture.core)
}

func TestMissingActualSourceRowIsLocalizedToItsOwnFirstLedgerEntry(t *testing.T) {
	for _, kind := range []string{"event", "measurement"} {
		t.Run(kind, func(t *testing.T) {
			fixture := newTestFixture(t)
			var target testLedgerRow
			for _, row := range ledgerRows(t, fixture.core) {
				if row.kind == kind {
					target = row
					break
				}
			}
			if target.id == "" {
				t.Fatal("missing source fixture")
			}
			table := "events"
			guard := "events_no_delete"
			if kind == "measurement" {
				table = "measurements"
				guard = "measurements_no_delete"
			}
			dropTestGuards(t, fixture, guard)
			if _, err := fixture.core.db.Exec("DELETE FROM "+table+" WHERE id=?", target.id); err != nil {
				t.Fatal(err)
			}
			requireBrokenAt(t, verifyStoredChain(t, fixture.core), target.sequence)
		})
	}
}

