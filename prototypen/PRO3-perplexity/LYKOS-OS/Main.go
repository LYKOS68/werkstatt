package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	_ "modernc.org/sqlite"
)

//go:embed all:frontend
var assets embed.FS

const (
	Kennung        = "PERPLEX"
	AppName        = "LYKOS-" + Kennung
	DBFileName     = "lykos.sqlite"
	WindowWidth    = 1280
	WindowHeight   = 800
	SignalMinLen   = 1
	SignalMaxLen   = 500
	DefaultLimit   = 200
	MaxLimit       = 1000
	IDBytes        = 8
	SourceCore     = "core"
	SourceSignal   = "signal-input"
	SourceUI       = "frontend"
	EvAppStart     = "app_start"
	EvSignalRecv   = "signal_received"
	EvSignalValid  = "signal_validation"
	EvSignalDone   = "signal_processed"
	EvNavigate     = "navigate"
	StatusOK       = "ok"
	StatusError    = "error"
	MsgSignalRange = "signal must contain 1-500 characters"
	SchemaSQL      = `CREATE TABLE IF NOT EXISTS events (
 seq INTEGER PRIMARY KEY AUTOINCREMENT,
 id TEXT NOT NULL, timestamp TEXT NOT NULL, session_id TEXT NOT NULL,
 correlation_id TEXT NOT NULL, source TEXT NOT NULL, event_type TEXT NOT NULL,
 status TEXT NOT NULL, duration_ms INTEGER, message TEXT NOT NULL);`
)

// Event ist der verbindliche Ereignisvertrag (JSON-Namen = Frontend).
type Event struct {
	ID            string `json:"id"`
	Timestamp     string `json:"timestamp"`
	SessionID     string `json:"session_id"`
	CorrelationID string `json:"correlation_id"`
	Source        string `json:"source"`
	EventType     string `json:"event_type"`
	Status        string `json:"status"`
	DurationMs    *int64 `json:"duration_ms,omitempty"`
	Message       string `json:"message"`
}

type Usage struct {
	AppStarts    int `json:"app_starts"`
	SignalsOK    int `json:"signals_ok"`
	SignalErrors int `json:"signal_errors"`
}

type SignalResult struct {
	CorrelationID string `json:"correlation_id"`
	Accepted      bool   `json:"accepted"`
	WordCount     int    `json:"word_count"`
	Message       string `json:"message"`
}

type Info struct {
	AppName   string `json:"app_name"`
	SessionID string `json:"session_id"`
	DataPath  string `json:"data_path"`
	Online    bool   `json:"online"`
}

var ErrInvalidSignal = errors.New(MsgSignalRange)

// Store: Aufgabe speichern/lesen. Zustand: SQLite-Datei. Abhängigkeit: database/sql.
type Store struct{ db *sql.DB }

func OpenStore(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(SchemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("schema: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Insert(e Event) error {
	_, err := s.db.Exec(`INSERT INTO events (id,timestamp,session_id,correlation_id,source,event_type,status,duration_ms,message) VALUES (?,?,?,?,?,?,?,?,?)`,
		e.ID, e.Timestamp, e.SessionID, e.CorrelationID, e.Source, e.EventType, e.Status, e.DurationMs, e.Message)
	return err
}

// List liefert neueste zuerst; Reihenfolge über seq, nicht über Zeitstempel (Windows-Zeitauflösung).
func (s *Store) List(limit int) ([]Event, error) {
	rows, err := s.db.Query(`SELECT id,timestamp,session_id,correlation_id,source,event_type,status,duration_ms,message FROM events ORDER BY seq DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		var e Event
		var d sql.NullInt64
		if err := rows.Scan(&e.ID, &e.Timestamp, &e.SessionID, &e.CorrelationID, &e.Source, &e.EventType, &e.Status, &d, &e.Message); err != nil {
			return nil, err
		}
		if d.Valid {
			v := d.Int64
			e.DurationMs = &v
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) count(where string, args ...any) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM events WHERE `+where, args...).Scan(&n)
	return n, err
}

// Core: Zeit und IDs werden injiziert, damit Tests deterministisch sind.
type Core struct {
	store     *Store
	now       func() time.Time
	newID     func() string
	sessionID string
	dataPath  string
}

func NewCore(store *Store, dataPath string, now func() time.Time, newID func() string) *Core {
	return &Core{store: store, now: now, newID: newID, sessionID: newID(), dataPath: dataPath}
}

func randomID() string {
	b := make([]byte, IDBytes)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func (c *Core) record(corr, source, typ, status, msg string, dur *int64) error {
	return c.store.Insert(Event{ID: c.newID(), Timestamp: c.now().UTC().Format(time.RFC3339Nano),
		SessionID: c.sessionID, CorrelationID: corr, Source: source, EventType: typ, Status: status, DurationMs: dur, Message: msg})
}

func validateSignal(text string) (string, error) {
	trimmed := strings.TrimSpace(text)
	length := utf8.RuneCountInString(trimmed)
	if length < SignalMinLen || length > SignalMaxLen {
		return "", ErrInvalidSignal
	}
	return trimmed, nil
}

// SubmitSignal: Signal prüfen, verarbeiten, Ereignisse speichern.
func (c *Core) SubmitSignal(text string) (SignalResult, error) {
	corr := c.newID()
	start := c.now()
	trimmed, err := validateSignal(text)
	if err != nil {
		if recErr := c.record(corr, SourceCore, EvSignalValid, StatusError, err.Error(), nil); recErr != nil {
			return SignalResult{}, recErr
		}
		return SignalResult{CorrelationID: corr, Message: err.Error()}, nil
	}
	if err := c.record(corr, SourceSignal, EvSignalRecv, StatusOK, "signal accepted", nil); err != nil {
		return SignalResult{}, err
	}
	words := len(strings.Fields(trimmed))
	dur := c.now().Sub(start).Milliseconds()
	msg := fmt.Sprintf("word_count=%d", words)
	if err := c.record(corr, SourceCore, EvSignalDone, StatusOK, msg, &dur); err != nil {
		return SignalResult{}, err
	}
	return SignalResult{CorrelationID: corr, Accepted: true, WordCount: words, Message: msg}, nil
}

func (c *Core) RecordNavigation(area string) error {
	return c.record(c.newID(), SourceUI, EvNavigate, StatusOK, "area="+area, nil)
}

func (c *Core) ListEvents(limit int) ([]Event, error) {
	if limit < 1 || limit > MaxLimit {
		limit = DefaultLimit
	}
	return c.store.List(limit)
}

func (c *Core) Usage() (Usage, error) {
	starts, err := c.store.count(`event_type=?`, EvAppStart)
	if err != nil {
		return Usage{}, err
	}
	ok, err := c.store.count(`event_type=? AND status=?`, EvSignalDone, StatusOK)
	if err != nil {
		return Usage{}, err
	}
	bad, err := c.store.count(`event_type=? AND status=?`, EvSignalValid, StatusError)
	if err != nil {
		return Usage{}, err
	}
	return Usage{AppStarts: starts, SignalsOK: ok, SignalErrors: bad}, nil
}

func (c *Core) Info() Info {
	return Info{AppName: AppName, SessionID: c.sessionID, DataPath: c.dataPath, Online: true}
}

// API: vom Frontend aufrufbare Funktionen (siehe API.md).
type API struct{ core *Core }

func (a *API) GetInfo() Info                                  { return a.core.Info() }
func (a *API) GetUsage() (Usage, error)                       { return a.core.Usage() }
func (a *API) ListEvents(limit int) ([]Event, error)          { return a.core.ListEvents(limit) }
func (a *API) SubmitSignal(text string) (SignalResult, error) { return a.core.SubmitSignal(text) }
func (a *API) RecordNavigation(area string) error             { return a.core.RecordNavigation(area) }

func dataPath() (string, error) {
	base, err := os.UserConfigDir() // Windows: %AppData%
	if err != nil {
		return "", err
	}
	return filepath.Join(base, AppName, DBFileName), nil
}

func run() error {
	path, err := dataPath()
	if err != nil {
		return err
	}
	store, err := OpenStore(path)
	if err != nil {
		return err
	}
	defer store.Close()
	core := NewCore(store, path, time.Now, randomID)
	if err := core.record(core.newID(), SourceCore, EvAppStart, StatusOK, "process started", nil); err != nil {
		return err
	}
	return wails.Run(&options.App{
		Title: AppName, Width: WindowWidth, Height: WindowHeight,
		AssetServer: &assetserver.Options{Assets: assets},
		Bind:        []interface{}{&API{core: core}},
		OnStartup:   func(ctx context.Context) {},
		Windows:     &windows.Options{},
	})
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
