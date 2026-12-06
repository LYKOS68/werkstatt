package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// ecoFile holds workspaces and catalog cards (agents, skills, plugins) of the ecosystem area.
var ecoFile = filepath.Join(dataDir, "oekosystem.json")

// ecoMu serializes writes, so two saves at once never interleave.
var ecoMu sync.Mutex

// serverStarted records when this Go process booted for uptime monitoring.
var serverStarted = time.Now()

// workspace groups up to ~100 projects with shared goals and rules.
type workspace struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Goal        string `json:"goal,omitempty"`
	Rules       string `json:"rules,omitempty"`
	MaxProjects int    `json:"max_projects,omitempty"`
	Created     string `json:"created,omitempty"`
}

// card is one catalog entry (agent, skill or plugin) on the ecosystem canvas and catalog.
type card struct {
	ID          string  `json:"id"`
	Kind        string  `json:"kind"`
	Title       string  `json:"title"`
	Text        string  `json:"text"`
	Status      string  `json:"status,omitempty"`
	Provider    string  `json:"provider,omitempty"`
	Source      string  `json:"source,omitempty"`
	Tags        string  `json:"tags,omitempty"`
	WorkspaceID string  `json:"workspace_id,omitempty"`
	X           float64 `json:"x"`
	Y           float64 `json:"y"`
}

type ecosystem struct {
	Workspaces []workspace `json:"workspaces"`
	Cards      []card      `json:"cards"`
	Bots       []bot       `json:"bots"`
}

// kinds lists the allowed catalog card kinds; cardStatuses lists allowed lifecycle states.
var (
	kinds        = map[string]bool{"agent": true, "skill": true, "plugin": true}
	cardStatuses = map[string]bool{"aktiv": true, "geplant": true, "pausiert": true}
)

// readEco returns an empty ecosystem when the file does not exist yet.
func readEco() (ecosystem, error) {
	eco := ecosystem{Workspaces: []workspace{}, Cards: []card{}, Bots: []bot{}}
	data, err := os.ReadFile(ecoFile)
	if errors.Is(err, os.ErrNotExist) {
		return eco, nil
	}
	if err != nil {
		return eco, err
	}
	if err := json.Unmarshal(data, &eco); err != nil {
		return eco, err
	}
	if eco.Workspaces == nil {
		eco.Workspaces = []workspace{}
	}
	if eco.Cards == nil {
		eco.Cards = []card{}
	}
	if eco.Bots == nil {
		eco.Bots = []bot{}
	}
	for i := range eco.Bots {
		normalizeBot(&eco.Bots[i])
	}
	return eco, nil
}

// validate checks workspaces and cards for missing IDs, unknown kinds/statuses or duplicates.
func (e ecosystem) validate() error {
	seenWS := map[string]bool{}
	for _, ws := range e.Workspaces {
		switch {
		case strings.TrimSpace(ws.ID) == "":
			return errors.New("workspace without id")
		case strings.TrimSpace(ws.Name) == "":
			return errors.New("workspace without name")
		case seenWS[ws.ID]:
			return errors.New("duplicate workspace id " + ws.ID)
		}
		seenWS[ws.ID] = true
	}
	seen := map[string]bool{}
	for _, c := range e.Cards {
		switch {
		case c.ID == "":
			return errors.New("card without id")
		case !kinds[c.Kind]:
			return errors.New("unknown kind " + c.Kind + ", allowed: agent, skill, plugin")
		case c.Status != "" && !cardStatuses[c.Status]:
			return errors.New("unknown status " + c.Status + ", allowed: aktiv, geplant, pausiert")
		case seen[c.ID]:
			return errors.New("duplicate id " + c.ID)
		}
		seen[c.ID] = true
	}
	seenBot := map[string]bool{}
	for _, b := range e.Bots {
		if err := validateBot(b); err != nil {
			return err
		}
		if seenBot[b.ID] {
			return errors.New("duplicate bot id " + b.ID)
		}
		seenBot[b.ID] = true
	}
	return nil
}

// writeEco writes to a temp file and renames it, so a crash never leaves a half-written file.
func writeEco(e ecosystem) error {
	if err := os.MkdirAll(filepath.Dir(ecoFile), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	tmp := ecoFile + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, ecoFile)
}

// handleEcoGet serves GET /api/eco.
func handleEcoGet(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	eco, err := readEco()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "oekosystem.json not readable: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, eco)
}

// handleEcoPut serves PUT /api/eco: the body replaces workspaces and catalog cards.
func handleEcoPut(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	var eco ecosystem
	dec := json.NewDecoder(io.LimitReader(r.Body, 2<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&eco); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if eco.Workspaces == nil {
		eco.Workspaces = []workspace{}
	}
	if eco.Cards == nil {
		eco.Cards = []card{}
	}
	if eco.Bots == nil {
		if cur, err := readEco(); err == nil {
			eco.Bots = cur.Bots
		} else {
			eco.Bots = []bot{}
		}
	}
	for i := range eco.Bots {
		normalizeBot(&eco.Bots[i])
	}
	for i := range eco.Workspaces {
		if eco.Workspaces[i].MaxProjects <= 0 {
			eco.Workspaces[i].MaxProjects = 100
		}
	}
	if err := eco.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ecoMu.Lock()
	defer ecoMu.Unlock()
	if err := writeEco(eco); err != nil {
		writeError(w, http.StatusInternalServerError, "save failed: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, eco)
}

type toolStatus struct {
	Name      string `json:"name"`
	Available bool   `json:"available"`
	Path      string `json:"path,omitempty"`
	Version   string `json:"version,omitempty"`
	Detail    string `json:"detail,omitempty"`
}

type providerMetric struct {
	Provider      string  `json:"provider"`
	Tickets       int     `json:"tickets"`
	ContextTokens int     `json:"context_tokens"`
	OutputTokens  int     `json:"output_tokens"`
	CostUSD       float64 `json:"cost_usd"`
	AvgMs         int64   `json:"avg_ms"`
}

type modelMetric struct {
	Provider      string  `json:"provider"`
	Model         string  `json:"model"`
	Tickets       int     `json:"tickets"`
	ContextTokens int     `json:"context_tokens"`
	OutputTokens  int     `json:"output_tokens"`
	CostUSD       float64 `json:"cost_usd"`
}

type ecoMonitor struct {
	CheckedAt string `json:"checked_at"`
	Server    struct {
		StartedAt string `json:"started_at"`
		UptimeSec int64  `json:"uptime_sec"`
		GoVersion string `json:"go_version"`
		OS        string `json:"os"`
		Arch      string `json:"arch"`
		ChatBusy  bool   `json:"chat_busy"`
	} `json:"server"`
	Tools     []toolStatus `json:"tools"`
	Telemetry struct {
		Workspaces    int              `json:"workspaces"`
		Projects      int              `json:"projects"`
		ProjectsReady int              `json:"projects_ready"`
		TicketsTotal  int              `json:"tickets_total"`
		PlannedTotal  int              `json:"planned_total"`
		PlannedOpen   int              `json:"planned_open"`
		PlannedActive int              `json:"planned_active"`
		PlannedDone   int              `json:"planned_done"`
		ContextTokens int              `json:"context_tokens"`
		OutputTokens  int              `json:"output_tokens"`
		CostUSD       float64          `json:"cost_usd"`
		AvgMs         int64            `json:"avg_ms"`
		ByProvider    []providerMetric `json:"by_provider"`
		ByModel       []modelMetric    `json:"by_model"`
	} `json:"telemetry"`
	Catalog struct {
		Agents  int `json:"agents"`
		Skills  int `json:"skills"`
		Plugins int `json:"plugins"`
		Active  int `json:"active"`
		Planned int `json:"planned"`
		Paused  int `json:"paused"`
	} `json:"catalog"`
	Data struct {
		RhymeVowels   []vowelInfo `json:"rhyme_vowels"`
		RhymeWords    int         `json:"rhyme_words"`
		LyricsFiles   int         `json:"lyrics_files"`
		DocsFiles     int         `json:"docs_files"`
		PckFiles      int         `json:"pck_files"`
		ProjectFiles  int         `json:"project_files"`
		HasEcosystem  bool        `json:"has_ecosystem"`
		HasWordClass  bool        `json:"has_word_classes"`
	} `json:"data"`
}

func probeTool(ctx context.Context, name string, args ...string) toolStatus {
	st := toolStatus{Name: name}
	p, err := exec.LookPath(name)
	if err != nil {
		return st
	}
	st.Available = true
	st.Path = p
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, name, args...).CombinedOutput()
	line := strings.TrimSpace(strings.Split(strings.TrimSpace(string(out)), "\n")[0])
	if line != "" {
		st.Version = line
	} else if err != nil {
		st.Detail = err.Error()
	}
	return st
}

func countFilesInDir(dir string, exts ...string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if len(exts) == 0 {
			n++
			continue
		}
		for _, ext := range exts {
			if strings.HasSuffix(strings.ToLower(e.Name()), ext) {
				n++
				break
			}
		}
	}
	return n
}

// handleEcoMonitor gathers live CLI/tool availability, project/ticket telemetry and local data counts.
// Only explicit workspace paths (docs/, pck/) are inspected; locked directories are never touched.
func handleEcoMonitor(w http.ResponseWriter, r *http.Request) {
	if !localOnly(w, r) {
		return
	}
	var m ecoMonitor
	m.CheckedAt = time.Now().Format(time.RFC3339)
	m.Server.StartedAt = serverStarted.Format(time.RFC3339)
	m.Server.UptimeSec = int64(time.Since(serverStarted).Seconds())
	m.Server.GoVersion = runtime.Version()
	m.Server.OS = runtime.GOOS
	m.Server.Arch = runtime.GOARCH
	if chatMu.TryLock() {
		chatMu.Unlock()
	} else {
		m.Server.ChatBusy = true
	}

	toolSpecs := []struct {
		name string
		args []string
	}{
		{"opencode", []string{"--version"}},
		{"agy", []string{"--version"}},
		{"claude", []string{"--version"}},
		{"go", []string{"version"}},
		{"git", []string{"--version"}},
	}
	m.Tools = make([]toolStatus, len(toolSpecs))
	var wg sync.WaitGroup
	for i, spec := range toolSpecs {
		wg.Add(1)
		go func(idx int, name string, args []string) {
			defer wg.Done()
			st := probeTool(r.Context(), name, args...)
			if name == "git" && st.Available {
				cctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
				out, err := exec.CommandContext(cctx, "git", "status", "--short").Output()
				cancel()
				if err == nil {
					lines := strings.FieldsFunc(string(out), func(c rune) bool { return c == '\n' || c == '\r' })
					st.Detail = itoa(len(lines)) + " offene Änderungen"
				} else {
					st.Detail = "kein aktives Git-Repo"
				}
			}
			m.Tools[idx] = st
		}(i, spec.name, spec.args)
	}
	wg.Wait()

	eco, err := readEco()
	if err == nil {
		m.Telemetry.Workspaces = len(eco.Workspaces)
		for _, c := range eco.Cards {
			switch c.Kind {
			case "agent":
				m.Catalog.Agents++
			case "skill":
				m.Catalog.Skills++
			case "plugin":
				m.Catalog.Plugins++
			}
			switch c.Status {
			case "geplant":
				m.Catalog.Planned++
			case "pausiert":
				m.Catalog.Paused++
			default:
				m.Catalog.Active++
			}
		}
	}

	projects := loadAllProjects()
	m.Telemetry.Projects = len(projects)
	m.Data.ProjectFiles = len(projects)
	provAgg := map[string]*providerMetric{}
	provMs := map[string]int64{}
	modelAgg := map[string]*modelMetric{}
	var totalMs int64

	for _, p := range projects {
		if len(p.Tickets) >= p.MinTickets {
			m.Telemetry.ProjectsReady++
		}
		for _, pt := range p.PlannedTickets {
			m.Telemetry.PlannedTotal++
			switch pt.Status {
			case "aktiv":
				m.Telemetry.PlannedActive++
			case "erledigt":
				m.Telemetry.PlannedDone++
			default:
				m.Telemetry.PlannedOpen++
			}
		}
		for _, t := range p.Tickets {
			m.Telemetry.TicketsTotal++
			m.Telemetry.ContextTokens += t.ContextTokens
			m.Telemetry.OutputTokens += t.OutputTokens
			m.Telemetry.CostUSD += t.CostUSD
			totalMs += t.Ms

			prov := t.Provider
			if prov == "" {
				prov = "unbekannt"
			}
			pm, ok := provAgg[prov]
			if !ok {
				pm = &providerMetric{Provider: prov}
				provAgg[prov] = pm
			}
			pm.Tickets++
			pm.ContextTokens += t.ContextTokens
			pm.OutputTokens += t.OutputTokens
			pm.CostUSD += t.CostUSD
			provMs[prov] += t.Ms

			mod := t.Model
			if mod == "" {
				mod = "(standard)"
			}
			mk := prov + "\x00" + mod
			mm, ok := modelAgg[mk]
			if !ok {
				mm = &modelMetric{Provider: prov, Model: mod}
				modelAgg[mk] = mm
			}
			mm.Tickets++
			mm.ContextTokens += t.ContextTokens
			mm.OutputTokens += t.OutputTokens
			mm.CostUSD += t.CostUSD
		}
	}
	if m.Telemetry.TicketsTotal > 0 {
		m.Telemetry.AvgMs = totalMs / int64(m.Telemetry.TicketsTotal)
	}
	m.Telemetry.ByProvider = make([]providerMetric, 0, len(provAgg))
	for k, pm := range provAgg {
		if pm.Tickets > 0 {
			pm.AvgMs = provMs[k] / int64(pm.Tickets)
		}
		m.Telemetry.ByProvider = append(m.Telemetry.ByProvider, *pm)
	}
	sort.Slice(m.Telemetry.ByProvider, func(i, j int) bool {
		return m.Telemetry.ByProvider[i].Tickets > m.Telemetry.ByProvider[j].Tickets
	})
	m.Telemetry.ByModel = make([]modelMetric, 0, len(modelAgg))
	for _, mm := range modelAgg {
		m.Telemetry.ByModel = append(m.Telemetry.ByModel, *mm)
	}
	sort.Slice(m.Telemetry.ByModel, func(i, j int) bool {
		return m.Telemetry.ByModel[i].Tickets > m.Telemetry.ByModel[j].Tickets
	})

	m.Data.RhymeVowels = make([]vowelInfo, 0, len(order))
	for _, v := range order {
		if vd, err := loadVowel(v); err == nil {
			m.Data.RhymeVowels = append(m.Data.RhymeVowels, vd.vowelInfo)
			m.Data.RhymeWords += vd.Count
		}
	}
	m.Data.LyricsFiles = countFilesInDir(filepath.Join(dataDir, "lyrics"), ".txt", ".md")
	m.Data.DocsFiles = countFilesInDir(dataDir, ".md")
	m.Data.PckFiles = countFilesInDir("pck")
	_, ecoStatErr := os.Stat(ecoFile)
	m.Data.HasEcosystem = ecoStatErr == nil
	_, clsStatErr := os.Stat(filepath.Join(dataDir, classesFile))
	m.Data.HasWordClass = clsStatErr == nil

	writeJSON(w, http.StatusOK, m)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
