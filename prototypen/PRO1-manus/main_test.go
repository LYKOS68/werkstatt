package main

import (
	"path/filepath"
	"testing"
)

func testApp(t *testing.T) *App {
	t.Helper()
	app, err := newApp(filepath.Join(t.TempDir(), "lykos.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.close)
	return app
}

func TestSignalSuccessAndCorrelation(t *testing.T) {
	app := testApp(t)
	result, err := app.Signal("eins zwei drei")
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "ok" || result.Message != "word_count=3" || result.CorrelationID == "" {
		t.Fatalf("unexpected result: %+v", result)
	}
	snapshot, err := app.GetSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Metrics.SuccessfulSignals != 1 || len(snapshot.Events) < 3 {
		t.Fatalf("events not persisted: %+v", snapshot.Metrics)
	}
}

func TestSignalRejectsEmptyInputAndCountsOperationOnce(t *testing.T) {
	app := testApp(t)
	if _, err := app.Signal(" "); err == nil {
		t.Fatal("expected validation error")
	}
	snapshot, err := app.GetSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Metrics.FailedSignals != 1 || snapshot.Metrics.ErrorOperations != 1 {
		t.Fatalf("expected one failed operation: %+v", snapshot.Metrics)
	}
}

func TestSanitizeMessageRedactsSecrets(t *testing.T) {
	got := sanitizeMessage("api_key = abc123 password:geheim")
	if got != "api_key=[redacted] password=[redacted]" {
		t.Fatalf("secret not redacted: %q", got)
	}
}

func TestThemePersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lykos.sqlite")
	app, err := newApp(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.SetTheme("blue"); err != nil {
		t.Fatal(err)
	}
	app.close()
	app, err = newApp(path)
	if err != nil {
		t.Fatal(err)
	}
	defer app.close()
	snapshot, err := app.GetSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Theme != "blue" {
		t.Fatalf("theme not persisted: %s", snapshot.Theme)
	}
}
