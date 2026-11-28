package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/LYKOS68/werkstatt/agent_protocols/go_expert/capabilities"
	"github.com/LYKOS68/werkstatt/devagent"
	"github.com/LYKOS68/werkstatt/reimarchiv"
)

// Hunspell de_DE (LibreOffice), encoded in ISO-8859-1.
const source = "https://raw.githubusercontent.com/LibreOffice/dictionaries/master/de/de_DE_frami.dic"

// nuclei maps vowel groups spoken as one syllable to the vowels they count for (Haus -> a and u).
var nuclei = map[string]string{
	"a": "a", "aa": "a", "ai": "ai", "au": "au", "ay": "a",
	"e": "e", "ee": "e", "ei": "ei", "eu": "eu", "ey": "e",
	"i": "i", "ie": "i", "o": "o", "oo": "o", "u": "u",
	"ä": "ä", "äu": "äu", "ö": "ö", "ü": "ü",
}

// dataDir holds the vowel lists and, in lyrics/, the default text sources.
const dataDir = "docs"

// files maps each vowel to its output file; umlauts are spelled out for safe file names.
var files = map[rune]string{'a': "a", 'e': "e", 'i': "i", 'o': "o", 'u': "u", 'ä': "ae", 'ö': "oe", 'ü': "ue"}

// words holds the lists per vowel, seen holds every known word in lowercase.
var words, seen = map[rune][]string{}, map[string]bool{}

// classesFile maps every listed word to its word class: noun, verb, adj or other.
const classesFile = "word_classes.json"

// adjectives and verbs hold lowercase forms taken from Hunspell flags; classes is the persisted word -> class map.
var adjectives, verbs, classes = map[string]bool{}, map[string]bool{}, map[string]string{}

// order fixes the vowel sequence for the API, since map iteration is random.
var order = []rune("aeiouäöü")

type vowelInfo struct {
	Vowel string `json:"vowel"`
	ID    string `json:"id"`
	Count int    `json:"count"`
}

// wordClasses splits one vowel list by word class; every slice keeps the order of the list.
type wordClasses struct {
	Noun  []string `json:"noun"`
	Verb  []string `json:"verb"`
	Adj   []string `json:"adj"`
	Other []string `json:"other"`
}

// vowelData is one vowel with its words, served by GET /api/words.
type vowelData struct {
	vowelInfo
	Words   []string    `json:"words"`
	Classes wordClasses `json:"classes"`
}

// agentToken lets the page served from here open the agent socket without a manual link.
type agentToken struct {
	Token string `json:"token"`
}

type apiError struct {
	Error string `json:"error"`
}

func listPath(id string) string { return filepath.Join(dataDir, id+"_one_syllable.json") }

// writeJSON indents the body, so curl and the browser show readable JSON; it marshals before the header
// (json_serialization.md rule 6), so a marshalling failure still becomes a 500.
func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		status, body = http.StatusInternalServerError, []byte(`{"error":"response not serializable"}`)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(append(body, '\n'))
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, apiError{msg})
}

// loadVowel reads one list from disk per request, so a new run of the generator shows up without restart.
func loadVowel(v rune) (vowelData, error) {
	data, err := os.ReadFile(listPath(files[v]))
	if err != nil {
		return vowelData{}, err
	}
	words := []string{}
	if err := json.Unmarshal(data, &words); err != nil {
		return vowelData{}, err
	}
	return vowelData{vowelInfo: vowelInfo{string(v), files[v], len(words)}, Words: words}, nil
}

// readClasses reads the word -> class map written by the generator.
func readClasses() (map[string]string, error) {
	data, err := os.ReadFile(filepath.Join(dataDir, classesFile))
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	return m, json.Unmarshal(data, &m)
}

// groupClasses sorts words into their classes; unknown words count as other.
func groupClasses(words []string, cls map[string]string) wordClasses {
	wc := wordClasses{[]string{}, []string{}, []string{}, []string{}}
	for _, w := range words {
		switch cls[w] {
		case "noun":
			wc.Noun = append(wc.Noun, w)
		case "verb":
			wc.Verb = append(wc.Verb, w)
		case "adj":
			wc.Adj = append(wc.Adj, w)
		default:
			wc.Other = append(wc.Other, w)
		}
	}
	return wc
}

// loadAll reads the class map once and attaches the classes to every vowel.
func loadAll() ([]vowelData, error) {
	cls, err := readClasses()
	if err != nil {
		return nil, err
	}
	all := make([]vowelData, 0, len(order))
	for _, v := range order {
		d, err := loadVowel(v)
		if err != nil {
			return nil, err
		}
		d.Classes = groupClasses(d.Words, cls)
		all = append(all, d)
	}
	return all, nil
}

// vowelByID resolves a path id (a, ae, ...) to its vowel rune.
func vowelByID(id string) (rune, bool) {
	for _, v := range order {
		if files[v] == id {
			return v, true
		}
	}
	return 0, false
}

func handleWords(w http.ResponseWriter, r *http.Request) {
	all, err := loadAll()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "lists not readable, run the generator first")
		return
	}
	writeJSON(w, http.StatusOK, all)
}

func handleVowels(w http.ResponseWriter, r *http.Request) {
	all, err := loadAll()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "lists not readable, run the generator first")
		return
	}
	infos := make([]vowelInfo, len(all))
	for i, d := range all {
		infos[i] = d.vowelInfo
	}
	writeJSON(w, http.StatusOK, infos)
}

// handleVowel serves GET /api/vowels/{id} and, with words=true, GET /api/vowels/{id}/words.
func handleVowel(words bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, ok := vowelByID(r.PathValue("id"))
		if !ok {
			writeError(w, http.StatusNotFound, "unknown vowel id")
			return
		}
		d, err := loadVowel(v)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "list not readable, run the generator first")
			return
		}
		if words {
			writeJSON(w, http.StatusOK, d.Words)
			return
		}
		writeJSON(w, http.StatusOK, d.vowelInfo)
	}
}

// handleAPIFallback answers unknown API routes and wrong methods with JSON instead of plain text.
func handleAPIFallback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeError(w, http.StatusNotFound, "unknown endpoint")
}

func handleAgentToken(w http.ResponseWriter, r *http.Request) {
	t, err := devagent.ReadToken()
	if err != nil {
		writeError(w, http.StatusNotFound, "agent token not found, start the agent first")
		return
	}
	// no-store keeps the token out of every cache, it is only meant for this one page load.
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, agentToken{Token: t})
}

// newMux builds all routes, wrapped in withErrorLog; split from serve so tests run the real router without port 8000.
func newMux() http.Handler {
	mux := http.NewServeMux()
	// "/" without method: "GET /" would conflict with the method-less "/api/" fallback.
	// no-cache makes browsers revalidate web/ on every load, so an edited app.js is never served stale.
	files := http.FileServer(http.Dir("web"))
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	}))
	mux.HandleFunc("GET /api/words", handleWords)
	mux.HandleFunc("GET /api/vowels", handleVowels)
	mux.HandleFunc("GET /api/vowels/{id}", handleVowel(false))
	mux.HandleFunc("GET /api/vowels/{id}/words", handleVowel(true))
	mux.HandleFunc("GET /api/agent-token", handleAgentToken)
	mux.HandleFunc("GET /api/inventory", handleList(inventory))
	mux.HandleFunc("GET /api/inventory/{id}", handleGet(inventory))
	mux.HandleFunc("POST /api/inventory", handleCreate(inventory, "/api/inventory"))
	mux.HandleFunc("PUT /api/inventory/{id}", handleUpdate(inventory))
	mux.HandleFunc("DELETE /api/inventory/{id}", handleDelete(inventory))
	mux.HandleFunc("GET /api/lyrics", handleList(lyrics))
	mux.HandleFunc("GET /api/lyrics/{id}", handleGet(lyrics))
	mux.HandleFunc("POST /api/lyrics", handleCreate(lyrics, "/api/lyrics"))
	mux.HandleFunc("PUT /api/lyrics/{id}", handleUpdate(lyrics))
	mux.HandleFunc("DELETE /api/lyrics/{id}", handleDelete(lyrics))
	mux.HandleFunc("GET /api/tasks", handleList(tasks))
	mux.HandleFunc("GET /api/tasks/{id}", handleGet(tasks))
	mux.HandleFunc("POST /api/tasks", handleCreate(tasks, "/api/tasks"))
	mux.HandleFunc("PUT /api/tasks/{id}", handleUpdate(tasks))
	mux.HandleFunc("DELETE /api/tasks/{id}", handleDelete(tasks))
	mux.HandleFunc("GET /api/health", handleHealth)
	mux.HandleFunc("GET /api/layout", handleLayoutGet)
	mux.HandleFunc("PUT /api/layout", handleLayoutPut)
	mux.HandleFunc("/api/", handleAPIFallback)
	return withErrorLog(mux)
}

// serve exposes web/ and the REST API on localhost:8000.
func serve() { panic(http.ListenAndServe("localhost:8000", newMux())) }

func isVowel(r rune) bool { return strings.ContainsRune("aeiouyäöü", r) }

// nucleus returns the vowels of w's only vowel group, or "" if w has not exactly one syllable.
func nucleus(w []rune) string {
	group, n := "", 0
	for i := 0; i < len(w); i++ {
		if !isVowel(w[i]) || (w[i] == 'u' && i > 0 && w[i-1] == 'q') {
			continue
		}
		j := i
		for j < len(w) && isVowel(w[j]) {
			j++
		}
		group, n, i = string(w[i:j]), n+1, j
	}
	if n != 1 {
		return ""
	}
	return nuclei[group]
}

// add sorts w into the vowel lists unless it is too short, an abbreviation, a duplicate or not one syllable.
func add(w []rune) {
	lower := make([]rune, len(w))
	for i, r := range w {
		if !unicode.IsLetter(r) || (i > 0 && unicode.IsUpper(r)) {
			return
		}
		lower[i] = unicode.ToLower(r)
	}
	key := string(lower)
	if len(w) < 2 || seen[key] {
		return
	}
	seen[key] = true
	for _, v := range nucleus(lower) {
		words[v] = append(words[v], string(w))
	}
}

// markClass records adjectives (flags A, C) and verbs: an infinitive with conjugation flags W-Z
// and its stem (laufen -> lauf), since the one-syllable lists hold stems, not infinitives.
func markClass(root, flags string) {
	if root == "" || unicode.IsUpper([]rune(root)[0]) {
		return
	}
	if strings.ContainsAny(flags, "AC") {
		adjectives[root] = true
	}
	if strings.ContainsAny(flags, "WXYZ") && strings.HasSuffix(root, "n") {
		verbs[root] = true
		if stem, ok := strings.CutSuffix(root, "en"); ok {
			verbs[stem] = true
		} else {
			verbs[strings.TrimSuffix(root, "n")] = true
		}
	}
}

// classify derives the word class: German nouns are capitalized, the rest comes from the dictionary flags.
func classify(w string) string {
	l := strings.ToLower(w)
	switch {
	case unicode.IsUpper([]rune(w)[0]):
		return "noun"
	case adjectives[l]:
		return "adj"
	case verbs[l]:
		return "verb"
	}
	return "other"
}

// loadDictionary builds the base lists and the word class sets from the Hunspell source.
func loadDictionary() {
	resp, err := http.Get(source)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		root, flags, _ := bytes.Cut(sc.Bytes(), []byte("/"))
		w := make([]rune, len(root))
		for i, b := range root { // ISO-8859-1: every byte is its own code point
			w[i] = rune(b)
		}
		markClass(string(w), string(flags))
		add(w)
	}
}

// loadLists reads existing JSON lists as base; it reports false if they do not exist yet.
func loadLists() bool {
	for v, name := range files {
		data, err := os.ReadFile(listPath(name))
		if err != nil {
			return false
		}
		var list []string
		json.Unmarshal(data, &list)
		words[v] = list
		for _, s := range list {
			seen[strings.ToLower(s)] = true
		}
	}
	return true
}

// scanText adds every word of a UTF-8 text file.
func scanText(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var w []rune
	for _, r := range string(data) + " " {
		if unicode.IsLetter(r) {
			w = append(w, r)
			continue
		}
		add(w)
		w = w[:0]
	}
}

var coverageLine = regexp.MustCompile(`coverage: ([0-9.]+)% of statements`)

// runCoverage runs every test with coverage and stores the result as data/coverage.json for the dashboard.
// It is a separate command, since the web server must not run tests on its own.
func runCoverage() error {
	out, runErr := exec.Command("go", "test", "-count=1", "-cover", "-json", "./...").Output()
	// A failing test exits non-zero but still prints the whole event stream, which is what we report.
	if len(out) == 0 && runErr != nil {
		return runErr
	}
	pkgs := map[string]*packageCoverage{}
	for _, line := range bytes.Split(out, []byte("\n")) {
		var ev struct{ Action, Package, Test, Output string }
		if json.Unmarshal(line, &ev) != nil || ev.Package == "" {
			continue
		}
		p := pkgs[ev.Package]
		if p == nil {
			p = &packageCoverage{Name: ev.Package}
			pkgs[ev.Package] = p
		}
		switch {
		case ev.Action == "output":
			if m := coverageLine.FindStringSubmatch(ev.Output); m != nil {
				p.Coverage, _ = strconv.ParseFloat(m[1], 64)
			}
		case ev.Test != "" && ev.Action == "pass":
			p.Passed++
			p.HasTests = true
		case ev.Test != "" && ev.Action == "fail":
			p.Failed++
			p.HasTests = true
		case ev.Test == "" && (ev.Action == "pass" || ev.Action == "skip"): // skip = no test files
			p.OK = true
		}
	}
	rep := coverageReport{Time: time.Now().Format(time.RFC3339), Packages: []packageCoverage{}}
	for _, p := range pkgs {
		rep.Packages = append(rep.Packages, *p)
	}
	// Map order is random; sorted, the dashboard keeps its bars in place between runs.
	sort.Slice(rep.Packages, func(i, j int) bool { return rep.Packages[i].Name < rep.Packages[j].Name })
	for _, p := range rep.Packages {
		fmt.Printf("%-50s %5.1f%%  %d ok, %d fehlgeschlagen\n", p.Name, p.Coverage, p.Passed, p.Failed)
	}
	return writeCoverage(rep)
}

// runReimarchiv derives data/reimarchiv.json from the songs in the Bestand; docs/ word lists stay untouched,
// so the personal archive never mixes with the external dictionary.
func runReimarchiv() error {
	recs, err := lyrics.list()
	if err != nil {
		return err
	}
	songs := make([]reimarchiv.Song, len(recs))
	for i, r := range recs {
		songs[i] = reimarchiv.Song{ID: r.ID, Title: r.Title, Content: r.Content}
	}
	arch := reimarchiv.Build(songs)
	data, err := json.MarshalIndent(arch, "", "  ")
	if err != nil {
		return err
	}
	if err := writeAtomic(storeDir, "reimarchiv.json", data); err != nil {
		return err
	}
	for _, s := range arch.Songs {
		fmt.Printf("%-20s %3d Endwörter, %2d Reimfamilien\n", s.Title, len(s.Ends), len(s.Families))
	}
	fmt.Printf("über alle Songs: %d Reimfamilien\n", len(arch.Keys))
	return nil
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		serve()
	}
	if len(os.Args) > 1 && os.Args[1] == "coverage" {
		if err := runCoverage(); err != nil {
			fmt.Fprintln(os.Stderr, "coverage:", err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "reimarchiv" {
		if err := runReimarchiv(); err != nil {
			fmt.Fprintln(os.Stderr, "reimarchiv:", err)
			os.Exit(1)
		}
		return
	}
	// agent runs the chat bridge on its own port, outside of Air's restarts.
	if len(os.Args) > 1 && os.Args[1] == "agent" {
		panic(devagent.Serve("127.0.0.1:8001"))
	}
	// The dictionary is only fetched when lists or classes are missing; delete word_classes.json to reclassify.
	cls, err := readClasses()
	if err == nil {
		classes = cls
	}
	if !loadLists() || err != nil {
		loadDictionary()
	}
	dirs := os.Args[1:]
	if len(dirs) == 0 {
		dirs = []string{filepath.Join(dataDir, "lyrics")}
	}
	for _, dir := range dirs {
		filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && (strings.HasSuffix(path, ".txt") || strings.HasSuffix(path, ".md")) {
				scanText(path)
			}
			return nil
		})
	}
	for v, name := range files {
		// Sorted right before writing, so every run persists the same order regardless of input order.
		sorted, err := capabilities.SortWords(words[v])
		if err != nil {
			panic(name + ": " + err.Error())
		}
		data, _ := json.MarshalIndent(sorted, "", "  ")
		os.WriteFile(listPath(name), data, 0o644)
		for _, w := range sorted {
			if _, ok := classes[w]; !ok {
				classes[w] = classify(w)
			}
		}
	}
	// Map keys are marshaled in sorted order, so this file is deterministic too.
	data, _ := json.MarshalIndent(classes, "", "  ")
	os.WriteFile(filepath.Join(dataDir, classesFile), data, 0o644)
}
