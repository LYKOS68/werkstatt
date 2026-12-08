package main

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

const testHash = "0000000000000000000000000000000000000000000000000000000000000000"

type memoryStore struct {
	chain  []Link
	texts  []TextVersion
	broken bool
}

func (s *memoryStore) Load() ([]Link, []TextVersion, error) {
	return append([]Link{}, s.chain...), append([]TextVersion{}, s.texts...), nil
}

func (s *memoryStore) Append(link Link, text *TextVersion) error {
	if s.broken {
		return errors.New("disk full")
	}
	s.chain = append(s.chain, link)
	if text != nil {
		s.texts = append(s.texts, *text)
	}
	return nil
}

func (s *memoryStore) Close() error { return nil }

func testClock() func() time.Time {
	now := time.Date(2026, 12, 7, 20, 0, 0, 0, time.UTC)
	return func() time.Time {
		now = now.Add(time.Minute)
		return now
	}
}

func startTestKernel(t *testing.T) (*Kernel, *memoryStore) {
	t.Helper()
	store := &memoryStore{}
	kernel, err := startKernel(store, testClock())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(kernel.Stop)
	return kernel, store
}

func textSignalFor(title, content string) Signal {
	return Signal{Kind: kindText, Source: sourceOwner, Text: &TextBody{Title: title, Content: content}}
}

func TestGateRules(t *testing.T) {
	known := map[string]bool{"Songs": true, goalDuplicates: true}
	cases := []struct {
		name   string
		signal Signal
		reason Reason
	}{
		{"owner goal", Signal{Kind: kindGoal, Source: sourceOwner, Target: "Songs", Value: 24, Direction: directionMin}, 0},
		{"owner measurement", Signal{Kind: kindMeasurement, Source: sourceOwner, Target: "Songs", Value: 3}, 0},
		{"kernel system goal", Signal{Kind: kindGoal, Source: sourceKernel, Target: goalDuplicates, Direction: directionMax}, 0},
		{"kernel system measurement", Signal{Kind: kindMeasurement, Source: sourceKernel, Target: goalDuplicates, Value: 2}, 0},
		{"kernel reaction", Signal{Kind: kindReaction, Source: sourceKernel, Target: goalDuplicates, Value: 2}, 0},
		{"kernel scan", Signal{Kind: kindScan, Source: sourceKernel, Target: testHash, Unit: "web"}, 0},
		{"owner text", textSignalFor("Fluch", "Zeile eins"), 0},
		{"owner must not use SYS", Signal{Kind: kindGoal, Source: sourceOwner, Target: goalDuplicates, Direction: directionMax}, reasonSystemPrefix},
		{"kernel only SYS", Signal{Kind: kindGoal, Source: sourceKernel, Target: "Songs", Direction: directionMin}, reasonSystemPrefix},
		{"owner no reaction", Signal{Kind: kindReaction, Source: sourceOwner, Target: goalDuplicates}, reasonSource | reasonSystemPrefix},
		{"owner no scan", Signal{Kind: kindScan, Source: sourceOwner, Target: testHash}, reasonSource},
		{"kernel no text", Signal{Kind: kindText, Source: sourceKernel, Text: &TextBody{Title: "X", Content: "y"}}, reasonSource},
		{"scan without hash", Signal{Kind: kindScan, Source: sourceKernel, Target: "no hash"}, reasonTarget},
		{"reaction unknown", Signal{Kind: kindReaction, Source: sourceKernel, Target: systemPrefix + "Missing"}, reasonUnknownGoal},
		{"foreign source", Signal{Kind: kindMeasurement, Source: "FOREIGN", Target: "Songs", Value: 1}, reasonSource},
		{"unknown kind", Signal{Kind: "DELETE", Source: sourceOwner, Target: "Songs"}, reasonKind},
		{"value NaN", Signal{Kind: kindMeasurement, Source: sourceOwner, Target: "Songs", Value: math.NaN()}, reasonValue},
		{"unit too long", Signal{Kind: kindScan, Source: sourceKernel, Target: testHash, Unit: strings.Repeat("x", maxUnitRunes+1)}, reasonUnit},
		{"text without title", textSignalFor(" ", "Zeile"), reasonText},
		{"text without content", textSignalFor("Fluch", "  \n "), reasonText},
		{"text missing body", Signal{Kind: kindText, Source: sourceOwner}, reasonTarget | reasonText},
		{"daily goal", Signal{Kind: kindGoal, Source: sourceOwner, Target: "Liegestütze", Value: 10, Direction: directionMin, Period: periodDay}, 0},
		{"unknown period", Signal{Kind: kindGoal, Source: sourceOwner, Target: "Songs", Direction: directionMin, Period: "MONAT"}, reasonPeriod},
		{"period only on goals", Signal{Kind: kindMeasurement, Source: sourceOwner, Target: "Songs", Value: 1, Period: periodDay}, reasonPeriod},
	}
	for _, c := range cases {
		if got := checkSignal(normalize(c.signal), known); got != c.reason {
			t.Errorf("%s: reason %v, want %v", c.name, got.Names(), c.reason.Names())
		}
	}
}

func TestReasonBitsNeverMove(t *testing.T) {
	stored := map[Reason]uint16{reasonKind: 1, reasonValue: 8, reasonUnknownGoal: 64, reasonSystemPrefix: 128}
	for reason, bits := range stored {
		if uint16(reason) != bits {
			t.Errorf("%v moved to %d, stored chains expect %d", reason.Names(), reason, bits)
		}
	}
}

func TestForgeryIsDetected(t *testing.T) {
	kernel, _ := startTestKernel(t)
	kernel.Send(Signal{Kind: kindGoal, Source: sourceOwner, Target: "Songs", Value: 24, Direction: directionMin})
	kernel.Send(Signal{Kind: kindMeasurement, Source: sourceOwner, Target: "Songs", Value: 3})
	chain := kernel.Chain()
	if breakAt := verifyChain(chain); breakAt != 0 {
		t.Fatalf("real chain broken at #%d", breakAt)
	}
	chain[2].Value = 30
	if breakAt := verifyChain(chain); breakAt != 3 {
		t.Fatalf("forgery at #3 not detected, breakAt=%d", breakAt)
	}
}

func TestRejectedIsAppended(t *testing.T) {
	kernel, _ := startTestKernel(t)
	link, err := kernel.Send(Signal{Kind: kindMeasurement, Source: sourceOwner, Target: "Missing", Value: 1})
	if !errors.Is(err, errRejected) || link.Kind != kindRejected || link.Reason != reasonUnknownGoal {
		t.Fatalf("want rejected/unknown goal, got %v %+v", err, link)
	}
	if count := len(kernel.Chain()); count != 2 {
		t.Fatalf("rejection not in chain: %d links", count)
	}
}

func TestStoreFailureAppendsNothing(t *testing.T) {
	kernel, store := startTestKernel(t)
	store.broken = true
	if _, err := kernel.Send(Signal{Kind: kindStart, Source: sourceKernel}); !errors.Is(err, errStore) {
		t.Fatalf("want errStore, got %v", err)
	}
	if count := len(kernel.Chain()); count != 1 {
		t.Fatalf("chain grew despite store failure: %d", count)
	}
}

func TestTextVersions(t *testing.T) {
	kernel, store := startTestKernel(t)
	first, err := kernel.Send(textSignalFor("Fluch", "Zeile eins\nZeile zwei\n"))
	if err != nil || first.Kind != kindText || first.Value != 2 {
		t.Fatalf("first version: %v %+v", err, first)
	}
	if _, err := kernel.Send(textSignalFor("Fluch", "Zeile eins\nZeile zwei\n")); !errors.Is(err, errUnchanged) {
		t.Fatalf("unchanged text must not append, got %v", err)
	}
	if _, err := kernel.Send(textSignalFor("Fluch", "Zeile eins\nZeile drei\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := kernel.Send(textSignalFor("", "ohne Titel")); !errors.Is(err, errRejected) {
		t.Fatalf("empty title must be rejected, got %v", err)
	}
	chain, texts := kernel.State()
	cockpit := evaluate(chain, texts, testClock()())
	if len(store.texts) != 2 || cockpit.System.Counters.Texts != 1 || cockpit.System.Counters.Versions != 2 {
		t.Fatalf("want 1 text with 2 versions, got %+v", cockpit.System.Counters)
	}
	latest, _ := latestText(texts, "Fluch")
	if latest.Content != "Zeile eins\nZeile drei\n" || !cockpit.ChainOK {
		t.Fatalf("latest text or chain wrong: %+v", latest)
	}
}

func TestTamperedTextIsDetected(t *testing.T) {
	kernel, _ := startTestKernel(t)
	kernel.Send(textSignalFor("Fluch", "original"))
	chain, texts := kernel.State()
	texts[0].Content = "changed"
	if breakAt := verifyTexts(chain, texts); breakAt != texts[0].Seq {
		t.Fatalf("tampered text not detected, breakAt=%d", breakAt)
	}
}

func TestCompareFiles(t *testing.T) {
	before := map[string]FileInfo{"a.go": {1, "h1"}, "web/k.js": {1, "h2"}, "web/gone.js": {1, "h3"}}
	after := map[string]FileInfo{"a.go": {1, "h1"}, "web/k.js": {1, "h9"}, "web/new.js": {1, "h1"}, "empty.txt": {0, "e"}}
	finding := compareFiles(before, after)
	diffOK := strings.Join(finding.Added, ",") == "empty.txt,web/new.js" && strings.Join(finding.Changed, ",") == "web/k.js" && strings.Join(finding.Removed, ",") == "web/gone.js"
	if !diffOK {
		t.Fatalf("diff wrong: %+v", finding)
	}
	if finding.DuplicateFiles() != 1 || len(finding.Empty) != 1 || finding.Hotspot != "web" {
		t.Fatalf("duplicates/empty/hotspot wrong: %+v", finding)
	}
}

func TestSnapshotHash(t *testing.T) {
	files := map[string]FileInfo{"a": {1, "x"}, "b": {2, "y"}}
	if snapshotHash(files) != snapshotHash(map[string]FileInfo{"b": {2, "y"}, "a": {1, "x"}}) {
		t.Fatal("hash depends on order")
	}
	forged := map[string]FileInfo{"a": {1, "x"}, "b": {2, "z"}}
	if snapshotHash(files) == snapshotHash(forged) || !isHash(snapshotHash(files)) {
		t.Fatal("hash misses a change")
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), dirPerm); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), filePerm); err != nil {
		t.Fatal(err)
	}
}

func countKind(chain []Link, kind string) int {
	count := 0
	for _, link := range chain {
		if link.Kind == kind {
			count++
		}
	}
	return count
}

func sensorFixture(t *testing.T) (*Kernel, SensorConfig) {
	t.Helper()
	kernel, _ := startTestKernel(t)
	root := t.TempDir()
	config := SensorConfig{Root: root, DataDir: filepath.Join(root, dataDirName), Interval: time.Hour, Clock: testClock()}
	writeFile(t, filepath.Join(root, "Main.go"), "package main")
	kernel.createSystemGoals()
	if err := kernel.cycle(config, true); err != nil {
		t.Fatal(err)
	}
	return kernel, config
}

func TestControlLoop(t *testing.T) {
	kernel, config := sensorFixture(t)
	writeFile(t, filepath.Join(config.DataDir, "ignored.txt"), "never scanned")
	afterStart := len(kernel.Chain())
	if countKind(kernel.Chain(), kindScan) != 1 || countKind(kernel.Chain(), kindReaction) != 0 {
		t.Fatal("start: want 1 SCAN and 0 REAKTION")
	}
	if err := kernel.cycle(config, false); err != nil {
		t.Fatal(err)
	}
	if len(kernel.Chain()) != afterStart {
		t.Fatal("no change must not write a link")
	}
	writeFile(t, filepath.Join(config.Root, "web", "copy.go"), "package main")
	if err := kernel.cycle(config, false); err != nil {
		t.Fatal(err)
	}
	chain := kernel.Chain()
	scan := lastOfKind(chain, kindScan)
	if scan.Value != 1 || scan.Unit != "web" {
		t.Fatalf("scan wrong: %+v", scan)
	}
	reaction := lastOfKind(chain, kindReaction)
	if reaction == nil || reaction.Target != goalDuplicates {
		t.Fatalf("duplicate triggered no reaction: %+v", reaction)
	}
	reports, _ := os.ReadDir(filepath.Join(config.DataDir, reportDirName))
	if len(reports) != 1 || !strings.HasSuffix(reports[0].Name(), "dubletten.txt") {
		t.Fatalf("report missing: %v", reports)
	}
	if verifyChain(chain) != 0 {
		t.Fatal("chain broken after control loop")
	}
}

func TestSwappedSnapshotIsDetected(t *testing.T) {
	kernel, config := sensorFixture(t)
	writeFile(t, filepath.Join(config.DataDir, snapshotName), `{"time":"x","files":{}}`)
	if err := kernel.cycle(config, false); err != nil {
		t.Fatal(err)
	}
	reaction := lastOfKind(kernel.Chain(), kindReaction)
	if reaction == nil || reaction.Target != goalSnapshotIntact {
		t.Fatalf("swapped snapshot not detected: %+v", reaction)
	}
}

func TestLegacySnapshotIsTrusted(t *testing.T) {
	kernel, config := sensorFixture(t)
	files, err := loadSnapshot(config.DataDir)
	if err != nil {
		t.Fatal(err)
	}
	legacy := `{"zeit":"x","dateien":{"Main.go":{"groesse":12,"hash":"` + files["Main.go"].Hash + `"}}}`
	os.Remove(filepath.Join(config.DataDir, snapshotName))
	writeFile(t, filepath.Join(config.DataDir, legacySnapshotName), legacy)
	if err := kernel.cycle(config, true); err != nil {
		t.Fatal(err)
	}
	if reaction := lastOfKind(kernel.Chain(), kindReaction); reaction != nil {
		t.Fatalf("legacy snapshot caused a false reaction: %+v", reaction)
	}
	if _, err := os.Stat(filepath.Join(config.DataDir, legacySnapshotName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("legacy snapshot not replaced")
	}
}

func TestStoreIsAppendOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), databaseName)
	store, err := openStore(sqliteDriver, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	kernel, err := startKernel(store, testClock())
	if err != nil {
		t.Fatal(err)
	}
	defer kernel.Stop()
	kernel.Send(textSignalFor("Fluch", "original"))
	for _, statement := range []string{`UPDATE chain SET value = 9`, `DELETE FROM chain`, `UPDATE texts SET content = 'x'`, `DELETE FROM texts`} {
		if _, err := store.db.Exec(statement); err == nil {
			t.Errorf("%s was allowed", statement)
		}
	}
}

const legacySchema = `CREATE TABLE kette (seq INTEGER PRIMARY KEY, zeit TEXT NOT NULL, art TEXT NOT NULL, quelle TEXT NOT NULL,
	ziel TEXT NOT NULL, wert REAL NOT NULL, einheit TEXT NOT NULL, richtung TEXT NOT NULL,
	versuch TEXT NOT NULL, grund INTEGER NOT NULL, prev TEXT NOT NULL, hash TEXT NOT NULL UNIQUE)`

func TestLegacyChainIsMigrated(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, databaseName)
	first := genesis(time.Date(2026, 12, 7, 17, 46, 8, 0, time.UTC))
	second := buildLink(first, Signal{Kind: kindStart, Source: sourceKernel}, 0, time.Date(2026, 12, 7, 17, 46, 9, 0, time.UTC))
	legacy, err := sql.Open(sqliteDriver, path)
	if err != nil {
		t.Fatal(err)
	}
	legacy.Exec(legacySchema)
	for _, l := range []Link{first, second} {
		legacy.Exec(`INSERT INTO kette VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`, l.Seq, l.Time, l.Kind, l.Source, l.Target, l.Value, l.Unit, l.Direction, l.Attempt, l.Reason, l.Prev, l.Hash)
	}
	legacy.Close()
	store, err := openStore(sqliteDriver, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	chain, _, err := store.Load()
	if err != nil || len(chain) != 2 || verifyChain(chain) != 0 {
		t.Fatalf("migration lost or broke links: %v %d", err, len(chain))
	}
	backups, _ := filepath.Glob(filepath.Join(dir, "lykos-backup-*.db"))
	if len(backups) != 1 {
		t.Fatalf("want one backup, got %v", backups)
	}
}

func TestParseGoalSentence(t *testing.T) {
	cases := []struct {
		sentence string
		want     GoalDraft
	}{
		{"Ich will jeden Tag 10 Liegestütze schaffen", GoalDraft{Name: "Liegestütze", Target: 10, Unit: "Liegestütze", Direction: directionMin, Period: periodDay}},
		{"3 Songs pro Woche schreiben", GoalDraft{Name: "Songs schreiben", Target: 3, Unit: "Songs", Direction: directionMin, Period: periodWeek}},
		{"Höchstens 2 Kaffee am Tag", GoalDraft{Name: "Kaffee", Target: 2, Unit: "Kaffee", Direction: directionMax, Period: periodDay}},
		{"täglich 2,5 Liter Wasser trinken", GoalDraft{Name: "Liter Wasser trinken", Target: 2.5, Unit: "Liter Wasser", Direction: directionMin, Period: periodDay}},
		{"Ich will 5 km laufen", GoalDraft{Name: "km laufen", Target: 5, Unit: "km", Direction: directionMin, Period: periodTotal}},
		{"24 Songs fertig machen", GoalDraft{Name: "Songs", Target: 24, Unit: "Songs", Direction: directionMin, Period: periodTotal}},
	}
	for _, c := range cases {
		got, err := parseGoalSentence(c.sentence)
		if err != nil || got != c.want {
			t.Errorf("%q: got %+v (%v), want %+v", c.sentence, got, err, c.want)
		}
	}
	if _, err := parseGoalSentence("Ich will fitter werden"); !errors.Is(err, errNoNumber) {
		t.Errorf("sentence without number must fail, got %v", err)
	}
}

func localTime(day, hour int) time.Time {
	return time.Date(2026, 12, day, hour, 0, 0, 0, time.Local)
}

func dailyChain(t *testing.T) []Link {
	t.Helper()
	chain := []Link{genesis(localTime(1, 8))}
	add := func(s Signal, at time.Time) {
		chain = append(chain, buildLink(chain[len(chain)-1], s, 0, at))
	}
	add(Signal{Kind: kindGoal, Source: sourceOwner, Target: "Liegestütze", Value: 10, Unit: "Liegestütze", Direction: directionMin, Period: periodDay}, localTime(5, 9))
	for _, day := range []int{5, 6} {
		add(Signal{Kind: kindMeasurement, Source: sourceOwner, Target: "Liegestütze", Value: 10}, localTime(day, 10))
	}
	add(Signal{Kind: kindMeasurement, Source: sourceOwner, Target: "Liegestütze", Value: 4}, localTime(7, 10))
	add(Signal{Kind: kindMeasurement, Source: sourceOwner, Target: "Liegestütze", Value: 3}, localTime(7, 11))
	return chain
}

func TestDailyGoalCountsUpWithStreak(t *testing.T) {
	chain := dailyChain(t)
	morning := evaluate(chain, nil, localTime(7, 12))
	goal := morning.Goals[0]
	if goal.Actual != 7 || goal.State != stateOpen || goal.Streak != 2 || len(goal.Recent) != recentDays || goal.Recent[recentDays-1] != 7 {
		t.Fatalf("daily goal wrong: %+v", goal)
	}
	evening := evaluate(chain, nil, localTime(7, 19))
	if evening.Goals[0].State != stateRisk || len(evening.Alerts) != 1 || evening.Alerts[0].Kind != alertRisk {
		t.Fatalf("evening must warn: %+v %+v", evening.Goals[0], evening.Alerts)
	}
	nextDay := evaluate(chain, nil, localTime(8, 9))
	if nextDay.Goals[0].Actual != 0 || nextDay.Goals[0].Streak != 0 {
		t.Fatalf("new day must start at 0 and the broken streak at 0: %+v", nextDay.Goals[0])
	}
}

func TestReachedEventAndQuietCockpit(t *testing.T) {
	chain := dailyChain(t)
	chain = append(chain, buildLink(chain[len(chain)-1], Signal{Kind: kindMeasurement, Source: sourceOwner, Target: "Liegestütze", Value: 3}, 0, localTime(7, 12)))
	cockpit := evaluate(chain, nil, localTime(7, 20))
	latest := cockpit.Events[0]
	if latest.Kind != eventReached || latest.Total != 10 {
		t.Fatalf("crossing the target must be a reached event: %+v", latest)
	}
	if cockpit.Goals[0].State != stateDone || len(cockpit.Alerts) != 0 {
		t.Fatalf("a done goal must stay quiet: %+v %+v", cockpit.Goals[0], cockpit.Alerts)
	}
}

func TestPeriodKeepsOldHashes(t *testing.T) {
	first := genesis(localTime(1, 8))
	withoutPeriod := buildLink(first, Signal{Kind: kindStart, Source: sourceKernel}, 0, localTime(1, 9))
	legacyFields := strings.Join([]string{"2", withoutPeriod.Time, kindStart, sourceKernel, "", "0", "", "", "", "0", first.Hash}, fieldSeparator)
	if hashOf(withoutPeriod) != hexSHA256(legacyFields) {
		t.Fatal("links without period must hash exactly like before")
	}
}

func TestSelfTestCatchesForgery(t *testing.T) {
	kernel, config := sensorFixture(t)
	if !detectsForgery(kernel.Chain()) {
		t.Fatal("forgery not detected")
	}
	cockpit := evaluate(kernel.Chain(), nil, config.Clock())
	if len(cockpit.System.Goals) != len(systemGoals) || !cockpit.System.Healthy {
		t.Fatalf("system goals: %+v", cockpit.System.Goals)
	}
}

func hexSHA256(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// --- Cockpit boundary (section 0) -------------------------------------------------

func TestCockpitIsTheOnlyRoot(t *testing.T) {
	if err := checkAreas(areas); err != nil {
		t.Fatalf("real area table broken: %v", err)
	}
	broken := map[string][]Area{
		"second root":   {{ID: areaCockpit}, {ID: "x"}},
		"above cockpit": {{ID: "x"}, {ID: areaCockpit, Parent: "x"}},
		"nested":        {{ID: areaCockpit}, {ID: "a", Parent: areaCockpit}, {ID: "b", Parent: "a"}},
		"twice":         {{ID: areaCockpit}, {ID: "a", Parent: areaCockpit}, {ID: "a", Parent: areaCockpit}},
		"no root":       {},
	}
	for name, list := range broken {
		if checkAreas(list) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestEveryRouteBelongsToAnArea(t *testing.T) {
	if err := checkRoutes(routes, areas); err != nil {
		t.Fatal(err)
	}
	if checkRoutes([]route{{pattern: "GET /x", area: "canvas"}}, areas) == nil {
		t.Fatal("route of unknown area accepted")
	}
}

func TestDoor(t *testing.T) {
	kernel, _ := startTestKernel(t)
	server, err := newServer(ports{kernel: kernel, library: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, method, host, guard string
		want                      int
	}{
		{"own GET", http.MethodGet, listenAddress, "", http.StatusOK},
		{"foreign host", http.MethodGet, "evil.example:47110", "", http.StatusForbidden},
		{"POST without guard", http.MethodPost, listenAddress, "", http.StatusForbidden},
		{"POST with guard", http.MethodPost, listenAddress, guardValue, http.StatusOK},
	}
	for _, c := range cases {
		path := "/api/cockpit"
		body := ""
		if c.method == http.MethodPost {
			path, body = "/api/goal/preview", `{"sentence":"Ich will jeden Tag 10 Liegestütze schaffen"}`
		}
		request := httptest.NewRequest(c.method, path, strings.NewReader(body))
		request.Host = c.host
		if c.guard != "" {
			request.Header.Set(guardHeader, c.guard)
		}
		recorder := httptest.NewRecorder()
		server.Handler.ServeHTTP(recorder, request)
		if recorder.Code != c.want {
			t.Errorf("%s: status %d, want %d", c.name, recorder.Code, c.want)
		}
	}
}

// TestScreenMatchesScript catches the break where app.js looks for an element
// that index.html no longer has: then the whole screen stays empty.
func TestScreenMatchesScript(t *testing.T) {
	script, err := webFiles.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	page, err := webFiles.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, match := range regexp.MustCompile(`byId\("([^"]+)"\)`).FindAllStringSubmatch(string(script), -1) {
		if !strings.Contains(string(page), `id="`+match[1]+`"`) {
			t.Errorf("app.js needs #%s, index.html lacks it", match[1])
		}
	}
}

func TestAreasCarryWork(t *testing.T) {
	kernel, _ := startTestKernel(t)
	if _, err := kernel.Send(textSignalFor("Erster", "Zeile eins")); err != nil {
		t.Fatal(err)
	}
	chain, texts := kernel.State()
	cockpit := evaluate(chain, texts, time.Now())
	if len(cockpit.Areas) != len(areas) || cockpit.Areas[0].ID != areaCockpit {
		t.Fatalf("areas: %+v", cockpit.Areas)
	}
	lab := cockpit.Areas[1]
	if lab.ID != areaRap || lab.Work != 1 || lab.Last == "" {
		t.Fatalf("raplab: %+v", lab)
	}
}

// --- Rhymes (section 9) ----------------------------------------------------------

func TestRhymeListsLoad(t *testing.T) {
	lists, err := loadRhymeLists(rhymeFiles)
	if err != nil {
		t.Fatal(err)
	}
	if len(lists) != len(rhymeVowels) || lists[0].Vowel != "a" {
		t.Fatalf("lists: %d", len(lists))
	}
	for _, list := range lists {
		split := len(list.Classes.Noun) + len(list.Classes.Verb) + len(list.Classes.Adj) + len(list.Classes.Other)
		if list.Count == 0 || list.Count != len(list.Words) || split != list.Count {
			t.Errorf("%s: count %d, words %d, classes %d", list.Vowel, list.Count, len(list.Words), split)
		}
	}
	if got := splitClasses([]string{"Nacht", "gehn", "x"}, map[string]string{"Nacht": classNoun, "gehn": classVerb}); len(got.Noun) != 1 || len(got.Verb) != 1 || len(got.Other) != 1 {
		t.Fatalf("split: %+v", got)
	}
}

func TestRhymeRoute(t *testing.T) {
	server := httptest.NewRecorder()
	handleRhymes(ports{})(server, httptest.NewRequest(http.MethodGet, "/api/rhymes", nil))
	if server.Code != http.StatusOK || !strings.Contains(server.Body.String(), `"vowel":"ü"`) {
		t.Fatalf("status %d", server.Code)
	}
}

// --- Library (section 7) ---------------------------------------------------------

func libraryFixture(t *testing.T) ports {
	t.Helper()
	kernel, _ := startTestKernel(t)
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "LYRICS", "zwei-seelen.txt"), "Verdammt nochmal | ich habe zwei Seelen\r\n")
	writeFile(t, filepath.Join(root, "REIMBUCH", "ust.txt"), "Brust / Lust / Frust\n")
	writeFile(t, filepath.Join(root, ".versteckt", "x.txt"), "nicht zeigen")
	return ports{kernel: kernel, library: root}
}

func TestLibraryTree(t *testing.T) {
	p := libraryFixture(t)
	tree, err := readTree(p.library)
	if err != nil {
		t.Fatal(err)
	}
	if len(tree.Children) != 2 || tree.Children[0].Name != "LYRICS" || tree.Children[0].Type != nodeDir {
		t.Fatalf("tree: %+v", tree)
	}
	if file := tree.Children[0].Children[0]; file.Path != "LYRICS/zwei-seelen.txt" || file.Type != nodeFile {
		t.Fatalf("file node: %+v", file)
	}
}

func TestLibraryStaysInside(t *testing.T) {
	p := libraryFixture(t)
	for _, rel := range []string{"../geheim.txt", "LYRICS/../../x", "C:/Windows/win.ini", "/etc/passwd"} {
		if _, err := fileView(p, rel); !errors.Is(err, errOutside) {
			t.Errorf("%q: got %v, want errOutside", rel, err)
		}
		if err := createEntry(p.library, createRequest{Path: rel}); !errors.Is(err, errOutside) {
			t.Errorf("create %q: got %v", rel, err)
		}
	}
}

func TestLibrarySaveKeepsVersions(t *testing.T) {
	p := libraryFixture(t)
	rel := "LYRICS/zwei-seelen.txt"
	view, err := fileView(p, rel)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := saveFile(p, saveRequest{Path: rel, Content: "Verdammt nochmal | ich habe zwei Seelen\ntief in meiner Brust\n", BaseHash: view.Hash})
	if err != nil {
		t.Fatal(err)
	}
	disk, _ := os.ReadFile(filepath.Join(p.library, "LYRICS", "zwei-seelen.txt"))
	if string(disk) != "Verdammt nochmal | ich habe zwei Seelen\r\ntief in meiner Brust\r\n" {
		t.Fatalf("disk content or line endings wrong: %q", disk)
	}
	if len(saved.Versions) != 1 || saved.Versions[0].Content != string(disk) || saved.Versions[0].Lines != 2 {
		t.Fatalf("versions: %+v", saved.Versions)
	}
	if _, err := saveFile(p, saveRequest{Path: rel, Content: "tief in meiner Brust", BaseHash: view.Hash}); !errors.Is(err, errConflict) {
		t.Fatalf("stale hash must conflict, got %v", err)
	}
	if _, err := saveFile(p, saveRequest{Path: rel, Content: string(disk), BaseHash: saved.Hash}); !errors.Is(err, errUnchanged) {
		t.Fatalf("same content must be unchanged, got %v", err)
	}
	if verifyChain(p.kernel.Chain()) != 0 {
		t.Fatal("chain broken after save")
	}
}

func TestLibraryCreateNeverOverwrites(t *testing.T) {
	p := libraryFixture(t)
	if err := createEntry(p.library, createRequest{Path: "LYRICS/zwei-seelen.txt"}); !errors.Is(err, errExists) {
		t.Fatalf("existing file: got %v", err)
	}
	if err := createEntry(p.library, createRequest{Path: "LYRICS/Neu", Folder: true}); err != nil {
		t.Fatal(err)
	}
	if err := createEntry(p.library, createRequest{Path: "LYRICS/Neu/track.txt"}); err != nil {
		t.Fatal(err)
	}
	if view, err := fileView(p, "LYRICS/Neu/track.txt"); err != nil || view.Content != "" {
		t.Fatalf("new file: %+v %v", view, err)
	}
}

func TestLibraryRefusesBinary(t *testing.T) {
	p := libraryFixture(t)
	if err := os.WriteFile(filepath.Join(p.library, "beat.wav"), []byte{'R', 'I', 'F', 'F', 0, 1}, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := fileView(p, "beat.wav"); !errors.Is(err, errNotText) {
		t.Fatalf("binary: got %v", err)
	}
}
