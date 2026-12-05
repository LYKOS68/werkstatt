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

// chatTimeout bounds one CLI run; free models can be slow, so it is generous.
const chatTimeout = 5 * time.Minute

// defaultModel is the free OpenCode model used by "auto" and when no model is chosen.
const defaultModel = "opencode/deepseek-v4.1-flash-free"

// chatContext opens every prompt: it names the project and keeps the chat advisory.
// It also guarantees the prompt never starts with "-", so no CLI reads it as a flag.
const chatContext = "Kontext: Projekt werkstatt, Website LYKOS-OS (Go-Server main.go, Frontend web/). " +
	"Halte dich an AGENTS.md. Antworte kurz auf Deutsch. Du berätst nur: ändere keine Dateien und führe nichts aus.\n\nAnweisung: "

// provider builds the argument list for one CLI; every CLI runs in its read-only plan mode.
type provider struct {
	bin  string
	args func(model, prompt string) []string
}

// providers holds the callable CLIs. Cost strategy: OpenCode and Antigravity are free, Claude costs tokens.
var providers = map[string]provider{
	"opencode": {"opencode", func(m, p string) []string { return []string{"run", "--agent", "plan", "-m", m, p} }},
	"agy":      {"agy", func(_, p string) []string { return []string{"--mode", "plan", "-p", p} }},
	"claude":   {"claude", func(_, p string) []string { return []string{"-p", "--permission-mode", "plan", p} }},
}

// modelName accepts provider/model ids only, so a model can never smuggle in a flag.
var modelName = regexp.MustCompile(`^[\w.-]+/[\w.:-]+$`)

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

// handleChatModels lists the OpenCode models that `opencode models` reports.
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
	writeJSON(w, http.StatusOK, map[string]any{"opencode": models})
}

type chatRequest struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Message  string `json:"message"`
}

// handleChat runs one prompt through the chosen CLI and returns its answer as plain text.
// "auto" routes to free OpenCode; Claude runs only when chosen explicitly.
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
	model := req.Model
	if route != "opencode" {
		model = ""
	} else if !modelName.MatchString(model) {
		model = defaultModel
	}
	if !chatMu.TryLock() {
		writeError(w, http.StatusConflict, "Die KI arbeitet noch an der letzten Anfrage")
		return
	}
	defer chatMu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), chatTimeout)
	defer cancel()
	start := time.Now()
	cmd := exec.CommandContext(ctx, p.bin, p.args(model, chatContext+req.Message)...)
	cmd.Stdin = nil
	out, err := cmd.CombinedOutput()
	reply := strings.TrimSpace(opencodeHead.ReplaceAllString(ansi.ReplaceAllString(string(out), ""), ""))
	res := map[string]any{"provider": route, "model": model, "ms": time.Since(start).Milliseconds(), "reply": reply}
	if err != nil {
		res["error"] = err.Error()
	}
	writeJSON(w, http.StatusOK, res)
}
