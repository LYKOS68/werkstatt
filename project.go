package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// A project is one chat session in the KI-Zentrale: at least minTickets user inputs towards one goal.
// Every input is a ticket with measured context, output, cost, duration and changed files.
// Each project is one JSON file in docs/projekte/, so it can be read, diffed and archived like any document.
const projectDir, minTickets = "docs/projekte", 30

// ticket is one user input and what it cost. ContextTokens is everything the model read
// (prompt, project files, history), OutputTokens what it wrote including hidden reasoning.
type ticket struct {
	Nr            int      `json:"nr"`
	Time          string   `json:"time"`
	Provider      string   `json:"provider"`
	Model         string   `json:"model"`
	Mode          string   `json:"mode"`
	Input         string   `json:"input"`
	Reply         string   `json:"reply"`
	Ms            int64    `json:"ms"`
	ContextTokens int      `json:"context_tokens"`
	OutputTokens  int      `json:"output_tokens"`
	CostUSD       float64  `json:"cost_usd"`
	Changed       []string `json:"changed,omitempty"`
	Error         string   `json:"error,omitempty"`
}

// project keeps one CLI session per provider, so every CLI remembers the earlier tickets of this project.
type project struct {
	ID         string            `json:"id"`
	Title      string            `json:"title"`
	Goal       string            `json:"goal"`
	Created    string            `json:"created"`
	MinTickets int               `json:"min_tickets"`
	Sessions   map[string]string `json:"sessions"`
	Tickets    []ticket          `json:"tickets"`
}

// projectID is the creation time; it names the file and is the only id the API accepts (no path tricks).
var projectID = regexp.MustCompile(`^\d{8}-\d{6}$`)

// projectMu guards the project files against two writes at the same time.
var projectMu sync.Mutex

func projectPath(id string) string { return filepath.Join(projectDir, id+".json") }

func loadProject(id string) (*project, error) {
	if !projectID.MatchString(id) {
		return nil, os.ErrNotExist
	}
	data, err := os.ReadFile(projectPath(id))
	if err != nil {
		return nil, err
	}
	p := &project{}
	if err := json.Unmarshal(data, p); err != nil {
		return nil, err
	}
	if p.Sessions == nil {
		p.Sessions = map[string]string{}
	}
	return p, nil
}

func saveProject(p *project) error {
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(projectPath(p.ID), data, 0o644)
}

// projectInfo is one line of the project list.
type projectInfo struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Goal       string `json:"goal"`
	Tickets    int    `json:"tickets"`
	MinTickets int    `json:"min_tickets"`
}

// handleProjects lists all projects, newest first.
func handleProjects(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	entries, _ := os.ReadDir(projectDir)
	list := []projectInfo{}
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok {
			continue
		}
		if p, err := loadProject(id); err == nil {
			list = append(list, projectInfo{p.ID, p.Title, p.Goal, len(p.Tickets), p.MinTickets})
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID > list[j].ID })
	writeJSON(w, http.StatusOK, list)
}

// handleProjectGet returns one project with all tickets, so the chat can show its history.
func handleProjectGet(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	p, err := loadProject(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "Projekt nicht gefunden")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// handleProjectCreate starts a new project from a title and a goal.
func handleProjectCreate(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	var req struct{ Title, Goal string }
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&req); err != nil || strings.TrimSpace(req.Title) == "" {
		writeError(w, http.StatusBadRequest, "Projektname fehlt")
		return
	}
	projectMu.Lock()
	defer projectMu.Unlock()
	now := time.Now()
	p := &project{
		ID: now.Format("20060102-150405"), Title: strings.TrimSpace(req.Title), Goal: strings.TrimSpace(req.Goal),
		Created: now.Format(time.RFC3339), MinTickets: minTickets, Sessions: map[string]string{}, Tickets: []ticket{},
	}
	if _, err := os.Stat(projectPath(p.ID)); err == nil {
		writeError(w, http.StatusConflict, "Projekt mit dieser Zeit existiert schon, bitte eine Sekunde warten")
		return
	}
	if err := saveProject(p); err != nil {
		writeError(w, http.StatusInternalServerError, "Projekt nicht speicherbar")
		return
	}
	writeJSON(w, http.StatusCreated, p)
}
