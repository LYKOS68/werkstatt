//go:build !nosqlite

package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Real SQLite: restart persistence, schema guard, corrupt-file guard. Runs locally with the driver.

func openCore(t *testing.T, path string) (*Core, *sqliteStore) {
	t.Helper()
	st, err := openSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	c, err := NewCore(st, time.Now, newRandomID, filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	return c, st
}

func TestSQLiteRestartKeepsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), dbFileName)
	c1, st1 := openCore(t, path)
	if err := c1.RecordStart(time.Millisecond); err != nil {
		t.Fatal(err)
	}
	res, err := c1.ProcessSignal("tief in meiner Brust")
	if err != nil || !res.OK {
		t.Fatal(res, err)
	}
	if err := c1.SetTheme("BLUE"); err != nil {
		t.Fatal(err)
	}
	if _, err := c1.TransitionGoal("G-02", GoalImplemented, ""); err != nil {
		t.Fatal(err)
	}
	systemID := c1.meta.SystemID
	st1.Close()

	c2, st2 := openCore(t, path)
	defer st2.Close()
	if c2.meta.SystemID != systemID {
		t.Fatal("system id changed across restart")
	}
	evs, err := st2.ListEvents(EventFilter{Limit: 100})
	if err != nil || len(eventsByCorrelation(evs, res.CorrelationID)) != 4 {
		t.Fatalf("events lost: %d %v", len(evs), err)
	}
	if th, _ := c2.Theme(); th != "BLUE" {
		t.Fatalf("theme %s", th)
	}
	gs, _ := st2.Goals()
	if g, _ := findGoal(gs, "G-02"); g.Status != GoalImplemented {
		t.Fatalf("goal status %s", g.Status)
	}
	if _, err := st2.ApplyTransition(GoalTransition{GoalID: "G-02", From: GoalOpen, To: GoalVerified}); !errors.Is(err, ErrStaleStatus) {
		t.Fatalf("stale transition accepted: %v", err)
	}
}

func TestSQLiteRejectsNewerSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), dbFileName)
	_, st := openCore(t, path)
	if _, err := st.db.Exec(`UPDATE meta SET value = '99' WHERE key = ?`, metaSchemaVersion); err != nil {
		t.Fatal(err)
	}
	st.Close()
	st2, err := openSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()
	if _, err := NewCore(st2, time.Now, newRandomID, ""); !errors.Is(err, ErrSchemaTooNew) {
		t.Fatalf("want schema error, got %v", err)
	}
}

func TestSQLiteDoesNotOverwriteGarbage(t *testing.T) {
	path := filepath.Join(t.TempDir(), dbFileName)
	garbage := []byte("this is not a sqlite database, keep me")
	if err := os.WriteFile(path, garbage, filePerm); err != nil {
		t.Fatal(err)
	}
	if _, _, err := startCore(path, filepath.Dir(path)); err == nil {
		t.Fatal("garbage file accepted")
	}
	after, _ := os.ReadFile(path)
	if string(after) != string(garbage) {
		t.Fatal("defect data was overwritten")
	}
}
