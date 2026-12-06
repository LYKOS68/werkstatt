// LYKOS-OS · CORE "HAWKING" · package main
//
// Build chain rule: everything lives in this file until a block has a proven,
// separately encapsulable responsibility. Sections are numbered and ordered
// chronologically (see produktionsplan.md, chain C-01..C-10):
//
//	01 Identity · 02 Runtime · 03 Events · 04 Persistence · 05 CORE
//	06 Audit (goals + evidence) · 07 Metrics · 08 SOLL-IST · 09 Interfaces (REST/SSE)
//	10 Instance + Window
//
// Coding rules: guard clauses, no nested pyramids, named constants, pure
// functions where possible (same input -> same output), no hidden globals.
package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

// ============================================================================
// 01 IDENTITY
// ============================================================================

const (
	SystemName     = "LYKOS-OS"
	CoreName       = "HAWKING"
	UserName       = "Roman"
	AnchorName     = "LYKOS"
	AppVersion     = "0.1.0-mvp"
	SchemaVersion  = 1
	GoalSetVersion = 1
)

// ============================================================================
// 02 RUNTIME
// ============================================================================

const (
	dataDirEnv         = "LYKOS_DATA_DIR"
	dataDirName        = "lykos-data"
	dbFileName         = "lykos.db"
	instanceFileName   = "instance.json"
	fatalLogFileName   = "lykos-fatal.log"
	browserProfileDir  = "window-profile"
	sessionCookie      = "lykos_session"
	launchPath         = "/launch"
	launchKeyParam     = "k"
	maxBodyBytes       = 16 << 10
	maxSignalRunes     = 2000
	maxDetailRunes     = 240
	minEvidenceRunes   = 10
	defaultEventLimit  = 200
	maxEventLimit      = 1000
	tokenBytes         = 32
	idBytes            = 8
	percentileP95      = 0.95
	msPerSecond        = 1000.0
	nsPerMs            = 1e6
	hoursPerDay        = 24
	sseHeartbeat       = 25 * time.Second
	shutdownGrace      = 3 * time.Second
	healthProbeTimeout = 800 * time.Millisecond
	dbBusyTimeoutMs    = 5000
	dirPerm            = 0o700
	filePerm           = 0o600
)

// Clock and IDGen are injected so CORE stays deterministic under test.
type Clock func() time.Time
type IDGen func() string

func randomHex(n int) string {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		panic("crypto/rand unavailable: " + err.Error()) // unrecoverable platform fault
	}
	return hex.EncodeToString(buf)
}

func newRandomID() string { return randomHex(idBytes) }

// resolveDataDir: flag > env > <exe dir>/lykos-data. Never the CWD.
func resolveDataDir(flagValue, envValue, exePath string) string {
	if flagValue != "" {
		return filepath.Clean(flagValue)
	}
	if envValue != "" {
		return filepath.Clean(envValue)
	}
	return filepath.Join(filepath.Dir(exePath), dataDirName)
}

// ============================================================================
// 03 EVENTS — one contract, one write path (Core.record)
// ============================================================================

type Status string

const (
	StatusOK       Status = "OK"
	StatusWarning  Status = "WARNING"
	StatusCritical Status = "CRITICAL"
	StatusUnknown  Status = "UNKNOWN"
)

func (s Status) Valid() bool {
	return s == StatusOK || s == StatusWarning || s == StatusCritical || s == StatusUnknown
}

const (
	UnitApp       = "APP"
	UnitInput     = "INPUT"
	UnitValidator = "VALIDATOR"
	UnitProcessor = "PROCESSOR"
	UnitGoals     = "SOLL-IST"
	UnitSettings  = "SETTINGS"
)

const (
	EvAppStart        = "app.start"
	EvAppStop         = "app.stop"
	EvSignalReceived  = "signal.received"
	EvSignalValidated = "signal.validated"
	EvSignalRejected  = "signal.rejected"
	EvSignalProcessed = "signal.processed"
	EvSignalCompleted = "signal.completed" // terminal: exactly one per operation
	EvSignalFailed    = "signal.failed"    // terminal: exactly one per operation
	EvGoalTransition  = "goal.transition"
	EvThemeChanged    = "settings.theme"
)

type Event struct {
	ID            int64    `json:"id"`
	TimeMs        int64    `json:"tsMs"`
	SessionID     string   `json:"sessionId"`
	CorrelationID string   `json:"correlationId"`
	Unit          string   `json:"unit"`
	Type          string   `json:"type"`
	Status        Status   `json:"status"`
	DurationMs    *float64 `json:"durationMs,omitempty"`
	Detail        string   `json:"detail"`
}

type EventFilter struct {
	SinceMs int64  // 0 = no lower bound
	Status  Status // "" = all
	Limit   int    // newest first
}

// sanitizeDetail strips control characters and bounds length. Never pass raw user content.
func sanitizeDetail(s string) string {
	clean := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
	if utf8.RuneCountInString(clean) <= maxDetailRunes {
		return clean
	}
	return string([]rune(clean)[:maxDetailRunes]) + "…"
}

func msDuration(d time.Duration) *float64 {
	v := float64(d.Nanoseconds()) / nsPerMs
	return &v
}

// ============================================================================
// 04 PERSISTENCE — Store interface (dependency inversion) + SQLite implementation
// ============================================================================

var (
	ErrUnknownGoal     = errors.New("unknown goal")
	ErrStaleStatus     = errors.New("goal status changed concurrently")
	ErrSchemaTooNew    = errors.New("database schema is newer than this app")
	ErrDatabaseCorrupt = errors.New("database integrity check failed")
)

type Meta struct {
	SystemID      string `json:"systemId"`
	CreatedMs     int64  `json:"createdMs"`
	SchemaVersion int    `json:"schemaVersion"`
	User          string `json:"user"`
	Anchor        string `json:"anchor"`
	Core          string `json:"core"`
}

type Goal struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	Criterion  string     `json:"criterion"`
	SetVersion int        `json:"setVersion"`
	Status     GoalStatus `json:"status"`
	CreatedMs  int64      `json:"createdMs"`
}

type GoalTransition struct {
	ID       int64      `json:"id"`
	GoalID   string     `json:"goalId"`
	From     GoalStatus `json:"from"`
	To       GoalStatus `json:"to"`
	TimeMs   int64      `json:"tsMs"`
	Evidence string     `json:"evidence"`
	Manual   bool       `json:"manual"`
}

type Store interface {
	Init(newMeta Meta) (Meta, error)
	AppendEvent(e Event) (int64, error)
	ListEvents(f EventFilter) ([]Event, error)
	SeedGoals(goals []Goal, tsMs int64) error
	Goals() ([]Goal, error)
	Transitions() ([]GoalTransition, error)
	ApplyTransition(t GoalTransition) (int64, error)
	Setting(key string) (string, bool, error)
	SetSetting(key, value string) error
	Close() error
}

const sqliteDriverName = "sqlite" // registered by sqlite_driver.go (modernc.org/sqlite, pure Go)

const (
	metaSchemaVersion = "schema_version"
	metaSystemID      = "system_id"
	metaCreatedMs     = "created_ms"
	metaUser          = "user"
	metaAnchor        = "anchor"
	metaCore          = "core"
)

var schemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS meta (key TEXT PRIMARY KEY, value TEXT NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ts_ms INTEGER NOT NULL, session_id TEXT NOT NULL, correlation_id TEXT NOT NULL,
		unit TEXT NOT NULL, type TEXT NOT NULL, status TEXT NOT NULL,
		duration_ms REAL, detail TEXT NOT NULL DEFAULT '')`,
	`CREATE INDEX IF NOT EXISTS idx_events_ts ON events(ts_ms)`,
	`CREATE TABLE IF NOT EXISTS goals (
		id TEXT PRIMARY KEY, title TEXT NOT NULL, criterion TEXT NOT NULL,
		set_version INTEGER NOT NULL, status TEXT NOT NULL, created_ms INTEGER NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS goal_transitions (
		id INTEGER PRIMARY KEY AUTOINCREMENT, goal_id TEXT NOT NULL REFERENCES goals(id),
		from_status TEXT NOT NULL, to_status TEXT NOT NULL, ts_ms INTEGER NOT NULL,
		evidence TEXT NOT NULL DEFAULT '', manual INTEGER NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS settings (key TEXT PRIMARY KEY, value TEXT NOT NULL)`,
}

type sqliteStore struct{ db *sql.DB }

// openSQLite never creates over or deletes an existing file; corrupt data -> error.
func openSQLite(path string) (*sqliteStore, error) {
	db, err := sql.Open(sqliteDriverName, path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1) // serialise writes inside this process; pragmas stay on the one conn
	pragmas := []string{
		"PRAGMA busy_timeout = " + strconv.Itoa(dbBusyTimeoutMs),
		"PRAGMA journal_mode = WAL",
		"PRAGMA foreign_keys = ON",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			db.Close()
			return nil, fmt.Errorf("%s: %w", p, err)
		}
	}
	var check string
	if err := db.QueryRow("PRAGMA quick_check").Scan(&check); err != nil {
		db.Close()
		return nil, fmt.Errorf("%w: %v", ErrDatabaseCorrupt, err)
	}
	if check != "ok" {
		db.Close()
		return nil, fmt.Errorf("%w: %s", ErrDatabaseCorrupt, sanitizeDetail(check))
	}
	return &sqliteStore{db: db}, nil
}

func (s *sqliteStore) Close() error { return s.db.Close() }

func (s *sqliteStore) Init(newMeta Meta) (Meta, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return Meta{}, err
	}
	defer tx.Rollback()
	for _, stmt := range schemaStatements {
		if _, err := tx.Exec(stmt); err != nil {
			return Meta{}, fmt.Errorf("schema: %w", err)
		}
	}
	existing, err := readMeta(tx)
	if err != nil {
		return Meta{}, err
	}
	if existing.SchemaVersion > SchemaVersion {
		return Meta{}, fmt.Errorf("%w (db=%d app=%d)", ErrSchemaTooNew, existing.SchemaVersion, SchemaVersion)
	}
	if existing.SchemaVersion == SchemaVersion {
		return existing, tx.Commit()
	}
	rows := map[string]string{
		metaSchemaVersion: strconv.Itoa(newMeta.SchemaVersion),
		metaSystemID:      newMeta.SystemID,
		metaCreatedMs:     strconv.FormatInt(newMeta.CreatedMs, 10),
		metaUser:          newMeta.User,
		metaAnchor:        newMeta.Anchor,
		metaCore:          newMeta.Core,
	}
	for k, v := range rows {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO meta(key, value) VALUES(?, ?)`, k, v); err != nil {
			return Meta{}, err
		}
	}
	stored, err := readMeta(tx)
	if err != nil {
		return Meta{}, err
	}
	return stored, tx.Commit()
}

func readMeta(tx *sql.Tx) (Meta, error) {
	rows, err := tx.Query(`SELECT key, value FROM meta`)
	if err != nil {
		return Meta{}, err
	}
	defer rows.Close()
	kv := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return Meta{}, err
		}
		kv[k] = v
	}
	if err := rows.Err(); err != nil {
		return Meta{}, err
	}
	version, _ := strconv.Atoi(kv[metaSchemaVersion]) // missing -> 0 -> fresh database
	created, _ := strconv.ParseInt(kv[metaCreatedMs], 10, 64)
	return Meta{
		SystemID: kv[metaSystemID], CreatedMs: created, SchemaVersion: version,
		User: kv[metaUser], Anchor: kv[metaAnchor], Core: kv[metaCore],
	}, nil
}

func (s *sqliteStore) AppendEvent(e Event) (int64, error) {
	var dur any
	if e.DurationMs != nil {
		dur = *e.DurationMs
	}
	res, err := s.db.Exec(`INSERT INTO events(ts_ms, session_id, correlation_id, unit, type, status, duration_ms, detail)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?)`,
		e.TimeMs, e.SessionID, e.CorrelationID, e.Unit, e.Type, string(e.Status), dur, e.Detail)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *sqliteStore) ListEvents(f EventFilter) ([]Event, error) {
	query := `SELECT id, ts_ms, session_id, correlation_id, unit, type, status, duration_ms, detail
		FROM events WHERE ts_ms >= ? AND (? = '' OR status = ?) ORDER BY id DESC LIMIT ?`
	rows, err := s.db.Query(query, f.SinceMs, string(f.Status), string(f.Status), f.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		var e Event
		var st string
		var dur sql.NullFloat64
		if err := rows.Scan(&e.ID, &e.TimeMs, &e.SessionID, &e.CorrelationID, &e.Unit, &e.Type, &st, &dur, &e.Detail); err != nil {
			return nil, err
		}
		e.Status = Status(st)
		if dur.Valid {
			v := dur.Float64
			e.DurationMs = &v
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *sqliteStore) SeedGoals(goals []Goal, tsMs int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, g := range goals {
		res, err := tx.Exec(`INSERT OR IGNORE INTO goals(id, title, criterion, set_version, status, created_ms)
			VALUES(?, ?, ?, ?, ?, ?)`, g.ID, g.Title, g.Criterion, g.SetVersion, string(GoalOpen), tsMs)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			continue // goal exists: keep user's status untouched
		}
		if _, err := tx.Exec(`INSERT INTO goal_transitions(goal_id, from_status, to_status, ts_ms, evidence, manual)
			VALUES(?, '', ?, ?, 'seed', 0)`, g.ID, string(GoalOpen), tsMs); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *sqliteStore) Goals() ([]Goal, error) {
	rows, err := s.db.Query(`SELECT id, title, criterion, set_version, status, created_ms FROM goals ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Goal{}
	for rows.Next() {
		var g Goal
		var st string
		if err := rows.Scan(&g.ID, &g.Title, &g.Criterion, &g.SetVersion, &st, &g.CreatedMs); err != nil {
			return nil, err
		}
		g.Status = GoalStatus(st)
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *sqliteStore) Transitions() ([]GoalTransition, error) {
	rows, err := s.db.Query(`SELECT id, goal_id, from_status, to_status, ts_ms, evidence, manual
		FROM goal_transitions ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []GoalTransition{}
	for rows.Next() {
		var t GoalTransition
		var from, to string
		if err := rows.Scan(&t.ID, &t.GoalID, &from, &to, &t.TimeMs, &t.Evidence, &t.Manual); err != nil {
			return nil, err
		}
		t.From, t.To = GoalStatus(from), GoalStatus(to)
		out = append(out, t)
	}
	return out, rows.Err()
}

// ApplyTransition is atomic and optimistic: it fails if the stored status != t.From.
func (s *sqliteStore) ApplyTransition(t GoalTransition) (int64, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var current string
	err = tx.QueryRow(`SELECT status FROM goals WHERE id = ?`, t.GoalID).Scan(&current)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrUnknownGoal
	}
	if err != nil {
		return 0, err
	}
	if GoalStatus(current) != t.From {
		return 0, ErrStaleStatus
	}
	if _, err := tx.Exec(`UPDATE goals SET status = ? WHERE id = ?`, string(t.To), t.GoalID); err != nil {
		return 0, err
	}
	res, err := tx.Exec(`INSERT INTO goal_transitions(goal_id, from_status, to_status, ts_ms, evidence, manual)
		VALUES(?, ?, ?, ?, ?, ?)`, t.GoalID, string(t.From), string(t.To), t.TimeMs, t.Evidence, t.Manual)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

func (s *sqliteStore) Setting(key string) (string, bool, error) {
	var v string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return v, true, nil
}

func (s *sqliteStore) SetSetting(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO settings(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

// ============================================================================
// 05 CORE — single authority for domain state; bounded, non-recursive operations
// ============================================================================

const (
	ValEmpty        = "EMPTY"
	ValInvalidUTF8  = "INVALID_UTF8"
	ValTooLong      = "TOO_LONG"
	ValControlChars = "CONTROL_CHARS"
)

// validateSignal is pure. Returns "" when valid, otherwise a stable error code.
func validateSignal(text string) string {
	if !utf8.ValidString(text) {
		return ValInvalidUTF8
	}
	if strings.TrimSpace(text) == "" {
		return ValEmpty
	}
	if utf8.RuneCountInString(text) > maxSignalRunes {
		return ValTooLong
	}
	if strings.IndexFunc(text, isForbiddenControl) >= 0 {
		return ValControlChars
	}
	return ""
}

func isForbiddenControl(r rune) bool {
	return unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t'
}

type SignalStats struct {
	Words int `json:"words"`
	Runes int `json:"runes"`
	Lines int `json:"lines"`
}

// analyzeSignal is pure and deterministic.
func analyzeSignal(text string) SignalStats {
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	return SignalStats{
		Words: len(strings.Fields(normalized)),
		Runes: utf8.RuneCountInString(normalized),
		Lines: strings.Count(normalized, "\n") + 1,
	}
}

type SignalResult struct {
	CorrelationID string       `json:"correlationId"`
	OK            bool         `json:"ok"`
	ErrorCode     string       `json:"errorCode,omitempty"`
	Stats         *SignalStats `json:"stats,omitempty"`
	DurationMs    *float64     `json:"durationMs,omitempty"`
}

type Core struct {
	store     Store
	now       Clock
	newID     IDGen
	sessionID string
	startedAt time.Time
	meta      Meta
	dataDir   string
	bus       *Bus

	mu           sync.Mutex
	lastWriteErr string
	lastWriteAt  int64
}

func NewCore(store Store, now Clock, newID IDGen, dataDir string) (*Core, error) {
	c := &Core{store: store, now: now, newID: newID, sessionID: newID(), startedAt: now(), dataDir: dataDir, bus: NewBus()}
	meta, err := store.Init(Meta{
		SystemID: newID() + newID(), CreatedMs: now().UnixMilli(), SchemaVersion: SchemaVersion,
		User: UserName, Anchor: AnchorName, Core: CoreName,
	})
	if err != nil {
		return nil, fmt.Errorf("init store: %w", err)
	}
	c.meta = meta
	if err := store.SeedGoals(seedGoals(), now().UnixMilli()); err != nil {
		return nil, fmt.Errorf("seed goals: %w", err)
	}
	return c, nil
}

// record is the ONLY event write path. Write failures are kept visible, never hidden.
func (c *Core) record(e Event) error {
	e.TimeMs = c.now().UnixMilli()
	e.SessionID = c.sessionID
	e.Detail = sanitizeDetail(e.Detail)
	id, err := c.store.AppendEvent(e)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		c.lastWriteErr = sanitizeDetail(err.Error())
		c.lastWriteAt = e.TimeMs
		return fmt.Errorf("event write failed: %w", err)
	}
	c.lastWriteErr = ""
	c.bus.Publish(id)
	return nil
}

func (c *Core) StorageHealth() (ok bool, lastErr string, atMs int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lastWriteErr == "", c.lastWriteErr, c.lastWriteAt
}

func (c *Core) RecordStart(startup time.Duration) error {
	return c.record(Event{CorrelationID: c.newID(), Unit: UnitApp, Type: EvAppStart, Status: StatusOK,
		DurationMs: msDuration(startup), Detail: "version=" + AppVersion + " os=" + runtime.GOOS})
}

func (c *Core) RecordStop() error {
	return c.record(Event{CorrelationID: c.newID(), Unit: UnitApp, Type: EvAppStop, Status: StatusOK,
		Detail: fmt.Sprintf("uptime_s=%.0f", c.now().Sub(c.startedAt).Seconds())})
}

// ProcessSignal: Eingang -> Validierung -> Verarbeitung -> Ergebnis|Fehler, one correlation ID.
// Error return = storage failure (system fault). Validation failure = OK=false result.
func (c *Core) ProcessSignal(text string) (SignalResult, error) {
	cid := c.newID()
	res := SignalResult{CorrelationID: cid}
	received := Event{CorrelationID: cid, Unit: UnitInput, Type: EvSignalReceived, Status: StatusOK,
		Detail: fmt.Sprintf("bytes=%d", len(text))} // content itself is never logged
	if err := c.record(received); err != nil {
		return res, err
	}
	if code := validateSignal(text); code != "" {
		res.ErrorCode = code
		if err := c.record(Event{CorrelationID: cid, Unit: UnitValidator, Type: EvSignalRejected, Status: StatusWarning, Detail: "code=" + code}); err != nil {
			return res, err
		}
		return res, c.record(Event{CorrelationID: cid, Unit: UnitValidator, Type: EvSignalFailed, Status: StatusWarning, Detail: "code=" + code})
	}
	if err := c.record(Event{CorrelationID: cid, Unit: UnitValidator, Type: EvSignalValidated, Status: StatusOK}); err != nil {
		return res, err
	}
	start := c.now()
	stats := analyzeSignal(text)
	dur := msDuration(c.now().Sub(start))
	summary := fmt.Sprintf("words=%d runes=%d lines=%d", stats.Words, stats.Runes, stats.Lines)
	if err := c.record(Event{CorrelationID: cid, Unit: UnitProcessor, Type: EvSignalProcessed, Status: StatusOK, DurationMs: dur, Detail: summary}); err != nil {
		return res, err
	}
	if err := c.record(Event{CorrelationID: cid, Unit: UnitProcessor, Type: EvSignalCompleted, Status: StatusOK, Detail: summary}); err != nil {
		return res, err
	}
	res.OK, res.Stats, res.DurationMs = true, &stats, dur
	return res, nil
}

const settingTheme = "theme"

var validThemes = []string{"RED", "BLUE", "GREEN"}

const defaultTheme = "RED"

func (c *Core) Theme() (string, error) {
	v, ok, err := c.store.Setting(settingTheme)
	if err != nil {
		return defaultTheme, err
	}
	if !ok {
		return defaultTheme, nil
	}
	return v, nil
}

var ErrInvalidTheme = errors.New("invalid theme")

func (c *Core) SetTheme(theme string) error {
	if !contains(validThemes, theme) {
		return ErrInvalidTheme
	}
	if err := c.store.SetSetting(settingTheme, theme); err != nil {
		return err
	}
	return c.record(Event{CorrelationID: c.newID(), Unit: UnitSettings, Type: EvThemeChanged, Status: StatusOK, Detail: "theme=" + theme})
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// ============================================================================
// 06 AUDIT — goal status rules + evidence (pure)
// ============================================================================

type GoalStatus string

const (
	GoalOpen        GoalStatus = "open"
	GoalImplemented GoalStatus = "implemented"
	GoalVerified    GoalStatus = "verified"
)

var (
	ErrInvalidGoalStatus = errors.New("invalid goal status")
	ErrSameStatus        = errors.New("goal already has this status")
	ErrEvidenceRequired  = fmt.Errorf("status verified requires evidence (min %d chars)", minEvidenceRunes)
)

func (g GoalStatus) Valid() bool {
	return g == GoalOpen || g == GoalImplemented || g == GoalVerified
}

// validateTransition is pure.
func validateTransition(from, to GoalStatus, evidence string) error {
	if !to.Valid() {
		return ErrInvalidGoalStatus
	}
	if from == to {
		return ErrSameStatus
	}
	if to == GoalVerified && utf8.RuneCountInString(strings.TrimSpace(evidence)) < minEvidenceRunes {
		return ErrEvidenceRequired
	}
	return nil
}

// seedGoals: versioned initial SOLL set. New IDs are added on upgrade; existing ones are never reset.
func seedGoals() []Goal {
	g := func(id, title, crit string) Goal {
		return Goal{ID: id, Title: title, Criterion: crit, SetVersion: GoalSetVersion}
	}
	return []Goal{
		g("G-01", "Signalweg", "Gültige Eingabe -> Ergebnis; ungültige -> genau 1 Fehlvorgang; gemeinsame Korrelations-ID"),
		g("G-02", "Persistenz", "Ereignisse, Ziele und Theme nach Neustart unverändert lesbar"),
		g("G-03", "Speicherfehler sichtbar", "Schreibfehler erscheint im Cockpit; kein vorgetäuschter Erfolg"),
		g("G-04", "Windows-Build", "EXE gebaut; Desktop-Verknüpfung öffnet Cockpit mit angezeigtem Datenpfad"),
		g("G-05", "Startzeit", "app.start-Dauer <= 2000 ms (Baseline offen)"),
		g("G-06", "Verarbeitung p95", "signal.processed p95 <= 100 ms (Baseline offen)"),
		g("G-07", "PH-01 Codezustand", "Snapshot-Hash-Diff eines Projektordners erfasst"),
		g("G-08", "PH-02 Check-Anbindung", "Test-/Buildlauf mit Exitcode und Codezustand erfasst"),
	}
}

func (c *Core) TransitionGoal(goalID string, to GoalStatus, evidence string) (GoalTransition, error) {
	goals, err := c.store.Goals()
	if err != nil {
		return GoalTransition{}, err
	}
	current, found := findGoal(goals, goalID)
	if !found {
		return GoalTransition{}, ErrUnknownGoal
	}
	evidence = sanitizeDetail(strings.TrimSpace(evidence))
	if err := validateTransition(current.Status, to, evidence); err != nil {
		return GoalTransition{}, err
	}
	t := GoalTransition{GoalID: goalID, From: current.Status, To: to, TimeMs: c.now().UnixMilli(), Evidence: evidence, Manual: true}
	id, err := c.store.ApplyTransition(t)
	if err != nil {
		return GoalTransition{}, err
	}
	t.ID = id
	detail := fmt.Sprintf("goal=%s %s->%s manual=true", goalID, t.From, t.To)
	return t, c.record(Event{CorrelationID: c.newID(), Unit: UnitGoals, Type: EvGoalTransition, Status: StatusOK, Detail: detail})
}

func findGoal(goals []Goal, id string) (Goal, bool) {
	for _, g := range goals {
		if g.ID == id {
			return g, true
		}
	}
	return Goal{}, false
}

// ============================================================================
// 07 METRICS — pure functions over stored events. Definitions in ARCHITEKTUR.md.
// ============================================================================

type DayBucket struct {
	Date      string `json:"date"`
	Recorded  bool   `json:"recorded"` // false = before system creation -> "nicht erfasst"
	Starts    int    `json:"starts"`
	Completed int    `json:"completed"`
	Failed    int    `json:"failed"`
}

type UsageMetrics struct {
	RangeDays   int         `json:"rangeDays"`
	TimeZone    string      `json:"timeZone"`
	FromMs      int64       `json:"fromMs"`
	ToMs        int64       `json:"toMs"`
	AppStarts   int         `json:"appStarts"`
	Completed   int         `json:"completed"`
	Failed      int         `json:"failed"`
	SignalP95Ms *float64    `json:"signalP95Ms"`
	StartupMs   *float64    `json:"startupMs"`
	Days        []DayBucket `json:"days"`
}

func dayStart(t time.Time, loc *time.Location) time.Time {
	l := t.In(loc)
	return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, loc)
}

// computeUsage is pure: counts terminal events only (one per operation), never log lines.
func computeUsage(events []Event, now time.Time, rangeDays int, loc *time.Location, createdMs int64) UsageMetrics {
	first := dayStart(now, loc).AddDate(0, 0, -(rangeDays - 1))
	m := UsageMetrics{RangeDays: rangeDays, TimeZone: loc.String(), FromMs: first.UnixMilli(), ToMs: now.UnixMilli()}
	index := map[string]int{}
	createdDay := dayStart(time.UnixMilli(createdMs), loc)
	for i := 0; i < rangeDays; i++ {
		d := first.AddDate(0, 0, i)
		key := d.Format(time.DateOnly)
		index[key] = i
		m.Days = append(m.Days, DayBucket{Date: key, Recorded: !d.Before(createdDay)})
	}
	durations := []float64{}
	var latestStart *Event
	for i := range events {
		e := events[i]
		if e.TimeMs < m.FromMs || e.TimeMs > m.ToMs {
			continue
		}
		pos, ok := index[time.UnixMilli(e.TimeMs).In(loc).Format(time.DateOnly)]
		if !ok {
			continue
		}
		switch e.Type {
		case EvAppStart:
			m.AppStarts++
			m.Days[pos].Starts++
			if latestStart == nil || e.TimeMs > latestStart.TimeMs {
				latestStart = &events[i]
			}
		case EvSignalCompleted:
			m.Completed++
			m.Days[pos].Completed++
		case EvSignalFailed:
			m.Failed++
			m.Days[pos].Failed++
		case EvSignalProcessed:
			if e.DurationMs != nil {
				durations = append(durations, *e.DurationMs)
			}
		}
	}
	m.SignalP95Ms = percentile(durations, percentileP95)
	if latestStart != nil {
		m.StartupMs = latestStart.DurationMs
	}
	return m
}

// percentile uses nearest-rank; nil when no data (UNKNOWN, not 0).
func percentile(values []float64, p float64) *float64 {
	if len(values) == 0 {
		return nil
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	rank := int(math.Ceil(p*float64(len(sorted)))) - 1
	rank = max(0, min(rank, len(sorted)-1))
	v := sorted[rank]
	return &v
}

type UnitCount struct {
	Unit   string `json:"unit"`
	Events int    `json:"events"`
	Issues int    `json:"issues"` // WARNING + CRITICAL
}

func countByUnit(events []Event) map[string]UnitCount {
	out := map[string]UnitCount{}
	for _, e := range events {
		uc := out[e.Unit]
		uc.Unit = e.Unit
		uc.Events++
		if e.Status == StatusWarning || e.Status == StatusCritical {
			uc.Issues++
		}
		out[e.Unit] = uc
	}
	return out
}

// ============================================================================
// 08 SOLL-IST — goal history (pure)
// ============================================================================

type GoalHistoryPoint struct {
	TimeMs      int64 `json:"tsMs"`
	Open        int   `json:"open"`
	Implemented int   `json:"implemented"`
	Verified    int   `json:"verified"`
}

// computeGoalHistory replays transitions in order; one point per transition.
func computeGoalHistory(ts []GoalTransition) []GoalHistoryPoint {
	ordered := append([]GoalTransition(nil), ts...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].ID < ordered[j].ID })
	counts := map[GoalStatus]int{}
	out := []GoalHistoryPoint{}
	for _, t := range ordered {
		if t.From != "" {
			counts[t.From]--
		}
		counts[t.To]++
		out = append(out, GoalHistoryPoint{TimeMs: t.TimeMs, Open: counts[GoalOpen], Implemented: counts[GoalImplemented], Verified: counts[GoalVerified]})
	}
	return out
}

// Station = implemented unit or declared placeholder. Purpose is binding (see produktionsplan.md).
type Station struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Purpose     string   `json:"purpose"`
	Implemented bool     `json:"implemented"`
	Tickets     []string `json:"tickets"`
}

func stations() []Station {
	impl := func(id, name, purpose string) Station {
		return Station{ID: id, Name: name, Purpose: purpose, Implemented: true, Tickets: []string{}}
	}
	ph := func(id, name, purpose string, tickets ...string) Station {
		return Station{ID: id, Name: name, Purpose: purpose, Tickets: tickets}
	}
	return []Station{
		impl(UnitInput, "Eingang", "Signal annehmen; nur Länge protokollieren"),
		impl(UnitValidator, "Validierung", "UTF-8, leer, Länge, Steuerzeichen"),
		impl(UnitProcessor, "Verarbeitung", "Wörter/Zeichen/Zeilen regelbasiert zählen"),
		impl("EVENTLOG", "Ereignisprotokoll", "Einzige Schreibschnittstelle, SQLite"),
		ph("PH-01", "Codezustand / Diffs", "Projektordner lesend snapshotten, Hash-Diff zweier Snapshots", "T-101", "T-102", "T-103"),
		ph("PH-02", "Check-Anbindung", "Test-/Buildläufe mit Exitcode + Codezustand übernehmen", "T-201", "T-202"),
		ph("PH-03", "Rap-Lab / Reimarchiv", "Eigene Reime, Lyrics, Notizen; getrennt: universelle Sammlung mit Quellen", "T-301", "T-302", "T-303"),
		ph("PH-04", "Bausteine / Generator", "Phrasen-Fragmente speichern, regelbasiert kombinieren", "T-401", "T-402"),
		ph("PH-05", "Prompt-Archiv / Grimoire", "Prompts, Vorlagen, Skills, Tags, Beziehungen", "T-501"),
		ph("PH-06", "Sessionprotokolle", "Entwicklungssitzungen, Entscheidungen, nächste Schritte", "T-601"),
		ph("PH-07", "Automationen", "Deterministische Abläufe; keine Löschung/Push im MVP", "T-701", "T-702"),
		ph("PH-08", "Ziele / Produkte / Ressourcen", "Aufwand, Budget, Experimente; nur erhobene Daten", "T-801"),
	}
}

// ============================================================================
// 09 INTERFACES — REST + SSE on 127.0.0.1, token cookie, host check
// ============================================================================

//go:embed web
var webFS embed.FS

type Bus struct {
	mu   sync.Mutex
	subs map[chan int64]struct{}
}

func NewBus() *Bus { return &Bus{subs: map[chan int64]struct{}{}} }

func (b *Bus) Subscribe() chan int64 {
	ch := make(chan int64, 1)
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs[ch] = struct{}{}
	return ch
}

func (b *Bus) Unsubscribe(ch chan int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.subs, ch)
}

// Publish never blocks: a slow client only misses intermediate IDs, it refetches anyway.
func (b *Bus) Publish(id int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.subs {
		select {
		case ch <- id:
		default:
		}
	}
}

type Server struct {
	core     *Core  // nil when startup failed (degraded mode)
	fatal    string // reason for degraded mode, shown in cockpit
	token    string
	host     string // expected Host header, e.g. 127.0.0.1:54321
	dataDir  string
	dbPath   string
	loc      *time.Location
	shutdown func()
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	static, _ := fs.Sub(webFS, "web")
	mux.HandleFunc("GET "+launchPath, s.handleLaunch)
	mux.Handle("GET /", s.auth(http.FileServer(http.FS(static))))
	mux.Handle("GET /api/status", s.auth(http.HandlerFunc(s.handleStatus)))
	mux.Handle("POST /api/signal", s.auth(s.needCore(s.handleSignal)))
	mux.Handle("GET /api/events", s.auth(s.needCore(s.handleEvents)))
	mux.Handle("GET /api/metrics/usage", s.auth(s.needCore(s.handleUsage)))
	mux.Handle("GET /api/flow", s.auth(s.needCore(s.handleFlow)))
	mux.Handle("GET /api/goals", s.auth(s.needCore(s.handleGoals)))
	mux.Handle("POST /api/goals/transition", s.auth(s.needCore(s.handleGoalTransition)))
	mux.Handle("PUT /api/settings/theme", s.auth(s.needCore(s.handleTheme)))
	mux.Handle("GET /api/stream", s.auth(s.needCore(s.handleStream)))
	mux.Handle("POST /api/shutdown", s.auth(http.HandlerFunc(s.handleShutdown)))
	return s.secure(mux)
}

func (s *Server) secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		if r.Host != s.host { // DNS-rebinding guard
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) tokenMatches(candidate string) bool {
	return subtle.ConstantTimeCompare([]byte(candidate), []byte(s.token)) == 1
}

func (s *Server) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil || !s.tokenMatches(c.Value) {
			http.Error(w, "LYKOS-OS: bitte über die Desktop-Verknüpfung starten.", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) needCore(h http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.core == nil {
			writeError(w, http.StatusServiceUnavailable, "CORE_UNAVAILABLE", s.fatal)
			return
		}
		h(w, r)
	})
}

func (s *Server) handleLaunch(w http.ResponseWriter, r *http.Request) {
	if !s.tokenMatches(r.URL.Query().Get(launchKeyParam)) {
		http.Error(w, "invalid launch key", http.StatusUnauthorized)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: s.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]string{"error": code, "message": sanitizeDetail(msg)})
}

// decodeJSON enforces JSON content type (CSRF guard), body limit and strict fields.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		writeError(w, http.StatusUnsupportedMediaType, "CONTENT_TYPE", "application/json required")
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_JSON", err.Error())
		return false
	}
	return true
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{
		"system": SystemName, "core": CoreName, "user": UserName, "anchor": AnchorName,
		"version": AppVersion, "dataDir": s.dataDir, "dbPath": s.dbPath, "timeZone": s.loc.String(),
		"fatal": s.fatal, "theme": defaultTheme,
	}
	if s.core == nil {
		writeJSON(w, http.StatusOK, out)
		return
	}
	ok, lastErr, atMs := s.core.StorageHealth()
	theme, themeErr := s.core.Theme()
	if themeErr != nil && ok {
		ok, lastErr = false, sanitizeDetail(themeErr.Error())
	}
	out["theme"] = theme
	out["meta"] = s.core.meta
	out["sessionId"] = s.core.sessionID
	out["startedMs"] = s.core.startedAt.UnixMilli()
	out["uptimeSec"] = s.core.now().Sub(s.core.startedAt).Seconds()
	out["storage"] = map[string]any{"ok": ok, "lastError": lastErr, "atMs": atMs}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleSignal(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text string `json:"text"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := s.core.ProcessSignal(req.Text)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "STORAGE_WRITE", err.Error())
		return
	}
	if !res.OK {
		writeJSON(w, http.StatusUnprocessableEntity, res)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

var rangeDurations = map[string]time.Duration{
	"24h": hoursPerDay * time.Hour,
	"7d":  7 * hoursPerDay * time.Hour,
	"30d": 30 * hoursPerDay * time.Hour,
	"all": 0,
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	span, ok := rangeDurations[q.Get("range")]
	if !ok {
		writeError(w, http.StatusBadRequest, "BAD_RANGE", "range must be 24h|7d|30d|all")
		return
	}
	status := Status(q.Get("status"))
	if status != "" && !status.Valid() {
		writeError(w, http.StatusBadRequest, "BAD_STATUS", "unknown status")
		return
	}
	f := EventFilter{Status: status, Limit: defaultEventLimit}
	if span > 0 {
		f.SinceMs = s.core.now().Add(-span).UnixMilli()
	}
	events, err := s.core.store.ListEvents(f)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "STORAGE_READ", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": events, "limit": f.Limit, "timeZone": s.loc.String()})
}

var allowedUsageDays = map[string]int{"7": 7, "30": 30, "90": 90}

func (s *Server) handleUsage(w http.ResponseWriter, r *http.Request) {
	days, ok := allowedUsageDays[r.URL.Query().Get("days")]
	if !ok {
		writeError(w, http.StatusBadRequest, "BAD_DAYS", "days must be 7|30|90")
		return
	}
	now := s.core.now()
	since := dayStart(now, s.loc).AddDate(0, 0, -(days - 1)).UnixMilli()
	events, err := s.core.store.ListEvents(EventFilter{SinceMs: since, Limit: math.MaxInt32})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "STORAGE_READ", err.Error())
		return
	}
	m := computeUsage(events, now, days, s.loc, s.core.meta.CreatedMs)
	writeJSON(w, http.StatusOK, map[string]any{"usage": m, "uptimeSec": now.Sub(s.core.startedAt).Seconds()})
}

func (s *Server) handleFlow(w http.ResponseWriter, r *http.Request) {
	events, err := s.core.store.ListEvents(EventFilter{Limit: math.MaxInt32})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "STORAGE_READ", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"stations": stations(), "counts": countByUnit(events)})
}

func (s *Server) handleGoals(w http.ResponseWriter, r *http.Request) {
	goals, err := s.core.store.Goals()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "STORAGE_READ", err.Error())
		return
	}
	ts, err := s.core.store.Transitions()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "STORAGE_READ", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"goals": goals, "transitions": ts, "history": computeGoalHistory(ts), "setVersion": GoalSetVersion})
}

func (s *Server) handleGoalTransition(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GoalID   string     `json:"goalId"`
		To       GoalStatus `json:"to"`
		Evidence string     `json:"evidence"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	t, err := s.core.TransitionGoal(req.GoalID, req.To, req.Evidence)
	if errors.Is(err, ErrUnknownGoal) {
		writeError(w, http.StatusNotFound, "UNKNOWN_GOAL", err.Error())
		return
	}
	if errors.Is(err, ErrInvalidGoalStatus) || errors.Is(err, ErrSameStatus) || errors.Is(err, ErrEvidenceRequired) || errors.Is(err, ErrStaleStatus) {
		writeError(w, http.StatusUnprocessableEntity, "RULE", err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "STORAGE_WRITE", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleTheme(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Theme string `json:"theme"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	err := s.core.SetTheme(req.Theme)
	if errors.Is(err, ErrInvalidTheme) {
		writeError(w, http.StatusUnprocessableEntity, "BAD_THEME", "theme must be RED|BLUE|GREEN")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "STORAGE_WRITE", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"theme": req.Theme})
}

func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "NO_STREAM", "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	ch := s.core.bus.Subscribe()
	defer s.core.bus.Unsubscribe(ch)
	ticker := time.NewTicker(sseHeartbeat)
	defer ticker.Stop()
	fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case id := <-ch:
			fmt.Fprintf(w, "event: changed\ndata: %d\n\n", id)
		case <-ticker.C:
			fmt.Fprint(w, ": heartbeat\n\n")
		}
		flusher.Flush()
	}
}

func (s *Server) handleShutdown(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "stopping"})
	if s.shutdown != nil {
		go s.shutdown()
	}
}

// ============================================================================
// 10 INSTANCE + WINDOW
// ============================================================================

type instanceInfo struct {
	PID   int    `json:"pid"`
	Port  int    `json:"port"`
	Token string `json:"token"`
}

func launchURL(port int, token string) string {
	return fmt.Sprintf("http://127.0.0.1:%d%s?%s=%s", port, launchPath, launchKeyParam, token)
}

// probeInstance returns the running instance if its API answers with the stored token.
func probeInstance(dataDir string) (instanceInfo, bool) {
	raw, err := os.ReadFile(filepath.Join(dataDir, instanceFileName))
	if err != nil {
		return instanceInfo{}, false
	}
	var info instanceInfo
	if json.Unmarshal(raw, &info) != nil || info.Port == 0 || info.Token == "" {
		return instanceInfo{}, false
	}
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/api/status", info.Port), nil)
	if err != nil {
		return instanceInfo{}, false
	}
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: info.Token})
	resp, err := (&http.Client{Timeout: healthProbeTimeout}).Do(req)
	if err != nil {
		return instanceInfo{}, false
	}
	resp.Body.Close()
	return info, resp.StatusCode == http.StatusOK
}

func writeInstanceFile(dataDir string, info instanceInfo) error {
	raw, err := json.Marshal(info)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dataDir, instanceFileName), raw, filePerm)
}

func edgeCandidates() []string {
	return []string{
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("LocalAppData"), "Microsoft", "Edge", "Application", "msedge.exe"),
	}
}

func firstExisting(paths []string) string {
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// openWindow starts an app window. Returns a channel closed when the window process exits
// (nil if the lifetime cannot be tracked). Arguments are fixed; no user input reaches exec.
func openWindow(url, dataDir string) (<-chan struct{}, error) {
	if runtime.GOOS != "windows" {
		opener := map[string]string{"darwin": "open"}[runtime.GOOS]
		if opener == "" {
			opener = "xdg-open"
		}
		return nil, exec.Command(opener, url).Start()
	}
	edge := firstExisting(edgeCandidates())
	if edge == "" {
		return nil, exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	}
	cmd := exec.Command(edge, "--app="+url, "--user-data-dir="+filepath.Join(dataDir, browserProfileDir),
		"--no-first-run", "--no-default-browser-check", "--window-size=1440,920")
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	return done, nil
}

func logFatal(dataDir, msg string) {
	line := time.Now().UTC().Format(time.RFC3339) + " " + sanitizeDetail(msg) + "\n"
	fmt.Fprint(os.Stderr, line)
	f, err := os.OpenFile(filepath.Join(dataDir, fatalLogFileName), os.O_CREATE|os.O_APPEND|os.O_WRONLY, filePerm)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(line)
}

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	started := time.Now()
	fl := flag.NewFlagSet(SystemName, flag.ContinueOnError)
	dataFlag := fl.String("data", "", "data directory (default: <exe dir>/lykos-data)")
	noWindow := fl.Bool("no-window", false, "serve only, print launch URL (dev/test)")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot resolve executable:", err)
		return 1
	}
	dataDir := resolveDataDir(*dataFlag, os.Getenv(dataDirEnv), exe)
	if err := os.MkdirAll(dataDir, dirPerm); err != nil {
		fmt.Fprintln(os.Stderr, "cannot create data dir:", err)
		return 1
	}
	if info, alive := probeInstance(dataDir); alive {
		if _, err := openWindow(launchURL(info.Port, info.Token), dataDir); err != nil {
			logFatal(dataDir, "reuse instance: "+err.Error())
			return 1
		}
		return 0
	}

	srv := &Server{token: randomHex(tokenBytes), dataDir: dataDir, dbPath: filepath.Join(dataDir, dbFileName), loc: time.Local}
	core, store, coreErr := startCore(srv.dbPath, dataDir)
	if coreErr != nil {
		srv.fatal = coreErr.Error()
		logFatal(dataDir, "degraded mode: "+srv.fatal)
	}
	srv.core = core

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		logFatal(dataDir, "listen: "+err.Error())
		return 1
	}
	port := ln.Addr().(*net.TCPAddr).Port
	srv.host = fmt.Sprintf("127.0.0.1:%d", port)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var once sync.Once
	srv.shutdown = func() { once.Do(stop) }
	httpSrv := &http.Server{Handler: srv.Routes(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := httpSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logFatal(dataDir, "serve: "+err.Error())
			srv.shutdown()
		}
	}()
	if err := writeInstanceFile(dataDir, instanceInfo{PID: os.Getpid(), Port: port, Token: srv.token}); err != nil {
		logFatal(dataDir, "instance file: "+err.Error())
	}
	if core != nil {
		_ = core.RecordStart(time.Since(started)) // failure is kept visible via StorageHealth
	}

	url := launchURL(port, srv.token)
	if *noWindow {
		fmt.Println(url)
	} else if done, err := openWindow(url, dataDir); err != nil {
		logFatal(dataDir, "window: "+err.Error()+" — open manually: "+url)
	} else if done != nil {
		go func() { <-done; srv.shutdown() }()
	}

	<-ctx.Done()
	if core != nil {
		_ = core.RecordStop()
	}
	shCtx, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()
	_ = httpSrv.Shutdown(shCtx)
	_ = os.Remove(filepath.Join(dataDir, instanceFileName))
	if store != nil {
		_ = store.Close()
	}
	return 0
}

func startCore(dbPath, dataDir string) (*Core, Store, error) {
	store, err := openSQLite(dbPath)
	if err != nil {
		return nil, nil, err
	}
	core, err := NewCore(store, time.Now, newRandomID, dataDir)
	if err != nil {
		store.Close()
		return nil, nil, err
	}
	return core, store, nil
}
