package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

// ecoFile holds all cards of the ecosystem area: agents, skills and plugins.
var ecoFile = filepath.Join(dataDir, "oekosystem.json")

// ecoMu serializes writes, so two saves at once never interleave.
var ecoMu sync.Mutex

// card is one field on the ecosystem canvas; x and y are its world position.
type card struct {
	ID    string  `json:"id"`
	Kind  string  `json:"kind"`
	Title string  `json:"title"`
	Text  string  `json:"text"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
}

type ecosystem struct {
	Cards []card `json:"cards"`
}

// kinds lists the allowed card kinds.
var kinds = map[string]bool{"agent": true, "skill": true, "plugin": true}

// readEco returns an empty ecosystem when the file does not exist yet.
func readEco() (ecosystem, error) {
	eco := ecosystem{Cards: []card{}}
	data, err := os.ReadFile(ecoFile)
	if errors.Is(err, os.ErrNotExist) {
		return eco, nil
	}
	if err != nil {
		return eco, err
	}
	return eco, json.Unmarshal(data, &eco)
}

// validate rejects cards without id, with an unknown kind or with a duplicate id.
func (e ecosystem) validate() error {
	seen := map[string]bool{}
	for _, c := range e.Cards {
		switch {
		case c.ID == "":
			return errors.New("card without id")
		case !kinds[c.Kind]:
			return errors.New("unknown kind " + c.Kind + ", allowed: agent, skill, plugin")
		case seen[c.ID]:
			return errors.New("duplicate id " + c.ID)
		}
		seen[c.ID] = true
	}
	return nil
}

// writeEco writes to a temp file and renames it, so a crash never leaves a half-written file.
func writeEco(e ecosystem) error {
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
	eco, err := readEco()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "oekosystem.json not readable: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, eco)
}

// handleEcoPut serves PUT /api/eco: the body replaces all cards.
func handleEcoPut(w http.ResponseWriter, r *http.Request) {
	var eco ecosystem
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&eco); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if eco.Cards == nil {
		eco.Cards = []card{}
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
