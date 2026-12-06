package main

import (
	"encoding/json"
	"errors"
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

// plannedTicket is a planned work unit inside a project before or alongside chat execution.
type plannedTicket struct {
	ID             string `json:"id"`
	Nr             int    `json:"nr"`
	Title          string `json:"title"`
	Goal           string `json:"goal,omitempty"`
	Spec           string `json:"spec,omitempty"`
	Tool           string `json:"tool,omitempty"`
	Status         string `json:"status"`
	LinkedTicketNr int    `json:"linked_ticket_nr,omitempty"`
}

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
	ID             string            `json:"id"`
	WorkspaceID    string            `json:"workspace_id,omitempty"`
	Title          string            `json:"title"`
	Goal           string            `json:"goal"`
	Created        string            `json:"created"`
	MinTickets     int               `json:"min_tickets"`
	X              float64           `json:"x,omitempty"`
	Y              float64           `json:"y,omitempty"`
	Sessions       map[string]string `json:"sessions"`
	PlannedTickets []plannedTicket   `json:"planned_tickets,omitempty"`
	Tickets        []ticket          `json:"tickets"`
}

// projectID is the creation time; it names the file and is the only id the API accepts (no path tricks).
var projectID = regexp.MustCompile(`^\d{8}-\d{6}$`)

// projectMu guards the project files against two writes at the same time.
var projectMu sync.Mutex

var plannedStatuses = map[string]bool{"offen": true, "aktiv": true, "erledigt": true}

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
	if p.Tickets == nil {
		p.Tickets = []ticket{}
	}
	if p.PlannedTickets == nil {
		p.PlannedTickets = []plannedTicket{}
	}
	if p.MinTickets <= 0 {
		p.MinTickets = minTickets
	}
	return p, nil
}

// saveProject writes atomically via a temp file + rename so crashes never corrupt project JSONs.
func saveProject(p *project) error {
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	target := projectPath(p.ID)
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, target)
}

// projectInfo is one summary entry of the project list.
type projectInfo struct {
	ID            string  `json:"id"`
	WorkspaceID   string  `json:"workspace_id,omitempty"`
	Title         string  `json:"title"`
	Goal          string  `json:"goal"`
	Created       string  `json:"created"`
	Tickets       int     `json:"tickets"`
	MinTickets    int     `json:"min_tickets"`
	Planned       int     `json:"planned"`
	PlannedDone   int     `json:"planned_done"`
	ContextTokens int     `json:"context_tokens"`
	OutputTokens  int     `json:"output_tokens"`
	CostUSD       float64 `json:"cost_usd"`
	X             float64 `json:"x,omitempty"`
	Y             float64 `json:"y,omitempty"`
}

func loadAllProjects() []*project {
	entries, _ := os.ReadDir(projectDir)
	list := []*project{}
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok {
			continue
		}
		if p, err := loadProject(id); err == nil {
			list = append(list, p)
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID > list[j].ID })
	return list
}

func summarizeProject(p *project) projectInfo {
	var ctxTok, outTok, plannedDone int
	var cost float64
	for _, t := range p.Tickets {
		ctxTok += t.ContextTokens
		outTok += t.OutputTokens
		cost += t.CostUSD
	}
	for _, pt := range p.PlannedTickets {
		if pt.Status == "erledigt" {
			plannedDone++
		}
	}
	return projectInfo{
		ID:            p.ID,
		WorkspaceID:   p.WorkspaceID,
		Title:         p.Title,
		Goal:          p.Goal,
		Created:       p.Created,
		Tickets:       len(p.Tickets),
		MinTickets:    p.MinTickets,
		Planned:       len(p.PlannedTickets),
		PlannedDone:   plannedDone,
		ContextTokens: ctxTok,
		OutputTokens:  outTok,
		CostUSD:       cost,
		X:             p.X,
		Y:             p.Y,
	}
}

// handleProjects lists all projects, newest first.
func handleProjects(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	projects := loadAllProjects()
	list := make([]projectInfo, 0, len(projects))
	for _, p := range projects {
		list = append(list, summarizeProject(p))
	}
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

// handleProjectCreate starts a new project from a title, optional goal, workspace_id and min_tickets.
func handleProjectCreate(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	var req struct {
		Title       string  `json:"title"`
		Goal        string  `json:"goal"`
		WorkspaceID string  `json:"workspace_id"`
		MinTickets  int     `json:"min_tickets"`
		X           float64 `json:"x"`
		Y           float64 `json:"y"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&req); err != nil || strings.TrimSpace(req.Title) == "" {
		writeError(w, http.StatusBadRequest, "Projektname fehlt")
		return
	}
	targetTickets := req.MinTickets
	if targetTickets <= 0 {
		targetTickets = minTickets
	}
	projectMu.Lock()
	defer projectMu.Unlock()
	now := time.Now()
	p := &project{
		ID:             now.Format("20060102-150405"),
		WorkspaceID:    strings.TrimSpace(req.WorkspaceID),
		Title:          strings.TrimSpace(req.Title),
		Goal:           strings.TrimSpace(req.Goal),
		Created:        now.Format(time.RFC3339),
		MinTickets:     targetTickets,
		X:              req.X,
		Y:              req.Y,
		Sessions:       map[string]string{},
		PlannedTickets: []plannedTicket{},
		Tickets:        []ticket{},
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

func validatePlannedTickets(list []plannedTicket) error {
	seen := map[string]bool{}
	for _, pt := range list {
		if strings.TrimSpace(pt.ID) == "" {
			return errors.New("Geplantes Ticket ohne ID")
		}
		if seen[pt.ID] {
			return errors.New("Doppelte Ticket-ID: " + pt.ID)
		}
		seen[pt.ID] = true
		if strings.TrimSpace(pt.Title) == "" {
			return errors.New("Geplantes Ticket ohne Titel")
		}
		if pt.Status != "" && !plannedStatuses[pt.Status] {
			return errors.New("Unbekannter Ticket-Status: " + pt.Status)
		}
	}
	return nil
}

// handleProjectUpdate updates workspace assignment, goal, canvas coordinates and planned tickets.
func handleProjectUpdate(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	var req struct {
		Title          *string          `json:"title"`
		Goal           *string          `json:"goal"`
		WorkspaceID    *string          `json:"workspace_id"`
		MinTickets     *int             `json:"min_tickets"`
		X              *float64         `json:"x"`
		Y              *float64         `json:"y"`
		PlannedTickets *[]plannedTicket `json:"planned_tickets"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 256<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültiges JSON: "+err.Error())
		return
	}
	if req.PlannedTickets != nil {
		if err := validatePlannedTickets(*req.PlannedTickets); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	projectMu.Lock()
	defer projectMu.Unlock()
	p, err := loadProject(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "Projekt nicht gefunden")
		return
	}
	if req.Title != nil {
		t := strings.TrimSpace(*req.Title)
		if t == "" {
			writeError(w, http.StatusBadRequest, "Projektname darf nicht leer sein")
			return
		}
		p.Title = t
	}
	if req.Goal != nil {
		p.Goal = strings.TrimSpace(*req.Goal)
	}
	if req.WorkspaceID != nil {
		p.WorkspaceID = strings.TrimSpace(*req.WorkspaceID)
	}
	if req.MinTickets != nil && *req.MinTickets > 0 {
		p.MinTickets = *req.MinTickets
	}
	if req.X != nil {
		p.X = *req.X
	}
	if req.Y != nil {
		p.Y = *req.Y
	}
	if req.PlannedTickets != nil {
		next := make([]plannedTicket, 0, len(*req.PlannedTickets))
		for i, pt := range *req.PlannedTickets {
			if pt.Status == "" {
				pt.Status = "offen"
			}
			pt.Nr = i + 1
			next = append(next, pt)
		}
		p.PlannedTickets = next
	}
	if err := saveProject(p); err != nil {
		writeError(w, http.StatusInternalServerError, "Projekt nicht speicherbar")
		return
	}
	writeJSON(w, http.StatusOK, p)
}
