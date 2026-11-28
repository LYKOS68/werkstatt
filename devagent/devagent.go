// Package devagent bridges the browser chat to coding CLIs over a WebSocket. Development only.
//
// It runs as its own process (main.go agent), so Air can restart the web server while a CLI
// is editing Go files without killing the CLI or the chat connection.
package devagent

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/net/websocket"

	"github.com/LYKOS68/werkstatt/errlog"
)

// backend is one CLI alias; use tells the chat what it is meant for.
type backend struct {
	Name      string `json:"name"`
	Label     string `json:"label"`
	Use       string `json:"use"`
	Available bool   `json:"available"`
	cmd       string
}

var backends = []backend{
	{Name: "claude", Label: "Claude Code", Use: "Architektur, mehrere Dateien", cmd: "claude"},
	{Name: "opencode", Label: "opencode", Use: "kleine Änderungen, lokale oder günstige Modelle", cmd: "opencode"},
	{Name: "agy", Label: "Antigravity", Use: "kleine bis mittlere Änderungen", cmd: "agy"},
}

// claudeTools limits Claude to file work, Go and JS checks and read-only git; everything else is denied in print mode.
const claudeTools = "Read,Edit,Write,Glob,Grep,Bash(go build:*),Bash(go vet:*),Bash(gofmt:*)," +
	"Bash(node --check:*),Bash(git status:*),Bash(git diff:*)"

// configFile lists the protocol files in load order (instructions); opencode reads it natively,
// the bridge turns the same list into the system prompt for the other CLIs.
const configFile = "opencode.json"

// formatHint is appended to every prompt: weaker models drop the JSON format of prime_directive.md §3
// on longer answers unless it is repeated next to the task.
const formatHint = "\n\n[Antwortformat: genau ein JSON-Objekt nach prime_directive.md §3, kein Text davor oder danach.]"

// maxArg stays below Linux MAX_ARG_STRLEN (128 KiB), since the bundle is passed as one argument.
const maxArg = 120 * 1024

// bundle concatenates the protocol files in load order; it is rebuilt per run, so protocol edits apply at once.
func bundle() (string, error) {
	data, err := os.ReadFile(configFile)
	if err != nil {
		return "", err
	}
	var cfg struct {
		Instructions []string `json:"instructions"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return "", fmt.Errorf("%s: %w", configFile, err)
	}
	if len(cfg.Instructions) == 0 {
		return "", fmt.Errorf("%s: instructions is empty", configFile)
	}
	var b strings.Builder
	b.WriteString("# Systemprompt-Bündel: Ladeschritte 0–6, bereits geladen. Nicht erneut lesen.\n")
	for _, path := range cfg.Instructions {
		text, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "\n=== %s ===\n%s\n", path, text)
	}
	if b.Len() > maxArg {
		return "", fmt.Errorf("bundle has %d bytes, limit %d", b.Len(), maxArg)
	}
	return b.String(), nil
}

// complexHints route a prompt to Claude in auto mode; everything else goes to the cheaper backend.
var complexHints = []string{"architektur", "manifest", "refactor", "umbau", "struktur", "package", "paket", "api", "main.go", "go-", "backend", "mehrere dateien"}

// claudeSession keeps one Claude conversation per agent process, so follow-up prompts have context.
var claudeSession = struct {
	sync.Mutex
	id      string
	started bool
}{id: newUUID()}

type inMsg struct {
	Type    string `json:"type"` // prompt, cancel, read
	Backend string `json:"backend"`
	Text    string `json:"text"`
	Path    string `json:"path"`
}

type outMsg struct {
	Type     string    `json:"type"` // hello, status, output, changes, build, file, error
	Backend  string    `json:"backend,omitempty"`
	State    string    `json:"state,omitempty"`  // running, done, failed, cancelled, ok, fail
	Stream   string    `json:"stream,omitempty"` // stdout, stderr
	Text     string    `json:"text,omitempty"`
	Path     string    `json:"path,omitempty"`
	Files    []string  `json:"files,omitempty"`
	Backends []backend `json:"backends,omitempty"`
}

// conn serializes writes: websocket.Conn is not safe for concurrent senders.
type conn struct {
	mu sync.Mutex
	ws *websocket.Conn
}

func (c *conn) send(m outMsg) {
	c.mu.Lock()
	defer c.mu.Unlock()
	websocket.JSON.Send(c.ws, m)
}

func (c *conn) fail(text string) { c.send(outMsg{Type: "error", Text: text}) }

// recent records every run and read of this bridge process (session snapshot), 32 entries in fixed memory.
var recent = errlog.NewRing(32)

// tailSize is how many output lines a failed run keeps for the log; the end of stderr usually names the cause.
const tailSize = 20

// runState is the context carrier of one CLI run: pipe writes the output tail, the error log reads it.
// mu guards tail, since stdout and stderr are read by two goroutines.
type runState struct {
	mu      sync.Mutex
	backend string
	tail    []string
}

func (rs *runState) keep(line string) {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if len(line) > 300 {
		line = line[:300]
	}
	rs.tail = append(rs.tail, line)
	if len(rs.tail) > tailSize {
		rs.tail = rs.tail[len(rs.tail)-tailSize:]
	}
}

// logRun writes one failed or crashed run to data/errors.jsonl. The prompt goes in as payload,
// the agent token never does. withStack is for unexpected failures (start, bundle, panic);
// a CLI that exits non-zero is an external failure, its output tail says more than our stack.
func logRun(m inMsg, rs *runState, state string, cause string, stack []string, panicked bool) {
	rs.mu.Lock()
	tail := append([]string{}, rs.tail...)
	rs.mu.Unlock()
	claudeSession.Lock()
	sid := claudeSession.id
	claudeSession.Unlock()
	e := errlog.Entry{
		Source: "agent", Error: cause, Panic: panicked, Output: tail, Stack: stack,
		Context:  map[string]string{"type": m.Type, "backend": rs.backend, "state": state, "claude_session": sid, "prompt_chars": fmt.Sprint(len(m.Text))},
		Snapshot: errlog.Take(recent),
	}
	e.SetPayload([]byte(m.Text))
	errlog.Append(e)
}

// Serve starts the agent bridge; addr should be a loopback address. A broken bundle stops the start.
func Serve(addr string) error {
	if _, err := bundle(); err != nil {
		return fmt.Errorf("INIT_FAILED: %w", err)
	}
	for i := range backends {
		_, err := exec.LookPath(backends[i].cmd)
		backends[i].Available = err == nil
	}
	token, err := loadToken()
	if err != nil {
		return fmt.Errorf("INIT_FAILED: %w", err)
	}
	fmt.Fprintln(os.Stderr, "agent: Token bereit, die Seite holt es über /api/agent-token")
	srv := websocket.Server{Handshake: handshake(token), Handler: websocket.Handler(session)}
	mux := http.NewServeMux()
	mux.Handle("GET /agent", srv)
	return http.ListenAndServe(addr, mux)
}

// checkOrigin only admits pages served from this machine; any other site could otherwise drive the CLIs.
func checkOrigin(_ *websocket.Config, r *http.Request) error {
	u, err := url.Parse(r.Header.Get("Origin"))
	if err != nil || (u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1") {
		return errors.New("origin not allowed")
	}
	return nil
}

// handshake admits a socket only with a local origin and the agent token; the origin check alone
// would still let any local process or browser tab on this machine drive the CLIs.
func handshake(token string) func(*websocket.Config, *http.Request) error {
	return func(cfg *websocket.Config, r *http.Request) error {
		if err := checkOrigin(cfg, r); err != nil {
			return err
		}
		if subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("token")), []byte(token)) != 1 {
			return errors.New("token invalid")
		}
		return nil
	}
}

func tokenPath() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "werkstatt", "agent.token"), err
}

// ReadToken returns the agent token without creating it; the web server hands it to its own page,
// which other sites cannot read because the response carries no CORS header.
func ReadToken() (string, error) {
	if t := os.Getenv("WERKSTATT_TOKEN"); t != "" {
		return t, nil
	}
	path, err := tokenPath()
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if t := strings.TrimSpace(string(b)); len(t) >= 32 {
		return t, nil
	}
	return "", errors.New("agent token too short")
}

// loadToken keeps one random token in the user config dir, so it survives restarts.
func loadToken() (string, error) {
	if t, err := ReadToken(); err == nil {
		return t, nil
	}
	path, err := tokenPath()
	if err != nil {
		return "", err
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	t := hex.EncodeToString(b)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	return t, os.WriteFile(path, []byte(t+"\n"), 0o600)
}

// session reads commands until the socket closes; at most one CLI run per connection at a time.
func session(ws *websocket.Conn) {
	c := &conn{ws: ws}
	c.send(outMsg{Type: "hello", Backends: backends})
	var running atomic.Bool
	cancel := context.CancelFunc(func() {})
	defer func() { cancel() }()
	for {
		var m inMsg
		if err := websocket.JSON.Receive(ws, &m); err != nil {
			return
		}
		switch m.Type {
		case "prompt":
			if !running.CompareAndSwap(false, true) {
				c.fail("es läuft bereits ein Auftrag")
				continue
			}
			ctx, stop := context.WithCancel(context.Background())
			cancel = stop
			go func() {
				defer running.Store(false)
				defer stop()
				// A panic in a run would otherwise kill the whole bridge and every open chat.
				defer func() {
					if v := recover(); v != nil {
						logRun(m, &runState{backend: m.Backend}, "panic", fmt.Sprint(v), errlog.Stack(1), true)
						c.send(outMsg{Type: "status", Backend: m.Backend, State: "failed", Text: "internal error"})
					}
				}()
				c.run(ctx, m)
			}()
		case "cancel":
			cancel()
		case "read":
			begin := time.Now()
			recent.Add(begin, "read "+m.Path, c.read(m.Path))
		default:
			c.fail("unknown message type")
		}
	}
}

func route(text string) string {
	t := strings.ToLower(text)
	for _, h := range complexHints {
		if strings.Contains(t, h) {
			return "claude"
		}
	}
	if len(t) > 300 {
		return "claude"
	}
	return "opencode"
}

// argsFor builds the CLI call; opencode gets the bundle from opencode.json itself.
func argsFor(name, prompt, system string) []string {
	switch name {
	case "claude":
		claudeSession.Lock()
		defer claudeSession.Unlock()
		flag := "--session-id"
		if claudeSession.started {
			flag = "--resume"
		}
		claudeSession.started = true
		return []string{"-p", prompt, flag, claudeSession.id, "--permission-mode", "acceptEdits",
			"--allowedTools", claudeTools, "--append-system-prompt", system}
	case "opencode":
		args := []string{"run", prompt}
		if m := os.Getenv("WERKSTATT_OPENCODE_MODEL"); m != "" { // e.g. ollama/qwen2.5-coder
			args = append(args, "-m", m)
		}
		return args
	default: // agy
		return []string{"-p", system + "\n=== Auftrag ===\n" + prompt, "--mode", "accept-edits"}
	}
}

// run starts the CLI in its own process group, so cancel also stops the tools it spawned.
func (c *conn) run(ctx context.Context, m inMsg) {
	name := m.Backend
	if name == "" || name == "auto" {
		name = route(m.Text)
	}
	var b *backend
	for i := range backends {
		if backends[i].Name == name {
			b = &backends[i]
		}
	}
	if b == nil || !b.Available {
		c.fail(fmt.Sprintf("backend %q not available", name))
		return
	}
	begin, rs := time.Now(), &runState{backend: name}
	system, err := bundle()
	if err != nil {
		logRun(m, rs, "failed", "INIT_FAILED: "+err.Error(), errlog.Stack(0), false)
		recent.Add(begin, "prompt "+name, "failed")
		c.send(outMsg{Type: "status", Backend: name, State: "failed", Text: "INIT_FAILED: " + err.Error()})
		return
	}
	c.send(outMsg{Type: "status", Backend: name, State: "running"})
	before := snapshot()
	cmd := exec.CommandContext(ctx, b.cmd, argsFor(name, m.Text+formatHint, system)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		logRun(m, rs, "failed", "start: "+err.Error(), errlog.Stack(0), false)
		recent.Add(begin, "prompt "+name, "failed")
		c.send(outMsg{Type: "status", Backend: name, State: "failed", Text: err.Error()})
		return
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go c.pipe(&wg, rs, "stdout", stdout)
	go c.pipe(&wg, rs, "stderr", stderr)
	wg.Wait()
	err = cmd.Wait()
	state := "done"
	switch {
	case ctx.Err() != nil:
		state = "cancelled"
	case err != nil:
		state = "failed"
		logRun(m, rs, state, "exit: "+err.Error(), nil, false)
	}
	recent.Add(begin, "prompt "+name, state)
	c.send(outMsg{Type: "status", Backend: name, State: state})
	c.report(before)
}

// ansi matches terminal color and cursor codes, which some CLIs print even without a TTY.
var ansi = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

func (c *conn) pipe(wg *sync.WaitGroup, rs *runState, stream string, r io.Reader) {
	defer wg.Done()
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		if line := ansi.ReplaceAllString(sc.Text(), ""); strings.TrimSpace(line) != "" {
			rs.keep(line)
			c.send(outMsg{Type: "output", Stream: stream, Text: line})
		}
	}
}

// snapshot records size and modification time of every repo file outside .git.
func snapshot() map[string]string {
	m := map[string]string{}
	filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.Name() == ".git" && d.IsDir() {
			return filepath.SkipDir
		}
		if info, err := d.Info(); err == nil && !d.IsDir() {
			m[path] = fmt.Sprint(info.Size(), info.ModTime().UnixNano())
		}
		return nil
	})
	return m
}

// report sends the files the run created, changed or deleted, and whether the module still builds.
func (c *conn) report(before map[string]string) {
	after, files := snapshot(), []string{}
	for path, v := range after {
		if before[path] != v {
			files = append(files, path)
		}
	}
	for path := range before {
		if _, ok := after[path]; !ok {
			files = append(files, path+" (gelöscht)")
		}
	}
	sort.Strings(files)
	c.send(outMsg{Type: "changes", Files: files})
	build, err := exec.Command("go", "build", "-o", os.DevNull, ".").CombinedOutput()
	state := "ok"
	if err != nil {
		state = "fail"
	}
	c.send(outMsg{Type: "build", State: state, Text: string(build)})
}

// read returns one repo file; docs/ stays closed (DOCS_READ_BLOCK in the manifest), as do .git and paths outside.
// The result ("ok", "denied", "unreadable") goes into the session ring; refusals are expected and not logged as errors.
func (c *conn) read(p string) string {
	clean := filepath.Clean(p)
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") ||
		clean == "docs" || strings.HasPrefix(clean, "docs/") || strings.HasPrefix(clean, ".git") {
		c.fail("path not allowed")
		return "denied"
	}
	info, err := os.Stat(clean)
	if err != nil || info.IsDir() || info.Size() > 200*1024 {
		c.fail("file not readable or larger than 200 KB")
		return "unreadable"
	}
	data, err := os.ReadFile(clean)
	if err != nil {
		c.fail("file not readable")
		return "unreadable"
	}
	c.send(outMsg{Type: "file", Path: clean, Text: string(data)})
	return "ok"
}

func newUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = b[6]&0x0f | 0x40 // version 4
	b[8] = b[8]&0x3f | 0x80 // RFC 4122 variant
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
