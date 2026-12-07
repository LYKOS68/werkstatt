package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	_ "modernc.org/sqlite"
)

// Production chain: Main.go only. Test files are verification, not runtime modules.
const (
	appName             = "LYKOS-OS"
	appVersion          = "0.1.0"
	anchorName          = "LYKOS"
	ownerName           = "Roman"
	databaseName        = "lykos.sqlite"
	schemaVersion       = 2
	maxSignalCharacters = 500
	maxEventLimit       = 200
	maxSessionLimit     = 50
	activityMinutes     = 60
	randomIDBytes       = 16
	busyTimeoutMS       = 5000
	defaultTheme        = "red"
	defaultStation      = "cockpit"
	statusOK            = "OK"
	statusError         = "ERROR"
	statusCritical      = "CRITICAL"
	statusUnknown       = "UNKNOWN"
	sourceCore          = "HAWKING"
	sourceDesktop       = "desktop"
	sourceSignal        = "signal-input"
	windowWidth         = 1360
	windowHeight        = 900
	minWindowWidth      = 1040
	minWindowHeight     = 720
	contentPolicy       = "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'none'; frame-src 'none'"
)

//go:embed frontend
var embeddedAssets embed.FS

// Event is the sole public event contract. Never add raw signal bodies to audit messages.
type Event struct {
	ID            string `json:"id"`
	Timestamp     string `json:"timestamp"`
	SessionID     string `json:"session_id"`
	CorrelationID string `json:"correlation_id"`
	Source        string `json:"source"`
	EventType     string `json:"event_type"`
	Status        string `json:"status"`
	DurationMS    *int64 `json:"duration_ms,omitempty"`
	Message       string `json:"message"`
}

type SignalInput struct {
	Text string `json:"text"`
}
type SignalResult struct {
	Normalized     string `json:"normalized"`
	Classification string `json:"classification"`
	WordCount      int    `json:"word_count"`
	CharacterCount int    `json:"character_count"`
	Digest         string `json:"digest"`
}
type SignalReply struct {
	Signal   SignalResult `json:"signal"`
	Snapshot Snapshot     `json:"snapshot"`
}
type EventQuery struct {
	Status        string `json:"status"`
	CorrelationID string `json:"correlation_id"`
	Limit         int    `json:"limit"`
}
type EventPage struct {
	Events []Event `json:"events"`
	Total  int64   `json:"total"`
}
type Station struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Kind    string   `json:"kind"`
	Purpose string   `json:"purpose"`
	Ticket  string   `json:"ticket,omitempty"`
	Columns []string `json:"columns"`
	Fields  []string `json:"fields"`
}
type Session struct {
	SessionID string  `json:"session_id"`
	StartedAt string  `json:"started_at"`
	EndedAt   *string `json:"ended_at"`
	Status    string  `json:"status"`
}
type Metrics struct {
	AppStarts    int64 `json:"app_starts"`
	SignalsOK    int64 `json:"signals_ok"`
	SignalsError int64 `json:"signals_error"`
	EventsTotal  int64 `json:"events_total"`
}
type Check struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Status  string `json:"status"`
	Message string `json:"message"`
}
type Boundary struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	Direction  string `json:"direction"`
	Status     string `json:"status"`
	Protection string `json:"protection"`
	Risk       string `json:"risk"`
	Ticket     string `json:"ticket,omitempty"`
}
type Requirement struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Target string `json:"target"`
	Actual string `json:"actual"`
	Status string `json:"status"`
	Ticket string `json:"ticket,omitempty"`
}
type ActivityBucket struct {
	Timestamp string `json:"timestamp"`
	Received  int    `json:"received"`
	Processed int    `json:"processed"`
	Rejected  int    `json:"rejected"`
}
type Snapshot struct {
	AppName       string           `json:"app_name"`
	Anchor        string           `json:"anchor"`
	Owner         string           `json:"owner"`
	Version       string           `json:"version"`
	Theme         string           `json:"theme"`
	ActiveStation string           `json:"active_station"`
	SessionID     string           `json:"session_id"`
	CoreStatus    string           `json:"core_status"`
	StartedAt     string           `json:"started_at"`
	DataPath      string           `json:"data_path"`
	UptimeSeconds int64            `json:"uptime_seconds"`
	Metrics       Metrics          `json:"metrics"`
	Events        []Event          `json:"events"`
	Sessions      []Session        `json:"sessions"`
	Stations      []Station        `json:"stations"`
	Checks        []Check          `json:"checks"`
	Boundaries    []Boundary       `json:"boundaries"`
	Requirements  []Requirement    `json:"requirements"`
	Activity      []ActivityBucket `json:"activity"`
	History       []Measurement    `json:"history"`
	Targets       []Target         `json:"targets"`
	CodeChanges   []CodeChange     `json:"code_changes"`
	ChainHead     ChainHead        `json:"chain_head"`
}

type core struct {
	mu        sync.Mutex
	db        *sql.DB
	dataPath  string
	sessionID string
	startedAt time.Time
	clock     func() time.Time
	id        func() (string, error)
	stations  []Station
	closed    bool
}

// App exposes bounded cockpit methods; the append-only store stays private.
type App struct {
	core *core
	ctx  context.Context
	fsMu sync.Mutex
}
type userError struct{ message string }

// Task: describe; Input: userError; State: none; Effect: return German text; Dependencies: none; Verify: error assertions.
func (e userError) Error() string { return e.message }

// Task: identify; Input: OS entropy; State: none; Effect: 128-bit ID/error; Dependencies: crypto/rand; Verify: uniqueness test.
func newID() (string, error) {
	bytes := make([]byte, randomIDBytes)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// Task: timestamp; Input: time.Time; State: none; Effect: UTC RFC3339Nano; Dependencies: time; Verify: round-trip test.
func timestamp(at time.Time) string { return at.UTC().Format(time.RFC3339Nano) }

// Task: validate; Input: untrusted Unicode text; State: none; Effect: deterministic result/error; Dependencies: UTF-8/SHA256; Verify: table/property tests.
func evaluateSignal(text string) (SignalResult, error) {
	if !utf8.ValidString(text) {
		return SignalResult{}, userError{"Signal enthält ungültiges UTF-8."}
	}
	if utf8.RuneCountInString(text) > maxSignalCharacters {
		return SignalResult{}, userError{"Signal darf höchstens 500 Unicode-Zeichen enthalten."}
	}
	for _, character := range text {
		if unicode.IsControl(character) && character != '\n' && character != '\r' && character != '\t' {
			return SignalResult{}, userError{"Signal enthält unzulässige Steuerzeichen."}
		}
	}
	words := strings.Fields(text)
	if len(words) == 0 {
		return SignalResult{}, userError{"Signal darf nicht leer sein."}
	}
	normalized := strings.Join(words, " ")
	classification := "text"
	if strings.HasPrefix(normalized, "/") {
		classification = "command-text"
	}
	digest := sha256.Sum256([]byte(normalized))
	return SignalResult{normalized, classification, len(words), utf8.RuneCountInString(normalized), hex.EncodeToString(digest[:])}, nil
}

// Task: load; Input: embedded station JSON; State: none; Effect: validated manifest/error; Dependencies: embed/json; Verify: PH parity test.
func loadStations() ([]Station, error) {
	data, err := embeddedAssets.ReadFile("frontend/stations.json")
	if err != nil {
		return nil, err
	}
	var stations []Station
	if err := json.Unmarshal(data, &stations); err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	for _, station := range stations {
		if station.ID == "" || station.Name == "" || station.Purpose == "" || seen[station.ID] {
			return nil, errors.New("invalid station contract")
		}
		if station.Kind != "live" && station.Kind != "planned" {
			return nil, errors.New("invalid station kind")
		}
		if station.Kind == "planned" && station.Ticket == "" {
			return nil, errors.New("missing placeholder ticket")
		}
		seen[station.ID] = true
	}
	if !seen[defaultStation] {
		return nil, errors.New("missing default station")
	}
	return stations, nil
}

// Task: open; Input: dedicated absolute data directory, clock, ID source; State: SQLite; Effect: migrate additively/start session; Dependencies: filesystem/SQLite; Verify: reopen/Unicode-path tests.
func openCore(directory string, clock func() time.Time, id func() (string, error)) (*core, error) {
	if !filepath.IsAbs(directory) {
		return nil, errors.New("data directory must be absolute")
	}
	if clock == nil || id == nil {
		return nil, errors.New("clock and ID source required")
	}
	if err := os.MkdirAll(directory, 0700); err != nil {
		return nil, err
	}
	if err := rejectSymlink(directory); err != nil {
		return nil, err
	}
	path := filepath.Join(directory, databaseName)
	if err := rejectSymlink(path); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := file.Close(); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	ready := false
	defer func() {
		if !ready {
			_ = db.Close()
		}
	}()
	for _, pragma := range []string{fmt.Sprintf("PRAGMA busy_timeout=%d", busyTimeoutMS), "PRAGMA journal_mode=WAL", "PRAGMA foreign_keys=ON"} {
		if _, err := db.Exec(pragma); err != nil {
			return nil, err
		}
	}
	stations, err := loadStations()
	if err != nil {
		return nil, err
	}
	sessionID, err := id()
	if err != nil {
		return nil, err
	}
	c := &core{db: db, dataPath: path, sessionID: sessionID, startedAt: clock().UTC(), clock: clock, id: id, stations: stations}
	if err := c.initialize(); err != nil {
		return nil, err
	}
	ready = true
	return c, nil
}

// Task: reject; Input: leaf path; State: reads filesystem; Effect: reject symlinks/nonexistent permitted; Dependencies: os; Verify: symlink test; ancestor ACL/TOCTOU remain OS boundaries.
func rejectSymlink(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return errors.New("symlink data path refused")
	}
	return nil
}

// Task: initialize; Input: opened core; State: schema/settings/sessions/events; Effect: additive schema + atomic session start; Dependencies: SQLite; Verify: migration/reopen tests.
func (c *core) initialize() error {
	tx, err := c.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err := tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version != 0 && version != schemaVersion {
		return fmt.Errorf("unsupported schema version %d", version)
	}
	const schema = `
CREATE TABLE IF NOT EXISTS settings(key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS sessions(session_id TEXT PRIMARY KEY, started_at TEXT NOT NULL, ended_at TEXT);
CREATE TABLE IF NOT EXISTS events(
 sequence INTEGER PRIMARY KEY AUTOINCREMENT,
 id TEXT NOT NULL UNIQUE, timestamp TEXT NOT NULL, session_id TEXT NOT NULL REFERENCES sessions(session_id),
 correlation_id TEXT NOT NULL, source TEXT NOT NULL, event_type TEXT NOT NULL,
 status TEXT NOT NULL CHECK(status IN ('OK','ERROR')), duration_ms INTEGER CHECK(duration_ms IS NULL OR duration_ms >= 0), message TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS events_correlation ON events(correlation_id,sequence);
CREATE INDEX IF NOT EXISTS events_type ON events(event_type,sequence);
CREATE TABLE IF NOT EXISTS checks(id TEXT PRIMARY KEY, name TEXT NOT NULL, status TEXT NOT NULL, message TEXT NOT NULL);
PRAGMA user_version=2;`
	if _, err := tx.Exec(schema); err != nil {
		return err
	}
	if _, err := tx.Exec(measurementSchema); err != nil {
		return err
	}
	if _, err := tx.Exec(ledgerSchema); err != nil {
		return err
	}
	if _, err := tx.Exec("INSERT OR IGNORE INTO settings(key,value) VALUES('theme',?),('active_station',?)", defaultTheme, defaultStation); err != nil {
		return err
	}
	if _, err := tx.Exec("INSERT INTO sessions(session_id,started_at) VALUES(?,?)", c.sessionID, timestamp(c.startedAt)); err != nil {
		return err
	}
	if err := c.appendEvent(tx, c.sessionID, sourceCore, "session_started", statusOK, "Lokaler CORE gestartet.", nil); err != nil {
		return err
	}
	if err := c.recordCounters(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// Task: append; Input: transaction + event metadata; State: writes events; Effect: ordered immutable audit row/error; Dependencies: injected clock/ID; Verify: exact JSON/transaction tests.
func (c *core) appendEvent(tx *sql.Tx, correlation, source, eventType, status, message string, duration *int64) error {
	id, err := c.id()
	if err != nil {
		return err
	}
	event := Event{ID: id, Timestamp: timestamp(c.clock()), SessionID: c.sessionID, CorrelationID: correlation, Source: source, EventType: eventType, Status: status, DurationMS: duration, Message: message}
	_, err = tx.Exec("INSERT INTO events(id,timestamp,session_id,correlation_id,source,event_type,status,duration_ms,message) VALUES(?,?,?,?,?,?,?,?,?)", event.ID, event.Timestamp, event.SessionID, event.CorrelationID, event.Source, event.EventType, event.Status, event.DurationMS, event.Message)
	if err != nil {
		return err
	}
	return c.appendLedger(tx, "event", event.ID, event)
}

// Task: transact; Input: action callback; State: serialized SQLite transaction; Effect: commit or rollback; Dependencies: mutex/SQLite; Verify: race/rollback tests.
func (c *core) transact(action func(*sql.Tx) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return errors.New("CORE is closed")
	}
	tx, err := c.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := action(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// Task: confirm; Input: UI action + transaction callback; State: audit/store; Effect: atomic action snapshot/error; Dependencies: transact; Verify: facade integration tests.
func (c *core) confirm(eventType, message string, mutate func(*sql.Tx) error) (Snapshot, error) {
	var snapshot Snapshot
	err := c.transact(func(tx *sql.Tx) error {
		correlation, err := c.id()
		if err != nil {
			return err
		}
		if mutate != nil {
			if err := mutate(tx); err != nil {
				return err
			}
		}
		if err := c.appendEvent(tx, correlation, sourceDesktop, eventType, statusOK, message, nil); err != nil {
			return err
		}
		if err := c.recordCounters(tx); err != nil {
			return err
		}
		snapshot, err = c.snapshot(tx)
		return err
	})
	return snapshot, err
}

// Task: reject; Input: invalid action + safe message; State: audit; Effect: persist ERROR then return validation error; Dependencies: transact; Verify: invalid navigation/theme/query tests.
func (c *core) rejectAction(eventType, message string) error {
	err := c.transact(func(tx *sql.Tx) error {
		correlation, err := c.id()
		if err != nil {
			return err
		}
		if err := c.appendEvent(tx, correlation, sourceDesktop, eventType, statusError, message, nil); err != nil {
			return err
		}
		return c.recordCounters(tx)
	})
	if err != nil {
		return err
	}
	return userError{message}
}

// Task: inspect; Input: none; State: reads store/writes UI audit; Effect: consistent confirmed snapshot; Dependencies: core; Verify: snapshot tests.
func (a *App) Snapshot() (Snapshot, error) {
	return a.core.confirm("ui_snapshot", "CORE-Zustand angefordert.", nil)
}

// Task: navigate; Input: manifest station ID; State: settings/audit; Effect: confirmed active station; Dependencies: manifest/SQLite; Verify: all station navigation tests.
func (a *App) OpenStation(id string) (Snapshot, error) {
	if id != defaultStation {
		return Snapshot{}, a.core.rejectAction("ui_navigation", "Station ist PLATZHALTER und besitzt keine eigene Ansicht.")
	}
	return a.core.confirm("ui_navigation", "Station geöffnet: "+id, func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE settings SET value=? WHERE key='active_station'", id)
		return err
	})
}

// Task: recolor; Input: allowlisted theme ID; State: SQLite settings/audit; Effect: confirmed persistent theme; Dependencies: SQLite; Verify: four themes/reopen tests.
func (a *App) SetTheme(theme string) (Snapshot, error) {
	if !validTheme(theme) {
		return Snapshot{}, a.core.rejectAction("theme_changed", "Unbekannte Akzentfarbe abgewiesen.")
	}
	return a.core.confirm("theme_changed", "Akzentfarbe gespeichert: "+theme, func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE settings SET value=? WHERE key='theme'", theme)
		return err
	})
}

// Task: allowlist; Input: theme ID; State: none; Effect: boolean; Dependencies: none; Verify: theme table.
func validTheme(theme string) bool {
	return theme == "red" || theme == "green" || theme == "blue" || theme == "purple"
}

// Task: process; Input: SignalInput; State: transactional audit; Effect: deterministic result + confirmed snapshot or logged validation error; Dependencies: evaluateSignal; Verify: valid/error/correlation tests.
func (a *App) SubmitSignal(input SignalInput) (SignalReply, error) {
	c := a.core
	started := c.clock()
	result, validation := evaluateSignal(input.Text)
	var reply SignalReply
	err := c.transact(func(tx *sql.Tx) error {
		correlation, err := c.id()
		if err != nil {
			return err
		}
		if err := c.appendEvent(tx, correlation, sourceSignal, "signal_received", statusOK, "Signal empfangen; Inhalt wird nicht im Ereignislog gespeichert.", nil); err != nil {
			return err
		}
		if validation != nil {
			if err := c.appendEvent(tx, correlation, sourceCore, "signal_validation", statusError, validation.Error(), nil); err != nil {
				return err
			}
			return c.recordCounters(tx)
		}
		if err := c.appendEvent(tx, correlation, sourceCore, "signal_validation", statusOK, "Signal validiert.", nil); err != nil {
			return err
		}
		duration := c.clock().Sub(started).Milliseconds()
		if duration < 0 {
			duration = 0
		}
		message := fmt.Sprintf("Deterministisch verarbeitet: Klasse=%s; Wörter=%d; Zeichen=%d; SHA256=%s", result.Classification, result.WordCount, result.CharacterCount, result.Digest)
		if err := c.appendEvent(tx, correlation, sourceCore, "signal_processed", statusOK, message, &duration); err != nil {
			return err
		}
		if err := c.recordCounters(tx); err != nil {
			return err
		}
		reply.Signal = result
		reply.Snapshot, err = c.snapshot(tx)
		return err
	})
	if err != nil {
		return SignalReply{}, err
	}
	if validation != nil {
		return SignalReply{}, validation
	}
	return reply, nil
}

// Task: query; Input: bounded status/correlation filters; State: audit/read events; Effect: EventPage; Dependencies: SQL parameters; Verify: injection/filter/limit tests.
func (a *App) FindEvents(query EventQuery) (EventPage, error) {
	if query.Limit == 0 {
		query.Limit = maxEventLimit
	}
	if query.Limit < 1 || query.Limit > maxEventLimit {
		return EventPage{}, a.core.rejectAction("events_queried", "Ereignislimit muss zwischen 1 und 200 liegen.")
	}
	if query.Status != "" && query.Status != statusOK && query.Status != statusError {
		return EventPage{}, a.core.rejectAction("events_queried", "Ungültiger Ereignisstatus.")
	}
	if len(query.CorrelationID) > randomIDBytes*2 {
		return EventPage{}, a.core.rejectAction("events_queried", "Korrelations-ID ist zu lang.")
	}
	var page EventPage
	err := a.core.transact(func(tx *sql.Tx) error {
		correlation, err := a.core.id()
		if err != nil {
			return err
		}
		if err := a.core.appendEvent(tx, correlation, sourceDesktop, "events_queried", statusOK, "Persistierte Ereignisse gefiltert.", nil); err != nil {
			return err
		}
		if err := tx.QueryRow("SELECT COUNT(*) FROM events WHERE (?='' OR status=?) AND (?='' OR correlation_id=?)", query.Status, query.Status, query.CorrelationID, query.CorrelationID).Scan(&page.Total); err != nil {
			return err
		}
		if err := a.core.recordCounters(tx); err != nil {
			return err
		}
		page.Events, err = readEvents(tx, query)
		return err
	})
	return page, err
}

// Task: decode; Input: transaction + validated EventQuery; State: reads events; Effect: newest-first bounded exact events; Dependencies: SQLite; Verify: ordering/JSON tests.
func readEvents(tx *sql.Tx, query EventQuery) ([]Event, error) {
	rows, err := tx.Query("SELECT id,timestamp,session_id,correlation_id,source,event_type,status,duration_ms,message FROM events WHERE (?='' OR status=?) AND (?='' OR correlation_id=?) ORDER BY sequence DESC LIMIT ?", query.Status, query.Status, query.CorrelationID, query.CorrelationID, query.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := make([]Event, 0)
	for rows.Next() {
		var event Event
		var duration sql.NullInt64
		if err := rows.Scan(&event.ID, &event.Timestamp, &event.SessionID, &event.CorrelationID, &event.Source, &event.EventType, &event.Status, &duration, &event.Message); err != nil {
			return nil, err
		}
		if duration.Valid {
			value := duration.Int64
			event.DurationMS = &value
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

// Task: measure; Input: current transaction; State: reads actual store; Effect: coherent Snapshot; Dependencies: manifest/time/queries; Verify: integration metrics tests.
func (c *core) snapshot(tx *sql.Tx) (Snapshot, error) {
	now := c.clock().UTC()
	s := Snapshot{AppName: appName, Anchor: anchorName, Owner: ownerName, Version: appVersion, SessionID: c.sessionID, CoreStatus: statusOK, StartedAt: timestamp(c.startedAt), DataPath: c.dataPath, UptimeSeconds: int64(now.Sub(c.startedAt) / time.Second), Stations: c.stations}
	if s.UptimeSeconds < 0 {
		s.UptimeSeconds = 0
	}
	if err := tx.QueryRow("SELECT value FROM settings WHERE key='theme'").Scan(&s.Theme); err != nil {
		return s, err
	}
	if !validTheme(s.Theme) {
		return s, errors.New("stored theme violates contract")
	}
	if err := tx.QueryRow("SELECT value FROM settings WHERE key='active_station'").Scan(&s.ActiveStation); err != nil {
		return s, err
	}
	if err := tx.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&s.Metrics.AppStarts); err != nil {
		return s, err
	}
	if err := tx.QueryRow("SELECT COUNT(*), COALESCE(SUM(event_type='signal_processed' AND status='OK'),0), COALESCE(SUM(event_type='signal_validation' AND status='ERROR'),0) FROM events").Scan(&s.Metrics.EventsTotal, &s.Metrics.SignalsOK, &s.Metrics.SignalsError); err != nil {
		return s, err
	}
	var err error
	s.Events, err = readEvents(tx, EventQuery{Limit: maxEventLimit})
	if err != nil {
		return s, err
	}
	s.Sessions, err = c.readSessions(tx)
	if err != nil {
		return s, err
	}
	s.Checks, err = readChecks(tx)
	if err != nil {
		return s, err
	}
	s.Activity, err = readActivity(tx, now)
	if err != nil {
		return s, err
	}
	s.Boundaries = boundaries()
	s.Requirements = []Requirement{}
	if err := c.snapshotMeasurements(tx, &s); err != nil {
		return s, err
	}
	s.ChainHead, err = readHead(tx)
	if err != nil {
		return s, err
	}
	return s, nil
}

// Task: read; Input: transaction/current session; State: sessions; Effect: actual sessions, incomplete historic ends UNKNOWN; Dependencies: SQLite; Verify: close/reopen tests.
func (c *core) readSessions(tx *sql.Tx) ([]Session, error) {
	rows, err := tx.Query("SELECT session_id,started_at,ended_at FROM sessions ORDER BY rowid DESC LIMIT ?", maxSessionLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	sessions := make([]Session, 0)
	for rows.Next() {
		var session Session
		var ended sql.NullString
		if err := rows.Scan(&session.SessionID, &session.StartedAt, &ended); err != nil {
			return nil, err
		}
		session.Status = statusUnknown
		if session.SessionID == c.sessionID {
			session.Status = "ACTIVE"
		}
		if ended.Valid {
			value := ended.String
			session.EndedAt = &value
			session.Status = "CLOSED"
		}
		sessions = append(sessions, session)
	}
	return sessions, rows.Err()
}

// Task: initialize; Input: none; State: none; Effect: unexecuted check descriptors; Dependencies: none; Verify: UNKNOWN before run.
func defaultChecks() []Check {
	return []Check{{"sqlite", "SQLite quick_check", statusUnknown, "Noch nicht ausgeführt."}, {"events", "Ereignisvertrag", statusUnknown, "Noch nicht ausgeführt."}, {"determinism", "Determinismus", statusUnknown, "Noch nicht ausgeführt."}}
}

// Task: read; Input: transaction; State: checks; Effect: last confirmed check values/UNKNOWN; Dependencies: SQLite; Verify: before/after check tests.
func readChecks(tx *sql.Tx) ([]Check, error) {
	var detail string
	err := tx.QueryRow("SELECT detail FROM measurements WHERE metric='checks_result' ORDER BY sequence DESC LIMIT 1").Scan(&detail)
	if errors.Is(err, sql.ErrNoRows) {
		return defaultChecks(), nil
	}
	if err != nil {
		return nil, err
	}
	var checks []Check
	if err := json.Unmarshal([]byte(detail), &checks); err != nil {
		return nil, err
	}
	return checks, nil
}

// Task: check; Input: none; State: real database/check rows/audit; Effect: confirmed limited self-checks; Dependencies: SQLite/pure function; Verify: check integration; not an intrusion scanner.
func (a *App) RunChecks() (Snapshot, error) {
	return a.core.confirm("checks_completed", "CORE-Selbstprüfungen ausgeführt; kein Sicherheits- oder Repository-Scan.", func(tx *sql.Tx) error {
		checks := defaultChecks()
		var integrity string
		if err := tx.QueryRow("PRAGMA quick_check").Scan(&integrity); err != nil {
			return err
		}
		checks[0].Status = statusOK
		checks[0].Message = "SQLite meldet: " + integrity
		if integrity != "ok" {
			checks[0].Status = statusCritical
		}
		var invalid int
		if err := tx.QueryRow("SELECT COUNT(*) FROM events WHERE id='' OR timestamp='' OR session_id='' OR correlation_id='' OR source='' OR event_type='' OR message='' OR status NOT IN ('OK','ERROR') OR duration_ms<0").Scan(&invalid); err != nil {
			return err
		}
		checks[1].Status = statusOK
		checks[1].Message = fmt.Sprintf("%d Datensätze verletzen Pflichtfelder oder Statusregeln.", invalid)
		if invalid != 0 {
			checks[1].Status = statusCritical
		}
		first, firstErr := evaluateSignal("LYKOS   Software\nCORE")
		second, secondErr := evaluateSignal("LYKOS   Software\nCORE")
		checks[2].Status = statusOK
		checks[2].Message = "Identischer Prüfeingang liefert identisches Ergebnis; keine Modell- oder Shell-Ausführung."
		if firstErr != nil || secondErr != nil || first != second {
			checks[2].Status = statusCritical
			checks[2].Message = "Determinismus-Prüfung fehlgeschlagen."
		}
		passed := int64(0)
		for _, check := range checks {
			if check.Status == statusOK {
				passed++
			}
		}
		evidence, err := canonicalJSON(checks)
		if err != nil {
			return err
		}
		if err := a.core.appendMeasurement(tx, "checks_result", passed, "checks", "core-self-check", string(evidence)); err != nil {
			return err
		}
		if err := a.core.appendMeasurement(tx, "checks_passed", passed, "checks", "core-self-check", "Three explicitly executed limited CORE checks; not a security scan."); err != nil {
			return err
		}
		for _, check := range checks {
			if _, err := tx.Exec("INSERT INTO checks(id,name,status,message) VALUES(?,?,?,?) ON CONFLICT(id) DO UPDATE SET name=excluded.name,status=excluded.status,message=excluded.message", check.ID, check.Name, check.Status, check.Message); err != nil {
				return err
			}
		}
		return nil
	})
}

// Task: aggregate; Input: transaction + explicit now; State: reads signal events; Effect: exact rolling minute buckets; Dependencies: timestamp parsing; Verify: minute-boundary test.
func readActivity(tx *sql.Tx, now time.Time) ([]ActivityBucket, error) {
	last := now.UTC().Truncate(time.Minute)
	first := last.Add(-time.Duration(activityMinutes-1) * time.Minute)
	buckets := make([]ActivityBucket, activityMinutes)
	for i := range buckets {
		buckets[i].Timestamp = timestamp(first.Add(time.Duration(i) * time.Minute))
	}
	// julianday avoids lexical RFC3339 fractional-second ordering traps.
	rows, err := tx.Query("SELECT timestamp,event_type,status FROM events WHERE julianday(timestamp)>=julianday(?) AND event_type IN ('signal_received','signal_processed','signal_validation')", timestamp(first))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var stamp, kind, status string
		if err := rows.Scan(&stamp, &kind, &status); err != nil {
			return nil, err
		}
		at, err := time.Parse(time.RFC3339Nano, stamp)
		if err != nil {
			return nil, err
		}
		index := int(at.UTC().Truncate(time.Minute).Sub(first) / time.Minute)
		if index < 0 || index >= len(buckets) {
			continue
		}
		switch {
		case kind == "signal_received":
			buckets[index].Received++
		case kind == "signal_processed" && status == statusOK:
			buckets[index].Processed++
		case kind == "signal_validation" && status == statusError:
			buckets[index].Rejected++
		}
	}
	return buckets, rows.Err()
}

// Task: declare; Input: implemented capabilities; State: none; Effect: explicit trust-boundary inventory; Dependencies: architecture; Verify: boundary/PH parity tests.
func boundaries() []Boundary {
	return []Boundary{
		{"BR-01", "API", "WebView → Go · Cockpit-API", "LOKAL / EINGANG", "AKTIV", "Typisierte Eingaben; Allowlist; Grenzen; parametrisierte SQL-Queries; Ereignislog.", "Code im lokalen Renderer kann die freigegebene Brücke aufrufen; keine Authentisierung gegen denselben Windows-Benutzer.", ""},
		{"BR-02", "DATEI / SQL", "Go → SQLite und Datenverzeichnis", "LOKAL / LESEN + SCHREIBEN", "AKTIV", "AppData-Pfad; Append-only-Ereignisse/Messungen; Hash-Kette; Transaktionen; Blatt-Symlinks abgewiesen.", "Windows-ACLs werden geerbt; kein Schutz gegen kompromittiertes Benutzerkonto, Admin oder TOCTOU.", ""},
		{"BR-03", "RESSOURCEN", "Eingebettetes HTML / CSS / JavaScript", "LOKAL / ANZEIGE", "AKTIV", "Offline-Assets; CSP; keine externen URLs oder Shell-Ausführung.", "Wails benötigt Inline-Runtime-Skripte; CSP erlaubt unsafe-inline. WebView2-Laufzeit muss aktuell bleiben.", ""},
		{"PH-07", "SOCKET", "Socket-Erweiterungen", "GEPLANT", "NICHT AKTIV", "PH-07 · GEPLANT: nur nach separater Protokoll- und Berechtigungsfreigabe.", "Keine Listener und keine Socket-Sensoren durch diesen CORE implementiert. WebView2 kann eigene Laufzeitverbindungen besitzen.", "PH-07"},
		{"PH-08", "API / PROXY", "Externe APIs und Proxys", "GEPLANT", "NICHT AKTIV", "PH-08 · GEPLANT: Herkunft, Secrets, Ziel-Allowlist und Zustimmung definieren.", "Keine externen API-Aufrufe, kein Proxy und keine universelle Eindring-Erkennung implementiert.", "PH-08"},
	}
}

// Task: close; Input: current core; State: session/audit/database; Effect: idempotent orderly shutdown; Dependencies: mutex/SQLite; Verify: close/reopen/error tests.
func (c *core) close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	tx, err := c.db.Begin()
	if err != nil {
		_ = c.db.Close()
		return err
	}
	defer tx.Rollback()
	if err := c.appendEvent(tx, c.sessionID, sourceCore, "session_ended", statusOK, "Lokaler CORE geordnet beendet.", nil); err != nil {
		_ = tx.Rollback()
		_ = c.db.Close()
		return err
	}
	if _, err := tx.Exec("UPDATE sessions SET ended_at=? WHERE session_id=?", timestamp(c.clock()), c.sessionID); err != nil {
		_ = tx.Rollback()
		_ = c.db.Close()
		return err
	}
	if err := tx.Commit(); err != nil {
		_ = c.db.Close()
		return err
	}
	return c.db.Close()
}

// Task: constrain; Input: embedded resource handler; State: HTTP response only; Effect: CSP/nosniff/no external content; Dependencies: Wails internal asset interception; Verify: middleware test.
func secureAssets(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		response.Header().Set("Content-Security-Policy", contentPolicy)
		response.Header().Set("X-Content-Type-Options", "nosniff")
		response.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(response, request)
	})
}

// Task: sanitize; Input: binding error; State: logs technical details; Effect: safe German user error; Dependencies: errors/log; Verify: formatter test.
func formatError(err error) any {
	var validation userError
	if errors.As(err, &validation) {
		return validation.message
	}
	log.Printf("CORE action failed: %v", err)
	return "CORE-Aktion fehlgeschlagen. Technischen Befund prüfen; keine Bestätigung erhalten."
}

// Task: launch; Input: OS user config root; State: dedicated data directory/desktop; Effect: native Wails WebView2 window; Dependencies: installed WebView2 Runtime; Verify: mandatory Windows local smoke test.
func main() {
	root, err := os.UserConfigDir()
	if err != nil {
		log.Printf("Datenpfad nicht verfügbar: %v", err)
		return
	}
	c, err := openCore(filepath.Join(root, appName), time.Now, newID)
	if err != nil {
		log.Printf("LYKOS-CORE konnte nicht gestartet werden: %v", err)
		return
	}
	defer func() {
		if err := c.close(); err != nil {
			log.Printf("CORE shutdown failed: %v", err)
		}
	}()
	assets, err := fs.Sub(embeddedAssets, "frontend")
	if err != nil {
		log.Printf("Offline-Ressourcen fehlen: %v", err)
		return
	}
	app := &App{core: c}
	err = wails.Run(&options.App{
		Title: appName + " · Messen über Zeit", Width: windowWidth, Height: windowHeight, MinWidth: minWindowWidth, MinHeight: minWindowHeight,
		BackgroundColour: options.NewRGB(5, 5, 5),
		AssetServer:      &assetserver.Options{Assets: assets, Middleware: secureAssets},
		Bind:             []interface{}{app}, ErrorFormatter: formatError,
		EnableDefaultContextMenu: false, EnableFraudulentWebsiteDetection: false,
		Windows: &windows.Options{Theme: windows.Dark, WebviewUserDataPath: filepath.Join(root, appName, "webview2"), DisablePinchZoom: true,
			Messages: &windows.Messages{
				InstallationRequired: "Die separate WebView2-Laufzeit fehlt. Installation nur nach deiner Zustimmung; Microsoft Edge ist nicht erforderlich.",
				UpdateRequired:       "Die WebView2-Laufzeit muss aktualisiert werden.", MissingRequirements: "Laufzeit fehlt", Webview2NotInstalled: "WebView2-Laufzeit nicht installiert",
				Error: "LYKOS-Startfehler", FailedToInstall: "WebView2-Installation fehlgeschlagen.", DownloadPage: "WebView2-Laufzeit erforderlich. Downloadseite nur nach Bestätigung öffnen. Mindestversion: ",
				PressOKToInstall: "OK bestätigt die Laufzeitinstallation.", ContactAdmin: "Bitte die separate WebView2-Laufzeit installieren.", InvalidFixedWebview2: "Der angegebene WebView2-Laufzeitpfad ist ungültig.", WebView2ProcessCrash: "WebView2 wurde beendet. LYKOS bitte neu starten.",
			}},
		OnStartup: func(ctx context.Context) { app.ctx = ctx },
		OnShutdown: func(context.Context) {
			if err := c.close(); err != nil {
				log.Printf("CORE shutdown failed: %v", err)
			}
		},
	})
	if err != nil {
		log.Printf("Desktopfenster konnte nicht geöffnet werden: %v", err)
	}
}

// LYKOS-CJSON-1 is project canonical JSON, not an RFC8785/JCS claim.
// Ordered typed fields, UTF-8, integer numbers, no whitespace/newline, HTML escaping off.
const (
	chainGenesis    = "0000000000000000000000000000000000000000000000000000000000000000"
	canonicalFormat = "LYKOS-CJSON-1"
)

type ChainHead struct {
	Sequence int64  `json:"sequence"`
	Hash     string `json:"hash"`
}
type ChainReport struct {
	Intact      bool      `json:"intact"`
	Checked     int64     `json:"checked"`
	FirstBroken *int64    `json:"first_broken"`
	Reason      string    `json:"reason"`
	Head        ChainHead `json:"head"`
}
type HeadExport struct {
	Path     string `json:"path"`
	Sequence int64  `json:"sequence"`
	Hash     string `json:"hash"`
}
type ledgerEntry struct {
	Sequence int64           `json:"sequence"`
	Kind     string          `json:"kind"`
	Payload  json.RawMessage `json:"payload"`
}

const ledgerSchema = `
CREATE TABLE IF NOT EXISTS ledger(
 sequence INTEGER PRIMARY KEY, kind TEXT NOT NULL CHECK(kind IN ('event','measurement')),
 record_id TEXT NOT NULL, entry_json TEXT NOT NULL, prev_hash TEXT NOT NULL, hash TEXT NOT NULL,
 UNIQUE(kind,record_id));
CREATE TRIGGER IF NOT EXISTS events_no_update BEFORE UPDATE ON events BEGIN SELECT RAISE(ABORT,'append-only events'); END;
CREATE TRIGGER IF NOT EXISTS events_no_delete BEFORE DELETE ON events BEGIN SELECT RAISE(ABORT,'append-only events'); END;
CREATE TRIGGER IF NOT EXISTS measurements_no_update BEFORE UPDATE ON measurements BEGIN SELECT RAISE(ABORT,'append-only measurements'); END;
CREATE TRIGGER IF NOT EXISTS measurements_no_delete BEFORE DELETE ON measurements BEGIN SELECT RAISE(ABORT,'append-only measurements'); END;
CREATE TRIGGER IF NOT EXISTS ledger_no_update BEFORE UPDATE ON ledger BEGIN SELECT RAISE(ABORT,'append-only ledger'); END;
CREATE TRIGGER IF NOT EXISTS ledger_no_delete BEFORE DELETE ON ledger BEGIN SELECT RAISE(ABORT,'append-only ledger'); END;`

// Task: canonicalize; Input: typed event/measurement/envelope; State: none; Effect: stable UTF-8 bytes/error; Dependencies: encoding/json; Verify: golden Unicode/escaping vectors.
func canonicalJSON(value any) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buffer.Bytes(), []byte{'\n'}), nil
}

// Task: hash; Input: previous lowercase hexadecimal digest + canonical entry bytes; State: none; Effect: lowercase SHA256; Dependencies: crypto/sha256; Verify: independent golden test.
func chainHash(previous string, canonical []byte) string {
	digest := sha256.Sum256(append([]byte(previous), canonical...))
	return hex.EncodeToString(digest[:])
}

// Task: read; Input: SQLite transaction; State: ledger; Effect: actual head or explicit genesis; Dependencies: SQLite; Verify: empty/appended chain tests.
func readHead(tx *sql.Tx) (ChainHead, error) {
	head := ChainHead{Hash: chainGenesis}
	err := tx.QueryRow("SELECT sequence,hash FROM ledger ORDER BY sequence DESC LIMIT 1").Scan(&head.Sequence, &head.Hash)
	if errors.Is(err, sql.ErrNoRows) {
		return head, nil
	}
	return head, err
}

// Task: append; Input: transaction + typed immutable record; State: ledger; Effect: atomically append canonical chained record; Dependencies: canonicalJSON/SQLite; Verify: rollback/linkage tests.
func (c *core) appendLedger(tx *sql.Tx, kind, recordID string, payload any) error {
	if kind != "event" && kind != "measurement" {
		return errors.New("invalid ledger kind")
	}
	head, err := readHead(tx)
	if err != nil {
		return err
	}
	data, err := canonicalJSON(payload)
	if err != nil {
		return err
	}
	entry, err := canonicalJSON(ledgerEntry{head.Sequence + 1, kind, json.RawMessage(data)})
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO ledger(sequence,kind,record_id,entry_json,prev_hash,hash) VALUES(?,?,?,?,?,?)", head.Sequence+1, kind, recordID, string(entry), head.Hash, chainHash(head.Hash, entry))
	return err
}

// Task: reconstruct; Input: transaction + ledger reference; State: reads immutable source row; Effect: canonical typed payload; Dependencies: exact DTO field order; Verify: source-row manipulation tests.
func sourcePayload(tx *sql.Tx, kind, id string) ([]byte, error) {
	if kind == "event" {
		var value Event
		var duration sql.NullInt64
		err := tx.QueryRow("SELECT id,timestamp,session_id,correlation_id,source,event_type,status,duration_ms,message FROM events WHERE id=?", id).Scan(&value.ID, &value.Timestamp, &value.SessionID, &value.CorrelationID, &value.Source, &value.EventType, &value.Status, &duration, &value.Message)
		if err != nil {
			return nil, err
		}
		if duration.Valid {
			n := duration.Int64
			value.DurationMS = &n
		}
		return canonicalJSON(value)
	}
	if kind != "measurement" {
		return nil, errors.New("unknown ledger kind")
	}
	var value Measurement
	err := tx.QueryRow("SELECT id,timestamp,session_id,metric,value,unit,source,detail FROM measurements WHERE id=?", id).Scan(&value.ID, &value.Timestamp, &value.SessionID, &value.Metric, &value.Value, &value.Unit, &value.Source, &value.Detail)
	if err != nil {
		return nil, err
	}
	return canonicalJSON(value)
}

// Task: verify; Input: consistent read transaction; State: reads all ledger/source rows; Effect: intact or FIRST broken sequence; Dependencies: SHA256/canonical contract; Verify: tamper/reorder/delete/source-modification tests.
func verifyLedger(tx *sql.Tx) (ChainReport, error) {
	head, err := readHead(tx)
	if err != nil {
		return ChainReport{}, err
	}
	report := ChainReport{Intact: true, Head: head, Reason: "intakt · lokale Konsistenz; kein externer Wahrheits- oder Urheberschaftsnachweis"}
	rows, err := tx.Query("SELECT sequence,kind,record_id,entry_json,prev_hash,hash FROM ledger ORDER BY sequence")
	if err != nil {
		return report, err
	}
	defer rows.Close()
	previous := chainGenesis
	expected := int64(1)
	counts := map[string]int64{"event": 0, "measurement": 0}
	broken := func(sequence int64, reason string) (ChainReport, error) {
		report.Intact = false
		report.FirstBroken = &sequence
		report.Reason = reason
		return report, nil
	}
	for rows.Next() {
		var sequence int64
		var kind, recordID, raw, storedPrevious, storedHash string
		if err := rows.Scan(&sequence, &kind, &recordID, &raw, &storedPrevious, &storedHash); err != nil {
			return report, err
		}
		if sequence != expected {
			return broken(expected, "Sequenzlücke oder umsortierter Eintrag.")
		}
		if storedPrevious != previous {
			return broken(sequence, "Vorgänger-Hash stimmt nicht überein.")
		}
		var entry ledgerEntry
		decoder := json.NewDecoder(strings.NewReader(raw))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&entry); err != nil {
			return broken(sequence, "Ungültiger kanonischer JSON-Eintrag.")
		}
		if entry.Sequence != sequence || entry.Kind != kind {
			return broken(sequence, "Eintragskennung oder Sequenz manipuliert.")
		}
		payload, err := sourcePayload(tx, kind, recordID)
		if errors.Is(err, sql.ErrNoRows) {
			return broken(sequence, "Zugehöriger Ereignis- oder Messdatensatz fehlt.")
		}
		if err != nil {
			return report, err
		}
		expectedBytes, err := canonicalJSON(ledgerEntry{sequence, kind, json.RawMessage(payload)})
		if err != nil {
			return report, err
		}
		if !bytes.Equal(expectedBytes, []byte(raw)) {
			return broken(sequence, "Eintrag oder Quelldatensatz weicht vom kanonischen Inhalt ab.")
		}
		if chainHash(previous, expectedBytes) != storedHash {
			return broken(sequence, "SHA256-Ketten-Hash stimmt nicht überein.")
		}
		previous = storedHash
		expected++
		report.Checked++
		counts[kind]++
	}
	if err := rows.Err(); err != nil {
		return report, err
	}
	if err := rows.Close(); err != nil {
		return report, err
	}
	var events, measurements int64
	if err := tx.QueryRow("SELECT COUNT(*) FROM events").Scan(&events); err != nil {
		return report, err
	}
	if err := tx.QueryRow("SELECT COUNT(*) FROM measurements").Scan(&measurements); err != nil {
		return report, err
	}
	if events != counts["event"] || measurements != counts["measurement"] {
		return broken(expected, "Ereignis oder Messung liegt außerhalb der Hash-Kette.")
	}
	return report, nil
}

// Task: check; Input: explicit user action; State: ledger read + append result event; Effect: report of checked PREFIX; Dependencies: verifyLedger; Verify: UI/integration tamper tests.
func (a *App) VerifyChain() (ChainReport, error) {
	var report ChainReport
	err := a.core.transact(func(tx *sql.Tx) error {
		var err error
		report, err = verifyLedger(tx)
		if err != nil {
			return err
		}
		status := statusOK
		if !report.Intact {
			status = statusError
		}
		correlation, err := a.core.id()
		if err != nil {
			return err
		}
		if err := a.core.appendEvent(tx, correlation, sourceCore, "chain_verified", status, report.Reason, nil); err != nil {
			return err
		}
		return a.core.recordCounters(tx)
	})
	return report, err
}

// Task: export; Input: explicit user action; State: ledger + NEW exclusive text file; Effect: externally anchorable verified head; Dependencies: O_EXCL/verifyLedger; Verify: contents/no-overwrite/export-on-broken refusal tests.
func (a *App) ExportHead() (HeadExport, error) {
	var result HeadExport
	err := a.core.transact(func(tx *sql.Tx) error {
		report, err := verifyLedger(tx)
		if err != nil {
			return err
		}
		if !report.Intact {
			return userError{"Kopf-Export verweigert: Die lokale Kette ist gebrochen. Zuerst Befund sichern."}
		}
		correlation, err := a.core.id()
		if err != nil {
			return err
		}
		if err := a.core.appendEvent(tx, correlation, sourceCore, "head_export_prepared", statusOK, "Verifizierter Kopf-Hash für externen Text-Export vorbereitet; kein automatischer Git-Zugriff.", nil); err != nil {
			return err
		}
		if err := a.core.recordCounters(tx); err != nil {
			return err
		}
		head, err := readHead(tx)
		if err != nil {
			return err
		}
		result.Sequence = head.Sequence
		result.Hash = head.Hash
		return nil
	})
	if err != nil {
		return HeadExport{}, err
	}
	directory := filepath.Join(filepath.Dir(a.core.dataPath), "exports")
	if err := os.MkdirAll(directory, 0700); err != nil {
		return HeadExport{}, err
	}
	if err := rejectSymlink(directory); err != nil {
		return HeadExport{}, err
	}
	id, err := newID()
	if err != nil {
		return HeadExport{}, err
	}
	result.Path = filepath.Join(directory, appName+"-head-"+id+".txt")
	body := fmt.Sprintf("LYKOS-OS HEAD ANCHOR v1\ncanonical_format=%s\nsequence=%d\nhash=%s\nexported_at=%s\nScope: locally consistent prefix; no signature, trusted timestamp, or truth proof. Anchor this file independently outside this database.\n", canonicalFormat, result.Sequence, result.Hash, timestamp(a.core.clock()))
	file, err := os.OpenFile(result.Path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return HeadExport{}, err
	}
	_, writeErr := file.WriteString(body)
	syncErr := file.Sync()
	closeErr := file.Close()
	if err := errors.Join(writeErr, syncErr, closeErr); err != nil {
		return HeadExport{}, err
	}
	return result, nil
}

// Integration: add standard-library imports "io" and "sort"; all other imports already exist in Main.go.
// Integration: execute measurementSchema in initialize before recording the initial counters.
// Integration: add Snapshot fields History []Measurement `json:"history"`, Targets []Target `json:"targets"`, CodeChanges []CodeChange `json:"code_changes"`.
// Integration: parent supplies appendLedger(tx, "measurement", id, value), ledger schema, and UPDATE/DELETE guards.
// Integration: call recordCounters after the action's final event in initialize, confirm, valid/invalid SubmitSignal, rejectAction, and other audited actions, before snapshot/commit.
// Integration: call recordChecks(tx, checks) only after the real RunChecks loop; call snapshotMeasurements(tx, &s) at the end of snapshot.
// Integration: do not record in appendEvent itself: multi-event actions must sample their final state once.
// Display bounds: latest 1000 points PER named metric, 200 code changes; persisted history is never pruned.
// Maturity is only the integer percentage of configured target criteria currently passing, not intelligence or weighted progress.
// No maturity measurement exists without targets; unmeasured criteria remain OPEN and contribute no passing credit.
// Scan boundary: explicit local read-only request; no watcher, network, execution, source writes, or stored file contents.
// Portable Lstat/Stat checks detect ordinary symlink/replacement races, not hostile concurrent OS namespace changes or Windows reparse-point attacks.
// WalkDir enumeration and filesystem latency remain OS boundaries; this is not an atomic filesystem snapshot or security scanner.

const (
	measurementHistoryLimit = 1000
	measurementChangeLimit  = 200
	measurementTargetLimit  = int64(1_000_000_000_000)
	measurementScanFiles    = 2000
	measurementScanEntries  = 10000
	measurementScanBytes    = int64(32 << 20)
	measurementFileBytes    = int64(2 << 20)
)

const measurementSchema = `
CREATE TABLE IF NOT EXISTS measurements(
 sequence INTEGER PRIMARY KEY AUTOINCREMENT,
 id TEXT NOT NULL UNIQUE,
 timestamp TEXT NOT NULL,
 session_id TEXT NOT NULL REFERENCES sessions(session_id),
 metric TEXT NOT NULL,
 value INTEGER NOT NULL,
 unit TEXT NOT NULL,
 source TEXT NOT NULL,
 detail TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS measurements_metric_sequence ON measurements(metric,sequence);
CREATE INDEX IF NOT EXISTS measurements_metric_source_sequence ON measurements(metric,source,sequence);
CREATE INDEX IF NOT EXISTS measurements_session_sequence ON measurements(session_id,sequence);
`

type Measurement struct {
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"`
	SessionID string `json:"session_id"`
	Metric    string `json:"metric"`
	Value     int64  `json:"value"`
	Unit      string `json:"unit"`
	Source    string `json:"source"`
	Detail    string `json:"detail"`
}

type TargetInput struct {
	Metric   string `json:"metric"`
	Target   int64  `json:"target"`
	Operator string `json:"operator"`
}

type Target struct {
	Metric     string  `json:"metric"`
	Target     int64   `json:"target"`
	Operator   string  `json:"operator"`
	Actual     *int64  `json:"actual"`
	Status     string  `json:"status"`
	MeasuredAt *string `json:"measured_at"`
}

type CodeInput struct {
	Root string `json:"root"`
}

type CodeChange struct {
	Root       string `json:"root"`
	Path       string `json:"path"`
	Change     string `json:"change"`
	BeforeHash string `json:"before_hash"`
	AfterHash  string `json:"after_hash"`
	Timestamp  string `json:"timestamp"`
}

type measurementFile struct {
	Path string `json:"path"`
	Hash string `json:"hash"`
	Size int64  `json:"size"`
}

type sequencedMeasurement struct {
	Sequence int64
	Point    Measurement
}

// Task: append; Input: transaction/measurement fields; State: measurements and ledger; Effect: atomic ordered row and chained payload; Dependencies: injected ID/clock and appendLedger; Verify: rollback and exact field-order tests.
func (c *core) appendMeasurement(tx *sql.Tx, metric string, value int64, unit, source, detail string) error {
	id, err := c.id()
	if err != nil {
		return err
	}
	point := Measurement{ID: id, Timestamp: timestamp(c.clock()), SessionID: c.sessionID, Metric: metric, Value: value, Unit: unit, Source: source, Detail: detail}
	if _, err := tx.Exec("INSERT INTO measurements(id,timestamp,session_id,metric,value,unit,source,detail) VALUES(?,?,?,?,?,?,?,?)", point.ID, point.Timestamp, point.SessionID, point.Metric, point.Value, point.Unit, point.Source, point.Detail); err != nil {
		return err
	}
	return c.appendLedger(tx, "measurement", point.ID, point)
}

// Task: allowlist; Input: proposed target metric; State: none; Effect: explicit measurable criterion boolean; Dependencies: none; Verify: reject maturity and unknown names.
func measurementTargetMetric(metric string) bool {
	switch metric {
	case "app_starts", "signals_in", "signals_ok", "signals_error", "errors", "checks_passed", "files_scanned", "code_changes":
		return true
	default:
		return false
	}
}

// Task: configure; Input: typed target; State: append-only target revision/audit; Effect: confirmed Soll without fabricated Ist; Dependencies: confirm/rejectAction; Verify: operator, bounds, OPEN/PASS/FAIL, revision tests.
func (a *App) SetTarget(input TargetInput) (Snapshot, error) {
	if !measurementTargetMetric(input.Metric) || (input.Operator != "gte" && input.Operator != "lte") || input.Target < 0 || input.Target > measurementTargetLimit {
		return Snapshot{}, a.core.rejectAction("target_rejected", "Sollwert abgewiesen: erlaubte Messgröße, Vergleich gte/lte und Ganzzahl von 0 bis 1000000000000 erforderlich.")
	}
	return a.core.confirm("target_set", "Messbarer Sollwert gespeichert: "+input.Metric+" ("+input.Operator+").", func(tx *sql.Tx) error {
		return a.core.appendMeasurement(tx, "target."+input.Metric, input.Target, "threshold", "application", input.Operator)
	})
}

// Task: sample; Input: completed core action transaction; State: real session/event counters; Effect: explicit counter samples and optional target maturity; Dependencies: SQLite and appendMeasurement; Verify: repeated equal values, invalid signals, all ERROR events, no fabricated checks/scan tests.
func (c *core) recordCounters(tx *sql.Tx) error {
	var starts, received, processed, rejected, failures int64
	if err := tx.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&starts); err != nil {
		return err
	}
	if err := tx.QueryRow(`SELECT
 COALESCE(SUM(event_type='signal_received'),0),
 COALESCE(SUM(event_type='signal_processed' AND status='OK'),0),
 COALESCE(SUM(event_type='signal_validation' AND status='ERROR'),0),
 COALESCE(SUM(status='ERROR'),0) FROM events`).Scan(&received, &processed, &rejected, &failures); err != nil {
		return err
	}
	for _, item := range []struct {
		metric string
		value  int64
	}{{"app_starts", starts}, {"signals_in", received}, {"signals_ok", processed}, {"signals_error", rejected}, {"errors", failures}} {
		if err := c.appendMeasurement(tx, item.metric, item.value, "count", "sqlite", ""); err != nil {
			return err
		}
	}
	targets, err := readMeasurementTargets(tx)
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return nil
	}
	var passed int64
	for _, target := range targets {
		if target.Status == "PASS" {
			passed++
		}
		if target.Actual == nil {
			continue
		}
		gap := target.Target - *target.Actual
		if target.Operator == "lte" {
			gap = *target.Actual - target.Target
		}
		detail, err := json.Marshal(struct {
			Operator   string `json:"operator"`
			MeasuredAt string `json:"measured_at"`
			Target     int64  `json:"target"`
			Actual     int64  `json:"actual"`
		}{target.Operator, *target.MeasuredAt, target.Target, *target.Actual})
		if err != nil {
			return err
		}
		if err := c.appendMeasurement(tx, "goal_target."+target.Metric, target.Target, "threshold", "application", string(detail)); err != nil {
			return err
		}
		if err := c.appendMeasurement(tx, "goal_gap."+target.Metric, gap, "delta", "application", string(detail)); err != nil {
			return err
		}
	}
	return c.appendMeasurement(tx, "maturity", passed*100/int64(len(targets)), "percent", "application", "Configured target criteria passing; unmeasured criteria are not passing.")
}

// Task: sample; Input: checks from a just-executed RunChecks; State: append-only measurements; Effect: count of actual OK checks, never a pre-run zero; Dependencies: appendMeasurement; Verify: no pre-run point and exact OK count.
func (c *core) recordChecks(tx *sql.Tx, checks []Check) error {
	var passed int64
	for _, check := range checks {
		if check.Status == statusOK {
			passed++
		}
	}
	return c.appendMeasurement(tx, "checks_passed", passed, "count", "application", "OK results from the completed RunChecks execution.")
}

// Task: evaluate; Input: current transaction; State: reads latest target revision and actual per metric; Effect: only configured targets with nullable actual/time and explicit comparison; Dependencies: SQLite; Verify: missing actual OPEN, gte/lte equality, zero and revision order.
func readMeasurementTargets(tx *sql.Tx) ([]Target, error) {
	rows, err := tx.Query(`SELECT m.metric,m.value,m.detail FROM measurements m
 JOIN (SELECT metric,MAX(sequence) AS latest FROM measurements WHERE metric LIKE 'target.%' GROUP BY metric) last
 ON m.sequence=last.latest ORDER BY m.metric`)
	if err != nil {
		return nil, err
	}
	targets := make([]Target, 0)
	for rows.Next() {
		var name, operator string
		var value int64
		if err := rows.Scan(&name, &value, &operator); err != nil {
			rows.Close()
			return nil, err
		}
		metric := strings.TrimPrefix(name, "target.")
		if !measurementTargetMetric(metric) || (operator != "gte" && operator != "lte") || value < 0 || value > measurementTargetLimit {
			rows.Close()
			return nil, errors.New("stored target violates measurement contract")
		}
		targets = append(targets, Target{Metric: metric, Target: value, Operator: operator, Status: "OPEN"})
	}
	rowErr := rows.Err()
	closeErr := rows.Close()
	if rowErr != nil {
		return nil, rowErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	for i := range targets {
		var actual int64
		var measuredAt string
		err := tx.QueryRow("SELECT value,timestamp FROM measurements WHERE metric=? ORDER BY sequence DESC LIMIT 1", targets[i].Metric).Scan(&actual, &measuredAt)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		targets[i].Actual = &actual
		targets[i].MeasuredAt = &measuredAt
		targets[i].Status = "FAIL"
		if (targets[i].Operator == "gte" && actual >= targets[i].Target) || (targets[i].Operator == "lte" && actual <= targets[i].Target) {
			targets[i].Status = "PASS"
		}
	}
	return targets, nil
}

// Task: display; Input: transaction/snapshot; State: reads persisted samples; Effect: chronological per-metric bounded history and last code-change window; Dependencies: SQLite/sort/JSON; Verify: per-metric 1000 limit, sequence ordering, empty arrays and timestamp restoration.
func (c *core) snapshotMeasurements(tx *sql.Tx, snapshot *Snapshot) error {
	history := make([]sequencedMeasurement, 0)
	metrics := []string{"app_starts", "signals_in", "signals_ok", "signals_error", "errors", "checks_passed", "files_scanned", "code_changes", "maturity"}
	for _, metric := range []string{"app_starts", "signals_in", "signals_ok", "signals_error", "errors", "checks_passed", "files_scanned", "code_changes"} {
		metrics = append(metrics, "target."+metric, "goal_target."+metric, "goal_gap."+metric)
	}
	for _, metric := range metrics {
		rows, err := tx.Query("SELECT sequence,id,timestamp,session_id,metric,value,unit,source,detail FROM measurements WHERE metric=? ORDER BY sequence DESC LIMIT ?", metric, measurementHistoryLimit)
		if err != nil {
			return err
		}
		for rows.Next() {
			var item sequencedMeasurement
			m := &item.Point
			if err := rows.Scan(&item.Sequence, &m.ID, &m.Timestamp, &m.SessionID, &m.Metric, &m.Value, &m.Unit, &m.Source, &m.Detail); err != nil {
				rows.Close()
				return err
			}
			history = append(history, item)
		}
		rowErr := rows.Err()
		closeErr := rows.Close()
		if rowErr != nil {
			return rowErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	sort.Slice(history, func(i, j int) bool { return history[i].Sequence < history[j].Sequence })
	snapshot.History = make([]Measurement, 0, len(history))
	for _, item := range history {
		snapshot.History = append(snapshot.History, item.Point)
	}
	var err error
	snapshot.Targets, err = readMeasurementTargets(tx)
	if err != nil {
		return err
	}
	rows, err := tx.Query(`SELECT timestamp,detail FROM
 (SELECT sequence,timestamp,detail FROM measurements WHERE metric='code_change' ORDER BY sequence DESC LIMIT ?)
 ORDER BY sequence ASC`, measurementChangeLimit)
	if err != nil {
		return err
	}
	defer rows.Close()
	snapshot.CodeChanges = make([]CodeChange, 0)
	for rows.Next() {
		var stamp, detail string
		if err := rows.Scan(&stamp, &detail); err != nil {
			return err
		}
		var change CodeChange
		if err := json.Unmarshal([]byte(detail), &change); err != nil {
			return err
		}
		change.Timestamp = stamp
		snapshot.CodeChanges = append(snapshot.CodeChanges, change)
	}
	return rows.Err()
}

// Task: contain; Input: absolute base/candidate paths; State: none; Effect: directory containment boolean; Dependencies: filepath; Verify: equal path, sibling prefix, descendant and parent cases.
func measurementPathWithin(base, candidate string) bool {
	relative, err := filepath.Rel(base, candidate)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) && !filepath.IsAbs(relative)
}

// Task: reject; Input: absolute path; State: reads every ancestor with Lstat; Effect: reject root or ancestor symlinks; Dependencies: OS filesystem; Verify: leaf/ancestor symlink tests; hostile namespace changes remain OS boundary.
func measurementNoSymlinks(path string) error {
	for current := filepath.Clean(path); ; current = filepath.Dir(current) {
		info, err := os.Lstat(current)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return errors.New("scan symlink refused")
		}
		if filepath.Dir(current) == current {
			return nil
		}
	}
}

// Task: allowlist; Input: filename; State: none; Effect: eligible source/config/document file boolean; Dependencies: filepath/strings; Verify: extensions, go.mod/go.sum, database/WAL exclusions.
func measurementSourceFile(name string) bool {
	name = strings.ToLower(name)
	if strings.HasSuffix(name, ".db") || strings.HasSuffix(name, ".sqlite") || strings.HasSuffix(name, ".sqlite3") || strings.HasSuffix(name, "-wal") || strings.HasSuffix(name, "-shm") || strings.Contains(name, ".sqlite.") {
		return false
	}
	if name == "go.mod" || name == "go.sum" {
		return true
	}
	switch filepath.Ext(name) {
	case ".go", ".c", ".h", ".html", ".css", ".js", ".json", ".md", ".ps1", ".txt":
		return true
	default:
		return false
	}
}

// Task: hash; Input: regular-file path; State: reads bounded raw bytes only; Effect: SHA256/size or rejection on size/mtime/identity changes; Dependencies: io/os/SHA256; Verify: exact bytes including CRLF, oversized files and replacement tests.
func measurementHashFile(path string) (string, int64, error) {
	before, err := os.Lstat(path)
	if err != nil {
		return "", 0, err
	}
	if !before.Mode().IsRegular() || before.Size() > measurementFileBytes {
		return "", 0, errors.New("scan file type or size refused")
	}
	file, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return "", 0, err
	}
	if !opened.Mode().IsRegular() || !os.SameFile(before, opened) || opened.Size() != before.Size() || !opened.ModTime().Equal(before.ModTime()) {
		return "", 0, errors.New("scan file changed before reading")
	}
	hash := sha256.New()
	count, err := io.Copy(hash, io.LimitReader(file, measurementFileBytes+1))
	if err != nil {
		return "", 0, err
	}
	after, err := file.Stat()
	if err != nil {
		return "", 0, err
	}
	leaf, err := os.Lstat(path)
	if err != nil {
		return "", 0, err
	}
	if count > measurementFileBytes || count != opened.Size() || !os.SameFile(opened, after) || !os.SameFile(after, leaf) || !leaf.Mode().IsRegular() || after.Size() != opened.Size() || leaf.Size() != after.Size() || !after.ModTime().Equal(opened.ModTime()) || !leaf.ModTime().Equal(after.ModTime()) {
		return "", 0, errors.New("scan file changed while reading")
	}
	if err := file.Close(); err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(hash.Sum(nil)), count, nil
}

// Task: scan; Input: explicit absolute root and private database path; State: bounded read-only filesystem walk; Effect: sorted manifest without source contents or partial persistence; Dependencies: WalkDir/bounded hashing; Verify: skipped dirs, symlinks, resource limits and data-root overlap.
func measurementReadCode(root, databasePath string) (string, []measurementFile, error) {
	if root == "" || !filepath.IsAbs(root) {
		return "", nil, errors.New("scan root must be absolute")
	}
	root = filepath.Clean(root)
	if err := measurementNoSymlinks(root); err != nil {
		return "", nil, err
	}
	canonical, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", nil, err
	}
	root = filepath.Clean(canonical)
	dataDirectory, err := filepath.Abs(filepath.Dir(databasePath))
	if err != nil {
		return "", nil, err
	}
	dataDirectory, err = filepath.EvalSymlinks(dataDirectory)
	if err != nil {
		return "", nil, err
	}
	if measurementPathWithin(root, dataDirectory) || measurementPathWithin(dataDirectory, root) {
		return "", nil, errors.New("scan root overlaps private application data")
	}
	initial, err := os.Lstat(root)
	if err != nil {
		return "", nil, err
	}
	if !initial.IsDir() || initial.Mode()&os.ModeSymlink != 0 {
		return "", nil, errors.New("scan root must be a real directory")
	}
	manifest := make([]measurementFile, 0)
	var total int64
	entries := 0
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		entries++
		if entries > measurementScanEntries {
			return errors.New("scan entry limit exceeded")
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return errors.New("scan symlink entry refused")
		}
		if entry.IsDir() {
			if path != root {
				switch strings.ToLower(entry.Name()) {
				case ".git", "node_modules", "build", "dist", ".idea", ".vscode", "data":
					return filepath.SkipDir
				}
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return errors.New("scan special file refused")
		}
		if !measurementSourceFile(entry.Name()) {
			return nil
		}
		if len(manifest) >= measurementScanFiles {
			return errors.New("scan file limit exceeded")
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Size() > measurementFileBytes || info.Size() > measurementScanBytes-total {
			return errors.New("scan byte limit exceeded")
		}
		digest, count, err := measurementHashFile(path)
		if err != nil {
			return err
		}
		total += count
		if total > measurementScanBytes {
			return errors.New("scan byte limit exceeded")
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		manifest = append(manifest, measurementFile{Path: filepath.ToSlash(relative), Hash: digest, Size: count})
		return nil
	})
	if err != nil {
		return "", nil, err
	}
	if err := measurementNoSymlinks(root); err != nil {
		return "", nil, err
	}
	final, err := os.Lstat(root)
	if err != nil {
		return "", nil, err
	}
	if !final.IsDir() || !os.SameFile(initial, final) || !initial.ModTime().Equal(final.ModTime()) {
		return "", nil, errors.New("scan root changed during traversal")
	}
	sort.Slice(manifest, func(i, j int) bool { return manifest[i].Path < manifest[j].Path })
	return root, manifest, nil
}

// Task: append; Input: one file change; State: measurement/ledger; Effect: value zero for BASELINE and one for real change with audit timestamp restored on display; Dependencies: JSON/appendMeasurement; Verify: baseline excluded from global cumulative count.
func (c *core) appendCodeChange(tx *sql.Tx, change CodeChange) error {
	change.Timestamp = ""
	detail, err := json.Marshal(change)
	if err != nil {
		return err
	}
	value := int64(1)
	if change.Change == "BASELINE" {
		value = 0
	}
	return c.appendMeasurement(tx, "code_change", value, "change", "code-scan", string(detail))
}

// Task: compare; Input: complete manifest and canonical root; State: prior same-root manifest and chained changes; Effect: atomic baseline/diff, manifest, scanned count and global cumulative real changes; Dependencies: SQLite/JSON/sort; Verify: baseline, unchanged, added/changed/deleted, multiple roots, rollback and reopen.
func (c *core) recordCodeManifest(tx *sql.Tx, root string, current []measurementFile) error {
	var previousJSON string
	err := tx.QueryRow("SELECT detail FROM measurements WHERE metric='scan_manifest' AND source=? ORDER BY sequence DESC LIMIT 1", root).Scan(&previousJSON)
	baseline := errors.Is(err, sql.ErrNoRows)
	if err != nil && !baseline {
		return err
	}
	previous := make([]measurementFile, 0)
	if !baseline {
		if err := json.Unmarshal([]byte(previousJSON), &previous); err != nil {
			return err
		}
	}
	before := make(map[string]measurementFile, len(previous))
	after := make(map[string]measurementFile, len(current))
	paths := make([]string, 0, len(previous)+len(current))
	for _, item := range previous {
		before[item.Path] = item
		paths = append(paths, item.Path)
	}
	for _, item := range current {
		after[item.Path] = item
		if _, found := before[item.Path]; !found {
			paths = append(paths, item.Path)
		}
	}
	sort.Strings(paths)
	for _, path := range paths {
		old, hadOld := before[path]
		now, hasNow := after[path]
		change := CodeChange{Root: root, Path: path, BeforeHash: old.Hash, AfterHash: now.Hash}
		switch {
		case baseline:
			change.Change = "BASELINE"
		case !hadOld && hasNow:
			change.Change = "ADDED"
		case hadOld && !hasNow:
			change.Change = "DELETED"
		case old.Hash != now.Hash:
			change.Change = "CHANGED"
		default:
			continue
		}
		if err := c.appendCodeChange(tx, change); err != nil {
			return err
		}
	}
	manifestJSON, err := json.Marshal(current)
	if err != nil {
		return err
	}
	if err := c.appendMeasurement(tx, "scan_manifest", int64(len(current)), "files", root, string(manifestJSON)); err != nil {
		return err
	}
	if err := c.appendMeasurement(tx, "files_scanned", int64(len(current)), "files", root, "Last completed explicit scan; raw-byte SHA256; no file contents stored."); err != nil {
		return err
	}
	var cumulative int64
	if err := tx.QueryRow("SELECT COALESCE(SUM(value),0) FROM measurements WHERE metric='code_change'").Scan(&cumulative); err != nil {
		return err
	}
	return c.appendMeasurement(tx, "code_changes", cumulative, "count", "code-scan", "Global cumulative ADDED/CHANGED/DELETED records across opted-in roots; BASELINE excluded.")
}

// Task: opt-in scan; Input: explicit absolute local root; State: filesystem read outside lock, then one confirmed transaction; Effect: complete chained baseline/diff or safe rejection without partial baseline; Dependencies: bounded scanner/confirm/rejectAction; Verify: no automatic scan, safe failures, unchanged files and atomic rollback.
func (a *App) MeasureCode(input CodeInput) (Snapshot, error) {
	root, manifest, err := measurementReadCode(input.Root, a.core.dataPath)
	if err != nil {
		log.Printf("Code scan refused; no scan measurements persisted (%T).", err)
		return Snapshot{}, a.core.rejectAction("code_scan_rejected", "Code-Messung abgewiesen: absoluten Projektordner, Dateigrenzen und symbolische Verknüpfungen prüfen; App-Daten sind ausgeschlossen. Keine Teil-Baseline gespeichert.")
	}
	return a.core.confirm("code_scan_completed", "Freigegebene Code-Messung abgeschlossen; nur relative Pfade, Größen und SHA256-Hashes gespeichert.", func(tx *sql.Tx) error {
		return a.core.recordCodeManifest(tx, root, manifest)
	})
}

