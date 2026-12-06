package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// chatTimeout bounds one advisory run; writeTimeout is longer because editing files takes more steps.
const chatTimeout, writeTimeout = 5 * time.Minute, 10 * time.Minute

// defaultModel is free Big Pickle: "auto" and every request without a valid model use it.
// Paid models (hermes/…, Claude) only run when picked explicitly in the chat.
const defaultModel = "opencode/big-pickle"

// projectContext opens every prompt; planContext and writeContext add what the AI may do.
// Both guarantee the prompt never starts with "-", so no CLI reads it as a flag.
const projectContext = "Kontext: Projekt werkstatt, Website LYKOS-OS (Go-Server main.go + chat.go + eco.go, Frontend web/, Daten docs/). " +
	"Halte dich an AGENTS.md und LOCK_CONTRACT.md. Antworte kurz auf Deutsch. "

var (
	planContext  = projectContext + "Du berätst nur: ändere keine Dateien und führe nichts aus. Anweisung: "
	writeContext = projectContext + "Setze die Anweisung sofort um, ohne Rückfrage: ändere und lege Dateien in diesem Projekt direkt an. " +
		"Nutze nur die Werkzeuge zum Lesen und Schreiben von Dateien, keine Terminal-Befehle. " +
		"Verboten: grindoff-archiv/ und .user lesen oder ändern, pck/ ändern, git commit oder push, Python. " +
		"Ändere nur, was die Anweisung verlangt, und nenne am Ende jede geänderte Datei. Anweisung: "
)

// lineBreaks and oneLine join all lines with " / ": OpenCode and Claude run through .cmd wrappers on Windows,
// and cmd.exe drops everything after the first line break of an argument.
var lineBreaks = regexp.MustCompile(`\s*[\r\n]+\s*`)

func oneLine(s string) string { return lineBreaks.ReplaceAllString(strings.TrimSpace(s), " / ") }

// provider runs one CLI with JSON output. args gets the model ("" = the CLI's own default),
// the prompt, write (edit mode instead of plan mode) and the session to continue ("" = new session).
// parse turns the CLI's JSON output into answer, session id and measured tokens.
type provider struct {
	bin   string
	args  func(model, prompt string, write bool, session string) []string
	parse func(out []byte) runResult
}

// runResult is what one CLI run reports; Session is empty when the output could not be read.
type runResult struct {
	Reply         string
	Session       string
	ContextTokens int
	OutputTokens  int
	CostUSD       float64
}

// opt adds flag and value to args when value is set.
func opt(args []string, flag, value string) []string {
	if value == "" {
		return args
	}
	return append(args, flag, value)
}

// providers holds the callable CLIs. Cost strategy: OpenCode (opencode/…) and Antigravity are free,
// Hermes models in OpenCode use Nous credit, Claude costs subscription tokens.
var providers = map[string]provider{
	"opencode": {"opencode", func(m, p string, write bool, s string) []string {
		agent := "plan"
		if write {
			agent = "build"
		}
		return append(opt([]string{"run", "--format", "json", "--agent", agent, "-m", m}, "--session", s), p)
	}, parseOpencode},
	"agy": {"agy", func(m, p string, write bool, s string) []string {
		mode := "plan"
		if write {
			mode = "accept-edits"
		}
		args := opt(opt([]string{"--output-format", "json", "--mode", mode}, "--model", m), "--conversation", s)
		return append(args, "-p", p)
	}, parseAgy},
	"claude": {"claude", func(m, p string, write bool, s string) []string {
		mode := "plan"
		if write {
			mode = "acceptEdits"
		}
		args := opt(opt([]string{"-p", "--output-format", "json", "--permission-mode", mode}, "--model", m), "--resume", s)
		return append(args, p)
	}, parseClaude},
}

// parseOpencode reads OpenCode's event stream: one JSON object per line. Text parts form the answer,
// tool parts become "[tool] target" lines, and every finished step adds its tokens and cost.
func parseOpencode(out []byte) runResult {
	var res runResult
	var reply []string
	for _, line := range strings.Split(string(out), "\n") {
		var ev struct {
			Type      string `json:"type"`
			SessionID string `json:"sessionID"`
			Part      struct {
				Text  string `json:"text"`
				Tool  string `json:"tool"`
				State struct {
					Input map[string]any `json:"input"`
				} `json:"state"`
				Tokens struct {
					Input, Output, Reasoning int
					Cache                    struct{ Read, Write int }
				} `json:"tokens"`
				Cost float64 `json:"cost"`
			} `json:"part"`
		}
		if json.Unmarshal([]byte(line), &ev) != nil {
			if t := strings.TrimSpace(ansi.ReplaceAllString(line, "")); t != "" {
				reply = append(reply, t)
			}
			continue
		}
		if ev.SessionID != "" {
			res.Session = ev.SessionID
		}
		switch ev.Type {
		case "text":
			reply = append(reply, strings.TrimSpace(ev.Part.Text))
		case "tool_use":
			target := ""
			for _, k := range []string{"filePath", "path", "pattern", "command"} {
				if v, ok := ev.Part.State.Input[k].(string); ok {
					target = v
					break
				}
			}
			reply = append(reply, "["+ev.Part.Tool+"] "+target)
		case "step_finish":
			t := ev.Part.Tokens
			res.ContextTokens += t.Input + t.Cache.Read + t.Cache.Write
			res.OutputTokens += t.Output + t.Reasoning
			res.CostUSD += ev.Part.Cost
		}
	}
	res.Reply = strings.Join(reply, "\n")
	return res
}

// parseAgy reads Antigravity's single JSON result; its input_tokens already include the cached part.
func parseAgy(out []byte) runResult {
	var r struct {
		ConversationID string `json:"conversation_id"`
		Response       string `json:"response"`
		Usage          struct {
			InputTokens    int `json:"input_tokens"`
			OutputTokens   int `json:"output_tokens"`
			ThinkingTokens int `json:"thinking_tokens"`
		} `json:"usage"`
	}
	if json.Unmarshal(lastJSON(out), &r) != nil || r.ConversationID == "" {
		return runResult{Reply: string(out)}
	}
	// Antigravity counts thinking inside output_tokens already (2073 output with 1962 thinking).
	return runResult{strings.TrimSpace(r.Response), r.ConversationID, r.Usage.InputTokens, r.Usage.OutputTokens, 0}
}

// parseClaude reads Claude's JSON result; the context is fresh input plus cache writes and cache reads.
func parseClaude(out []byte) runResult {
	var r struct {
		Result       string  `json:"result"`
		SessionID    string  `json:"session_id"`
		TotalCostUSD float64 `json:"total_cost_usd"`
		Usage        struct {
			InputTokens              int `json:"input_tokens"`
			CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
			CacheReadInputTokens     int `json:"cache_read_input_tokens"`
			OutputTokens             int `json:"output_tokens"`
		} `json:"usage"`
	}
	if json.Unmarshal(lastJSON(out), &r) != nil || r.SessionID == "" {
		return runResult{Reply: string(out)}
	}
	u := r.Usage
	return runResult{strings.TrimSpace(r.Result), r.SessionID, u.InputTokens + u.CacheCreationInputTokens + u.CacheReadInputTokens, u.OutputTokens, r.TotalCostUSD}
}

// lastJSON returns the last line that starts with "{", since warnings may come before the result.
func lastJSON(out []byte) []byte {
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if l := strings.TrimSpace(lines[i]); strings.HasPrefix(l, "{") {
			return []byte(l)
		}
	}
	return out
}

// claudeModels are full model names, cheapest first. The short alias "haiku" ran Sonnet in a real test
// (7 cents instead of 0.3 cents for one "OK"), so only full names are offered.
var claudeModels = []string{"claude-haiku-5-5", "claude-sonnet-5-5", "claude-opus-5-5", "claude-fable-5-2"}

// modelName accepts provider/model ids only (OpenCode), plainModel single names (Antigravity, Claude);
// both start with a letter or digit, so a model can never smuggle in a flag. sessionName does the same for session ids.
var modelName, plainModel, sessionName = regexp.MustCompile(`^[\w.-]+/[\w.:-]+$`), regexp.MustCompile(`^[A-Za-z0-9][\w.-]*$`), regexp.MustCompile(`^[A-Za-z0-9][\w-]*$`)

// ansi matches terminal color codes.
var ansi = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

// chatMu lets one CLI run at a time; a second request gets 409 instead of queueing.
var chatMu sync.Mutex

// localOnly allows this machine and devices in the home network (e.g. the phone), rejects everything else:
// the chat starts programs on this machine. The firewall opens port 8000 only for the private network.
func localOnly(w http.ResponseWriter, r *http.Request) bool {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip := net.ParseIP(host); ip == nil || !(ip.IsLoopback() || ip.IsPrivate()) {
		writeError(w, http.StatusForbidden, "KI-Chat nur im eigenen Heimnetz")
		return false
	}
	return true
}

// handleChatModels lists the models per CLI: OpenCode and Antigravity from their "models" command,
// Claude from its fixed list of full names. A CLI that fails just gets an empty list (OpenCode keeps Big Pickle).
func handleChatModels(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "opencode", "models").Output()
	models := []string{}
	for _, m := range strings.Fields(string(out)) {
		if modelName.MatchString(m) {
			models = append(models, m)
		}
	}
	if err != nil && len(models) == 0 {
		models = append(models, defaultModel)
	}
	// agy prints "Fetching available models..." and then one "id<TAB>name" line per model.
	out, _ = exec.CommandContext(ctx, "agy", "models").Output()
	agy := []string{}
	for _, line := range strings.Split(string(out), "\n") {
		if id, _, ok := strings.Cut(line, "\t"); ok && plainModel.MatchString(id) {
			agy = append(agy, id)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"opencode": models, "agy": agy, "claude": claudeModels})
}

// changedFiles returns `git status --short`: every file that differs from the last commit.
func changedFiles(ctx context.Context) []string {
	out, err := exec.CommandContext(ctx, "git", "status", "--short", "--untracked-files=all").Output()
	if err != nil {
		return nil
	}
	return strings.FieldsFunc(string(out), func(r rune) bool { return r == '\n' || r == '\r' })
}

// newChanges keeps the lines of after that were not already in before, so only this run's files show.
func newChanges(before, after []string) []string {
	had := map[string]bool{}
	for _, l := range before {
		had[l] = true
	}
	fresh := []string{}
	for _, l := range after {
		if !had[l] {
			fresh = append(fresh, l)
		}
	}
	return fresh
}

type chatRequest struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Message  string `json:"message"`
	Mode     string `json:"mode"`    // "write" lets the CLI edit files, anything else is advisory
	Project  string `json:"project"` // optional: the message becomes the next ticket of this project
}

// handleChat runs one prompt through the chosen CLI and returns its answer with measured tokens and cost.
// "auto" routes to free OpenCode; Claude runs only when chosen explicitly.
// In write mode the answer also lists the files that changed during the run.
// With a project, the CLI continues that project's session and the run is saved as the next ticket.
func handleChat(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	var req chatRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&req); err != nil || strings.TrimSpace(req.Message) == "" {
		writeError(w, http.StatusBadRequest, "Nachricht fehlt")
		return
	}
	route := req.Provider
	if route == "" || route == "auto" {
		route = "opencode"
	}
	p, ok := providers[route]
	if !ok {
		writeError(w, http.StatusBadRequest, "unbekannter Anbieter")
		return
	}
	// OpenCode always gets a model (Big Pickle by default); Antigravity and Claude keep their own default when none is valid.
	model := req.Model
	switch {
	case route == "opencode" && !modelName.MatchString(model):
		model = defaultModel
	case route != "opencode" && !plainModel.MatchString(model):
		model = ""
	}
	write := req.Mode == "write"
	if !chatMu.TryLock() {
		writeError(w, http.StatusConflict, "Die KI arbeitet noch an der letzten Anfrage")
		return
	}
	defer chatMu.Unlock()

	var proj *project
	session := ""
	if req.Project != "" {
		var err error
		if proj, err = loadProject(req.Project); err != nil {
			writeError(w, http.StatusNotFound, "Projekt nicht gefunden")
			return
		}
		if s := proj.Sessions[route]; sessionName.MatchString(s) {
			session = s
		}
	}

	timeout, prompt := chatTimeout, planContext+oneLine(req.Message)
	if write {
		timeout, prompt = writeTimeout, writeContext+oneLine(req.Message)
	}
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()
	before := changedFiles(ctx)
	start := time.Now()
	cmd := exec.CommandContext(ctx, p.bin, p.args(model, prompt, write, session)...)
	cmd.Stdin = nil
	// On timeout or "Stopp" kill the whole process tree: the npm wrapper alone would die, its CLI child
	// would keep the output pipe open and the chat would stay locked forever ("arbeitet noch").
	cmd.Cancel = func() error {
		return exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
	}
	cmd.WaitDelay = 5 * time.Second
	out, err := cmd.CombinedOutput()
	run := p.parse(out)
	t := ticket{
		Time: start.Format(time.RFC3339), Provider: route, Model: model, Mode: "plan", Input: req.Message,
		Reply: strings.TrimSpace(ansi.ReplaceAllString(run.Reply, "")), Ms: time.Since(start).Milliseconds(),
		ContextTokens: run.ContextTokens, OutputTokens: run.OutputTokens, CostUSD: run.CostUSD,
	}
	if write {
		t.Mode = "write"
		t.Changed = newChanges(before, changedFiles(context.Background()))
	}
	if err != nil {
		t.Error = err.Error()
	}
	res := map[string]any{"ticket": t}
	if proj != nil {
		projectMu.Lock()
		if fresh, err := loadProject(proj.ID); err == nil {
			proj = fresh
		}
		if run.Session != "" {
			proj.Sessions[route] = run.Session
		}
		t.Nr = len(proj.Tickets) + 1
		proj.Tickets = append(proj.Tickets, t)
		if err := saveProject(proj); err != nil {
			t.Error = strings.TrimSpace(t.Error + " · Ticket nicht gespeichert: " + err.Error())
		}
		projectMu.Unlock()
		res = map[string]any{"ticket": t, "min_tickets": proj.MinTickets}
	}
	writeJSON(w, http.StatusOK, res)
}
