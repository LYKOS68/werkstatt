package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	_ "modernc.org/sqlite"
)

const (
	appName        = "LYKOS-GPT"
	coreName       = "HAWKING"
	schemaVersion  = 1
	maxSignalBytes = 8192
	eventLimit     = 500
	statusOK       = "OK"
	statusError    = "ERROR"
)

//go:embed all:frontend
var assets embed.FS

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
type Goal struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	Evidence  string `json:"evidence"`
	Timestamp string `json:"timestamp"`
}
type State struct {
	SystemID  string  `json:"system_id"`
	SessionID string  `json:"session_id"`
	DataPath  string  `json:"data_path"`
	Theme     string  `json:"theme"`
	Schema    int     `json:"schema"`
	Starts    int     `json:"starts"`
	Success   int     `json:"success"`
	Failures  int     `json:"failures"`
	Uptime    int64   `json:"uptime"`
	Events    []Event `json:"events"`
	Goals     []Goal  `json:"goals"`
	History   []Goal  `json:"history"`
}
type SignalResult struct {
	Words         int    `json:"words"`
	Status        string `json:"status"`
	CorrelationID string `json:"correlation_id"`
	Message       string `json:"message"`
}
type Core struct {
	mu            sync.Mutex
	db            *sql.DB
	path, session string
	started       time.Time
}

func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
func stamp() string { return time.Now().UTC().Format(time.RFC3339Nano) }
func openCore(path string) (*Core, error) {
	if err := os.MkdirAll(path, 0700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(path, "system.sqlite"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	c := &Core{db: db, path: path, started: time.Now()}
	if err = c.initialize(); err != nil {
		db.Close()
		return nil, err
	}
	return c, nil
}
func (c *Core) initialize() error {
	var err error
	c.session, err = newID()
	if err != nil {
		return err
	}
	if _, err = c.db.Exec(`PRAGMA busy_timeout=5000`); err != nil {
		return err
	}
	var version int
	if err = c.db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		return err
	}
	if version != 0 && version != schemaVersion {
		return errors.New("unsupported schema version")
	}
	tx, err := c.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{`CREATE TABLE IF NOT EXISTS settings(key TEXT PRIMARY KEY,value TEXT NOT NULL)`, `CREATE TABLE IF NOT EXISTS events(id TEXT PRIMARY KEY,timestamp TEXT NOT NULL,session_id TEXT NOT NULL,correlation_id TEXT NOT NULL,source TEXT NOT NULL,event_type TEXT NOT NULL,status TEXT NOT NULL,duration_ms INTEGER,message TEXT NOT NULL)`, `CREATE TABLE IF NOT EXISTS goals(id TEXT PRIMARY KEY,name TEXT NOT NULL,status TEXT NOT NULL,evidence TEXT NOT NULL,timestamp TEXT NOT NULL)`, `CREATE TABLE IF NOT EXISTS goal_history(seq INTEGER PRIMARY KEY AUTOINCREMENT,id TEXT NOT NULL,name TEXT NOT NULL,status TEXT NOT NULL,evidence TEXT NOT NULL,timestamp TEXT NOT NULL)`} {
		if _, err = tx.Exec(q); err != nil {
			return err
		}
	}
	id, err := newID()
	if err != nil {
		return err
	}
	for k, v := range map[string]string{"system_id": id, "theme": "red", "profile": "Roman / LYKOS"} {
		if _, err = tx.Exec(`INSERT OR IGNORE INTO settings VALUES(?,?)`, k, v); err != nil {
			return err
		}
	}
	for _, g := range []Goal{{ID: "G01", Name: "Deterministischer Signalweg"}, {ID: "G02", Name: "Persistenz ohne Datenverlust"}, {ID: "G03", Name: "Windows Desktop-Abnahme"}} {
		if _, err = tx.Exec(`INSERT OR IGNORE INTO goals VALUES(?,?,?,?,?)`, g.ID, g.Name, "offen", "", stamp()); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(fmt.Sprintf("PRAGMA user_version=%d", schemaVersion)); err != nil {
		return err
	}
	if err = c.appendEvent(tx, c.session, "runtime", "app.start", statusOK, "Process started", nil); err != nil {
		return err
	}
	return tx.Commit()
}
func (c *Core) appendEvent(tx *sql.Tx, correlation, source, kind, status, message string, duration *int64) error {
	id, err := newID()
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO events VALUES(?,?,?,?,?,?,?,?,?)`, id, stamp(), c.session, correlation, source, kind, status, duration, message)
	return err
}
func countWords(input string) (int, error) {
	if len(input) > maxSignalBytes {
		return 0, errors.New("Input exceeds limit")
	}
	words := strings.Fields(input)
	if len(words) == 0 {
		return 0, errors.New("Empty input")
	}
	return len(words), nil
}
func (c *Core) Signal(input string) (SignalResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	start := time.Now()
	id, err := newID()
	if err != nil {
		return SignalResult{}, err
	}
	tx, err := c.db.Begin()
	if err != nil {
		return SignalResult{}, err
	}
	defer tx.Rollback()
	if err = c.appendEvent(tx, id, "input", "signal.received", statusOK, "Input received", nil); err != nil {
		return SignalResult{}, err
	}
	words, validation := countWords(input)
	result := SignalResult{Words: words, Status: statusOK, CorrelationID: id, Message: "Word count"}
	if validation != nil {
		result.Status = statusError
		result.Message = validation.Error()
	} else {
		for _, step := range []string{"signal.validated", "signal.processed"} {
			if err = c.appendEvent(tx, id, coreName, step, statusOK, step, nil); err != nil {
				return SignalResult{}, err
			}
		}
	}
	duration := time.Since(start).Milliseconds()
	if err = c.appendEvent(tx, id, coreName, "signal.result", result.Status, result.Message, &duration); err != nil {
		return SignalResult{}, err
	}
	if err = tx.Commit(); err != nil {
		return SignalResult{}, err
	}
	return result, nil
}
func (c *Core) SetTheme(theme string) error {
	if theme != "red" && theme != "blue" && theme != "green" {
		return errors.New("invalid theme")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	tx, err := c.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`UPDATE settings SET value=? WHERE key='theme'`, theme); err != nil {
		return err
	}
	id, err := newID()
	if err != nil {
		return err
	}
	if err = c.appendEvent(tx, id, "settings", "theme.changed", statusOK, theme, nil); err != nil {
		return err
	}
	return tx.Commit()
}
func (c *Core) Navigate(view string) error {
	if strings.Contains(view, "|") || !strings.Contains("|cockpit|signal|events|usage|goals|diffs|checks|rap|blocks|prompts|sessions|automation|resources|settings|", "|"+view+"|") || view == "" {
		return errors.New("invalid view")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	tx, err := c.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	id, err := newID()
	if err != nil {
		return err
	}
	if err = c.appendEvent(tx, id, "frontend", "view.open", statusOK, view, nil); err != nil {
		return err
	}
	return tx.Commit()
}
func (c *Core) SetGoal(id, status, evidence string) error {
	if status != "offen" && status != "umgesetzt" && status != "geprüft" {
		return errors.New("invalid goal status")
	}
	if len(evidence) > 1024 {
		return errors.New("evidence too long")
	}
	if status == "geprüft" && strings.TrimSpace(evidence) == "" {
		return errors.New("evidence required")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	tx, err := c.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var name string
	if err = tx.QueryRow(`SELECT name FROM goals WHERE id=?`, id).Scan(&name); err != nil {
		return err
	}
	now := stamp()
	if _, err = tx.Exec(`UPDATE goals SET status=?,evidence=?,timestamp=? WHERE id=?`, status, evidence, now, id); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT INTO goal_history(id,name,status,evidence,timestamp) VALUES(?,?,?,?,?)`, id, name, status, evidence, now); err != nil {
		return err
	}
	cid, err := newID()
	if err != nil {
		return err
	}
	if err = c.appendEvent(tx, cid, "audit", "goal.changed", statusOK, id+": manual "+status, nil); err != nil {
		return err
	}
	return tx.Commit()
}
func (c *Core) Snapshot() (State, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := State{SessionID: c.session, DataPath: c.path, Schema: schemaVersion, Uptime: int64(time.Since(c.started).Seconds()), Events: []Event{}, Goals: []Goal{}, History: []Goal{}}
	for k, p := range map[string]*string{"theme": &s.Theme, "system_id": &s.SystemID} {
		if err := c.db.QueryRow(`SELECT value FROM settings WHERE key=?`, k).Scan(p); err != nil {
			return s, err
		}
	}
	for q, p := range map[string]*int{`SELECT count(*) FROM events WHERE event_type='app.start'`: &s.Starts, `SELECT count(DISTINCT correlation_id) FROM events WHERE event_type='signal.result' AND status='OK'`: &s.Success, `SELECT count(DISTINCT correlation_id) FROM events WHERE event_type='signal.result' AND status='ERROR'`: &s.Failures} {
		if err := c.db.QueryRow(q).Scan(p); err != nil {
			return s, err
		}
	}
	rows, err := c.db.Query(`SELECT * FROM events ORDER BY rowid DESC LIMIT ?`, eventLimit)
	if err != nil {
		return s, err
	}
	for rows.Next() {
		var e Event
		if err = rows.Scan(&e.ID, &e.Timestamp, &e.SessionID, &e.CorrelationID, &e.Source, &e.EventType, &e.Status, &e.DurationMS, &e.Message); err != nil {
			rows.Close()
			return s, err
		}
		s.Events = append(s.Events, e)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return s, err
	}
	for _, query := range []struct {
		q string
		p *[]Goal
	}{{`SELECT * FROM goals ORDER BY id`, &s.Goals}, {`SELECT id,name,status,evidence,timestamp FROM goal_history ORDER BY seq DESC LIMIT 500`, &s.History}} {
		r, err := c.db.Query(query.q)
		if err != nil {
			return s, err
		}
		for r.Next() {
			var g Goal
			if err = r.Scan(&g.ID, &g.Name, &g.Status, &g.Evidence, &g.Timestamp); err != nil {
				r.Close()
				return s, err
			}
			*query.p = append(*query.p, g)
		}
		err = r.Err()
		r.Close()
		if err != nil {
			return s, err
		}
	}
	return s, nil
}
func main() {
	root, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	c, err := openCore(filepath.Join(root, appName))
	if err != nil {
		log.Fatal(err)
	}
	defer c.db.Close()
	web, err := fs.Sub(assets, "frontend")
	if err != nil {
		log.Fatal(err)
	}
	err = wails.Run(&options.App{Title: appName, Width: 1200, Height: 800, MinWidth: 780, MinHeight: 540, AssetServer: &assetserver.Options{Assets: web}, Bind: []interface{}{c}, OnStartup: func(context.Context) {}})
	if err != nil {
		log.Fatal(err)
	}
}
