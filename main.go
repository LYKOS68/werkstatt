// LYKOS-OS: one file, one execution path. main() is the only entry point.
// Sections: 0 Cockpit (system boundary), 1 Start and ports, 2 Kernel, 3 Store,
// 4 Evaluation, 5 Sensor, 6 Goal sentences, 7 Library, 8 Window, 9 Rhymes.
// A part gets its own file only when this file can no longer carry it.
package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
	_ "modernc.org/sqlite"
)

// =============================================================================
// 0. COCKPIT (SYSTEM BOUNDARY)
//
//	Task:         bound
//	Input:        area table, route table, every HTTP request
//	State:        none (both tables are fixed at build time)
//	Effect:       start refuses a broken hierarchy; a request reaches a handler
//	              only through the door
//	Dependencies: none
//	Check:        TestCockpitIsTheOnlyRoot, TestEveryRouteBelongsToAnArea, TestDoor
//
// Invariants, checked at every start (checkAreas, checkRoutes) and by tests:
//
//	A1  exactly one area has no parent, and that area is COCKPIT
//	A2  every other area has COCKPIT as parent: nothing above, nothing beside
//	A3  area IDs are unique
//	R1  every route names a known area; no route without area
//	D1  a request is served only if Host == listenAddress (no foreign site, no rebinding)
//	D2  a writing request (not GET) is served only with the guard header
//	K1  only the kernel writes the chain; its gate decides who may write what (section 2)
// =============================================================================

const (
	areaCockpit = "cockpit"
	areaRap     = "rap"
	areaRhymes  = "reime"
)

var (
	errAreaRoot   = errors.New("cockpit must be the only root")
	errAreaParent = errors.New("area must hang directly below cockpit")
	errAreaTwice  = errors.New("area id used twice")
	errRouteArea  = errors.New("route without known area")
	errForeign    = errors.New("foreign host")
)

// Area is one part of LYKOS-OS. Task answers "what can I do here?" on the first screen.
type Area struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Parent string `json:"parent"`
	Task   string `json:"task"`
}

var areas = []Area{
	{ID: areaCockpit, Name: "COCKPIT", Task: "Steuern und prüfen: Ziele, Messungen, Systemzustand"},
	{ID: areaRap, Name: "RAP", Parent: areaCockpit, Task: "Bibliothek: Lyrics und Reimbuch öffnen, bearbeiten, speichern; jede Fassung bleibt erhalten"},
	{ID: areaRhymes, Name: "REIME", Parent: areaCockpit, Task: "Reimlisten: Einsilber nach Vokal, Reim suchen, nach Wortart filtern"},
}

// ports is everything a handler may reach: the kernel and the library folder.
type ports struct {
	kernel  *Kernel
	library string
}

type route struct {
	pattern string
	area    string
	handle  func(ports) http.HandlerFunc
}

var routes = []route{
	{"GET /api/cockpit", areaCockpit, handleCockpit},
	{"POST /api/goal", areaCockpit, handleGoal},
	{"POST /api/goal/preview", areaCockpit, handleGoalPreview},
	{"POST /api/measurement", areaCockpit, handleMeasurement},
	{"GET /api/library/tree", areaRap, handleLibraryTree},
	{"GET /api/library/file", areaRap, handleLibraryFile},
	{"POST /api/library/file", areaRap, handleLibrarySave},
	{"POST /api/library/new", areaRap, handleLibraryNew},
	{"GET /api/rhymes", areaRhymes, handleRhymes},
}

func checkAreas(list []Area) error {
	seen := map[string]bool{}
	roots := 0
	for _, area := range list {
		if seen[area.ID] {
			return fmt.Errorf("%w: %s", errAreaTwice, area.ID)
		}
		seen[area.ID] = true
		if area.Parent == "" {
			roots++
		}
		if area.Parent == "" && area.ID != areaCockpit {
			return fmt.Errorf("%w: %s", errAreaRoot, area.ID)
		}
		if area.Parent != "" && area.Parent != areaCockpit {
			return fmt.Errorf("%w: %s", errAreaParent, area.ID)
		}
	}
	if roots != 1 {
		return errAreaRoot
	}
	return nil
}

func checkRoutes(list []route, known []Area) error {
	for _, r := range list {
		if !slices.ContainsFunc(known, func(area Area) bool { return area.ID == r.area }) {
			return fmt.Errorf("%w: %s", errRouteArea, r.pattern)
		}
	}
	return nil
}

// door enforces D1 and D2 before any handler runs.
func door(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != listenAddress {
			writeJSON(w, http.StatusForbidden, errorResponse{Error: errForeign.Error()})
			return
		}
		if r.Method != http.MethodGet && r.Header.Get(guardHeader) != guardValue {
			writeJSON(w, http.StatusForbidden, errorResponse{Error: errMissingGuard.Error()})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// =============================================================================
// 1. START AND PORTS
//
//	Task:         start
//	Input:        none; all data lives in data/ next to the exe
//	State:        creates data/, appends to data/kernel.log
//	Effect:       local HTTP server, START link, sensor running, window open;
//	              closing the window ends the program
//	Dependencies: cockpit boundary, kernel, store, sensor, window, web/ (embedded)
//	Check:        window shows KETTE OK; the start counter grows by one per start
// =============================================================================

const (
	listenAddress   = "127.0.0.1:47110"
	cockpitURL      = "http://" + listenAddress + "/"
	sqliteDriver    = "sqlite"
	dataDirName     = "data"
	databaseName    = "lykos.db"
	logName         = "kernel.log"
	webDirName      = "web"
	iconFile        = "web/wolf.ico"
	maxRequestBytes = 1 << 20
	headerTimeout   = 5 * time.Second
	shutdownTimeout = 5 * time.Second
	sensorInterval  = 5 * time.Minute
	guardHeader     = "X-Lykos"
	guardValue      = "1"
	contentTypeJSON = "application/json"
	dirPerm         = 0o755
	filePerm        = 0o644
)

//go:embed web
var webFiles embed.FS

var errMissingGuard = errors.New("guard header missing")

type goalRequest struct {
	Sentence string `json:"sentence"`
}

type measurementRequest struct {
	Goal  string  `json:"goal"`
	Value float64 `json:"value"`
}

type errorResponse struct {
	Error   string   `json:"error"`
	Reasons []string `json:"reasons,omitempty"`
	Link    *Link    `json:"link,omitempty"`
}

func main() {
	baseDir, dataDir, err := prepareDirs()
	if err != nil {
		log.Fatal(err)
	}
	closeLog := redirectLog(filepath.Join(dataDir, logName))
	err = run(baseDir, dataDir)
	if err != nil {
		log.Printf("stopped: %v", err)
	}
	closeLog()
	if err != nil {
		os.Exit(1)
	}
}

func run(baseDir, dataDir string) error {
	if err := errors.Join(checkAreas(areas), checkRoutes(routes, areas)); err != nil {
		return fmt.Errorf("cockpit boundary: %w", err)
	}
	listener, err := net.Listen("tcp", listenAddress)
	if err != nil {
		log.Printf("already running, focusing window: %v", err)
		return focusExistingWindow()
	}
	store, err := openStore(sqliteDriver, filepath.Join(dataDir, databaseName))
	if err != nil {
		return fmt.Errorf("store: %w", err)
	}
	defer store.Close()
	kernel, err := startKernel(store, time.Now)
	if err != nil {
		return fmt.Errorf("kernel: %w", err)
	}
	defer kernel.Stop()
	if _, err := kernel.Send(Signal{Kind: kindStart, Source: sourceKernel}); err != nil {
		log.Printf("start link: %v", err)
	}
	stopSensor := startSensor(kernel, SensorConfig{Root: baseDir, DataDir: dataDir, Interval: sensorInterval, Clock: time.Now})
	defer stopSensor()
	library, err := libraryDir()
	if err != nil {
		return fmt.Errorf("library: %w", err)
	}
	server, err := newServer(ports{kernel: kernel, library: library})
	if err != nil {
		return fmt.Errorf("server: %w", err)
	}
	go serve(server, listener)
	defer shutdown(server)
	icon, err := webFiles.ReadFile(iconFile)
	if err != nil {
		log.Printf("icon: %v", err)
	}
	return showWindow(cockpitURL, dataDir, icon)
}

func prepareDirs() (baseDir, dataDir string, err error) {
	baseDir, err = programDir()
	if err != nil {
		return "", "", fmt.Errorf("program dir: %w", err)
	}
	dataDir = filepath.Join(baseDir, dataDirName)
	if err := os.MkdirAll(dataDir, dirPerm); err != nil {
		return "", "", fmt.Errorf("data dir: %w", err)
	}
	return baseDir, dataDir, nil
}

// go run builds into the temp dir; then the working directory is the program dir.
func programDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(exe)
	if strings.HasPrefix(dir, os.TempDir()) {
		return os.Getwd()
	}
	return dir, nil
}

func redirectLog(path string) func() {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, filePerm)
	if err != nil {
		log.Printf("log stays on stderr: %v", err)
		return func() {}
	}
	log.SetOutput(file)
	return func() {
		log.SetOutput(os.Stderr)
		file.Close()
	}
}

func newServer(p ports) (*http.Server, error) {
	web, err := fs.Sub(webFiles, webDirName)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(web))
	for _, r := range routes {
		mux.HandleFunc(r.pattern, r.handle(p))
	}
	return &http.Server{Handler: door(mux), ReadHeaderTimeout: headerTimeout}, nil
}

func serve(server *http.Server, listener net.Listener) {
	err := server.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		return
	}
	log.Printf("server: %v", err)
}

func shutdown(server *http.Server) {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}

func handleCockpit(p ports) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chain, texts := p.kernel.State()
		writeJSON(w, http.StatusOK, evaluate(chain, texts, time.Now()))
	}
}

func handleMeasurement(p ports) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request measurementRequest
		if err := readJSON(w, r, &request); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		link, err := p.kernel.Send(measurementSignal(request))
		respondWithLink(w, link, err)
	}
}

func handleGoal(p ports) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		draft, ok := readGoalDraft(w, r)
		if !ok {
			return
		}
		link, err := p.kernel.Send(goalSignal(draft))
		respondWithLink(w, link, err)
	}
}

func handleGoalPreview(ports) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		draft, ok := readGoalDraft(w, r)
		if !ok {
			return
		}
		writeJSON(w, http.StatusOK, draft)
	}
}

func readGoalDraft(w http.ResponseWriter, r *http.Request) (GoalDraft, bool) {
	var request goalRequest
	if err := readJSON(w, r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return GoalDraft{}, false
	}
	draft, err := parseGoalSentence(request.Sentence)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return GoalDraft{}, false
	}
	return draft, true
}

func goalSignal(draft GoalDraft) Signal {
	return Signal{Kind: kindGoal, Source: sourceOwner, Target: draft.Name, Value: draft.Target, Unit: draft.Unit, Direction: draft.Direction, Period: draft.Period}
}

func measurementSignal(request measurementRequest) Signal {
	return Signal{Kind: kindMeasurement, Source: sourceOwner, Target: request.Goal, Value: request.Value}
}

func readJSON(w http.ResponseWriter, r *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBytes))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", contentTypeJSON)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("response: %v", err)
	}
}

func respondWithLink(w http.ResponseWriter, link Link, err error) {
	if err == nil {
		writeJSON(w, http.StatusOK, link)
		return
	}
	if errors.Is(err, errRejected) {
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Error: errRejected.Error(), Reasons: link.Reason.Names(), Link: &link})
		return
	}
	if errors.Is(err, errUnchanged) {
		writeJSON(w, http.StatusConflict, errorResponse{Error: errUnchanged.Error()})
		return
	}
	log.Printf("kernel: %v", err)
	writeJSON(w, http.StatusInternalServerError, errorResponse{Error: err.Error()})
}

// =============================================================================
// 2. KERNEL
//
//	Task:         own the chain
//	Input:        signals via Send, read requests via State
//	State:        only the kernel goroutine reads and writes chain and text versions
//	Effect:       every signal becomes exactly one link; none if the store fails
//	              or a text is unchanged
//	Dependencies: Store (section 3), clock
//	Check:        verifyChain returns 0; seq grows without gaps; rejected signals are links too
//
// Every signal runs the same cycle: read state, check signal, build link, append.
// Gate rules:
//
//	ZIEL, MESSUNG        from LYKOS (name without "SYS·") or KERNEL (name with "SYS·")
//	ZIEL period           "" (total), TAG or WOCHE; every other kind has no period
//	MESSUNG               from LYKOS counts up within the period, from KERNEL is a state
//	START, SCAN, REAKTION only from KERNEL
//	SCAN                  target is the snapshot SHA-256, unit carries the hotspot folder
//	REAKTION              only on a known SYS· goal
//	TEXT                  only from LYKOS; target is the SHA-256 of title and content
// =============================================================================

// Stored values are part of the hashed chain and must never change.
const (
	owner        = "LYKOS"
	architect    = "CLAUDE"
	sourceOwner  = owner
	sourceKernel = "KERNEL"

	kindGenesis     = "GENESIS"
	kindStart       = "START"
	kindGoal        = "ZIEL"
	kindMeasurement = "MESSUNG"
	kindRejected    = "ABGELEHNT"
	kindScan        = "SCAN"
	kindReaction    = "REAKTION"
	kindText        = "TEXT"

	directionMin  = "MIN"
	directionMax  = "MAX"
	periodTotal   = ""
	periodDay     = "TAG"
	periodWeek    = "WOCHE"
	systemPrefix  = "SYS·"
	genesisPrev   = "0"
	genesisTarget = owner + "+" + architect
)

const (
	fieldSeparator = "\x1f"
	timeLayout     = time.RFC3339Nano
	dayLayout      = "2006-01-02"
	hashLength     = 64
	maxNameRunes   = 60
	maxTitleRunes  = 260
	maxUnitRunes   = 20
	maxTextRunes   = 200_000
	maxAbsValue    = 1e12
)

var (
	errRejected  = errors.New("signal rejected")
	errUnchanged = errors.New("text unchanged")
	errStore     = errors.New("store failed")
)

// Reason is a bit mask: every set bit is a broken rule, 0 means valid.
// The bit order is stored in the chain and must never change.
type Reason uint16

const (
	reasonKind Reason = 1 << iota
	reasonSource
	reasonTarget
	reasonValue
	reasonDirection
	reasonUnit
	reasonUnknownGoal
	reasonSystemPrefix
	reasonText
	reasonPeriod
)

var reasonNames = []string{"kind", "source", "target", "value", "direction", "unit", "unknown_goal", "system_prefix", "text", "period"}

func (r Reason) Names() []string {
	names := []string{}
	for bit, name := range reasonNames {
		if r&(1<<bit) != 0 {
			names = append(names, name)
		}
	}
	return names
}

type TextBody struct {
	Title   string
	Content string
}

type Signal struct {
	Kind      string
	Source    string
	Target    string
	Value     float64
	Unit      string
	Direction string
	Period    string
	Text      *TextBody
}

type Link struct {
	Seq       int64   `json:"seq"`
	Time      string  `json:"time"`
	Kind      string  `json:"kind"`
	Source    string  `json:"source"`
	Target    string  `json:"target"`
	Value     float64 `json:"value"`
	Unit      string  `json:"unit"`
	Direction string  `json:"direction"`
	Period    string  `json:"period"`
	Attempt   string  `json:"attempt"`
	Reason    Reason  `json:"reason"`
	Prev      string  `json:"prev"`
	Hash      string  `json:"hash"`
}

type TextVersion struct {
	Seq     int64
	Title   string
	Content string
}

type Store interface {
	Load() ([]Link, []TextVersion, error)
	Append(link Link, text *TextVersion) error
	Close() error
}

func normalize(s Signal) Signal {
	s.Kind = strings.ToUpper(strings.TrimSpace(s.Kind))
	s.Target = strings.TrimSpace(s.Target)
	s.Unit = strings.TrimSpace(s.Unit)
	s.Direction = strings.ToUpper(strings.TrimSpace(s.Direction))
	s.Period = strings.ToUpper(strings.TrimSpace(s.Period))
	if s.Text == nil {
		return s
	}
	text := TextBody{Title: strings.TrimSpace(s.Text.Title), Content: s.Text.Content}
	s.Text = &text
	s.Target = textFingerprint(text)
	s.Value = float64(countLines(text.Content))
	return s
}

func textFingerprint(text TextBody) string {
	sum := sha256.Sum256([]byte(text.Title + fieldSeparator + text.Content))
	return hex.EncodeToString(sum[:])
}

func countLines(content string) int {
	lines := 0
	for line := range strings.Lines(content) {
		if strings.TrimSpace(line) != "" {
			lines++
		}
	}
	return lines
}

func checkSignal(s Signal, knownGoals map[string]bool) Reason {
	reason := checkKindAndSource(s) | checkTarget(s) | checkValue(s.Value) | checkSystemPrefix(s) | checkUnit(s.Unit) | checkPeriod(s)
	if s.Kind == kindGoal {
		reason |= checkDirection(s.Direction)
	}
	if s.Kind == kindText {
		reason |= checkText(s.Text)
	}
	if needsKnownGoal(s.Kind) && !knownGoals[s.Target] {
		reason |= reasonUnknownGoal
	}
	return reason
}

func checkKindAndSource(s Signal) Reason {
	switch s.Kind {
	case kindGoal, kindMeasurement:
		return reasonIf(s.Source != sourceOwner && s.Source != sourceKernel, reasonSource)
	case kindStart, kindScan, kindReaction:
		return reasonIf(s.Source != sourceKernel, reasonSource)
	case kindText:
		return reasonIf(s.Source != sourceOwner, reasonSource)
	}
	return reasonKind
}

func checkTarget(s Signal) Reason {
	switch s.Kind {
	case kindStart:
		return reasonIf(s.Target != "", reasonTarget)
	case kindScan, kindText:
		return reasonIf(!isHash(s.Target), reasonTarget)
	}
	length := utf8.RuneCountInString(s.Target)
	return reasonIf(length == 0 || length > maxNameRunes, reasonTarget)
}

func checkValue(value float64) Reason {
	isFinite := !math.IsNaN(value) && !math.IsInf(value, 0)
	return reasonIf(!isFinite || math.Abs(value) > maxAbsValue, reasonValue)
}

func checkSystemPrefix(s Signal) Reason {
	if !isGoalRelated(s.Kind) {
		return 0
	}
	isSystemGoal := strings.HasPrefix(s.Target, systemPrefix)
	fromKernel := s.Source == sourceKernel
	return reasonIf(isSystemGoal != fromKernel, reasonSystemPrefix)
}

func checkUnit(unit string) Reason {
	return reasonIf(utf8.RuneCountInString(unit) > maxUnitRunes, reasonUnit)
}

func checkPeriod(s Signal) Reason {
	if s.Kind != kindGoal {
		return reasonIf(s.Period != periodTotal, reasonPeriod)
	}
	isValid := s.Period == periodTotal || s.Period == periodDay || s.Period == periodWeek
	return reasonIf(!isValid, reasonPeriod)
}

func checkDirection(direction string) Reason {
	isValid := direction == directionMin || direction == directionMax
	return reasonIf(!isValid, reasonDirection)
}

func checkText(text *TextBody) Reason {
	if text == nil {
		return reasonText
	}
	titleLength := utf8.RuneCountInString(text.Title)
	titleValid := titleLength > 0 && titleLength <= maxTitleRunes
	contentValid := strings.TrimSpace(text.Content) != "" && utf8.RuneCountInString(text.Content) <= maxTextRunes
	return reasonIf(!titleValid || !contentValid, reasonText)
}

func isGoalRelated(kind string) bool {
	return kind == kindGoal || kind == kindMeasurement || kind == kindReaction
}

func needsKnownGoal(kind string) bool {
	return kind == kindMeasurement || kind == kindReaction
}

func reasonIf(broken bool, reason Reason) Reason {
	if !broken {
		return 0
	}
	return reason
}

func isHash(text string) bool {
	if len(text) != hashLength {
		return false
	}
	_, err := hex.DecodeString(text)
	return err == nil && strings.ToLower(text) == text
}

// hashOf must keep its field order forever, otherwise every stored link breaks.
// Period came later: it is only hashed when set, so older links keep their hash.
func hashOf(link Link) string {
	fields := []string{
		strconv.FormatInt(link.Seq, 10), link.Time, link.Kind, link.Source, link.Target,
		strconv.FormatFloat(link.Value, 'g', -1, 64), link.Unit, link.Direction, link.Attempt,
		strconv.Itoa(int(link.Reason)), link.Prev,
	}
	if link.Period != periodTotal {
		fields = append(fields, link.Period)
	}
	sum := sha256.Sum256([]byte(strings.Join(fields, fieldSeparator)))
	return hex.EncodeToString(sum[:])
}

func buildLink(prev Link, s Signal, reason Reason, now time.Time) Link {
	link := Link{
		Seq: prev.Seq + 1, Time: now.UTC().Format(timeLayout), Kind: s.Kind, Source: s.Source,
		Target: s.Target, Value: s.Value, Unit: s.Unit, Direction: s.Direction, Period: s.Period, Prev: prev.Hash,
	}
	if reason != 0 {
		link = asRejected(link, reason)
	}
	link.Hash = hashOf(link)
	return link
}

func asRejected(link Link, reason Reason) Link {
	link.Attempt = truncate(link.Kind, maxNameRunes)
	link.Kind = kindRejected
	link.Reason = reason
	link.Source = truncate(link.Source, maxNameRunes)
	link.Target = truncate(link.Target, maxNameRunes)
	link.Unit = truncate(link.Unit, maxUnitRunes)
	link.Direction = truncate(link.Direction, maxUnitRunes)
	link.Period = truncate(link.Period, maxUnitRunes)
	if checkValue(link.Value) != 0 {
		link.Value = 0
	}
	return link
}

func truncate(text string, maxRunes int) string {
	runes := []rune(text)
	if len(runes) <= maxRunes {
		return text
	}
	return string(runes[:maxRunes])
}

func genesis(now time.Time) Link {
	start := Link{Hash: genesisPrev}
	return buildLink(start, Signal{Kind: kindGenesis, Source: sourceKernel, Target: genesisTarget}, 0, now)
}

// verifyChain returns 0 if every link carries the hash of its predecessor and its own
// hash is correct, otherwise the seq of the first broken link.
func verifyChain(chain []Link) int64 {
	prev := Link{Hash: genesisPrev}
	for _, link := range chain {
		fits := link.Seq == prev.Seq+1 && link.Prev == prev.Hash && hashOf(link) == link.Hash
		if !fits {
			return prev.Seq + 1
		}
		prev = link
	}
	return 0
}

// verifyTexts returns 0 if every stored text matches the fingerprint in its TEXT link,
// otherwise the seq of the first text that does not.
func verifyTexts(chain []Link, texts []TextVersion) int64 {
	links := map[int64]Link{}
	for _, link := range chain {
		links[link.Seq] = link
	}
	for _, text := range texts {
		link, found := links[text.Seq]
		fits := found && link.Kind == kindText && link.Target == textFingerprint(TextBody{Title: text.Title, Content: text.Content})
		if !fits {
			return text.Seq
		}
	}
	return 0
}

func knownGoals(chain []Link) map[string]bool {
	known := map[string]bool{}
	for _, link := range chain {
		if link.Kind == kindGoal {
			known[link.Target] = true
		}
	}
	return known
}

func latestText(texts []TextVersion, title string) (TextVersion, bool) {
	for _, text := range slices.Backward(texts) {
		if text.Title == title {
			return text, true
		}
	}
	return TextVersion{}, false
}

func isUnchangedText(s Signal, texts []TextVersion) bool {
	if s.Kind != kindText || s.Text == nil {
		return false
	}
	latest, found := latestText(texts, s.Text.Title)
	return found && latest.Content == s.Text.Content
}

func textVersionFor(link Link, s Signal) *TextVersion {
	if link.Kind != kindText || s.Text == nil {
		return nil
	}
	return &TextVersion{Seq: link.Seq, Title: s.Text.Title, Content: s.Text.Content}
}

type kernelState struct {
	chain []Link
	texts []TextVersion
}

type kernelRequest struct {
	signal Signal
	read   bool
	reply  chan kernelReply
}

type kernelReply struct {
	link  Link
	state kernelState
	err   error
}

type Kernel struct {
	requests chan kernelRequest
	done     chan struct{}
}

func startKernel(store Store, clock func() time.Time) (*Kernel, error) {
	chain, texts, err := store.Load()
	if err != nil {
		return nil, fmt.Errorf("%w: load: %w", errStore, err)
	}
	if len(chain) == 0 {
		first := genesis(clock())
		if err := store.Append(first, nil); err != nil {
			return nil, fmt.Errorf("%w: genesis: %w", errStore, err)
		}
		chain = []Link{first}
	}
	kernel := &Kernel{requests: make(chan kernelRequest), done: make(chan struct{})}
	go kernel.own(store, clock, kernelState{chain: chain, texts: texts})
	return kernel, nil
}

func (k *Kernel) own(store Store, clock func() time.Time, state kernelState) {
	defer close(k.done)
	for request := range k.requests {
		var reply kernelReply
		state, reply = handleRequest(store, clock(), state, request)
		request.reply <- reply
	}
}

func handleRequest(store Store, now time.Time, state kernelState, request kernelRequest) (kernelState, kernelReply) {
	if request.read {
		return state, kernelReply{state: kernelState{chain: slices.Clone(state.chain), texts: slices.Clone(state.texts)}}
	}
	return appendSignal(store, now, state, normalize(request.signal))
}

func appendSignal(store Store, now time.Time, state kernelState, signal Signal) (kernelState, kernelReply) {
	if isUnchangedText(signal, state.texts) {
		return state, kernelReply{err: errUnchanged}
	}
	reason := checkSignal(signal, knownGoals(state.chain))
	link := buildLink(state.chain[len(state.chain)-1], signal, reason, now)
	text := textVersionFor(link, signal)
	if err := store.Append(link, text); err != nil {
		return state, kernelReply{err: fmt.Errorf("%w: %w", errStore, err)}
	}
	state.chain = append(state.chain, link)
	if text != nil {
		state.texts = append(state.texts, *text)
	}
	if reason != 0 {
		return state, kernelReply{link: link, err: fmt.Errorf("%w: %s", errRejected, strings.Join(reason.Names(), ","))}
	}
	return state, kernelReply{link: link}
}

func (k *Kernel) Send(s Signal) (Link, error) {
	request := kernelRequest{signal: s, reply: make(chan kernelReply, 1)}
	k.requests <- request
	reply := <-request.reply
	return reply.link, reply.err
}

func (k *Kernel) State() ([]Link, []TextVersion) {
	request := kernelRequest{read: true, reply: make(chan kernelReply, 1)}
	k.requests <- request
	reply := <-request.reply
	return reply.state.chain, reply.state.texts
}

func (k *Kernel) Chain() []Link {
	chain, _ := k.State()
	return chain
}

func (k *Kernel) Stop() {
	close(k.requests)
	<-k.done
}

// =============================================================================
// 3. STORE
//
//	Task:         persist
//	Input:        links and text versions from the kernel
//	State:        SQLite file data/lykos.db; tables chain and texts, append-only by trigger
//	Effect:       Load returns everything in seq order; Append writes a link and its
//	              optional text in one transaction
//	Dependencies: SQLite driver (modernc, pure Go)
//	Check:        UPDATE or DELETE aborts; a failed Append leaves nothing half-written
// =============================================================================

const storePragmas = `PRAGMA journal_mode=WAL; PRAGMA busy_timeout=5000; PRAGMA synchronous=FULL;`

const storeSchema = `
CREATE TABLE IF NOT EXISTS chain (
	seq INTEGER PRIMARY KEY, time TEXT NOT NULL, kind TEXT NOT NULL, source TEXT NOT NULL,
	target TEXT NOT NULL, value REAL NOT NULL, unit TEXT NOT NULL, direction TEXT NOT NULL,
	attempt TEXT NOT NULL, reason INTEGER NOT NULL, prev TEXT NOT NULL, hash TEXT NOT NULL UNIQUE,
	period TEXT NOT NULL DEFAULT '');
CREATE TRIGGER IF NOT EXISTS chain_no_update BEFORE UPDATE ON chain
	BEGIN SELECT RAISE(ABORT, 'chain is append-only'); END;
CREATE TRIGGER IF NOT EXISTS chain_no_delete BEFORE DELETE ON chain
	BEGIN SELECT RAISE(ABORT, 'chain is append-only'); END;
CREATE TABLE IF NOT EXISTS texts (
	seq INTEGER PRIMARY KEY REFERENCES chain(seq), title TEXT NOT NULL, content TEXT NOT NULL);
CREATE TRIGGER IF NOT EXISTS texts_no_update BEFORE UPDATE ON texts
	BEGIN SELECT RAISE(ABORT, 'texts are append-only'); END;
CREATE TRIGGER IF NOT EXISTS texts_no_delete BEFORE DELETE ON texts
	BEGIN SELECT RAISE(ABORT, 'texts are append-only'); END;`

const (
	sqlLoadChain   = `SELECT seq, time, kind, source, target, value, unit, direction, period, attempt, reason, prev, hash FROM chain ORDER BY seq`
	sqlLoadTexts   = `SELECT seq, title, content FROM texts ORDER BY seq`
	sqlAppendLink  = `INSERT INTO chain (seq, time, kind, source, target, value, unit, direction, period, attempt, reason, prev, hash) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`
	sqlAppendText  = `INSERT INTO texts (seq, title, content) VALUES (?,?,?)`
	sqlTableExists = `SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?`
)

// The first version stored the chain in the German table "kette". It is copied once
// into "chain" (values unchanged, so every hash stays valid) after a full backup.
const (
	legacyChainTable  = "kette"
	legacyBackupName  = "lykos-backup-%s.db"
	legacyBackupStamp = "20060102-150405"
	sqlBackup         = `VACUUM INTO ?`
	sqlCopyLegacy     = `INSERT INTO chain (seq, time, kind, source, target, value, unit, direction, attempt, reason, prev, hash)
		SELECT seq, zeit, art, quelle, ziel, wert, einheit, richtung, versuch, grund, prev, hash FROM kette`
	sqlDropLegacy = `DROP TABLE kette`
)

type SQLiteStore struct {
	db *sql.DB
}

func openStore(driver, path string) (*SQLiteStore, error) {
	db, err := sql.Open(driver, path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := prepareStore(db, filepath.Dir(path)); err != nil {
		db.Close()
		return nil, err
	}
	return &SQLiteStore{db: db}, nil
}

func prepareStore(db *sql.DB, dir string) error {
	if _, err := db.Exec(storePragmas + storeSchema); err != nil {
		return fmt.Errorf("schema: %w", err)
	}
	return migrateLegacyChain(db, dir)
}

func migrateLegacyChain(db *sql.DB, dir string) error {
	var count int
	if err := db.QueryRow(sqlTableExists, legacyChainTable).Scan(&count); err != nil {
		return fmt.Errorf("legacy check: %w", err)
	}
	if count == 0 {
		return nil
	}
	backup := filepath.Join(dir, fmt.Sprintf(legacyBackupName, time.Now().Format(legacyBackupStamp)))
	if _, err := db.Exec(sqlBackup, backup); err != nil {
		return fmt.Errorf("legacy backup: %w", err)
	}
	return inTransaction(db, func(tx *sql.Tx) error {
		if _, err := tx.Exec(sqlCopyLegacy); err != nil {
			return fmt.Errorf("legacy copy: %w", err)
		}
		_, err := tx.Exec(sqlDropLegacy)
		return err
	})
}

func inTransaction(db *sql.DB, work func(*sql.Tx) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	if err := work(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) Load() ([]Link, []TextVersion, error) {
	chain, err := s.loadChain()
	if err != nil {
		return nil, nil, err
	}
	texts, err := s.loadTexts()
	if err != nil {
		return nil, nil, err
	}
	return chain, texts, nil
}

func (s *SQLiteStore) loadChain() ([]Link, error) {
	rows, err := s.db.Query(sqlLoadChain)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	chain := []Link{}
	for rows.Next() {
		var l Link
		if err := rows.Scan(&l.Seq, &l.Time, &l.Kind, &l.Source, &l.Target, &l.Value, &l.Unit, &l.Direction, &l.Period, &l.Attempt, &l.Reason, &l.Prev, &l.Hash); err != nil {
			return nil, err
		}
		chain = append(chain, l)
	}
	return chain, rows.Err()
}

func (s *SQLiteStore) loadTexts() ([]TextVersion, error) {
	rows, err := s.db.Query(sqlLoadTexts)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	texts := []TextVersion{}
	for rows.Next() {
		var t TextVersion
		if err := rows.Scan(&t.Seq, &t.Title, &t.Content); err != nil {
			return nil, err
		}
		texts = append(texts, t)
	}
	return texts, rows.Err()
}

func (s *SQLiteStore) Append(l Link, text *TextVersion) error {
	return inTransaction(s.db, func(tx *sql.Tx) error {
		if _, err := tx.Exec(sqlAppendLink, l.Seq, l.Time, l.Kind, l.Source, l.Target, l.Value, l.Unit, l.Direction, l.Period, l.Attempt, l.Reason, l.Prev, l.Hash); err != nil {
			return err
		}
		if text == nil {
			return nil
		}
		_, err := tx.Exec(sqlAppendText, text.Seq, text.Title, text.Content)
		return err
	})
}

func (s *SQLiteStore) Close() error { return s.db.Close() }

// =============================================================================
// 4. EVALUATION
//
//	Task:         evaluate
//	Input:        chain, text versions, current time
//	State:        none (pure functions: same input, same cockpit)
//	Effect:       Cockpit: alerts first, then goals as cards, events as a story,
//	              technical details last
//	Dependencies: kernel types (section 2)
//	Check:        tests in Main_test.go feed fixed chains and compare the result
// =============================================================================

const (
	fullFulfilment  = 100.0
	activityDays    = 14
	reactionCount   = 5
	eventCount      = 12
	recentDays      = 7
	recentWeeks     = 6
	maxStreakDays   = 366
	riskHour        = 18
	weekRiskMargin  = 0.25
	daysPerWeek     = 7
	isoWeekLayout   = "%d-W%02d"
	totalPeriodKey  = "all"
	stateDone       = "done"
	stateOpen       = "open"
	stateRisk       = "risk"
	stateOver       = "over"
	stateMissed     = "missed"
	alertChain      = "chain"
	alertSystem     = "system"
	alertRisk       = "risk"
	alertOver       = "over"
	eventGoal       = "goal"
	eventProgress   = "progress"
	eventReached    = "reached"
	eventText       = "text"
	eventRejected   = "rejected"
	noTarget        = 0.0
	startOfDayHour  = 0
	daysBackToToday = 0
)

type GoalStatus struct {
	Name         string    `json:"name"`
	Unit         string    `json:"unit"`
	Direction    string    `json:"direction"`
	Period       string    `json:"period"`
	Target       float64   `json:"target"`
	Actual       float64   `json:"actual"`
	HasActual    bool      `json:"hasActual"`
	Fulfilment   float64   `json:"fulfilment"`
	State        string    `json:"state"`
	Streak       int       `json:"streak"`
	Recent       []float64 `json:"recent"`
	Measurements int       `json:"measurements"`
}

type Alert struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
	Seq  int64  `json:"seq"`
}

type Event struct {
	Time   string  `json:"time"`
	Kind   string  `json:"kind"`
	Name   string  `json:"name"`
	Value  float64 `json:"value"`
	Total  float64 `json:"total"`
	Target float64 `json:"target"`
	Unit   string  `json:"unit"`
	Period string  `json:"period"`
}

type Counters struct {
	Links        int `json:"links"`
	Starts       int `json:"starts"`
	Goals        int `json:"goals"`
	Measurements int `json:"measurements"`
	Rejected     int `json:"rejected"`
	Scans        int `json:"scans"`
	Reactions    int `json:"reactions"`
	Texts        int `json:"texts"`
	Versions     int `json:"versions"`
}

type DayCount struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
}

type SystemStatus struct {
	Owner     string       `json:"owner"`
	Architect string       `json:"architect"`
	Healthy   bool         `json:"healthy"`
	Goals     []GoalStatus `json:"goals"`
	LastScan  *Link        `json:"lastScan"`
	Reactions []Link       `json:"reactions"`
	Counters  Counters     `json:"counters"`
	Activity  []DayCount   `json:"activity"`
}

// AreaStatus tells the first screen where the work of an area lies.
type AreaStatus struct {
	Area
	Work int    `json:"work"`
	Last string `json:"last"`
}

type Cockpit struct {
	Areas   []AreaStatus `json:"areas"`
	ChainOK bool         `json:"chainOK"`
	BreakAt int64        `json:"breakAt"`
	Alerts  []Alert      `json:"alerts"`
	Goals   []GoalStatus `json:"goals"`
	Events  []Event      `json:"events"`
	System  SystemStatus `json:"system"`
}

func evaluate(chain []Link, texts []TextVersion, now time.Time) Cockpit {
	breakAt := firstBreak(chain, texts)
	goals, systemGoals := splitGoals(goalStatuses(chain, now))
	return Cockpit{
		Areas:   areaStatuses(chain, goals, texts),
		ChainOK: breakAt == 0, BreakAt: breakAt,
		Alerts: alerts(breakAt, goals, systemGoals),
		Goals:  goals, Events: events(chain, texts, now),
		System: SystemStatus{
			Owner: owner, Architect: architect, Healthy: breakAt == 0 && allDone(systemGoals),
			Goals: systemGoals, LastScan: lastOfKind(chain, kindScan),
			Reactions: latestOfKind(chain, kindReaction, reactionCount),
			Counters:  countLinks(chain, texts), Activity: activity(chain, now),
		},
	}
}

// areaStatuses counts the owner's work per area; a new area needs its own case here.
func areaStatuses(chain []Link, goals []GoalStatus, texts []TextVersion) []AreaStatus {
	statuses := make([]AreaStatus, 0, len(areas))
	for _, area := range areas {
		status := AreaStatus{Area: area}
		switch area.ID {
		case areaCockpit:
			status.Work = len(goals)
			status.Last = lastOwnerTime(chain, kindGoal, kindMeasurement)
		case areaRap:
			status.Work = len(distinctTitles(texts))
			status.Last = lastOwnerTime(chain, kindText)
		case areaRhymes:
			status.Work = rhymeWordCount()
		}
		statuses = append(statuses, status)
	}
	return statuses
}

func lastOwnerTime(chain []Link, kinds ...string) string {
	for _, link := range slices.Backward(chain) {
		if link.Source == sourceOwner && slices.Contains(kinds, link.Kind) {
			return link.Time
		}
	}
	return ""
}

func firstBreak(chain []Link, texts []TextVersion) int64 {
	if breakAt := verifyChain(chain); breakAt != 0 {
		return breakAt
	}
	return verifyTexts(chain, texts)
}

func isSystemGoal(name string) bool {
	return strings.HasPrefix(name, systemPrefix)
}

func isOwnerMeasurement(link Link) bool {
	return link.Kind == kindMeasurement && !isSystemGoal(link.Target)
}

func allDone(goals []GoalStatus) bool {
	for _, goal := range goals {
		if goal.State != stateDone {
			return false
		}
	}
	return true
}

func alerts(breakAt int64, goals, systemGoals []GoalStatus) []Alert {
	found := []Alert{}
	if breakAt != 0 {
		found = append(found, Alert{Kind: alertChain, Seq: breakAt})
	}
	for _, goal := range systemGoals {
		if goal.State == stateMissed {
			found = append(found, Alert{Kind: alertSystem, Name: goal.Name})
		}
	}
	for _, goal := range goals {
		if goal.State == stateRisk || goal.State == stateOver {
			found = append(found, Alert{Kind: goal.State, Name: goal.Name})
		}
	}
	return found
}

func splitGoals(all []GoalStatus) (goals, systemGoals []GoalStatus) {
	goals, systemGoals = []GoalStatus{}, []GoalStatus{}
	for _, goal := range all {
		if isSystemGoal(goal.Name) {
			systemGoals = append(systemGoals, goal)
			continue
		}
		goals = append(goals, goal)
	}
	return goals, systemGoals
}

// --- Goals ----------------------------------------------------------------------

type goalDefinition struct {
	name      string
	unit      string
	direction string
	period    string
	target    float64
	created   time.Time
}

type entry struct {
	at    time.Time
	value float64
}

func linkTime(link Link, location *time.Location) (time.Time, bool) {
	at, err := time.Parse(timeLayout, link.Time)
	if err != nil {
		return time.Time{}, false
	}
	return at.In(location), true
}

func goalDefinitions(chain []Link, location *time.Location) (map[string]goalDefinition, []string) {
	definitions := map[string]goalDefinition{}
	order := []string{}
	for _, link := range chain {
		if link.Kind != kindGoal {
			continue
		}
		previous, known := definitions[link.Target]
		created, _ := linkTime(link, location)
		if known {
			created = previous.created
		} else {
			order = append(order, link.Target)
		}
		definitions[link.Target] = goalDefinition{
			name: link.Target, unit: link.Unit, direction: link.Direction,
			period: link.Period, target: link.Value, created: created,
		}
	}
	return definitions, order
}

func goalEntries(chain []Link, location *time.Location) map[string][]entry {
	entries := map[string][]entry{}
	for _, link := range chain {
		if link.Kind != kindMeasurement {
			continue
		}
		at, ok := linkTime(link, location)
		if !ok {
			continue
		}
		entries[link.Target] = append(entries[link.Target], entry{at: at, value: link.Value})
	}
	return entries
}

func goalStatuses(chain []Link, now time.Time) []GoalStatus {
	definitions, order := goalDefinitions(chain, now.Location())
	entries := goalEntries(chain, now.Location())
	statuses := make([]GoalStatus, 0, len(order))
	for _, name := range order {
		statuses = append(statuses, goalStatus(definitions[name], entries[name], now))
	}
	return statuses
}

func goalStatus(definition goalDefinition, entries []entry, now time.Time) GoalStatus {
	if isSystemGoal(definition.name) {
		return systemGoalStatus(definition, entries)
	}
	return ownerGoalStatus(definition, entries, now)
}

func baseStatus(definition goalDefinition, entries []entry) GoalStatus {
	return GoalStatus{
		Name: definition.name, Unit: definition.unit, Direction: definition.direction,
		Period: definition.period, Target: definition.target, Measurements: len(entries), Recent: []float64{},
	}
}

// System measurements are states: the last value counts.
func systemGoalStatus(definition goalDefinition, entries []entry) GoalStatus {
	status := baseStatus(definition, entries)
	if len(entries) == 0 {
		status.State = stateOpen
		return status
	}
	status.Actual, status.HasActual = entries[len(entries)-1].value, true
	status.Fulfilment = fulfilment(status.Direction, status.Target, status.Actual)
	status.State = stateDone
	if status.Fulfilment < fullFulfilment {
		status.State = stateMissed
	}
	return status
}

// Owner measurements count up: everything inside the current period adds up.
func ownerGoalStatus(definition goalDefinition, entries []entry, now time.Time) GoalStatus {
	status := baseStatus(definition, entries)
	start := periodStart(definition.period, now)
	status.Actual = sumBetween(entries, start, periodEnd(definition.period, start))
	status.HasActual = true
	status.Fulfilment = fulfilment(status.Direction, status.Target, status.Actual)
	status.State = ownerState(definition, status.Actual, status.Fulfilment, now)
	status.Recent = recentTotals(definition.period, entries, now)
	status.Streak = streak(definition, entries, now)
	return status
}

func ownerState(definition goalDefinition, actual, fulfilled float64, now time.Time) string {
	if fulfilled >= fullFulfilment {
		return stateDone
	}
	if definition.direction == directionMax {
		return stateOver
	}
	if isBehind(definition, actual, now) {
		return stateRisk
	}
	return stateOpen
}

func isBehind(definition goalDefinition, actual float64, now time.Time) bool {
	switch definition.period {
	case periodDay:
		return now.Hour() >= riskHour
	case periodWeek:
		return weekShareElapsed(now)-progressShare(actual, definition.target) > weekRiskMargin
	}
	return false
}

func weekShareElapsed(now time.Time) float64 {
	start := periodStart(periodWeek, now)
	return now.Sub(start).Hours() / (daysPerWeek * 24)
}

func progressShare(actual, target float64) float64 {
	if target <= noTarget {
		return 1
	}
	return actual / target
}

func dayStart(at time.Time) time.Time {
	return time.Date(at.Year(), at.Month(), at.Day(), startOfDayHour, 0, 0, 0, at.Location())
}

// periodStart: Monday starts the week; a total goal has no start.
func periodStart(period string, now time.Time) time.Time {
	switch period {
	case periodDay:
		return dayStart(now)
	case periodWeek:
		daysSinceMonday := (int(now.Weekday()) + daysPerWeek - 1) % daysPerWeek
		return dayStart(now).AddDate(0, 0, -daysSinceMonday)
	}
	return time.Time{}
}

func periodEnd(period string, start time.Time) time.Time {
	switch period {
	case periodDay:
		return start.AddDate(0, 0, 1)
	case periodWeek:
		return start.AddDate(0, 0, daysPerWeek)
	}
	return time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)
}

func sumBetween(entries []entry, start, end time.Time) float64 {
	sum := 0.0
	for _, e := range entries {
		if !e.at.Before(start) && e.at.Before(end) {
			sum += e.value
		}
	}
	return sum
}

func recentTotals(period string, entries []entry, now time.Time) []float64 {
	count := map[string]int{periodDay: recentDays, periodWeek: recentWeeks}[period]
	totals := []float64{}
	current := periodStart(period, now)
	for back := count - 1; back >= 0; back-- {
		start := shiftPeriod(period, current, -back)
		totals = append(totals, sumBetween(entries, start, periodEnd(period, start)))
	}
	return totals
}

func shiftPeriod(period string, start time.Time, steps int) time.Time {
	if period == periodWeek {
		return start.AddDate(0, 0, steps*daysPerWeek)
	}
	return start.AddDate(0, 0, steps)
}

// streak counts fulfilled days in a row, ending today (if already done) or yesterday.
func streak(definition goalDefinition, entries []entry, now time.Time) int {
	if definition.period != periodDay {
		return 0
	}
	firstDay := dayStart(definition.created)
	count := 0
	for back := daysBackToToday; back < maxStreakDays; back++ {
		day := dayStart(now).AddDate(0, 0, -back)
		if day.Before(firstDay) {
			break
		}
		done := fulfilment(definition.direction, definition.target, sumBetween(entries, day, day.AddDate(0, 0, 1))) >= fullFulfilment
		if back == daysBackToToday && !done {
			continue
		}
		if !done {
			break
		}
		count++
	}
	return count
}

func fulfilment(direction string, target, actual float64) float64 {
	if direction == directionMax {
		return fulfilmentAtMost(target, actual)
	}
	return fulfilmentAtLeast(target, actual)
}

func fulfilmentAtLeast(target, actual float64) float64 {
	if target <= noTarget {
		return fullFulfilment
	}
	return math.Max(0, actual/target*fullFulfilment)
}

func fulfilmentAtMost(target, actual float64) float64 {
	if actual <= target {
		return fullFulfilment
	}
	if target <= noTarget {
		return 0
	}
	return target / actual * fullFulfilment
}

// --- Events (the story a human reads) ------------------------------------------------

func periodKey(period string, at time.Time) string {
	switch period {
	case periodDay:
		return at.Format(dayLayout)
	case periodWeek:
		year, week := at.ISOWeek()
		return fmt.Sprintf(isoWeekLayout, year, week)
	}
	return totalPeriodKey
}

func events(chain []Link, texts []TextVersion, now time.Time) []Event {
	titles := map[int64]string{}
	for _, text := range texts {
		titles[text.Seq] = text.Title
	}
	definitions := map[string]goalDefinition{}
	sums := map[string]float64{}
	story := []Event{}
	for _, link := range chain {
		event, ok := eventFor(link, definitions, sums, titles, now.Location())
		if ok {
			story = append(story, event)
		}
	}
	slices.Reverse(story)
	return story[:min(len(story), eventCount)]
}

func eventFor(link Link, definitions map[string]goalDefinition, sums map[string]float64, titles map[int64]string, location *time.Location) (Event, bool) {
	at, ok := linkTime(link, location)
	if !ok || link.Source != sourceOwner {
		return Event{}, false
	}
	switch link.Kind {
	case kindGoal:
		definitions[link.Target] = goalDefinition{name: link.Target, unit: link.Unit, direction: link.Direction, period: link.Period, target: link.Value}
		return Event{Time: link.Time, Kind: eventGoal, Name: link.Target, Target: link.Value, Unit: link.Unit, Period: link.Period}, true
	case kindMeasurement:
		return progressEvent(link, at, definitions[link.Target], sums), true
	case kindText:
		return Event{Time: link.Time, Kind: eventText, Name: titles[link.Seq], Value: link.Value}, true
	case kindRejected:
		return Event{Time: link.Time, Kind: eventRejected, Name: rejectedName(link)}, true
	}
	return Event{}, false
}

func progressEvent(link Link, at time.Time, definition goalDefinition, sums map[string]float64) Event {
	key := link.Target + fieldSeparator + periodKey(definition.period, at)
	before := sums[key]
	sums[key] = before + link.Value
	kind := eventProgress
	crossed := before < definition.target && sums[key] >= definition.target
	if definition.direction == directionMin && crossed {
		kind = eventReached
	}
	return Event{
		Time: link.Time, Kind: kind, Name: link.Target, Value: link.Value, Total: sums[key],
		Target: definition.target, Unit: definition.unit, Period: definition.period,
	}
}

func rejectedName(link Link) string {
	if link.Attempt == kindText {
		return ""
	}
	return link.Target
}

// --- Technical details ------------------------------------------------------------

// detectsForgery is the proof behind every "KETTE OK": a copy of the chain is forged
// in memory and verifyChain must catch it.
func detectsForgery(chain []Link) bool {
	if len(chain) == 0 {
		return false
	}
	forged := slices.Clone(chain)
	forged[len(forged)-1].Value++
	return verifyChain(forged) != 0
}

func countLinks(chain []Link, texts []TextVersion) Counters {
	counters := Counters{Links: len(chain), Versions: len(texts), Texts: len(distinctTitles(texts))}
	for _, link := range chain {
		switch {
		case link.Kind == kindStart:
			counters.Starts++
		case link.Kind == kindGoal && !isSystemGoal(link.Target):
			counters.Goals++
		case isOwnerMeasurement(link):
			counters.Measurements++
		case link.Kind == kindRejected:
			counters.Rejected++
		case link.Kind == kindScan:
			counters.Scans++
		case link.Kind == kindReaction:
			counters.Reactions++
		}
	}
	return counters
}

func distinctTitles(texts []TextVersion) []string {
	titles := []string{}
	for _, text := range texts {
		if !slices.Contains(titles, text.Title) {
			titles = append(titles, text.Title)
		}
	}
	return titles
}

func activity(chain []Link, now time.Time) []DayCount {
	perDay := map[string]int{}
	for _, link := range chain {
		at, ok := linkTime(link, now.Location())
		if !ok {
			continue
		}
		perDay[at.Format(dayLayout)]++
	}
	days := make([]DayCount, 0, activityDays)
	for offset := activityDays - 1; offset >= 0; offset-- {
		day := now.AddDate(0, 0, -offset).Format(dayLayout)
		days = append(days, DayCount{Day: day, Count: perDay[day]})
	}
	return days
}

func lastOfKind(chain []Link, kind string) *Link {
	for _, link := range slices.Backward(chain) {
		if link.Kind == kind {
			return &link
		}
	}
	return nil
}

func latestOfKind(chain []Link, kind string, limit int) []Link {
	found := []Link{}
	for _, link := range slices.Backward(chain) {
		if len(found) == limit {
			break
		}
		if link.Kind == kind {
			found = append(found, link)
		}
	}
	return found
}

// =============================================================================
// 5. SENSOR (CONTROL LOOP)
//
//	Task:         perceive
//	Input:        program folder (read only), last snapshot data/snapshot.json, chain
//	State:        writes data/snapshot.json and data/berichte/; the chain only via Kernel.Send
//	Effect:       SCAN, MESSUNG and REAKTION links; only at start and on change
//	Dependencies: kernel, file system, clock
//	Check:        no link without change; a duplicate triggers a report and a REAKTION
// =============================================================================

// System goal names are stored in the chain and must never change.
const (
	goalChainIntact    = systemPrefix + "Kette intakt"
	goalSnapshotIntact = systemPrefix + "Snapshot intakt"
	goalDuplicates     = systemPrefix + "Dubletten"
	goalEmptyFiles     = systemPrefix + "Leere Dateien"
	goalChanges        = systemPrefix + "Änderungen"
	goalSelfTest       = systemPrefix + "Fälschungstest"
)

const (
	snapshotName       = "snapshot.json"
	legacySnapshotName = "scan.json"
	reportDirName      = "berichte"
	reportStamp        = "20060102-150405"
	rootHotspot        = "."
	unitFiles          = "Dateien"
	unitState          = "ok"
	intact             = 1.0
	broken             = 0.0
	noDeviation        = 0.0
	noMinimum          = 0.0
)

var skippedDirs = []string{"data", ".git", "build", "node_modules"}

type systemGoal struct {
	Name      string
	Target    float64
	Unit      string
	Direction string
	Report    string
}

var systemGoals = []systemGoal{
	{Name: goalChainIntact, Target: intact, Unit: unitState, Direction: directionMin, Report: "kette"},
	{Name: goalSnapshotIntact, Target: intact, Unit: unitState, Direction: directionMin, Report: "snapshot"},
	{Name: goalDuplicates, Target: noDeviation, Unit: unitFiles, Direction: directionMax, Report: "dubletten"},
	{Name: goalEmptyFiles, Target: noDeviation, Unit: unitFiles, Direction: directionMax, Report: "leere-dateien"},
	{Name: goalChanges, Target: noMinimum, Unit: unitFiles, Direction: directionMin, Report: "aenderungen"},
	{Name: goalSelfTest, Target: intact, Unit: unitState, Direction: directionMin, Report: "faelschungstest"},
}

type FileInfo struct {
	Size int64  `json:"size"`
	Hash string `json:"hash"`
}

type Snapshot struct {
	Time  string              `json:"time"`
	Files map[string]FileInfo `json:"files"`
}

type Finding struct {
	Added      []string
	Changed    []string
	Removed    []string
	Duplicates [][]string
	Empty      []string
	Hotspot    string
}

func (f Finding) Changes() int { return len(f.Added) + len(f.Changed) + len(f.Removed) }

func (f Finding) DuplicateFiles() int {
	count := 0
	for _, group := range f.Duplicates {
		count += len(group) - 1
	}
	return count
}

type SensorConfig struct {
	Root     string
	DataDir  string
	Interval time.Duration
	Clock    func() time.Time
}

func hashFile(path string) (FileInfo, error) {
	file, err := os.Open(path)
	if err != nil {
		return FileInfo{}, err
	}
	defer file.Close()
	sum := sha256.New()
	size, err := io.Copy(sum, file)
	if err != nil {
		return FileInfo{}, err
	}
	return FileInfo{Size: size, Hash: hex.EncodeToString(sum.Sum(nil))}, nil
}

// scanFolder hashes every regular file below root except in skippedDirs.
// Unreadable entries are logged and skipped, so one locked folder never blinds the sensor.
func scanFolder(root string) (map[string]FileInfo, error) {
	files := map[string]FileInfo{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		relative, _ := filepath.Rel(root, path)
		relative = filepath.ToSlash(relative)
		if err != nil {
			return skipUnreadable(path == root, relative, entry, err)
		}
		if entry.IsDir() && slices.Contains(skippedDirs, relative) {
			return filepath.SkipDir
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		info, err := hashFile(path)
		if err != nil {
			log.Printf("sensor: skipped %s: %v", relative, err)
			return nil
		}
		files[relative] = info
		return nil
	})
	return files, err
}

func skipUnreadable(isRoot bool, relative string, entry fs.DirEntry, err error) error {
	if isRoot {
		return err
	}
	log.Printf("sensor: skipped %s: %v", relative, err)
	if entry != nil && entry.IsDir() {
		return filepath.SkipDir
	}
	return nil
}

func compareFiles(before, after map[string]FileInfo) Finding {
	var finding Finding
	for path, info := range after {
		previous, existed := before[path]
		if !existed {
			finding.Added = append(finding.Added, path)
			continue
		}
		if previous.Hash != info.Hash {
			finding.Changed = append(finding.Changed, path)
		}
	}
	for path := range before {
		if _, exists := after[path]; !exists {
			finding.Removed = append(finding.Removed, path)
		}
	}
	sort.Strings(finding.Added)
	sort.Strings(finding.Changed)
	sort.Strings(finding.Removed)
	finding.Duplicates = duplicates(after)
	finding.Empty = emptyFiles(after)
	finding.Hotspot = hotspot(slices.Concat(finding.Added, finding.Changed, finding.Removed))
	return finding
}

func duplicates(files map[string]FileInfo) [][]string {
	byHash := map[string][]string{}
	for path, info := range files {
		if info.Size == 0 {
			continue
		}
		byHash[info.Hash] = append(byHash[info.Hash], path)
	}
	groups := [][]string{}
	for _, paths := range byHash {
		if len(paths) < 2 {
			continue
		}
		sort.Strings(paths)
		groups = append(groups, paths)
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i][0] < groups[j][0] })
	return groups
}

func emptyFiles(files map[string]FileInfo) []string {
	empty := []string{}
	for path, info := range files {
		if info.Size == 0 {
			empty = append(empty, path)
		}
	}
	sort.Strings(empty)
	return empty
}

func topFolder(path string) string {
	folder, _, hasFolder := strings.Cut(path, "/")
	if !hasFolder {
		return rootHotspot
	}
	return folder
}

func hotspot(changedPaths []string) string {
	perFolder := map[string]int{}
	for _, path := range changedPaths {
		perFolder[topFolder(path)]++
	}
	best, bestCount := "", 0
	for folder, count := range perFolder {
		if count > bestCount || (count == bestCount && folder < best) {
			best, bestCount = folder, count
		}
	}
	return best
}

// snapshotHash fingerprints the content as sorted lines "path|hash|size".
func snapshotHash(files map[string]FileInfo) string {
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	sum := sha256.New()
	for _, path := range paths {
		info := files[path]
		fmt.Fprintf(sum, "%s|%s|%d\n", path, info.Hash, info.Size)
	}
	return hex.EncodeToString(sum.Sum(nil))
}

var errSnapshotMissing = errors.New("snapshot missing")

// The first version wrote data/scan.json with German keys. It is read once and
// replaced by snapshot.json on the next save.
type legacySnapshot struct {
	Files map[string]struct {
		Size int64  `json:"groesse"`
		Hash string `json:"hash"`
	} `json:"dateien"`
}

func loadSnapshot(dataDir string) (map[string]FileInfo, error) {
	content, err := os.ReadFile(filepath.Join(dataDir, snapshotName))
	if errors.Is(err, fs.ErrNotExist) {
		return loadLegacySnapshot(filepath.Join(dataDir, legacySnapshotName))
	}
	if err != nil {
		return nil, err
	}
	var snapshot Snapshot
	if err := json.Unmarshal(content, &snapshot); err != nil {
		return nil, err
	}
	return snapshot.Files, nil
}

func loadLegacySnapshot(path string) (map[string]FileInfo, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errSnapshotMissing
	}
	if err != nil {
		return nil, err
	}
	var legacy legacySnapshot
	if err := json.Unmarshal(content, &legacy); err != nil {
		return nil, err
	}
	files := map[string]FileInfo{}
	for path, info := range legacy.Files {
		files[path] = FileInfo{Size: info.Size, Hash: info.Hash}
	}
	return files, nil
}

func writeAtomic(path string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), dirPerm); err != nil {
		return err
	}
	temp := path + ".tmp"
	if err := os.WriteFile(temp, content, filePerm); err != nil {
		return err
	}
	return os.Rename(temp, path)
}

func saveSnapshot(dataDir string, files map[string]FileInfo, now time.Time) error {
	content, err := json.MarshalIndent(Snapshot{Time: now.UTC().Format(timeLayout), Files: files}, "", " ")
	if err != nil {
		return err
	}
	if err := writeAtomic(filepath.Join(dataDir, snapshotName), content); err != nil {
		return err
	}
	err = os.Remove(filepath.Join(dataDir, legacySnapshotName))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// isTrusted: the snapshot matches the hash of the last SCAN link.
// Without a SCAN link there is nothing to trust, so only "missing" is fine.
func isTrusted(before map[string]FileInfo, loadErr error, lastScan *Link) bool {
	if lastScan == nil {
		return errors.Is(loadErr, errSnapshotMissing)
	}
	return loadErr == nil && snapshotHash(before) == lastScan.Target
}

type measurements map[string]float64

func measure(finding Finding, chainIntact, snapshotIntact, forgeryDetected bool) measurements {
	return measurements{
		goalSelfTest:       stateValue(forgeryDetected),
		goalChainIntact:    stateValue(chainIntact),
		goalSnapshotIntact: stateValue(snapshotIntact),
		goalDuplicates:     float64(finding.DuplicateFiles()),
		goalEmptyFiles:     float64(len(finding.Empty)),
		goalChanges:        float64(finding.Changes()),
	}
}

func stateValue(ok bool) float64 {
	if ok {
		return intact
	}
	return broken
}

func reportLines(goal string, finding Finding, breakAt int64) []string {
	switch goal {
	case goalChainIntact:
		return []string{fmt.Sprintf("erstes gebrochenes Glied: #%d", breakAt)}
	case goalSelfTest:
		return []string{"eine gefälschte Kopie der Kette wurde nicht erkannt"}
	case goalSnapshotIntact:
		return []string{snapshotName + " passt nicht zum Hash des letzten SCAN-Glieds; neuer Snapshot als Basis"}
	case goalDuplicates:
		lines := []string{}
		for _, group := range finding.Duplicates {
			lines = append(lines, strings.Join(group, "  ==  "))
		}
		return lines
	case goalEmptyFiles:
		return finding.Empty
	}
	return nil
}

func reportName(goal string, now time.Time) string {
	for _, system := range systemGoals {
		if system.Name == goal {
			return now.Format(reportStamp) + "-" + system.Report + ".txt"
		}
	}
	return now.Format(reportStamp) + ".txt"
}

func writeReport(dir string, status GoalStatus, lines []string, now time.Time) error {
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return err
	}
	header := fmt.Sprintf("REAKTION auf %s\nSOLL %s %g · IST %g\n\n", status.Name, status.Direction, status.Target, status.Actual)
	content := header + strings.Join(lines, "\n") + "\n"
	return os.WriteFile(filepath.Join(dir, reportName(status.Name, now)), []byte(content), filePerm)
}

func (k *Kernel) createSystemGoals() {
	known := knownGoals(k.Chain())
	for _, goal := range systemGoals {
		if known[goal.Name] {
			continue
		}
		k.sendOrLog(Signal{Kind: kindGoal, Source: sourceKernel, Target: goal.Name, Value: goal.Target, Unit: goal.Unit, Direction: goal.Direction})
	}
}

func (k *Kernel) sendOrLog(s Signal) {
	if _, err := k.Send(s); err != nil {
		log.Printf("sensor: %s %s: %v", s.Kind, s.Target, err)
	}
}

// cycle runs the control loop once. Without a change and without force (start) no link is written.
func (k *Kernel) cycle(config SensorConfig, forced bool) error {
	chain := k.Chain()
	breakAt := verifyChain(chain)
	before, loadErr := loadSnapshot(config.DataDir)
	snapshotIntact := isTrusted(before, loadErr, lastOfKind(chain, kindScan))
	after, err := scanFolder(config.Root)
	if err != nil {
		return fmt.Errorf("scan: %w", err)
	}
	if !snapshotIntact {
		before = after
	}
	finding := compareFiles(before, after)
	if !forced && snapshotIntact && finding.Changes() == 0 {
		return nil
	}
	now := config.Clock()
	if err := saveSnapshot(config.DataDir, after, now); err != nil {
		return fmt.Errorf("snapshot: %w", err)
	}
	k.sendOrLog(Signal{Kind: kindScan, Source: sourceKernel, Target: snapshotHash(after), Value: float64(finding.Changes()), Unit: truncate(finding.Hotspot, maxUnitRunes)})
	values := measure(finding, breakAt == 0, snapshotIntact, detectsForgery(chain))
	for _, goal := range systemGoals {
		k.sendOrLog(Signal{Kind: kindMeasurement, Source: sourceKernel, Target: goal.Name, Value: values[goal.Name]})
	}
	k.react(config, finding, breakAt, now)
	return nil
}

// react writes a report and a REAKTION link for every missed system goal.
// It never deletes or changes a file in the program folder.
func (k *Kernel) react(config SensorConfig, finding Finding, breakAt int64, now time.Time) {
	for _, status := range goalStatuses(k.Chain(), now) {
		missed := isSystemGoal(status.Name) && status.HasActual && status.Fulfilment < fullFulfilment
		if !missed {
			continue
		}
		lines := reportLines(status.Name, finding, breakAt)
		if err := writeReport(filepath.Join(config.DataDir, reportDirName), status, lines, now); err != nil {
			log.Printf("sensor: report %s: %v", status.Name, err)
		}
		k.sendOrLog(Signal{Kind: kindReaction, Source: sourceKernel, Target: status.Name, Value: status.Actual})
	}
}

// startSensor creates the system goals, runs one forced cycle and then checks on every tick.
// The returned function stops the sensor and waits until it is done.
func startSensor(k *Kernel, config SensorConfig) func() {
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		k.createSystemGoals()
		k.runCycle(config, true)
		ticker := time.NewTicker(config.Interval)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				k.runCycle(config, false)
			}
		}
	}()
	return func() {
		close(stop)
		<-done
	}
}

func (k *Kernel) runCycle(config SensorConfig, forced bool) {
	if err := k.cycle(config, forced); err != nil {
		log.Printf("sensor: %v", err)
	}
}

// =============================================================================
// 6. GOAL SENTENCES
//
//	Task:         understand
//	Input:        one German sentence, e.g. "Ich will jeden Tag 10 Liegestütze schaffen"
//	State:        none (pure)
//	Effect:       GoalDraft with name, target, unit, direction and period, or errNoNumber
//	Dependencies: none
//	Check:        TestParseGoalSentence covers day, week, total, at-most and verbs
// =============================================================================

const (
	defaultUnit        = "mal"
	defaultGoalName    = "Ziel"
	maxShortUnitRunes  = 3
	wordTrimCharacters = ".,!?;:\"'()"
)

var (
	errNoNumber    = errors.New("no_number")
	dayPhrases     = []string{"jeden tag", "täglich", "pro tag", "am tag", "jeden morgen", "jeden abend", "jede nacht"}
	weekPhrases    = []string{"woche", "wöchentlich"}
	atMostPhrases  = []string{"höchstens", "maximal", "max.", "nicht mehr als", "weniger als"}
	periodNouns    = []string{"Tag", "Tage", "Woche", "Wochen", "Monat"}
	genericVerbs   = []string{"schaffen", "machen", "erreichen", "haben", "wollen", "werden"}
	wordsLikeVerbs = []string{"jeden", "einen", "keinen", "den", "morgen", "wochen"}
	verbEndings    = []string{"en", "ern", "eln"}
)

type GoalDraft struct {
	Name      string  `json:"name"`
	Target    float64 `json:"target"`
	Unit      string  `json:"unit"`
	Direction string  `json:"direction"`
	Period    string  `json:"period"`
}

func parseGoalSentence(sentence string) (GoalDraft, error) {
	words := strings.Fields(sentence)
	position, target, found := findNumber(words)
	if !found {
		return GoalDraft{}, errNoNumber
	}
	unit, rest := takeUnit(words[position+1:])
	lower := strings.ToLower(sentence)
	return GoalDraft{
		Name: goalName(unit, findVerb(rest)), Target: target, Unit: truncate(unitOrDefault(unit), maxUnitRunes),
		Direction: directionOf(lower), Period: periodOf(lower),
	}, nil
}

func cleanWord(word string) string {
	return strings.Trim(word, wordTrimCharacters)
}

func findNumber(words []string) (int, float64, bool) {
	for position, word := range words {
		cleaned := cleanWord(word)
		if cleaned == "" || !unicode.IsDigit([]rune(cleaned)[0]) {
			continue
		}
		value, err := strconv.ParseFloat(strings.Replace(cleaned, ",", ".", 1), 64)
		if err == nil {
			return position, value, true
		}
	}
	return 0, 0, false
}

// takeUnit reads the words right after the number: nouns (capitalized) or one short
// abbreviation like "km" or "min" at the start.
func takeUnit(words []string) (string, []string) {
	unit := []string{}
	for position, word := range words {
		cleaned := cleanWord(word)
		if !isUnitWord(cleaned, position == 0) {
			return strings.Join(unit, " "), words[position:]
		}
		unit = append(unit, cleaned)
	}
	return strings.Join(unit, " "), nil
}

func isUnitWord(word string, isFirst bool) bool {
	if word == "" || slices.Contains(periodNouns, word) {
		return false
	}
	isNoun := unicode.IsUpper([]rune(word)[0])
	isAbbreviation := isFirst && utf8.RuneCountInString(word) <= maxShortUnitRunes
	return isNoun || isAbbreviation
}

// findVerb returns the last verb-like word; German puts the verb at the end.
func findVerb(words []string) string {
	verb := ""
	for _, word := range words {
		cleaned := cleanWord(word)
		if isVerb(cleaned) {
			verb = cleaned
		}
	}
	return verb
}

func isVerb(word string) bool {
	if word == "" || unicode.IsUpper([]rune(word)[0]) || slices.Contains(wordsLikeVerbs, word) || slices.Contains(genericVerbs, word) {
		return false
	}
	for _, ending := range verbEndings {
		if strings.HasSuffix(word, ending) && utf8.RuneCountInString(word) > maxShortUnitRunes {
			return true
		}
	}
	return false
}

func goalName(unit, verb string) string {
	parts := []string{}
	if unit != "" && unit != defaultUnit {
		parts = append(parts, unit)
	}
	if verb != "" {
		parts = append(parts, verb)
	}
	if len(parts) == 0 {
		return defaultGoalName
	}
	return truncate(strings.Join(parts, " "), maxNameRunes)
}

func unitOrDefault(unit string) string {
	if unit == "" {
		return defaultUnit
	}
	return unit
}

func containsAny(text string, phrases []string) bool {
	for _, phrase := range phrases {
		if strings.Contains(text, phrase) {
			return true
		}
	}
	return false
}

func directionOf(lower string) string {
	if containsAny(lower, atMostPhrases) {
		return directionMax
	}
	return directionMin
}

func periodOf(lower string) string {
	if containsAny(lower, dayPhrases) {
		return periodDay
	}
	if containsAny(lower, weekPhrases) {
		return periodWeek
	}
	return periodTotal
}

// =============================================================================
// 7. LIBRARY
//
//	Task:         keep
//	Input:        the folder Documents\LYKOS-BIBLIOTHEK, relative slash paths from the screen
//	State:        reads and writes files only inside that folder; versions only via Kernel.Send
//	Effect:       tree of folders and files; a saved file is first a TEXT link
//	              (title = path), then written to disk; nothing is ever deleted
//	Dependencies: kernel, file system
//	Check:        TestLibraryStaysInside, TestLibrarySaveKeepsVersions, TestLibraryConflict
//
// Invariants:
//
//	L1  every path the screen sends resolves inside the library folder, else refused
//	L2  a file is written only if its disk content still has the hash the editor opened
//	L3  every written content is a version in the chain before it reaches the disk
//	L4  create never overwrites: an existing name is refused
// =============================================================================

const (
	libraryDirName = "LYKOS-BIBLIOTHEK"
	nodeDir        = "dir"
	nodeFile       = "file"
	maxTreeNodes   = 20_000
	maxFileBytes   = 1 << 20
	hiddenPrefix   = "."
	lineFeed       = "\n"
	carriageFeed   = "\r\n"
)

var (
	errOutside  = errors.New("path_outside")
	errNotText  = errors.New("not_text")
	errTooLarge = errors.New("too_large")
	errExists   = errors.New("exists")
	errConflict = errors.New("conflict")
	errTooMany  = errors.New("too_many_nodes")
)

// Node is one row of the library tree.
type Node struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Path     string `json:"path"`
	Children []Node `json:"children,omitempty"`
}

type VersionView struct {
	Seq     int64  `json:"seq"`
	Time    string `json:"time"`
	Lines   int    `json:"lines"`
	Content string `json:"content"`
}

type FileView struct {
	Path     string        `json:"path"`
	Content  string        `json:"content"`
	Hash     string        `json:"hash"`
	Versions []VersionView `json:"versions"`
}

type saveRequest struct {
	Path     string `json:"path"`
	Content  string `json:"content"`
	BaseHash string `json:"baseHash"`
}

type createRequest struct {
	Path   string `json:"path"`
	Folder bool   `json:"folder"`
}

func libraryDir() (string, error) {
	documents, err := windows.KnownFolderPath(windows.FOLDERID_Documents, 0)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(documents, libraryDirName)
	return dir, os.MkdirAll(dir, dirPerm)
}

// resolve enforces L1: "" is the root, everything else must be a local path below it.
func resolve(root, rel string) (string, error) {
	if rel == "" {
		return root, nil
	}
	local := filepath.FromSlash(rel)
	if !filepath.IsLocal(local) {
		return "", errOutside
	}
	return filepath.Join(root, local), nil
}

func readTree(root string) (Node, error) {
	count := 0
	tree, err := readNode(root, "", &count)
	tree.Name = libraryDirName
	return tree, err
}

func readNode(root, rel string, count *int) (Node, error) {
	node := Node{Name: path.Base(rel), Type: nodeDir, Path: rel, Children: []Node{}}
	entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		log.Printf("library: skip %q: %v", rel, err)
		return node, nil
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), hiddenPrefix) || entry.Type()&fs.ModeSymlink != 0 {
			continue
		}
		*count++
		if *count > maxTreeNodes {
			return node, errTooMany
		}
		child := Node{Name: entry.Name(), Type: nodeFile, Path: path.Join(rel, entry.Name())}
		if entry.IsDir() {
			child, err = readNode(root, child.Path, count)
			if err != nil {
				return node, err
			}
		}
		node.Children = append(node.Children, child)
	}
	sortNodes(node.Children)
	return node, nil
}

// sortNodes puts folders first, then names without regard to case.
func sortNodes(nodes []Node) {
	sort.SliceStable(nodes, func(i, j int) bool {
		if nodes[i].Type != nodes[j].Type {
			return nodes[i].Type == nodeDir
		}
		return strings.ToLower(nodes[i].Name) < strings.ToLower(nodes[j].Name)
	})
}

func readText(full string) (string, error) {
	info, err := os.Stat(full)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", errNotText
	}
	if info.Size() > maxFileBytes {
		return "", errTooLarge
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(data) || slices.Contains(data, 0) {
		return "", errNotText
	}
	return string(data), nil
}

func contentHash(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// keepLineEndings writes back the line endings the file had; the editor only knows "\n".
func keepLineEndings(previous, content string) string {
	if !strings.Contains(previous, carriageFeed) {
		return content
	}
	return strings.ReplaceAll(strings.ReplaceAll(content, carriageFeed, lineFeed), lineFeed, carriageFeed)
}

func versionsOf(chain []Link, texts []TextVersion, title string) []VersionView {
	times := map[int64]string{}
	for _, link := range chain {
		times[link.Seq] = link.Time
	}
	versions := []VersionView{}
	for _, text := range slices.Backward(texts) {
		if text.Title == title {
			versions = append(versions, VersionView{Seq: text.Seq, Time: times[text.Seq], Lines: countLines(text.Content), Content: text.Content})
		}
	}
	return versions
}

func fileView(p ports, rel string) (FileView, error) {
	full, err := resolve(p.library, rel)
	if err != nil {
		return FileView{}, err
	}
	content, err := readText(full)
	if err != nil {
		return FileView{}, err
	}
	chain, texts := p.kernel.State()
	return FileView{Path: rel, Content: content, Hash: contentHash(content), Versions: versionsOf(chain, texts, rel)}, nil
}

// saveFile enforces L2 and L3 in this order: hash check, chain, disk.
func saveFile(p ports, request saveRequest) (FileView, error) {
	full, err := resolve(p.library, request.Path)
	if err != nil {
		return FileView{}, err
	}
	current, err := readText(full)
	if err != nil {
		return FileView{}, err
	}
	if contentHash(current) != request.BaseHash {
		return FileView{}, errConflict
	}
	content := keepLineEndings(current, request.Content)
	if content == current {
		return FileView{}, errUnchanged
	}
	text := &TextBody{Title: request.Path, Content: content}
	if _, err := p.kernel.Send(Signal{Kind: kindText, Source: sourceOwner, Text: text}); err != nil && !errors.Is(err, errUnchanged) {
		return FileView{}, err
	}
	if err := writeAtomic(full, []byte(content)); err != nil {
		return FileView{}, err
	}
	return fileView(p, request.Path)
}

// createEntry enforces L4: O_EXCL for files, a stat check for folders.
func createEntry(root string, request createRequest) error {
	full, err := resolve(root, request.Path)
	if err != nil || request.Path == "" {
		return errOutside
	}
	if _, err := os.Stat(full); err == nil {
		return errExists
	}
	if request.Folder {
		return os.MkdirAll(full, dirPerm)
	}
	if err := os.MkdirAll(filepath.Dir(full), dirPerm); err != nil {
		return err
	}
	file, err := os.OpenFile(full, os.O_CREATE|os.O_EXCL|os.O_WRONLY, filePerm)
	if err != nil {
		return err
	}
	return file.Close()
}

func libraryStatus(err error) int {
	switch {
	case errors.Is(err, errConflict):
		return http.StatusPreconditionFailed
	case errors.Is(err, errUnchanged), errors.Is(err, errExists):
		return http.StatusConflict
	case errors.Is(err, errRejected):
		return http.StatusUnprocessableEntity
	case errors.Is(err, errOutside), errors.Is(err, errNotText), errors.Is(err, errTooLarge):
		return http.StatusBadRequest
	case errors.Is(err, fs.ErrNotExist):
		return http.StatusNotFound
	}
	return http.StatusInternalServerError
}

func writeLibraryError(w http.ResponseWriter, err error) {
	status := libraryStatus(err)
	if status == http.StatusInternalServerError {
		log.Printf("library: %v", err)
	}
	message := err.Error()
	for _, known := range []error{errConflict, errUnchanged, errExists, errRejected, errOutside, errNotText, errTooLarge, fs.ErrNotExist} {
		if errors.Is(err, known) {
			message = known.Error()
			break
		}
	}
	writeJSON(w, status, errorResponse{Error: message})
}

func handleLibraryTree(p ports) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tree, err := readTree(p.library)
		if err != nil {
			writeLibraryError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, tree)
	}
}

func handleLibraryFile(p ports) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		view, err := fileView(p, r.URL.Query().Get("path"))
		if err != nil {
			writeLibraryError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, view)
	}
}

func handleLibrarySave(p ports) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request saveRequest
		if err := readJSON(w, r, &request); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		view, err := saveFile(p, request)
		if err != nil {
			writeLibraryError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, view)
	}
}

func handleLibraryNew(p ports) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request createRequest
		if err := readJSON(w, r, &request); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		if err := createEntry(p.library, request); err != nil {
			writeLibraryError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, request)
	}
}

// =============================================================================
// 8. WINDOW
//
//	Task:         show
//	Input:        cockpit URL, data dir, icon bytes (.ico)
//	State:        WebView2 profile in data/webview
//	Effect:       own program window "LYKOS-OS" with wolf icon and dark title bar;
//	              blocks until the window is closed
//	Dependencies: WebView2 runtime (part of Windows 11), user32, dwmapi
//	Check:        double click opens a window without a browser; a second start focuses it
// =============================================================================

const (
	windowTitle     = "LYKOS-OS"
	windowWidth     = 1440
	windowHeight    = 920
	webviewDirName  = "webview"
	swRestore       = 9
	dwmDarkMode     = 20
	wmSetIcon       = 0x0080
	iconSmall       = 0
	iconBig         = 1
	icoHeaderBytes  = 6
	icoEntryBytes   = 16
	icoVersion      = 0x00030000
	icoFullEdge     = 256
	createAsIcon    = 1
	noFlags         = 0
	defaultIconSize = 0
)

var (
	user32                    = windows.NewLazySystemDLL("user32.dll")
	procFindWindow            = user32.NewProc("FindWindowW")
	procShowWindow            = user32.NewProc("ShowWindow")
	procSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
	procSendMessage           = user32.NewProc("SendMessageW")
	procCreateIconFromBytes   = user32.NewProc("CreateIconFromResourceEx")
	procDwmSetWindowAttribute = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	errNoWebView2             = errors.New("webview2 not available")
	errNoWindow               = errors.New("no LYKOS-OS window found")
)

func showWindow(url, dataDir string, icon []byte) error {
	view := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  filepath.Join(dataDir, webviewDirName),
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title: windowTitle, Width: windowWidth, Height: windowHeight, Center: true,
		},
	})
	if view == nil {
		return errNoWebView2
	}
	defer view.Destroy()
	handle := uintptr(view.Window())
	setWindowIcon(handle, icon)
	useDarkTitleBar(handle)
	view.Navigate(url)
	view.Run()
	return nil
}

func focusExistingWindow() error {
	title, err := syscall.UTF16PtrFromString(windowTitle)
	if err != nil {
		return err
	}
	handle, _, _ := procFindWindow.Call(0, uintptr(unsafe.Pointer(title)))
	if handle == 0 {
		return errNoWindow
	}
	procShowWindow.Call(handle, swRestore)
	procSetForegroundWindow.Call(handle)
	return nil
}

func useDarkTitleBar(handle uintptr) {
	enabled := int32(1)
	procDwmSetWindowAttribute.Call(handle, dwmDarkMode, uintptr(unsafe.Pointer(&enabled)), unsafe.Sizeof(enabled))
}

func setWindowIcon(handle uintptr, ico []byte) {
	image := largestIconImage(ico)
	if handle == 0 || len(image) == 0 {
		log.Printf("icon: no image")
		return
	}
	icon, _, _ := procCreateIconFromBytes.Call(uintptr(unsafe.Pointer(&image[0])), uintptr(len(image)), createAsIcon, icoVersion, defaultIconSize, defaultIconSize, noFlags)
	if icon == 0 {
		log.Printf("icon: not loadable")
		return
	}
	procSendMessage.Call(handle, wmSetIcon, iconSmall, icon)
	procSendMessage.Call(handle, wmSetIcon, iconBig, icon)
}

// largestIconImage returns the image with the largest area from an .ico file.
func largestIconImage(ico []byte) []byte {
	if len(ico) < icoHeaderBytes {
		return nil
	}
	count := int(binary.LittleEndian.Uint16(ico[4:6]))
	var best []byte
	bestArea := -1
	for i := range count {
		entry := icoHeaderBytes + i*icoEntryBytes
		if entry+icoEntryBytes > len(ico) {
			break
		}
		area := iconEdge(ico[entry]) * iconEdge(ico[entry+1])
		size := int(binary.LittleEndian.Uint32(ico[entry+8:]))
		offset := int(binary.LittleEndian.Uint32(ico[entry+12:]))
		if offset+size > len(ico) || area <= bestArea {
			continue
		}
		best, bestArea = ico[offset:offset+size], area
	}
	return best
}

// iconEdge reads an edge length; in .ico files 0 means 256 pixels.
func iconEdge(value byte) int {
	if value == 0 {
		return icoFullEdge
	}
	return int(value)
}

// =============================================================================
// 9. RHYMES
//
//	Task:         rhyme
//	Input:        reime/ (embedded): one word list per vowel, one word -> class map
//	State:        none; the lists are read once and kept in memory
//	Effect:       GET /api/rhymes serves every vowel with its words, split by class
//	Dependencies: reime/ (embedded)
//	Check:        TestRhymeListsLoad
//
// The lists come from the old web version (branch web, docs/*_one_syllable.json).
// Grouping into rhyme families happens on the screen, like before.
// =============================================================================

const (
	rhymeDirName     = "reime"
	rhymeListSuffix  = "_one_syllable.json"
	rhymeClassesFile = "word_classes.json"
	classNoun        = "noun"
	classVerb        = "verb"
	classAdj         = "adj"
)

//go:embed reime
var rhymeFiles embed.FS

// rhymeVowels fixes the order on screen; umlauts are spelled out in file names.
var rhymeVowels = []struct{ vowel, id string }{
	{"a", "a"}, {"e", "e"}, {"i", "i"}, {"o", "o"}, {"u", "u"}, {"ä", "ae"}, {"ö", "oe"}, {"ü", "ue"},
}

// WordClasses splits one vowel list by word class; every slice keeps the list order.
type WordClasses struct {
	Noun  []string `json:"noun"`
	Verb  []string `json:"verb"`
	Adj   []string `json:"adj"`
	Other []string `json:"other"`
}

// RhymeList is one vowel with its words, as the old /api/words served it.
type RhymeList struct {
	Vowel   string      `json:"vowel"`
	ID      string      `json:"id"`
	Count   int         `json:"count"`
	Words   []string    `json:"words"`
	Classes WordClasses `json:"classes"`
}

var rhymeCache = sync.OnceValues(func() ([]RhymeList, error) { return loadRhymeLists(rhymeFiles) })

func handleRhymes(ports) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		lists, err := rhymeCache()
		if err != nil {
			log.Printf("rhymes: %v", err)
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, lists)
	}
}

func rhymeWordCount() int {
	lists, err := rhymeCache()
	if err != nil {
		return 0
	}
	total := 0
	for _, list := range lists {
		total += list.Count
	}
	return total
}

func loadRhymeLists(fsys fs.FS) ([]RhymeList, error) {
	classes := map[string]string{}
	if err := readEmbeddedJSON(fsys, rhymeClassesFile, &classes); err != nil {
		return nil, err
	}
	lists := make([]RhymeList, 0, len(rhymeVowels))
	for _, v := range rhymeVowels {
		words := []string{}
		if err := readEmbeddedJSON(fsys, v.id+rhymeListSuffix, &words); err != nil {
			return nil, err
		}
		lists = append(lists, RhymeList{Vowel: v.vowel, ID: v.id, Count: len(words), Words: words, Classes: splitClasses(words, classes)})
	}
	return lists, nil
}

func readEmbeddedJSON(fsys fs.FS, name string, target any) error {
	data, err := fs.ReadFile(fsys, path.Join(rhymeDirName, name))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// splitClasses sorts words into their classes; a word without class counts as other.
func splitClasses(words []string, classes map[string]string) WordClasses {
	split := WordClasses{Noun: []string{}, Verb: []string{}, Adj: []string{}, Other: []string{}}
	for _, word := range words {
		switch classes[word] {
		case classNoun:
			split.Noun = append(split.Noun, word)
		case classVerb:
			split.Verb = append(split.Verb, word)
		case classAdj:
			split.Adj = append(split.Adj, word)
		default:
			split.Other = append(split.Other, word)
		}
	}
	return split
}
