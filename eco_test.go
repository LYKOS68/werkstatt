package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestEcoWorkspaceAndCatalogRoundtrip(t *testing.T) {
	tmp := t.TempDir()
	oldEco := ecoFile
	ecoFile = filepath.Join(tmp, "oekosystem.json")
	defer func() { ecoFile = oldEco }()

	// Initial GET returns empty slices
	req := httptest.NewRequest(http.MethodGet, "/api/eco", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	rec := httptest.NewRecorder()
	handleEcoGet(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/eco status = %d, want 200", rec.Code)
	}

	// PUT workspaces + cards
	payload := ecosystem{
		Workspaces: []workspace{{ID: "ws-1", Name: "OFFGRIDYT", Goal: "Kanal aufbauen"}},
		Cards: []card{
			{ID: "ag-1", Kind: "agent", Title: "Go Experte", Status: "aktiv", Provider: "opencode", X: 10, Y: 20},
			{ID: "sk-1", Kind: "skill", Title: "Planung", Status: "geplant", X: 300, Y: 20},
		},
	}
	body, _ := json.Marshal(payload)
	req = httptest.NewRequest(http.MethodPut, "/api/eco", bytes.NewReader(body))
	req.RemoteAddr = "127.0.0.1:12345"
	rec = httptest.NewRecorder()
	handleEcoPut(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /api/eco status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var got ecosystem
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Workspaces) != 1 || got.Workspaces[0].MaxProjects != 100 {
		t.Fatalf("unexpected workspaces: %+v", got.Workspaces)
	}
	if len(got.Cards) != 2 || got.Cards[0].Title != "Go Experte" {
		t.Fatalf("unexpected cards: %+v", got.Cards)
	}

	// Reject unknown card status
	bad := `{"workspaces":[],"cards":[{"id":"c1","kind":"agent","title":"X","status":"kaputt"}]}`
	req = httptest.NewRequest(http.MethodPut, "/api/eco", bytes.NewBufferString(bad))
	req.RemoteAddr = "127.0.0.1:12345"
	rec = httptest.NewRecorder()
	handleEcoPut(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid status, got %d", rec.Code)
	}
}

func TestProjectPlanningAndMonitor(t *testing.T) {
	// Ensure docs/projekte test cleanup if we create a temp file in projectDir
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}
	id := "20990101-120000"
	pPath := projectPath(id)
	defer os.Remove(pPath)

	p := &project{
		ID:          id,
		WorkspaceID: "ws-test",
		Title:       "Test-Projekt",
		Goal:        "30 Tickets testen",
		Created:     "2099-01-01T12:00:00Z",
		MinTickets:  30,
		Sessions:    map[string]string{},
		Tickets: []ticket{
			{Nr: 1, Provider: "opencode", Model: "opencode/big-pickle", ContextTokens: 1000, OutputTokens: 100, Ms: 500},
		},
	}
	if err := saveProject(p); err != nil {
		t.Fatal(err)
	}

	// Update planned tickets via handleProjectUpdate
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/projects/{id}", handleProjectUpdate)
	mux.HandleFunc("GET /api/eco/monitor", handleEcoMonitor)

	upd := `{"planned_tickets":[{"id":"pt-1","title":"Plan aufstellen","goal":"Klarheit","spec":"3+1","tool":"opencode","status":"aktiv"}]}`
	req := httptest.NewRequest(http.MethodPut, "/api/projects/"+id, bytes.NewBufferString(upd))
	req.RemoteAddr = "127.0.0.1:12345"
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /api/projects/{id} = %d, body = %s", rec.Code, rec.Body.String())
	}

	// Monitor endpoint returns telemetry including the test project
	req = httptest.NewRequest(http.MethodGet, "/api/eco/monitor", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/eco/monitor = %d, body = %s", rec.Code, rec.Body.String())
	}
	var mon ecoMonitor
	if err := json.Unmarshal(rec.Body.Bytes(), &mon); err != nil {
		t.Fatal(err)
	}
	if mon.Telemetry.Projects < 1 || mon.Telemetry.TicketsTotal < 1 || mon.Telemetry.PlannedActive < 1 {
		t.Fatalf("unexpected telemetry: %+v", mon.Telemetry)
	}
	if len(mon.Tools) < 5 {
		t.Fatalf("expected 5 probed tools, got %d", len(mon.Tools))
	}
	if mon.Data.RhymeWords == 0 {
		t.Fatalf("expected non-zero rhyme words in docs/")
	}
}

func TestBotCreationPolicyAndObservations(t *testing.T) {
	tmp := t.TempDir()
	oldEco := ecoFile
	ecoFile = filepath.Join(tmp, "oekosystem.json")
	defer func() { ecoFile = oldEco }()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/eco/bots", handleBotCreate)
	mux.HandleFunc("PUT /api/eco/bots/{id}", handleBotUpdate)
	mux.HandleFunc("POST /api/eco/bots/{id}/action", handleBotAction)
	mux.HandleFunc("POST /api/eco/bots/{id}/policy-check", handleBotPolicyCheck)
	mux.HandleFunc("POST /api/eco/bots/{id}/chat", handleBotChat)

	// 1. Create bot
	createBody := `{"id":"bot-1","workspace_id":"ws-1","name":"Lykos-Assistenz","persona":"assistenz","icon":"cloud-eye","folder":"docs","autonomy":"ask_before"}`
	req := httptest.NewRequest(http.MethodPost, "/api/eco/bots", bytes.NewBufferString(createBody))
	req.RemoteAddr = "127.0.0.1:12345"
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/eco/bots = %d, body = %s", rec.Code, rec.Body.String())
	}

	// 2. Wake computer
	req = httptest.NewRequest(http.MethodPost, "/api/eco/bots/bot-1/action", bytes.NewBufferString(`{"action":"wake"}`))
	req.RemoteAddr = "127.0.0.1:12345"
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("wake = %d, body = %s", rec.Code, rec.Body.String())
	}

	// 3. Policy check: ask_before blocks unapproved send_message with ask_before decision
	req = httptest.NewRequest(http.MethodPost, "/api/eco/bots/bot-1/policy-check", bytes.NewBufferString(`{"trigger":"send_message","target":"https://example.com","cost_usd":0.01}`))
	req.RemoteAddr = "127.0.0.1:12345"
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var pol policyResult
	_ = json.Unmarshal(rec.Body.Bytes(), &pol)
	if pol.Decision != "ask_before" {
		t.Fatalf("expected ask_before, got %+v", pol)
	}

	// 4. Add action rule with allowed domain + cost limit and verify blocking
	b := bot{
		ID:          "bot-1",
		WorkspaceID: "ws-1",
		Name:        "Lykos-Assistenz",
		Autonomy:    "autonomous",
		Folder:      "docs",
		ActionRules: []actionRule{
			{ID: "r1", Trigger: "web_request", Action: "allow", AllowedDomains: "localhost", MaxCostUSD: 0.05},
		},
	}
	res := evaluateBotPolicy(b, "web_request", "https://evil.example.org/x", 0.01)
	if res.Allowed || res.Decision != "block" {
		t.Fatalf("expected domain block, got %+v", res)
	}
	resOK := evaluateBotPolicy(b, "web_request", "http://localhost:8000/api/eco", 0.01)
	if !resOK.Allowed {
		t.Fatalf("expected localhost allow, got %+v", resOK)
	}

	// 5. Locked path check
	if isSafeRelPath("grindoff-archiv/secret") || isSafeRelPath("../outside") || isSafeRelPath(".user/data") {
		t.Fatalf("locked or traversal paths must be rejected")
	}

	// 6. Observation trigger via "Sag mir Bescheid, wenn..."
	req = httptest.NewRequest(http.MethodPost, "/api/eco/bots/bot-1/chat", bytes.NewBufferString(`{"message":"Sag mir Bescheid, wenn http://localhost:8000 antwortet","approve":true}`))
	req.RemoteAddr = "127.0.0.1:12345"
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("bot chat observation = %d, body = %s", rec.Code, rec.Body.String())
	}
	ecoAfter, _ := readEco()
	if len(ecoAfter.Bots) != 1 || len(ecoAfter.Bots[0].Observations) != 1 {
		t.Fatalf("expected 1 observation saved, got %+v", ecoAfter.Bots)
	}
}
