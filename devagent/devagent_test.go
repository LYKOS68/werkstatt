package devagent

import (
	"bufio"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/net/websocket"

	"github.com/LYKOS68/werkstatt/errlog"
)

// runPrompt sends one prompt over a real socket and waits for the build report that ends every run.
func runPrompt(t *testing.T, url, backend, text string) {
	t.Helper()
	ws, err := websocket.Dial(url, "", "http://localhost/")
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	if err := websocket.JSON.Send(ws, inMsg{Type: "prompt", Backend: backend, Text: text}); err != nil {
		t.Fatal(err)
	}
	for {
		var m outMsg
		if err := websocket.JSON.Receive(ws, &m); err != nil {
			t.Fatal(err)
		}
		// A start failure ends with status failed and no build report.
		if m.Type == "build" || m.Type == "status" && m.State == "failed" && m.Text != "" {
			return
		}
	}
}

func readLog(t *testing.T) []errlog.Entry {
	t.Helper()
	f, err := os.Open(errlog.File)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []errlog.Entry
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var e errlog.Entry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			t.Fatalf("broken line: %q", sc.Text())
		}
		out = append(out, e)
	}
	return out
}

// TestRunErrorsLogged: a CLI exiting non-zero is logged with output tail and no stack,
// a CLI that cannot start is logged with stack; both carry the prompt and the session snapshot.
func TestRunErrorsLogged(t *testing.T) {
	// bundle() and the build check read the repo root, as when started with go run . agent.
	wd, _ := os.Getwd()
	if err := os.Chdir(".."); err != nil {
		t.Fatal(err)
	}
	oldFile, oldBackends := errlog.File, backends
	errlog.File = filepath.Join(t.TempDir(), "errors.jsonl")
	backends = []backend{
		{Name: "agy", Available: true, cmd: "sh"},
		{Name: "opencode", Available: true, cmd: "werkstatt-no-such-cli"},
	}
	t.Cleanup(func() { os.Chdir(wd); errlog.File, backends = oldFile, oldBackends })

	srv := httptest.NewServer(websocket.Handler(session))
	defer srv.Close()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/"

	// agy gets "-p <bundle+prompt> --mode accept-edits"; sh reads -p as a script file that does not exist and exits 127.
	runPrompt(t, url, "agy", "Reim auf Licht")
	runPrompt(t, url, "opencode", "zweiter Versuch")

	log := readLog(t)
	if len(log) != 2 {
		t.Fatalf("%d lines, want 2: %+v", len(log), log)
	}
	exit, start := log[0], log[1]
	if exit.Source != "agent" || exit.Context["backend"] != "agy" || exit.Context["state"] != "failed" ||
		!strings.HasPrefix(exit.Error, "exit:") || exit.Payload != "Reim auf Licht" || len(exit.Stack) != 0 || len(exit.Output) == 0 {
		t.Fatalf("exit entry = %+v", exit)
	}
	if !strings.HasPrefix(start.Error, "start:") || start.Context["backend"] != "opencode" ||
		len(start.Stack) == 0 || !strings.Contains(start.Stack[0], "run") {
		t.Fatalf("start entry = %+v", start)
	}
	// The ring saw the first run before the second failed.
	r := start.Snapshot.Recent
	if len(r) == 0 || r[len(r)-1].What != "prompt agy" || r[len(r)-1].Result != "failed" {
		t.Fatalf("snapshot recent = %+v", r)
	}
	for _, e := range log {
		if b, _ := json.Marshal(e); strings.Contains(string(b), "token") {
			t.Fatalf("log line mentions a token: %s", b)
		}
	}
}
