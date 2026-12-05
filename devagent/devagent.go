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

	"golang.org/x/net/websocket"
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

type inMsg struct {
	Type    string `json:"type"` // prompt, cancel, read, chat, new
	Chat    string `json:"chat"`
	Backend string `json:"backend"`
	Text    string `json:"text"`
	Path    string `json:"path"`
}

type outMsg struct {
	Type     string    `json:"type"` // hello, history, user, status, output, changes, build, file, error
	Chat     string    `json:"chat,omitempty"`
	Backend  string    `json:"backend,omitempty"`
	State    string    `json:"state,omitempty"`  // running, done, failed, cancelled, ok, fail
	Stream   string    `json:"stream,omitempty"` // stdout, stderr
	Text     string    `json:"text,omitempty"`
	Path     string    `json:"path,omitempty"`
	Files    []string  `json:"files,omitempty"`
	Backends []backend `json:"backends,omitempty"`
	Entries  []outMsg  `json:"entries,omitempty"`
}

// chatRecord is one conversation: bound to one backend and one native CLI session, so follow-ups
// resume that session instead of resending the history. Entries are only for redisplay in the page.
type chatRecord struct {
	ID      string   `json:"id"`
	Backend string   `json:"backend,omitempty"`
	Session string   `json:"session,omitempty"`
	Entries []outMsg `json:"entries"`
	mu      sync.Mutex
}

// add records a message; consecutive output lines of one stream become one entry, like in the page.
func (r *chatRecord) add(m outMsg) {
	r.mu.Lock()
	defer r.mu.Unlock()
	m.Chat = ""
	if n := len(r.Entries); n > 0 && m.Type == "output" && r.Entries[n-1].Type == "output" && r.Entries[n-1].Stream == m.Stream {
		r.Entries[n-1].Text += "\n" + m.Text
		return
	}
	r.Entries = append(r.Entries, m)
}

var chatIDPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// chatFiles serializes reads and writes of chat files across all connections.
var chatFiles sync.Mutex

// busyChats allows one CLI run per chat, also across browser tabs on the same chat.
var busyChats = struct {
	sync.Mutex
	m map[string]bool
}{m: map[string]bool{}}

func lockChat(id string) bool {
	busyChats.Lock()
	defer busyChats.Unlock()
	if busyChats.m[id] {
		return false
	}
	busyChats.m[id] = true
	return true
}

func unlockChat(id string) {
	busyChats.Lock()
	defer busyChats.Unlock()
	delete(busyChats.m, id)
}

func chatBusy(id string) bool {
	busyChats.Lock()
	defer busyChats.Unlock()
	return busyChats.m[id]
}

// chatPath keeps chats next to the agent token, outside the repo, so snapshot() never reports them.
func chatPath(id string) (string, error) {
	if !chatIDPattern.MatchString(id) {
		return "", fmt.Errorf("invalid chat id %q", id)
	}
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "werkstatt", "chats", id+".json"), err
}

// loadChat reads one chat; a missing file is reported as fs.ErrNotExist.
func loadChat(id string) (*chatRecord, error) {
	path, err := chatPath(id)
	if err != nil {
		return nil, err
	}
	chatFiles.Lock()
	data, err := os.ReadFile(path)
	chatFiles.Unlock()
	if err != nil {
		return nil, err
	}
	r := &chatRecord{}
	if err := json.Unmarshal(data, r); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if r.ID != id {
		return nil, fmt.Errorf("%s: id mismatch", path)
	}
	return r, nil
}

// saveChat writes to a temp file and renames it, so a crash never leaves a half-written chat.
func saveChat(r *chatRecord) error {
	path, err := chatPath(r.ID)
	if err != nil {
		return err
	}
	r.mu.Lock()
	data, err := json.MarshalIndent(r, "", " ")
	r.mu.Unlock()
	if err != nil {
		return err
	}
	chatFiles.Lock()
	defer chatFiles.Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), r.ID+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func newChat() (*chatRecord, error) {
	r := &chatRecord{ID: newUUID(), Entries: []outMsg{}}
	return r, saveChat(r)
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

// emit sends a message of a chat run and records it in the chat.
func (c *conn) emit(r *chatRecord, m outMsg) {
	r.add(m)
	m.Chat = r.ID
	c.send(m)
}

// openChat sends a chat's history; an empty or unknown id gets a fresh chat, and an unknown one is said so.
func (c *conn) openChat(id string, fresh bool) {
	var r *chatRecord
	var err error
	note := ""
	if id != "" && !fresh {
		r, err = loadChat(id)
		if errors.Is(err, fs.ErrNotExist) {
			note = fmt.Sprintf("Chat %s nicht gefunden, neuer Chat angelegt", id)
		} else if err != nil {
			c.fail("Chat nicht lesbar: " + err.Error())
			return
		}
	}
	if r == nil {
		if r, err = newChat(); err != nil {
			c.fail("Chat nicht speicherbar: " + err.Error())
			return
		}
	}
	state := ""
	if chatBusy(r.ID) {
		state = "running"
	}
	c.send(outMsg{Type: "history", Chat: r.ID, Backend: r.Backend, State: state, Entries: r.Entries})
	if note != "" {
		c.fail(note)
	}
}

// Serve starts the agent bridge; addr should be a loopback address. A broken bundle stops the start.
func Serve(addr string) error {
	if _, err := bundle(); err != nil {
		return fmt.Errorf("INIT_FAILED: %w", err)
	}
	for i := range backends {
		path, err := exec.LookPath(backends[i].cmd)
		backends[i].Available = err == nil
		if err == nil {
			backends[i].cmd = resolveCLI(path)
			fmt.Fprintf(os.Stderr, "agent: %s → %s\n", backends[i].Name, backends[i].cmd)
		}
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
				c.run(ctx, m)
			}()
		case "cancel":
			cancel()
		case "read":
			c.read(m.Path)
		case "chat":
			c.openChat(m.Chat, false)
		case "new":
			c.openChat("", true)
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

// argsFor builds the CLI call; all three print JSON events, so the bridge learns the native session id.
// A non-empty session resumes it; the history is never sent again. opencode gets the bundle from opencode.json itself.
func argsFor(name, prompt, system, session string) []string {
	switch name {
	case "claude":
		args := []string{"-p", prompt, "--output-format", "stream-json", "--verbose", "--permission-mode", "acceptEdits",
			"--allowedTools", claudeTools, "--append-system-prompt", system}
		if session != "" {
			args = append(args, "--resume", session)
		}
		return args
	case "opencode":
		args := []string{"run", prompt, "--format", "json"}
		if session != "" {
			args = append(args, "-s", session)
		}
		if m := os.Getenv("WERKSTATT_OPENCODE_MODEL"); m != "" { // e.g. ollama/qwen2.5-coder
			args = append(args, "-m", m)
		}
		return args
	default: // agy
		args := []string{"-p", system + "\n=== Auftrag ===\n" + prompt, "--mode", "accept-edits", "--output-format", "stream-json"}
		if session != "" {
			args = append(args, "--conversation", session)
		}
		return args
	}
}

// run starts the CLI in its own process group, so cancel also stops the tools it spawned.
// A chat is bound to the backend of its first prompt; auto decides only then.
func (c *conn) run(ctx context.Context, m inMsg) {
	r, err := loadChat(m.Chat)
	if err != nil {
		c.fail("Chat nicht lesbar: " + err.Error())
		return
	}
	if !lockChat(r.ID) {
		c.fail("in diesem Chat läuft bereits ein Auftrag")
		return
	}
	defer unlockChat(r.ID)
	name := r.Backend
	switch {
	case name == "" && (m.Backend == "" || m.Backend == "auto"):
		name = route(m.Text)
	case name == "":
		name = m.Backend
	case m.Backend != "" && m.Backend != "auto" && m.Backend != name:
		c.fail(fmt.Sprintf("Chat ist an %s gebunden; für %s einen neuen Chat starten", name, m.Backend))
		return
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
	system, err := bundle()
	if err != nil {
		c.send(outMsg{Type: "status", Chat: r.ID, Backend: name, State: "failed", Text: "INIT_FAILED: " + err.Error()})
		return
	}
	r.Backend = name
	resume := r.Session
	r.add(outMsg{Type: "user", Text: m.Text})
	note := "neue Sitzung"
	if resume != "" {
		note = "Sitzung " + resume
	}
	c.emit(r, outMsg{Type: "status", Backend: name, State: "running", Text: note})
	if err := saveChat(r); err != nil {
		c.emit(r, outMsg{Type: "status", Backend: name, State: "failed", Text: "Chat nicht speicherbar: " + err.Error()})
		return
	}
	defer func() {
		if err := saveChat(r); err != nil {
			c.fail("Chat nicht speicherbar: " + err.Error())
		}
	}()
	before := snapshot()
	cmd := exec.CommandContext(ctx, b.cmd, argsFor(name, m.Text+formatHint, system, resume)...)
	setProcessGroup(cmd)
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		c.emit(r, outMsg{Type: "status", Backend: name, State: "failed", Text: err.Error()})
		return
	}
	var wg sync.WaitGroup
	var got string
	wg.Add(2)
	go func() { defer wg.Done(); got = c.events(r, name, stdout) }()
	go c.pipe(&wg, r, "stderr", stderr)
	wg.Wait()
	err = cmd.Wait()
	state, text := "done", ""
	switch {
	case ctx.Err() != nil:
		state = "cancelled"
	case err != nil:
		state = "failed"
	}
	// The session mapping never changes silently: a missing or different id is reported, not replaced.
	switch {
	case resume == "" && got != "":
		r.Session = got
	case resume != "" && got == "" && state != "cancelled":
		state, text = "failed", fmt.Sprintf("Resume fehlgeschlagen: %s hat Sitzung %s nicht fortgesetzt; Kontext nur in einem neuen Chat", name, resume)
	case resume != "" && got != "" && got != resume:
		text = fmt.Sprintf("%s meldet Sitzung %s statt %s; Zuordnung bleibt bei %s", name, got, resume, resume)
	case resume == "" && got == "" && state != "cancelled":
		state, text = "failed", "keine Sitzung angelegt; nächste Nachricht startet eine neue Sitzung"
	}
	c.emit(r, outMsg{Type: "status", Backend: name, State: state, Text: text})
	c.report(r, before)
}

// ansi matches terminal color and cursor codes, which some CLIs print even without a TTY.
var ansi = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

func (c *conn) pipe(wg *sync.WaitGroup, r *chatRecord, stream string, rd io.Reader) {
	defer wg.Done()
	sc := bufio.NewScanner(rd)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		c.line(r, stream, sc.Text())
	}
}

func (c *conn) line(r *chatRecord, stream, text string) {
	for _, l := range strings.Split(ansi.ReplaceAllString(text, ""), "\n") {
		if strings.TrimSpace(l) != "" {
			c.emit(r, outMsg{Type: "output", Stream: stream, Text: strings.TrimRight(l, "\r")})
		}
	}
}

// cliEvent holds the fields of the three JSON event formats the bridge needs:
// claude stream-json (type/subtype/session_id/result), opencode json (sessionID/part), agy stream-json (event/conversation_id).
type cliEvent struct {
	Type      string          `json:"type"`
	Subtype   string          `json:"subtype"`
	SessionID string          `json:"session_id"`
	Result    json.RawMessage `json:"result"`
	IsError   bool            `json:"is_error"`
	OCSession string          `json:"sessionID"`
	Part      struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"part"`
	Error          json.RawMessage `json:"error"`
	Event          string          `json:"event"`
	ConversationID string          `json:"conversation_id"`
	StepUpdate     struct {
		StepType  string `json:"step_type"`
		TextDelta string `json:"text_delta"`
	} `json:"step_update"`
}

// events turns the CLI's JSON events into chat lines and returns the session id the CLI confirmed.
// Only a start event counts as confirmation; claude and agy also name the requested id in a failed result.
func (c *conn) events(r *chatRecord, name string, rd io.Reader) string {
	sc := bufio.NewScanner(rd)
	sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
	session, pending := "", ""
	for sc.Scan() {
		var ev cliEvent
		if err := json.Unmarshal(sc.Bytes(), &ev); err != nil {
			c.line(r, "stdout", sc.Text())
			continue
		}
		switch name {
		case "claude":
			if ev.Type == "system" && ev.Subtype == "init" {
				session = ev.SessionID
			}
			if ev.Type == "result" {
				var s string
				if json.Unmarshal(ev.Result, &s) == nil && s != "" {
					stream := "stdout"
					if ev.IsError {
						stream = "stderr"
					}
					c.line(r, stream, s)
				}
			}
		case "opencode":
			if session == "" && ev.OCSession != "" {
				session = ev.OCSession
			}
			if ev.Type == "text" {
				c.line(r, "stdout", ev.Part.Text)
			}
			if ev.Type == "error" {
				c.line(r, "stderr", string(ev.Error))
			}
		default: // agy streams text deltas; complete lines are sent as they arrive
			if ev.Event == "init" {
				session = ev.ConversationID
			}
			if ev.StepUpdate.StepType == "agent_response" && ev.StepUpdate.TextDelta != "" {
				pending += ev.StepUpdate.TextDelta
				if i := strings.LastIndex(pending, "\n"); i >= 0 {
					c.line(r, "stdout", pending[:i])
					pending = pending[i+1:]
				}
			}
			if ev.Event == "result" {
				var res struct {
					Status string `json:"status"`
					Error  string `json:"error"`
				}
				if json.Unmarshal(ev.Result, &res) == nil && res.Error != "" {
					c.line(r, "stderr", res.Error)
				}
			}
		}
	}
	c.line(r, "stdout", pending)
	if err := sc.Err(); err != nil {
		c.line(r, "stderr", "Ausgabe nicht lesbar: "+err.Error())
	}
	return session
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
func (c *conn) report(r *chatRecord, before map[string]string) {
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
	c.emit(r, outMsg{Type: "changes", Files: files})
	build, err := exec.Command("go", "build", "-o", os.DevNull, ".").CombinedOutput()
	state := "ok"
	if err != nil {
		state = "fail"
	}
	c.emit(r, outMsg{Type: "build", State: state, Text: string(build)})
}

// read returns one repo file; docs/ stays closed (DOCS_READ_BLOCK in the manifest), as do .git and paths outside.
func (c *conn) read(p string) {
	clean := filepath.Clean(p)
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") ||
		clean == "docs" || strings.HasPrefix(clean, "docs/") || strings.HasPrefix(clean, ".git") {
		c.fail("path not allowed")
		return
	}
	info, err := os.Stat(clean)
	if err != nil || info.IsDir() || info.Size() > 200*1024 {
		c.fail("file not readable or larger than 200 KB")
		return
	}
	data, err := os.ReadFile(clean)
	if err != nil {
		c.fail("file not readable")
		return
	}
	c.send(outMsg{Type: "file", Path: clean, Text: string(data)})
}

func newUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = b[6]&0x0f | 0x40 // version 4
	b[8] = b[8]&0x3f | 0x80 // RFC 4122 variant
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
