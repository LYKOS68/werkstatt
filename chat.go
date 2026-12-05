package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os/exec"
	"regexp"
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

// provider builds the argument list for one CLI; write switches it from plan mode to its edit mode.
// An empty model leaves the CLI on its own default model.
type provider struct {
	bin  string
	args func(model, prompt string, write bool) []string
}

// withModel adds "--model m" in front of args when a model was chosen.
func withModel(m string, args ...string) []string {
	if m == "" {
		return args
	}
	return append([]string{"--model", m}, args...)
}

// providers holds the callable CLIs. Cost strategy: OpenCode (opencode/…) and Antigravity are free,
// Hermes models in OpenCode use Nous credit, Claude costs subscription tokens.
var providers = map[string]provider{
	"opencode": {"opencode", func(m, p string, write bool) []string {
		agent := "plan"
		if write {
			agent = "build"
		}
		return []string{"run", "--agent", agent, "-m", m, p}
	}},
	"agy": {"agy", func(m, p string, write bool) []string {
		mode := "plan"
		if write {
			mode = "accept-edits"
		}
		return withModel(m, "--mode", mode, "-p", p)
	}},
	"claude": {"claude", func(m, p string, write bool) []string {
		mode := "plan"
		if write {
			mode = "acceptEdits"
		}
		return withModel(m, "-p", "--permission-mode", mode, p)
	}},
}

// claudeModels are the aliases the Claude CLI accepts, cheapest first.
var claudeModels = []string{"haiku", "sonnet", "opus", "fable"}

// modelName accepts provider/model ids only (OpenCode), plainModel single names (Antigravity, Claude);
// both start with a letter or digit, so a model can never smuggle in a flag.
var modelName, plainModel = regexp.MustCompile(`^[\w.-]+/[\w.:-]+$`), regexp.MustCompile(`^[A-Za-z0-9][\w.-]*$`)

// ansi matches terminal color codes; opencodeHead matches its "> plan · model" banner line.
var ansi, opencodeHead = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`), regexp.MustCompile(`(?m)^> \S+ · .*$`)

// chatMu lets one CLI run at a time; a second request gets 409 instead of queueing.
var chatMu sync.Mutex

// localOnly rejects requests from other devices: the chat starts programs on this machine.
func localOnly(w http.ResponseWriter, r *http.Request) bool {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		writeError(w, http.StatusForbidden, "KI-Chat nur auf diesem Gerät (localhost)")
		return false
	}
	return true
}

// handleChatModels lists the models per CLI: OpenCode and Antigravity from their "models" command,
// Claude from its fixed aliases. A CLI that fails just gets an empty list (OpenCode keeps Big Pickle).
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
	Mode     string `json:"mode"` // "write" lets the CLI edit files, anything else is advisory
}

// handleChat runs one prompt through the chosen CLI and returns its answer as plain text.
// "auto" routes to free OpenCode; Claude runs only when chosen explicitly.
// In write mode the answer also lists the files that changed during the run.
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

	timeout, prompt := chatTimeout, planContext+oneLine(req.Message)
	if write {
		timeout, prompt = writeTimeout, writeContext+oneLine(req.Message)
	}
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()
	before := changedFiles(ctx)
	start := time.Now()
	cmd := exec.CommandContext(ctx, p.bin, p.args(model, prompt, write)...)
	cmd.Stdin = nil
	out, err := cmd.CombinedOutput()
	reply := strings.TrimSpace(opencodeHead.ReplaceAllString(ansi.ReplaceAllString(string(out), ""), ""))
	res := map[string]any{"provider": route, "model": model, "mode": "plan", "ms": time.Since(start).Milliseconds(), "reply": reply}
	if write {
		res["mode"] = "write"
		res["changed"] = newChanges(before, changedFiles(context.Background()))
	}
	if err != nil {
		res["error"] = err.Error()
	}
	writeJSON(w, http.StatusOK, res)
}
