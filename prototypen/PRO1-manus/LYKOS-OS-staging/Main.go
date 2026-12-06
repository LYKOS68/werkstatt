package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	goruntime "runtime"
	"strings"
	"sync"
	"time"

	"database/sql"
	_ "modernc.org/sqlite"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	systemName      = "LYKOS-OS"
	coreName        = "HAWKING"
	schemaVersion   = "1"
	maxSignalLength = 500
	defaultTheme    = "red"
)

var validThemes = map[string]bool{"red": true, "blue": true, "green": true}
var unsafeLogText = regexp.MustCompile(`(?i)(api[_-]?key|secret|password|token)\\s*[:=]\\s*[^\\s]+`)

//go:embed frontend/*
var embeddedFrontend embed.FS

type Event struct {
	ID            string `json:"id"`
	Timestamp     string `json:"timestamp"`
	SessionID     string `json:"session_id"`
	CorrelationID string `json:"correlation_id"`
	Source        string `json:"source"`
	EventType     string `json:"event_type"`
	Status        string `json:"status"`
	DurationMS    *int64 `json:"duration_ms,omitempty"`
	Message       string `json:"message,omitempty"`
}
type Goal struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Status    string `json:"status"`
	Evidence  string `json:"evidence"`
	UpdatedAt string `json:"updated_at"`
}
type Metrics struct {
	Starts            int   `json:"starts"`
	SuccessfulSignals int   `json:"successful_signals"`
	FailedSignals     int   `json:"failed_signals"`
	UptimeSeconds     int64 `json:"uptime_seconds"`
	ErrorOperations   int   `json:"error_operations"`
}
type Snapshot struct {
	SystemName    string   `json:"system_name"`
	CoreName      string   `json:"core_name"`
	Theme         string   `json:"theme"`
	DataPath      string   `json:"data_path"`
	SessionID     string   `json:"session_id"`
	SchemaVersion string   `json:"schema_version"`
	Events        []Event  `json:"events"`
	Goals         []Goal   `json:"goals"`
	Metrics       Metrics  `json:"metrics"`
	Placeholders  []string `json:"placeholders"`
}
type App struct {
	db                  *sql.DB
	dataPath, sessionID string
	startedAt           time.Time
	mu                  sync.Mutex
}

func main() {
	dataPath, err := defaultDataPath()
	if err != nil {
		panic(err)
	}
	app, err := newApp(dataPath)
	if err != nil {
		panic(err)
	}
	defer app.close()
	frontend, err := fs.Sub(embeddedFrontend, "frontend")
	if err != nil {
		panic(err)
	}
	assetHandler := http.FileServer(http.FS(frontend))
	_ = wails.Run(&options.App{Title: systemName, Width: 1440, Height: 960, MinWidth: 1100, MinHeight: 700, AssetServer: &assetserver.Options{Assets: frontend, Handler: assetHandler}, Bind: []interface{}{app}, OnStartup: func(ctx context.Context) { app.startup(ctx) }})
}

func newApp(dataPath string) (*App, error) {
	if dataPath == "" {
		return nil, errors.New("empty data path")
	}
	if err := os.MkdirAll(filepath.Dir(dataPath), 0o700); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	db, err := sql.Open("sqlite", dataPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	app := &App{db: db, dataPath: dataPath, sessionID: newID(), startedAt: time.Now().UTC()}
	if err := app.initSchema(); err != nil {
		db.Close()
		return nil, err
	}
	if err := app.record(Event{Source: coreName, EventType: "process_start", Status: "ok", Message: "process started"}); err != nil {
		db.Close()
		return nil, err
	}
	return app, nil
}

func defaultDataPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "LYKOS-OS", "lykos.sqlite"), nil
}
func (a *App) close() {
	if a.db != nil {
		_ = a.db.Close()
	}
}
func (a *App) startup(ctx context.Context) { wailsruntime.EventsEmit(ctx, "core-ready", true) }
func (a *App) initSchema() error {
	const schema = `PRAGMA busy_timeout=3000; CREATE TABLE IF NOT EXISTS meta(key TEXT PRIMARY KEY, value TEXT NOT NULL); CREATE TABLE IF NOT EXISTS events(id TEXT PRIMARY KEY, timestamp TEXT NOT NULL, session_id TEXT NOT NULL, correlation_id TEXT NOT NULL, source TEXT NOT NULL, event_type TEXT NOT NULL, status TEXT NOT NULL, duration_ms INTEGER, message TEXT NOT NULL); CREATE TABLE IF NOT EXISTS goals(id TEXT PRIMARY KEY, title TEXT NOT NULL, status TEXT NOT NULL, evidence TEXT NOT NULL, updated_at TEXT NOT NULL);`
	if _, err := a.db.Exec(schema); err != nil {
		return fmt.Errorf("initialize schema: %w", err)
	}
	for k, v := range map[string]string{"schema_version": schemaVersion, "system_name": systemName, "core_name": coreName} {
		if _, err := a.db.Exec(`INSERT OR IGNORE INTO meta(key,value) VALUES(?,?)`, k, v); err != nil {
			return err
		}
	}
	return nil
}
func newID() string { return fmt.Sprintf("%d-%d", time.Now().UnixNano(), os.Getpid()) }
func sanitizeMessage(s string) string {
	s = strings.TrimSpace(unsafeLogText.ReplaceAllString(s, "$1=[redacted]"))
	if len(s) > 240 {
		return s[:240]
	}
	return s
}
func (a *App) record(e Event) error {
	if e.ID == "" {
		e.ID = newID()
	}
	if e.Timestamp == "" {
		e.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
	}
	if e.SessionID == "" {
		e.SessionID = a.sessionID
	}
	if e.CorrelationID == "" {
		e.CorrelationID = e.ID
	}
	e.Message = sanitizeMessage(e.Message)
	_, err := a.db.Exec(`INSERT INTO events(id,timestamp,session_id,correlation_id,source,event_type,status,duration_ms,message) VALUES(?,?,?,?,?,?,?,?,?)`, e.ID, e.Timestamp, e.SessionID, e.CorrelationID, e.Source, e.EventType, e.Status, e.DurationMS, e.Message)
	return err
}
func (a *App) Signal(text string) (Event, error) {
	started := time.Now()
	correlation := newID()
	text = strings.TrimSpace(text)
	if text == "" || len(text) > maxSignalLength {
		e := Event{CorrelationID: correlation, Source: coreName, EventType: "signal_validation", Status: "error", Message: "signal must contain 1-500 characters"}
		_ = a.record(e)
		return e, errors.New(e.Message)
	}
	input := Event{CorrelationID: correlation, Source: "signal-input", EventType: "signal_received", Status: "ok", Message: "signal accepted"}
	if err := a.record(input); err != nil {
		return Event{}, err
	}
	words := len(strings.Fields(text))
	duration := time.Since(started).Milliseconds()
	result := Event{CorrelationID: correlation, Source: coreName, EventType: "signal_processed", Status: "ok", DurationMS: &duration, Message: fmt.Sprintf("word_count=%d", words)}
	if err := a.record(result); err != nil {
		return Event{}, err
	}
	return result, nil
}
func (a *App) GetSnapshot() (Snapshot, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	rows, err := a.db.Query(`SELECT id,timestamp,session_id,correlation_id,source,event_type,status,duration_ms,message FROM events ORDER BY timestamp DESC LIMIT 200`)
	if err != nil {
		return Snapshot{}, err
	}
	defer rows.Close()
	events := make([]Event, 0)
	for rows.Next() {
		var e Event
		var d sql.NullInt64
		if err := rows.Scan(&e.ID, &e.Timestamp, &e.SessionID, &e.CorrelationID, &e.Source, &e.EventType, &e.Status, &d, &e.Message); err != nil {
			return Snapshot{}, err
		}
		if d.Valid {
			v := d.Int64
			e.DurationMS = &v
		}
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return Snapshot{}, err
	}
	goals, err := a.goals()
	if err != nil {
		return Snapshot{}, err
	}
	theme := defaultTheme
	_ = a.db.QueryRow(`SELECT value FROM meta WHERE key='theme'`).Scan(&theme)
	var starts, success, failed int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM events WHERE event_type='process_start'`).Scan(&starts)
	_ = a.db.QueryRow(`SELECT COUNT(DISTINCT correlation_id) FROM events WHERE event_type='signal_processed' AND status='ok'`).Scan(&success)
	_ = a.db.QueryRow(`SELECT COUNT(DISTINCT correlation_id) FROM events WHERE event_type='signal_validation' AND status='error'`).Scan(&failed)
	return Snapshot{SystemName: systemName, CoreName: coreName, Theme: theme, DataPath: a.dataPath, SessionID: a.sessionID, SchemaVersion: schemaVersion, Events: events, Goals: goals, Metrics: Metrics{Starts: starts, SuccessfulSignals: success, FailedSignals: failed, UptimeSeconds: int64(time.Since(a.startedAt).Seconds()), ErrorOperations: failed}, Placeholders: []string{"PH-01 CODEZUSTAND / DIFFS — nicht implementiert", "PH-02 CHECK-ANBINDUNG — nicht implementiert", "PH-03 RAP-LAB / REIMARCHIV — nicht implementiert", "PH-04 BAUSTEINE / GENERATOR — nicht implementiert", "PH-05 PROMPT-ARCHIV / GRIMOIRE — nicht implementiert", "PH-06 SESSIONPROTOKOLLE — nicht implementiert", "PH-07 AUTOMATIONEN — nicht implementiert", "PH-08 ZIELE / PRODUKTE / RESSOURCEN — nicht implementiert"}}, nil
}
func (a *App) goals() ([]Goal, error) {
	rows, err := a.db.Query(`SELECT id,title,status,evidence,updated_at FROM goals ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Goal{}
	for rows.Next() {
		var g Goal
		if err := rows.Scan(&g.ID, &g.Title, &g.Status, &g.Evidence, &g.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	if len(out) == 0 {
		now := time.Now().UTC().Format(time.RFC3339)
		seeds := []Goal{{"GOAL-01", "Persistenter Core-Start", "umgesetzt", "process_start dauerhaft gespeichert", now}, {"GOAL-02", "Signalweg mit Fehlerpfad", "geprüft", "Signal() und Testfälle in main_test.go", now}, {"GOAL-03", "Echte Check-Anbindung", "offen", "PH-02 — nicht implementiert", now}}
		for _, g := range seeds {
			if _, err := a.db.Exec(`INSERT OR IGNORE INTO goals(id,title,status,evidence,updated_at) VALUES(?,?,?,?,?)`, g.ID, g.Title, g.Status, g.Evidence, g.UpdatedAt); err != nil {
				return nil, err
			}
		}
		return a.goals()
	}
	return out, rows.Err()
}
func (a *App) SetTheme(theme string) error {
	if !validThemes[theme] {
		return errors.New("invalid theme")
	}
	_, err := a.db.Exec(`INSERT INTO meta(key,value) VALUES('theme',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, theme)
	return err
}
func (a *App) SetGoalStatus(id, status, evidence string) error {
	if id == "" || !map[string]bool{"offen": true, "umgesetzt": true, "geprüft": true}[status] {
		return errors.New("invalid goal status")
	}
	evidence = sanitizeMessage(evidence)
	_, err := a.db.Exec(`UPDATE goals SET status=?,evidence=?,updated_at=? WHERE id=?`, status, evidence, time.Now().UTC().Format(time.RFC3339), id)
	if err == nil {
		err = a.record(Event{Source: "cockpit", EventType: "goal_status_changed", Status: "ok", Message: id + "=" + status})
	}
	return err
}
func (a *App) Health() string {
	b, _ := json.Marshal(map[string]string{"system": systemName, "core": coreName, "go": goruntime.Version()})
	return string(b)
}
