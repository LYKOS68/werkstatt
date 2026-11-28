package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/LYKOS68/werkstatt/errlog"
)

// storeDir keeps editable records apart from docs/, which agents may not read.
const storeDir = "data"

var (
	errNotFound = errors.New("record not found")
	errInvalid  = errors.New("record invalid")
)

// Position model taken from LYKOS68/ZTI2 (KANON). All three layers share the positions 0..3,
// the type tells the layer, so an Operator where an Object is expected does not compile.
type (
	Object   uint8 // what is there
	Operator uint8 // what operates on it
	Zoom     uint8 // on which level; labels are still open in kanon.json, so only the position counts
)

const (
	State Object = iota
	Transformation
	Information
	SyncPoint
)

const (
	Alpha   Operator = iota // identify
	Bravo                   // generate
	Charlie                 // validate
	Delta                   // integrate
)

var (
	objectNames   = [4]string{"State", "Transformation", "Information", "SyncPoint"}
	operatorNames = [4]string{"Alpha", "Bravo", "Charlie", "Delta"}
)

func (o Object) String() string    { return objectNames[o&3] }
func (op Operator) String() string { return operatorNames[op&3] }

// Address packs the three layers into one byte, 2 bits each: Object<<4 | Operator<<2 | Zoom.
// It places a record in the model; the ID stays the identity, since 64 addresses cannot tell records apart.
type Address uint8

// maxAddress is the highest value with all three layers set; the top 2 bits stay unused.
const maxAddress Address = 0x3f

func Addr(o Object, op Operator, z Zoom) Address {
	return Address(o&3)<<4 | Address(op&3)<<2 | Address(z&3)
}

func (a Address) Object() Object     { return Object(a >> 4 & 3) }
func (a Address) Operator() Operator { return Operator(a >> 2 & 3) }
func (a Address) Zoom() Zoom         { return Zoom(a & 3) }

func (a Address) String() string {
	return fmt.Sprintf("%s/%s/Zoom%d", a.Object(), a.Operator(), a.Zoom()+1)
}

func checkAddress(a Address) error {
	if a > maxAddress {
		return fmt.Errorf("%w: address %#02x above %#02x", errInvalid, uint8(a), uint8(maxAddress))
	}
	return nil
}

// InventoryItem is one word in the inventory; lyric projects point to it by ID.
type InventoryItem struct {
	ID            int     `json:"id"`
	Word          string  `json:"word"`
	SyllableCount int     `json:"syllable_count"`
	Category      string  `json:"category"`
	Address       Address `json:"address"`
}

// LyricProject is one lyric text with the inventory words it uses.
type LyricProject struct {
	ID               int     `json:"id"`
	Title            string  `json:"title"`
	Content          string  `json:"content"`
	InventoryItemIDs []int   `json:"inventory_item_ids"`
	Address          Address `json:"address"`
}

type taskStatus string

const (
	statusBacklog    taskStatus = "backlog"
	statusInProgress taskStatus = "in_progress"
	statusDone       taskStatus = "done"
)

// KanbanTask is one task on the board, optionally tied to a lyric project (0 = none).
// The three times (RFC 3339, "" = not reached) are set by the store on status changes, never by the
// client; they feed the cumulative flow diagram and the cycle time on the dashboard.
type KanbanTask struct {
	ID             int        `json:"id"`
	Title          string     `json:"title"`
	Status         taskStatus `json:"status"`
	LyricProjectID int        `json:"lyric_project_id"`
	CreatedAt      string     `json:"created_at"`
	StartedAt      string     `json:"started_at"`
	DoneAt         string     `json:"done_at"`
}

// now is a variable so tests can fix the clock.
var now = time.Now

// stampTask keeps the server-owned times of a task across create and update (old == nil on create).
// Moving a task back clears the times it no longer has reached, so the flow diagram shows the
// current path; the earlier, undone step is not kept.
func stampTask(old, r *KanbanTask) {
	t := now().Format(time.RFC3339)
	r.CreatedAt, r.StartedAt, r.DoneAt = t, "", ""
	if old != nil {
		r.CreatedAt, r.StartedAt, r.DoneAt = old.CreatedAt, old.StartedAt, old.DoneAt
	}
	switch r.Status {
	case statusBacklog:
		r.StartedAt, r.DoneAt = "", ""
	case statusInProgress:
		r.DoneAt = ""
		if r.StartedAt == "" {
			r.StartedAt = t
		}
	case statusDone:
		// Straight from backlog to done counts as started and finished at once.
		if r.StartedAt == "" {
			r.StartedAt = t
		}
		if r.DoneAt == "" {
			r.DoneAt = t
		}
	}
}

// table is one JSON file of records. Reads share mu, writes hold it alone,
// since HTTP handlers run concurrently and read-modify-write must not interleave.
//
// Edge cases, covered in store_test.go:
//   - mu only guards this process; a second process writing the same file (e.g. a
//     generator run next to serve) is not locked out, the last rename wins.
//   - a file that is not valid JSON blocks every write instead of being overwritten,
//     so data that cannot be read is never replaced by an empty table.
//   - without fsync on the folder a power cut right after the rename can bring back
//     the old file on some file systems; it is never half written.
//   - on Windows the rename fails while another program (editor, virus scanner) holds
//     the file open; the error is returned and the old file stays.
type table[T any] struct {
	mu    sync.RWMutex
	dir   string // storeDir in production, a temp dir in tests
	file  string
	id    func(*T) *int
	check func(*T) error
	stamp func(old, rec *T) // optional: fields only the server sets, old is nil on create
}

// tableFile is the on-disk form; NextID survives deletes, so an ID is never handed out twice
// and a task pointing to a deleted project never silently points to a new one.
type tableFile[T any] struct {
	NextID  int `json:"next_id"`
	Records []T `json:"records"`
}

var (
	inventory = &table[InventoryItem]{dir: storeDir, file: "inventory.json", id: func(r *InventoryItem) *int { return &r.ID }, check: checkItem}
	lyrics    = &table[LyricProject]{dir: storeDir, file: "lyrics.json", id: func(r *LyricProject) *int { return &r.ID }, check: checkProject}
	tasks     = &table[KanbanTask]{dir: storeDir, file: "kanban.json", id: func(r *KanbanTask) *int { return &r.ID }, check: checkTask, stamp: stampTask}
)

func checkItem(r *InventoryItem) error {
	if r.Word == "" {
		return fmt.Errorf("%w: word is empty", errInvalid)
	}
	if r.SyllableCount < 0 {
		return fmt.Errorf("%w: syllable_count is negative", errInvalid)
	}
	return checkAddress(r.Address)
}

func checkProject(r *LyricProject) error {
	if r.Title == "" {
		return fmt.Errorf("%w: title is empty", errInvalid)
	}
	// An empty list is stored as [], so the frontend never receives null.
	if r.InventoryItemIDs == nil {
		r.InventoryItemIDs = []int{}
	}
	return checkAddress(r.Address)
}

func checkTask(r *KanbanTask) error {
	if r.Title == "" {
		return fmt.Errorf("%w: title is empty", errInvalid)
	}
	switch r.Status {
	case "":
		r.Status = statusBacklog
	case statusBacklog, statusInProgress, statusDone:
	default:
		return fmt.Errorf("%w: unknown status %q", errInvalid, r.Status)
	}
	return nil
}

func (t *table[T]) path() string { return filepath.Join(t.dir, t.file) }

// load reads the file on every call, so edits on disk show up without restart; a missing file is an empty table.
func (t *table[T]) load() (tableFile[T], error) {
	tf := tableFile[T]{NextID: 1, Records: []T{}}
	data, err := os.ReadFile(t.path())
	if errors.Is(err, fs.ErrNotExist) {
		return tf, nil
	}
	if err != nil {
		return tf, err
	}
	if err := json.Unmarshal(data, &tf); err != nil {
		return tf, err
	}
	if tf.Records == nil {
		tf.Records = []T{}
	}
	// A hand-edited file may lack next_id or set it too low; never hand out an ID that exists.
	for i := range tf.Records {
		tf.NextID = max(tf.NextID, *t.id(&tf.Records[i])+1)
	}
	return tf, nil
}

// save writes a temp file in the same folder and renames it over the old one,
// so a crash or a killed phone process leaves the old or the new file, never half of one.
func (t *table[T]) save(tf tableFile[T]) error {
	data, err := json.MarshalIndent(tf, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(t.dir, t.file, data)
}

// writeAtomic replaces dir/file in one step: temp file, Sync, os.Rename.
func writeAtomic(dir, file string, data []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	// Same folder as the target, since os.Rename is only atomic within one file system.
	f, err := os.CreateTemp(dir, file+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // fails harmlessly after a successful rename
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, file))
}

func (t *table[T]) find(recs []T, id int) int {
	return slices.IndexFunc(recs, func(r T) bool { return *t.id(&r) == id })
}

func (t *table[T]) list() ([]T, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	tf, err := t.load()
	return tf.Records, err
}

// filter returns the records keep accepts, e.g. all items at one Address; never nil.
func (t *table[T]) filter(keep func(T) bool) ([]T, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	tf, err := t.load()
	if err != nil {
		return nil, err
	}
	out := []T{}
	for _, r := range tf.Records {
		if keep(r) {
			out = append(out, r)
		}
	}
	return out, nil
}

func (t *table[T]) get(id int) (T, error) {
	var zero T
	t.mu.RLock()
	defer t.mu.RUnlock()
	tf, err := t.load()
	if err != nil {
		return zero, err
	}
	i := t.find(tf.Records, id)
	if i < 0 {
		return zero, errNotFound
	}
	return tf.Records[i], nil
}

func (t *table[T]) create(rec T) (T, error) {
	var zero T
	if err := t.check(&rec); err != nil {
		return zero, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	tf, err := t.load()
	if err != nil {
		return zero, err
	}
	*t.id(&rec) = tf.NextID
	tf.NextID++
	if t.stamp != nil {
		t.stamp(nil, &rec)
	}
	tf.Records = append(tf.Records, rec)
	if err := t.save(tf); err != nil {
		return zero, err
	}
	return rec, nil
}

// update replaces the whole record (fields left out become zero values); the id argument
// wins over rec.ID, so a record cannot be moved to another ID.
func (t *table[T]) update(id int, rec T) (T, error) {
	var zero T
	if err := t.check(&rec); err != nil {
		return zero, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	tf, err := t.load()
	if err != nil {
		return zero, err
	}
	i := t.find(tf.Records, id)
	if i < 0 {
		return zero, errNotFound
	}
	*t.id(&rec) = id
	if t.stamp != nil {
		t.stamp(&tf.Records[i], &rec)
	}
	tf.Records[i] = rec
	if err := t.save(tf); err != nil {
		return zero, err
	}
	return rec, nil
}

func (t *table[T]) remove(id int) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	tf, err := t.load()
	if err != nil {
		return err
	}
	i := t.find(tf.Records, id)
	if i < 0 {
		return errNotFound
	}
	tf.Records = slices.Delete(tf.Records, i, i+1)
	return t.save(tf)
}

// --- dashboard data: coverage report and error counts ---

const coverageFile = "coverage.json"

// packageCoverage is one Go package in the report; HasTests is false for packages without _test.go.
type packageCoverage struct {
	Name     string  `json:"name"`
	HasTests bool    `json:"has_tests"`
	OK       bool    `json:"ok"`
	Passed   int     `json:"passed"`
	Failed   int     `json:"failed"`
	Coverage float64 `json:"coverage"`
}

// coverageReport is data/coverage.json, written by go run . coverage; Time is empty while it was never run.
type coverageReport struct {
	Time     string            `json:"time"`
	Packages []packageCoverage `json:"packages"`
}

func readCoverage() (coverageReport, error) {
	rep := coverageReport{Packages: []packageCoverage{}}
	data, err := os.ReadFile(filepath.Join(storeDir, coverageFile))
	if errors.Is(err, fs.ErrNotExist) {
		return rep, nil
	}
	if err != nil {
		return rep, err
	}
	if err := json.Unmarshal(data, &rep); err != nil {
		return rep, err
	}
	if rep.Packages == nil {
		rep.Packages = []packageCoverage{}
	}
	return rep, nil
}

func writeCoverage(rep coverageReport) error {
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(storeDir, coverageFile, data)
}

// errorCounts sums data/errors.jsonl per source; Last is the time of the newest line.
type errorCounts struct {
	Total int    `json:"total"`
	Web   int    `json:"web"`
	Agent int    `json:"agent"`
	Last  string `json:"last"`
}

// countErrors reads the whole log per call; it only grows by unexpected errors, so it stays small.
// A line that is not JSON (e.g. cut by a crash mid-write) is counted as total, not dropped.
func countErrors() (errorCounts, error) {
	var c errorCounts
	f, err := os.Open(errlog.File)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		var e struct {
			Time   string `json:"time"`
			Source string `json:"source"`
		}
		c.Total++
		if json.Unmarshal(sc.Bytes(), &e) != nil {
			continue
		}
		switch e.Source {
		case "web":
			c.Web++
		case "agent":
			c.Agent++
		}
		c.Last = e.Time
	}
	return c, sc.Err()
}

// --- layout: canvas window positions and groups (web/canvas.js, einsilber-layout) ---

// Layout is the whole canvas state; PUT replaces it in one atomic write, so positions and groups never disagree on disk.
type Layout struct {
	Pos    map[string][2]float64 `json:"pos"`
	Groups [][]string            `json:"groups"`
}

// layoutStore serializes writes; reads go to disk on every call like the tables.
type layoutStore struct {
	mu   sync.RWMutex
	dir  string // storeDir in production, a temp dir in tests
	file string
}

var layout = &layoutStore{dir: storeDir, file: "layout.json"}

// checkLayout enforces the group-table invariant: groups of ≥ 2 placed windows, each window in at most one group.
// Groups are sorted, so equal states give byte-equal files.
func checkLayout(l *Layout) error {
	if l.Pos == nil {
		l.Pos = map[string][2]float64{}
	}
	if l.Groups == nil {
		l.Groups = [][]string{}
	}
	for id := range l.Pos {
		if id == "" {
			return fmt.Errorf("%w: empty window id in pos", errInvalid)
		}
	}
	seen := map[string]bool{}
	for i, g := range l.Groups {
		if len(g) < 2 {
			return fmt.Errorf("%w: group %d has fewer than 2 windows", errInvalid, i)
		}
		for _, id := range g {
			if _, ok := l.Pos[id]; !ok {
				return fmt.Errorf("%w: group window %q has no position", errInvalid, id)
			}
			if seen[id] {
				return fmt.Errorf("%w: window %q is in more than one group", errInvalid, id)
			}
			seen[id] = true
		}
		slices.Sort(g)
	}
	slices.SortFunc(l.Groups, func(a, b []string) int { return strings.Compare(a[0], b[0]) })
	return nil
}

// load returns an empty layout when no file exists yet.
func (s *layoutStore) load() (Layout, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var l Layout
	data, err := os.ReadFile(filepath.Join(s.dir, s.file))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return l, err
	}
	if err == nil {
		if err := json.Unmarshal(data, &l); err != nil {
			return l, err
		}
	}
	// A broken file on disk is the server's fault: %v drops errInvalid, so the API answers 500, not 400.
	if err := checkLayout(&l); err != nil {
		return Layout{}, fmt.Errorf("%s: %v", s.file, err)
	}
	return l, nil
}

// save validates and replaces the stored layout; it returns the normalized layout as written.
func (s *layoutStore) save(l Layout) (Layout, error) {
	if err := checkLayout(&l); err != nil {
		return Layout{}, err
	}
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return Layout{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return l, writeAtomic(s.dir, s.file, data)
}
