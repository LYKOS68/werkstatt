package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type botComputer struct {
	State     string   `json:"state"`      // schlafend | wach | desktop
	ActiveTab string   `json:"active_tab"` // bildschirm | terminal | dateien | verwalten
	History   []string `json:"history,omitempty"`
}

type botPermissions struct {
	Read     bool `json:"read"`
	Write    bool `json:"write"`
	Terminal bool `json:"terminal"`
}

type botCapabilities struct {
	Computer     bool   `json:"computer"`
	Voice        bool   `json:"voice"`
	Knowledge    bool   `json:"knowledge"`
	Email        bool   `json:"email"`
	EmailAddress string `json:"email_address,omitempty"`
}

type botSchedule struct {
	Notifications bool   `json:"notifications"`
	AllowCalls    bool   `json:"allow_calls"`
	QuietHours    string `json:"quiet_hours,omitempty"`
}

type knowledgeSource struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Type    string `json:"type"` // datei | ordner | url | notiz
	Target  string `json:"target,omitempty"`
	Snippet string `json:"snippet,omitempty"`
}

type actionRule struct {
	ID             string  `json:"id"`
	Trigger        string  `json:"trigger"` // send_message | edit_file | run_command | web_request | spend_tokens
	Action         string  `json:"action"`  // ask_before | allow | block
	AllowedDomains string  `json:"allowed_domains,omitempty"`
	MaxCostUSD     float64 `json:"max_cost_usd,omitempty"`
	Note           string  `json:"note,omitempty"`
}

type observation struct {
	ID          string `json:"id"`
	Command     string `json:"command"`
	TargetType  string `json:"target_type"` // web | antwort | ergebnis | zeit
	Target      string `json:"target,omitempty"`
	IntervalSec int    `json:"interval_sec"`
	Active      bool   `json:"active"`
	LastCheck   string `json:"last_check,omitempty"`
	LastStatus  string `json:"last_status,omitempty"`
	Triggered   bool   `json:"triggered,omitempty"`
}

type chatAppConfig struct {
	Enabled bool   `json:"enabled"`
	Target  string `json:"target,omitempty"`
}

type botChatApps struct {
	Slack    chatAppConfig `json:"slack"`
	Telegram chatAppConfig `json:"telegram"`
}

type botEvent struct {
	ID      string `json:"id"`
	Time    string `json:"time"`
	Kind    string `json:"kind"` // lifecycle | policy | observation | chat | action
	Summary string `json:"summary"`
	Detail  string `json:"detail,omitempty"`
}

type botMessage struct {
	ID            string  `json:"id"`
	Time          string  `json:"time"`
	Role          string  `json:"role"` // user | bot | sys
	Text          string  `json:"text"`
	Provider      string  `json:"provider,omitempty"`
	ContextTokens int     `json:"context_tokens,omitempty"`
	CostUSD       float64 `json:"cost_usd,omitempty"`
}

type bot struct {
	ID           string            `json:"id"`
	WorkspaceID  string            `json:"workspace_id"`
	Name         string            `json:"name"`
	Icon         string            `json:"icon"`
	CustomIcon   string            `json:"custom_icon,omitempty"`
	Persona      string            `json:"persona"`
	Description  string            `json:"description,omitempty"`
	Instructions string            `json:"instructions,omitempty"`
	Folder       string            `json:"folder,omitempty"`
	Autonomy     string            `json:"autonomy"` // ask_before | ask_risky | autonomous
	Provider     string            `json:"provider,omitempty"`
	Published    bool              `json:"published,omitempty"`
	Created      string            `json:"created,omitempty"`
	Permissions  botPermissions    `json:"permissions"`
	Computer     botComputer       `json:"computer"`
	Capabilities botCapabilities   `json:"capabilities"`
	Schedule     botSchedule       `json:"schedule"`
	Knowledge    []knowledgeSource `json:"knowledge"`
	ActionRules  []actionRule      `json:"action_rules"`
	Observations []observation     `json:"observations"`
	Plugins      []string          `json:"plugins"`
	ChatApps     botChatApps       `json:"chat_apps"`
	Events       []botEvent        `json:"events"`
	Messages     []botMessage      `json:"messages"`
}

var (
	botAutonomies   = map[string]bool{"ask_before": true, "ask_risky": true, "autonomous": true}
	ruleTriggers    = map[string]bool{"send_message": true, "edit_file": true, "run_command": true, "web_request": true, "spend_tokens": true}
	ruleActions     = map[string]bool{"ask_before": true, "allow": true, "block": true}
	computerStates  = map[string]bool{"schlafend": true, "wach": true, "desktop": true}
	computerTabs    = map[string]bool{"bildschirm": true, "terminal": true, "dateien": true, "verwalten": true}
	lockedPathParts = []string{"grindoff-archiv", ".user", ".."}
)

func normalizeBot(b *bot) {
	if b.Icon == "" {
		b.Icon = "cloud"
	}
	if b.Persona == "" {
		b.Persona = "leer"
	}
	if !botAutonomies[b.Autonomy] {
		b.Autonomy = "ask_before"
	}
	if !computerStates[b.Computer.State] {
		b.Computer.State = "schlafend"
	}
	if !computerTabs[b.Computer.ActiveTab] {
		b.Computer.ActiveTab = "bildschirm"
	}
	if b.Computer.History == nil {
		b.Computer.History = []string{}
	}
	if b.Knowledge == nil {
		b.Knowledge = []knowledgeSource{}
	}
	if b.ActionRules == nil {
		b.ActionRules = []actionRule{}
	}
	if b.Observations == nil {
		b.Observations = []observation{}
	}
	if b.Plugins == nil {
		b.Plugins = []string{}
	}
	if b.Events == nil {
		b.Events = []botEvent{}
	}
	if b.Messages == nil {
		b.Messages = []botMessage{}
	}
}

func isSafeRelPath(p string) bool {
	if p == "" {
		return true
	}
	clean := filepath.ToSlash(filepath.Clean(p))
	if filepath.IsAbs(p) || strings.HasPrefix(clean, "/") {
		return false
	}
	low := strings.ToLower(clean)
	for _, part := range lockedPathParts {
		if strings.Contains(low, part) {
			return false
		}
	}
	return true
}

func validateBot(b bot) error {
	if strings.TrimSpace(b.ID) == "" {
		return errors.New("bot without id")
	}
	if strings.TrimSpace(b.Name) == "" {
		return errors.New("bot without name")
	}
	if !isSafeRelPath(b.Folder) {
		return errors.New("unzulässiger Ordnerpfad")
	}
	for _, r := range b.ActionRules {
		if r.Trigger != "" && !ruleTriggers[r.Trigger] {
			return errors.New("unbekannter Auslöser: " + r.Trigger)
		}
		if r.Action != "" && !ruleActions[r.Action] {
			return errors.New("unbekannte Handlungsweise: " + r.Action)
		}
	}
	return nil
}

func appendBotEvent(b *bot, kind, summary, detail string) botEvent {
	ev := botEvent{
		ID:      "ev-" + time.Now().Format("150405.000"),
		Time:    time.Now().Format(time.RFC3339),
		Kind:    kind,
		Summary: summary,
		Detail:  detail,
	}
	b.Events = append(b.Events, ev)
	if len(b.Events) > 100 {
		b.Events = b.Events[len(b.Events)-100:]
	}
	return ev
}

// PolicyResult is returned by the Go policy middleware before critical bot actions run.
type policyResult struct {
	Allowed  bool   `json:"allowed"`
	Decision string `json:"decision"` // allow | ask_before | block
	Reason   string `json:"reason"`
	RuleID   string `json:"rule_id,omitempty"`
}

// evaluateBotPolicy checks action rules first, then falls back to the bot's 3-level autonomy setting.
func evaluateBotPolicy(b bot, trigger, target string, costUSD float64) policyResult {
	for _, r := range b.ActionRules {
		if r.Trigger != trigger {
			continue
		}
		if r.MaxCostUSD > 0 && costUSD > r.MaxCostUSD {
			return policyResult{false, "block", "Kostenlimit überschritten", r.ID}
		}
		if r.AllowedDomains != "" && target != "" {
			if u, err := url.Parse(target); err == nil && u.Host != "" {
				host := strings.ToLower(u.Hostname())
				hostPort := strings.ToLower(u.Host)
				allowed := false
				for _, d := range strings.Split(r.AllowedDomains, ",") {
					dom := strings.ToLower(strings.TrimSpace(d))
					if dom == "" {
						continue
					}
					if dom == host || dom == hostPort || strings.HasSuffix(host, "."+dom) {
						allowed = true
						break
					}
				}
				if !allowed {
					return policyResult{false, "block", "Domain nicht freigegeben: " + u.Host, r.ID}
				}
			}
		}
		switch r.Action {
		case "block":
			return policyResult{false, "block", "Durch Aktionsregel blockiert", r.ID}
		case "ask_before":
			return policyResult{false, "ask_before", "Freigabe durch Aktionsregel erforderlich", r.ID}
		case "allow":
			return policyResult{true, "allow", "Durch Aktionsregel erlaubt", r.ID}
		}
	}
	switch b.Autonomy {
	case "ask_before":
		return policyResult{false, "ask_before", "Gehirn-Stufe: Vor dem Handeln fragen", ""}
	case "ask_risky":
		if trigger == "edit_file" || trigger == "run_command" || trigger == "spend_tokens" {
			return policyResult{false, "ask_before", "Gehirn-Stufe: Bei riskanten Aktionen fragen", ""}
		}
	}
	return policyResult{true, "allow", "Eigenständig freigegeben", ""}
}

// SSE hub for bidirectional-feeling real-time bot UI updates.
type ssePacket struct {
	Event string
	Data  any
}

var (
	sseMu   sync.Mutex
	sseSubs = map[string]map[chan ssePacket]struct{}{}
)

func subscribeBotSSE(botID string) chan ssePacket {
	ch := make(chan ssePacket, 16)
	sseMu.Lock()
	if sseSubs[botID] == nil {
		sseSubs[botID] = map[chan ssePacket]struct{}{}
	}
	sseSubs[botID][ch] = struct{}{}
	sseMu.Unlock()
	return ch
}

func unsubscribeBotSSE(botID string, ch chan ssePacket) {
	sseMu.Lock()
	if subs := sseSubs[botID]; subs != nil {
		delete(subs, ch)
		if len(subs) == 0 {
			delete(sseSubs, botID)
		}
	}
	sseMu.Unlock()
	close(ch)
}

func broadcastBotSSE(botID, event string, data any) {
	sseMu.Lock()
	subs := sseSubs[botID]
	targets := make([]chan ssePacket, 0, len(subs))
	for ch := range subs {
		targets = append(targets, ch)
	}
	sseMu.Unlock()
	pkt := ssePacket{Event: event, Data: data}
	for _, ch := range targets {
		select {
		case ch <- pkt:
		default:
		}
	}
}

func findBot(eco *ecosystem, id string) *bot {
	for i := range eco.Bots {
		if eco.Bots[i].ID == id {
			return &eco.Bots[i]
		}
	}
	return nil
}

// handleBotGet serves GET /api/eco/bots/{id}.
func handleBotGet(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	eco, err := readEco()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	b := findBot(&eco, r.PathValue("id"))
	if b == nil {
		writeError(w, http.StatusNotFound, "Bot nicht gefunden")
		return
	}
	normalizeBot(b)
	writeJSON(w, http.StatusOK, b)
}

// handleBotCreate serves POST /api/eco/bots.
func handleBotCreate(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	var b bot
	if err := json.NewDecoder(io.LimitReader(r.Body, 512<<10)).Decode(&b); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültiges JSON: "+err.Error())
		return
	}
	if b.ID == "" {
		b.ID = "bot-" + time.Now().Format("20060102-150405")
	}
	if b.Created == "" {
		b.Created = time.Now().Format(time.RFC3339)
	}
	normalizeBot(&b)
	if err := validateBot(b); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	appendBotEvent(&b, "lifecycle", "Bot erstellt", "Persona: "+b.Persona)

	ecoMu.Lock()
	defer ecoMu.Unlock()
	eco, err := readEco()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if findBot(&eco, b.ID) != nil {
		writeError(w, http.StatusConflict, "Bot-ID existiert bereits")
		return
	}
	eco.Bots = append(eco.Bots, b)
	if err := writeEco(eco); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

// handleBotUpdate serves PUT /api/eco/bots/{id}.
func handleBotUpdate(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	id := r.PathValue("id")
	var req bot
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültiges JSON: "+err.Error())
		return
	}
	req.ID = id
	normalizeBot(&req)
	if err := validateBot(req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	ecoMu.Lock()
	defer ecoMu.Unlock()
	eco, err := readEco()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	cur := findBot(&eco, id)
	if cur == nil {
		writeError(w, http.StatusNotFound, "Bot nicht gefunden")
		return
	}
	if len(req.Events) == 0 && len(cur.Events) > 0 {
		req.Events = cur.Events
	}
	if len(req.Messages) == 0 && len(cur.Messages) > 0 {
		req.Messages = cur.Messages
	}
	if req.Created == "" {
		req.Created = cur.Created
	}
	appendBotEvent(&req, "lifecycle", "Profil aktualisiert", "Autonomie: "+req.Autonomy)
	*cur = req
	if err := writeEco(eco); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	broadcastBotSSE(id, "state", req)
	writeJSON(w, http.StatusOK, req)
}

// handleBotStream serves Server-Sent Events at GET /api/eco/bots/{id}/stream.
func handleBotStream(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "Streaming nicht unterstützt")
		return
	}
	id := r.PathValue("id")
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := subscribeBotSSE(id)
	defer unsubscribeBotSSE(id, ch)
	_, _ = w.Write([]byte("event: connected\ndata: {}\n\n"))
	flusher.Flush()

	keep := time.NewTicker(20 * time.Second)
	defer keep.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-keep.C:
			_, _ = w.Write([]byte(": ping\n\n"))
			flusher.Flush()
		case pkt := <-ch:
			raw, _ := json.Marshal(pkt.Data)
			_, _ = w.Write([]byte("event: " + pkt.Event + "\ndata: " + string(raw) + "\n\n"))
			flusher.Flush()
		}
	}
}

// handleBotPolicyCheck evaluates a proposed action against the bot's policy engine.
func handleBotPolicyCheck(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	var req struct {
		Trigger string  `json:"trigger"`
		Target  string  `json:"target"`
		CostUSD float64 `json:"cost_usd"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültiges JSON")
		return
	}
	eco, err := readEco()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	b := findBot(&eco, r.PathValue("id"))
	if b == nil {
		writeError(w, http.StatusNotFound, "Bot nicht gefunden")
		return
	}
	res := evaluateBotPolicy(*b, req.Trigger, req.Target, req.CostUSD)
	writeJSON(w, http.StatusOK, res)
}

// handleBotAction runs computer actions: wake, sleep, desktop, reset, files, terminal.
func handleBotAction(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	var req struct {
		Action string `json:"action"`
		Input  string `json:"input"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültiges JSON")
		return
	}
	id := r.PathValue("id")
	ecoMu.Lock()
	defer ecoMu.Unlock()
	eco, err := readEco()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	b := findBot(&eco, id)
	if b == nil {
		writeError(w, http.StatusNotFound, "Bot nicht gefunden")
		return
	}
	normalizeBot(b)

	out := map[string]any{}
	switch req.Action {
	case "wake":
		b.Computer.State = "wach"
		appendBotEvent(b, "action", "Computer aufgeweckt", "")
	case "sleep":
		b.Computer.State = "schlafend"
		appendBotEvent(b, "action", "Ruhezustand aktiviert", "")
	case "desktop":
		b.Computer.State = "desktop"
		b.Computer.ActiveTab = "bildschirm"
		appendBotEvent(b, "action", "Zu Desktop gewechselt", "")
	case "reset":
		b.Messages = []botMessage{}
		b.Computer.History = []string{}
		b.Computer.State = "schlafend"
		appendBotEvent(b, "lifecycle", "Bot zurückgesetzt", "Verlauf geleert")
	case "files":
		dir := b.Folder
		if dir == "" {
			dir = "docs"
		}
		if !isSafeRelPath(dir) {
			writeError(w, http.StatusForbidden, "Ordner gesperrt")
			return
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			out["files"] = []string{}
			out["error"] = err.Error()
		} else {
			files := make([]string, 0, len(entries))
			for _, e := range entries {
				if isSafeRelPath(e.Name()) {
					name := e.Name()
					if e.IsDir() {
						name += "/"
					}
					files = append(files, name)
				}
			}
			out["files"] = files
		}
		out["folder"] = dir
	case "terminal":
		pol := evaluateBotPolicy(*b, "run_command", req.Input, 0)
		if !pol.Allowed {
			appendBotEvent(b, "policy", "Terminal blockiert: "+pol.Reason, req.Input)
			_ = writeEco(eco)
			writeJSON(w, http.StatusOK, map[string]any{"bot": b, "policy": pol, "output": "[POLICY] " + pol.Reason})
			return
		}
		cmdText := strings.TrimSpace(req.Input)
		line := runSafeBotTerminal(b.Folder, cmdText)
		b.Computer.History = append(b.Computer.History, "$ "+cmdText, line)
		if len(b.Computer.History) > 40 {
			b.Computer.History = b.Computer.History[len(b.Computer.History)-40:]
		}
		appendBotEvent(b, "action", "Terminal: "+cmdText, line)
		out["output"] = line
	default:
		writeError(w, http.StatusBadRequest, "Unbekannte Aktion")
		return
	}

	if err := writeEco(eco); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	broadcastBotSSE(id, "state", b)
	out["bot"] = b
	writeJSON(w, http.StatusOK, out)
}

func runSafeBotTerminal(folder, cmd string) string {
	fields := strings.Fields(cmd)
	if len(fields) == 0 {
		return "(leer)"
	}
	switch fields[0] {
	case "help":
		return "Erlaubte Befehle: help, pwd, date, ls, status, go-version"
	case "pwd":
		if folder == "" {
			return "werkstatt/"
		}
		return "werkstatt/" + folder
	case "date":
		return time.Now().Format(time.RFC3339)
	case "go-version":
		out, err := exec.Command("go", "version").CombinedOutput()
		if err != nil {
			return err.Error()
		}
		return strings.TrimSpace(string(out))
	case "status":
		out, err := exec.Command("git", "status", "--short").CombinedOutput()
		if err != nil {
			return "kein Git-Status verfügbar"
		}
		return strings.TrimSpace(string(out))
	case "ls":
		dir := folder
		if dir == "" {
			dir = "docs"
		}
		if !isSafeRelPath(dir) {
			return "gesperrter Pfad"
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err.Error()
		}
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			if isSafeRelPath(e.Name()) {
				names = append(names, e.Name())
			}
		}
		return strings.Join(names, "  ")
	default:
		return "Nur sichere Diagnosebefehle erlaubt (help für Liste)."
	}
}

// handleBotChat receives a user message for a bot, checks policy, parses "Sag mir Bescheid, wenn..."
// triggers, invokes a compact bounded LLM call if needed, and streams updates via SSE.
func handleBotChat(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	var req struct {
		Message  string `json:"message"`
		Approve  bool   `json:"approve"`
		Provider string `json:"provider"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 32<<10)).Decode(&req); err != nil || strings.TrimSpace(req.Message) == "" {
		writeError(w, http.StatusBadRequest, "Nachricht fehlt")
		return
	}
	id := r.PathValue("id")
	msgText := strings.TrimSpace(req.Message)

	ecoMu.Lock()
	eco, err := readEco()
	if err != nil {
		ecoMu.Unlock()
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	b := findBot(&eco, id)
	if b == nil {
		ecoMu.Unlock()
		writeError(w, http.StatusNotFound, "Bot nicht gefunden")
		return
	}
	normalizeBot(b)

	if !req.Approve {
		pol := evaluateBotPolicy(*b, "send_message", "", 0)
		if pol.Decision == "block" {
			appendBotEvent(b, "policy", "Nachricht blockiert: "+pol.Reason, msgText)
			_ = writeEco(eco)
			ecoMu.Unlock()
			writeJSON(w, http.StatusOK, map[string]any{"bot": b, "policy": pol})
			return
		}
		if pol.Decision == "ask_before" {
			appendBotEvent(b, "policy", "Freigabe angefordert: "+pol.Reason, msgText)
			_ = writeEco(eco)
			ecoMu.Unlock()
			writeJSON(w, http.StatusOK, map[string]any{"bot": b, "policy": pol, "pending_message": msgText})
			return
		}
	}

	userMsg := botMessage{
		ID:   "m-" + time.Now().Format("150405.000"),
		Time: time.Now().Format(time.RFC3339),
		Role: "user",
		Text: msgText,
	}
	b.Messages = append(b.Messages, userMsg)
	b.Computer.State = "wach"
	broadcastBotSSE(id, "message", userMsg)

	// Automatic observation trigger: "Sag mir Bescheid, wenn..."
	if strings.HasPrefix(strings.ToLower(msgText), "sag mir bescheid") {
		obs := parseObservationCommand(msgText)
		b.Observations = append(b.Observations, obs)
		reply := botMessage{
			ID:       "m-" + time.Now().Format("150405.001"),
			Time:     time.Now().Format(time.RFC3339),
			Role:     "bot",
			Provider: "scheduler",
			Text:     "Überwachungsauftrag aktiv (" + obs.TargetType + "): „" + obs.Command + "“. Ich prüfe regelmäßig und melde mich bei Auslösung.",
		}
		b.Messages = append(b.Messages, reply)
		appendBotEvent(b, "observation", "Überwachung aktiviert", obs.Command)
		_ = writeEco(eco)
		ecoMu.Unlock()
		broadcastBotSSE(id, "message", reply)
		broadcastBotSSE(id, "state", b)
		writeJSON(w, http.StatusOK, map[string]any{"bot": b, "reply": reply})
		return
	}

	// Build a strictly bounded prompt (never scans the whole project!) to keep context tokens tiny.
	provName := req.Provider
	if provName == "" || provName == "auto" {
		provName = b.Provider
	}
	if provName == "" || provName == "auto" {
		provName = "opencode"
	}
	botSnapshot := *b
	ecoMu.Unlock()

	replyText, ctxTok, cost := runCompactBotPrompt(r.Context(), botSnapshot, provName, msgText)

	ecoMu.Lock()
	eco2, err := readEco()
	if err == nil {
		if b2 := findBot(&eco2, id); b2 != nil {
			normalizeBot(b2)
			reply := botMessage{
				ID:            "m-" + time.Now().Format("150405.002"),
				Time:          time.Now().Format(time.RFC3339),
				Role:          "bot",
				Text:          replyText,
				Provider:      provName,
				ContextTokens: ctxTok,
				CostUSD:       cost,
			}
			b2.Messages = append(b2.Messages, reply)
			appendBotEvent(b2, "chat", "Antwort gesendet", provName)
			_ = writeEco(eco2)
			ecoMu.Unlock()
			broadcastBotSSE(id, "message", reply)
			broadcastBotSSE(id, "state", b2)
			writeJSON(w, http.StatusOK, map[string]any{"bot": b2, "reply": reply})
			return
		}
	}
	ecoMu.Unlock()
	writeError(w, http.StatusInternalServerError, "Bot-Status konnte nicht gespeichert werden")
}

func runCompactBotPrompt(parent context.Context, b bot, provName, userMsg string) (string, int, float64) {
	p, ok := providers[provName]
	if !ok {
		p = providers["opencode"]
	}
	if !chatMu.TryLock() {
		return "Die KI-Zentrale arbeitet gerade an einer anderen Anfrage. Bitte kurz warten.", 0, 0
	}
	defer chatMu.Unlock()

	var sb strings.Builder
	sb.WriteString("Rolle: ")
	sb.WriteString(b.Name)
	sb.WriteString(". Regeln: ")
	if b.Instructions != "" {
		sb.WriteString(oneLine(b.Instructions))
	} else {
		sb.WriteString("Kurz und direkt auf Deutsch antworten, keine Dateien ohne Auftrag lesen.")
	}
	if b.Folder != "" {
		sb.WriteString(" Zugewiesener Ordner: ")
		sb.WriteString(b.Folder)
		sb.WriteString(".")
	}
	if b.Capabilities.Knowledge && len(b.Knowledge) > 0 {
		sb.WriteString(" Wissen: ")
		for i, k := range b.Knowledge {
			if i >= 3 {
				break
			}
			sb.WriteString(k.Title)
			if k.Snippet != "" {
				sb.WriteString(" (")
				sb.WriteString(oneLine(k.Snippet))
				sb.WriteString(")")
			}
			sb.WriteString("; ")
		}
	}
	sb.WriteString(" Anfrage: ")
	sb.WriteString(oneLine(userMsg))

	ctx, cancel := context.WithTimeout(parent, 2*time.Minute)
	defer cancel()
	model := ""
	if provName == "opencode" {
		model = defaultModel
	}
	cmd := exec.CommandContext(ctx, p.bin, p.args(model, sb.String(), false, "")...)
	cmd.Stdin = nil
	out, err := cmd.CombinedOutput()
	res := p.parse(out)
	reply := strings.TrimSpace(ansi.ReplaceAllString(res.Reply, ""))
	if reply == "" && err != nil {
		reply = "CLI-Hinweis: " + err.Error()
	}
	if reply == "" {
		reply = "(keine Antwort)"
	}
	return reply, res.ContextTokens, res.CostUSD
}

func parseObservationCommand(cmd string) observation {
	low := strings.ToLower(cmd)
	ttype := "ergebnis"
	target := ""
	switch {
	case strings.Contains(low, "http://") || strings.Contains(low, "https://"):
		ttype = "web"
		for _, f := range strings.Fields(cmd) {
			if strings.HasPrefix(f, "http://") || strings.HasPrefix(f, "https://") {
				target = strings.TrimRight(f, ".,;!?")
				break
			}
		}
	case strings.Contains(low, "uhr") || strings.Contains(low, ":"):
		ttype = "zeit"
		for _, f := range strings.Fields(cmd) {
			if strings.Contains(f, ":") && len(f) <= 6 {
				target = strings.TrimRight(f, ".,;!?")
				break
			}
		}
	case strings.Contains(low, "antwort"):
		ttype = "antwort"
	}
	return observation{
		ID:          "obs-" + time.Now().Format("150405.000"),
		Command:     cmd,
		TargetType:  ttype,
		Target:      target,
		IntervalSec: 60,
		Active:      true,
		LastStatus:  "überwacht",
	}
}

func checkSingleObservation(ctx context.Context, obs *observation) bool {
	obs.LastCheck = time.Now().Format(time.RFC3339)
	switch obs.TargetType {
	case "web":
		if obs.Target == "" {
			obs.LastStatus = "keine URL"
			return false
		}
		cctx, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(cctx, http.MethodGet, obs.Target, nil)
		if err != nil {
			obs.LastStatus = err.Error()
			return false
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			obs.LastStatus = "nicht erreichbar"
			return false
		}
		resp.Body.Close()
		obs.LastStatus = "HTTP " + itoa(resp.StatusCode)
		if resp.StatusCode >= 200 && resp.StatusCode < 400 && !obs.Triggered {
			obs.Triggered = true
			return true
		}
	case "zeit":
		hhmm := time.Now().Format("15:04")
		obs.LastStatus = "aktuell " + hhmm
		if obs.Target != "" && hhmm == obs.Target && !obs.Triggered {
			obs.Triggered = true
			return true
		}
	default:
		obs.LastStatus = "geprüft (" + time.Now().Format("15:04:05") + ")"
	}
	return false
}

// handleBotObservationCheck runs all active observations for a bot immediately.
func handleBotObservationCheck(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	id := r.PathValue("id")
	ecoMu.Lock()
	defer ecoMu.Unlock()
	eco, err := readEco()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	b := findBot(&eco, id)
	if b == nil {
		writeError(w, http.StatusNotFound, "Bot nicht gefunden")
		return
	}
	normalizeBot(b)
	triggeredCount := 0
	for i := range b.Observations {
		if !b.Observations[i].Active {
			continue
		}
		if checkSingleObservation(r.Context(), &b.Observations[i]) {
			triggeredCount++
			appendBotEvent(b, "observation", "Beobachtung ausgelöst", b.Observations[i].Command+" ("+b.Observations[i].LastStatus+")")
		}
	}
	if err := writeEco(eco); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	broadcastBotSSE(id, "state", b)
	writeJSON(w, http.StatusOK, map[string]any{"bot": b, "triggered": triggeredCount})
}

// startObservationScheduler periodically evaluates active bot observations in the background.
func startObservationScheduler() {
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			ecoMu.Lock()
			eco, err := readEco()
			if err != nil {
				ecoMu.Unlock()
				continue
			}
			changed := false
			for bi := range eco.Bots {
				b := &eco.Bots[bi]
				for oi := range b.Observations {
					obs := &b.Observations[oi]
					if !obs.Active {
						continue
					}
					if checkSingleObservation(context.Background(), obs) {
						appendBotEvent(b, "observation", "Scheduler-Treffer", obs.Command+" ("+obs.LastStatus+")")
						broadcastBotSSE(b.ID, "state", b)
					}
					changed = true
				}
			}
			if changed {
				_ = writeEco(eco)
			}
			ecoMu.Unlock()
		}
	}()
}
