# Execute the LYKOS-PRO5 Windows handoff

## Accept only the authorized boundary

Act as a local CLI implementer, not an autonomous maintainer. Read `LIESMICH.txt`, `Anleitung.md`, `produktionsplan.md`, `API.md`, `Main.go`, `go.mod`, `wails.json`, `frontend/stations.json` and both `scripts/*.ps1` before execution. Apply latest user instructions over conflicting attachment passages: keep exactly ONE complete **Messen über Zeit** cockpit and twelve simple `PLATZHALTER` rows; create no other station UI. Use the attached `bauauftrag.md` and latest user text; invent no contents for the unsupplied separate vision/`pasted_content.txt` attachment.

Preserve `C:\Users\RPC\Documents\GitHub\LYKOS-OS` as an EXISTING repository. Build from a fresh source extraction OUTSIDE that repository and stage outside it. Perform no blind extraction/mirror, source overwrite, reset, clean, deletion, broad `git add`, automatic commit or push. Preserve all uncommitted work and existing shortcuts. Require approved destination-by-destination diffs before later integration; absence of a question is not overwrite consent.

Keep `LYKOS-PRO5.exe`, `%APPDATA%\LYKOS-PRO5`, optional `LYKOS-PRO5.lnk`. Permit `HAWKING` as internal event-source text only; migrate no former application's data automatically. Keep native Windows 11 amd64, pinned Go toolchain `go1.24.13`, Wails `v2.12.0`, SQLite `v1.36.3`. Require no Node, frontend build, LLM, cloud inference, Edge browser or GPU-vendor dependency.

Record Windows execution **NOT TESTED HERE — MANDATORY LOCAL GATE** until locally observed. Read external `TESTBERICHT.txt` for actual Linux/race/cross-compilation/GUI evidence; do not reuse old-scope results or invent counts, coverage, exit codes or window behavior. Treat Linux race and Windows cross-compilation as distinct from native Windows execution.

## Inspect package and prerequisites

Use native 64-bit PowerShell on Windows 11 x64; verify `go` is installed. Respect the user's existing Go 1.27 installation; do not replace it. Set process `GOTOOLCHAIN=go1.24.13` BEFORE any Wails installation, tests or build; allow Go's pinned toolchain selection rather than silently upgrading project dependencies. Permit initial toolchain/module/CLI downloads only as explicit build-time prerequisites; distinguish them from offline product runtime.

Use the already installed separate WebView2 Runtime; require no Microsoft Edge browser. Let `build-windows.ps1` inspect its explicit Runtime registry locations. If detection fails, stop and report the actual detection issue; install nothing automatically and do not assume Edge absence means Runtime absence. If Runtime truly is missing, require separately authorized acquisition/installation of Microsoft's official x64 Evergreen Standalone Installer. Bypass no execution policy, security warning, corporate control or administrator restriction.

Inspect the source-only ZIP before extraction. Include source, embedded assets, scripts and documents; exclude binaries, SQLite/DB/WAL/SHM, WebView profiles, head exports, logs, staged tools and build output. Extract to a NEW directory outside the repository; overwrite nothing. Verify integrity against supplied hashes if supplied; do not invent a signature or trusted source. Keep package provenance distinct from the app's local ledger.

Read the script's actual sequence: reject non-Windows/non-amd64 and repository-contained roots; validate required files and WebView2 Runtime; create unique `%LOCALAPPDATA%\LYKOS-Builds\LYKOS-PRO5-<timestamp>-<random>`; copy the package allowlist; copy embedded icon into new stage build resources; save process `GOTOOLCHAIN`, `GOOS`, `GOARCH`, `CGO_ENABLED`, `APPDATA`, `GOBIN`; create new `TestAppData`/`tools`; pin environment; run tests/CLI build; launch and wait; restore saved environment in finally. Treat script preflight and process exit 0 as necessary, not sufficient, for manual GUI acceptance.

## Run the isolated native script

Set `$SourceRoot` to the actual existing newly extracted source folder; the path below is an example location, not permission to create/overwrite a preexisting directory. Inspect scripts first. Use the script rather than reconstructing an unsafe alternate build.

```powershell
$ErrorActionPreference = 'Stop'
$SourceRoot = (Resolve-Path -LiteralPath 'C:\Users\RPC\Downloads\LYKOS-PRO5-Source').Path
Get-Content -LiteralPath (Join-Path $SourceRoot 'scripts\build-windows.ps1')
Get-Content -LiteralPath (Join-Path $SourceRoot 'scripts\create-shortcut.ps1')
$SavedToolchain = [Environment]::GetEnvironmentVariable('GOTOOLCHAIN', 'Process')
try {
    $env:GOTOOLCHAIN = 'go1.24.13'
    & (Join-Path $SourceRoot 'scripts\build-windows.ps1') -SourceRoot $SourceRoot
}
finally {
    [Environment]::SetEnvironmentVariable('GOTOOLCHAIN', $SavedToolchain, 'Process')
}
```

Keep the script's following internal settings/commands exact; do not execute an unisolated duplicate merely to reproduce this excerpt. Set APPDATA BEFORE installation/tests/binding generation/build/first launch because Wails binding generation executes `main()` and can create sessions/database data. Keep GOBIN inside the unique stage rather than modifying the global CLI installation. Retain the named local stage from script output.

```powershell
# Execute inside the NEW stage, after saving environment as the script does.
$env:GOTOOLCHAIN = 'go1.24.13'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
$env:APPDATA = Join-Path $Stage 'TestAppData'
$env:GOBIN = Join-Path $Stage 'tools'
# Let the script create these NEW directories; do not reuse production AppData.
go version
go mod verify
go test -count=1 ./...
go vet ./...
go install github.com/wailsapp/wails/v2/cmd/wails@v2.12.0
$Wails = Join-Path $env:GOBIN 'wails.exe'
& $Wails build -s -platform windows/amd64 -o 'LYKOS-PRO5.exe'
$Exe = Join-Path $Stage 'build\bin\LYKOS-PRO5.exe'
$FirstRun = Start-Process -FilePath $Exe -WorkingDirectory (Split-Path -Parent $Exe) -PassThru -Wait
```

Require every actual command's success and expected EXE existence; retain the script's nonzero-exit checks. Do not pass frontend tooling or dependency upgrades. Preserve the stage `windows-build.log` transcript and test data as evidence; copy neither into the source delivery. Expect binding-generation sessions under TestAppData; do not assume app starts must equal exactly one. Close the first GUI only after recording the checklist below; `Start-Process -Wait` keeps test environment active until closure. Let finally restore all saved variables, not merely clear them.

## Complete the mandatory native window gate

Record each gate as observed PASS/FAIL/NOT RUN with actual command, exit code and manual observation in a separate local continuation of `TESTBERICHT.txt`; preserve the supplied report unchanged. Treat unobserved items as NOT RUN, not PASS. Use only the unique test profile; do not test against normal user evidence or repository source. Require these checks before shortcut creation or production profile launch:

1. Open an actual native Wails/WebView2 desktop window with Edge browser absent. Confirm title/product `LYKOS-PRO5`, dedicated test data path and working bridge; do not substitute a browser tab or mock reply.
2. Confirm exactly ONE complete **Messen über Zeit** cockpit. Confirm twelve non-navigable docking rows with exact PH-01..PH-12 references and `PLATZHALTER`, no secondary views/forms. Confirm initial missing checks UNKNOWN and missing scan/criteria values absent/OPEN, not fabricated zeros or passes.
3. Cycle red → green → blue → purple → red through confirmed Go settings. Confirm geometry/assets remain identical. Close/reopen the SAME isolated profile and verify saved accent, actual accumulated sessions/history and orderly prior CLOSED status. Treat abnormal historic missing ends as UNKNOWN.
4. Process a known text including repeated whitespace/Unicode; verify returned complete normalized text, word/rune counts, classification and digest. Submit `/test` and confirm inert command-text, no shell/model action. Submit empty/oversize/control-character text and observe visible rejection plus actual received/validation ERROR audit/counter changes. Verify no raw body in persisted event messages.
5. Inspect actual I/O/error/start histories and timestamps. Refresh explicitly and observe new audited samples, including repeated equal counts. Confirm no periodic CORE polling, automatic scan or synthetic interpolation. Distinguish real empty minute buckets from absent unmeasured metrics.
6. Run actual limited checks; verify SQLite/event/determinism findings and immutable `checks_result`/`checks_passed` history after restart. Treat findings as limited self-tests, not safety certification.
7. Create a NEW disposable source fixture outside app data and repository, with spaces/Unicode in its path. Authorize only that fixture root in Code jetzt messen. Confirm initial BASELINE and zero cumulative real changes; unchanged rescan adds no fake change. Change/add/delete fixture files manually, rescan, and confirm rooted ADDED/CHANGED/DELETED with raw-byte SHA-256, including CRLF/LF differences. Verify source bytes remain unchanged by the app. Compare a second opted-in fixture root; confirm attribution by absolute root and cumulative totals across roots. Exercise rejected relative/symlink/data-overlap/over-limit inputs only in disposable fixtures; confirm no partial baseline.
8. Use a separate NEW isolated test profile, or perform this gate before steps 6–7: configure a checks/scan criterion BEFORE measuring that metric and confirm null actual/OPEN, never zero/PASS. Restore APPDATA afterward and keep each profile's findings distinct. Configure thresholds/operators at valid boundaries and invalid values; confirm revisions, measured zero handling, correct PASS/FAIL, target/actual/gap history and integer percentage of configured criteria satisfied. Confirm no maturity point without criteria and no intelligence/production-readiness claim. Do not backfill today's target across older history.
9. Filter events by OK/ERROR and exact correlation; confirm newest insertion order, total count versus <=200 displayed rows, and visible rejection of invalid limits/status. Verify equal/backwards timestamp fixtures through tests rather than changing the Windows system clock.
10. Run Kette prüfen; record returned checked prefix/head separately from current head AFTER its audit/samples/refresh. Confirm intact under real test data. Run Kopf als Text exportieren; inspect the returned NEW file under test `exports`, matching captured sequence/hash/format. Repeat; confirm another file and no overwrite. Do not expect the current head to remain equal after later actions.
11. Perform tamper testing only via automated disposable TEST-DB fixtures: drop relevant guard triggers there, update evidence and require first-break detection. Verify production guard UPDATE/DELETE refusal separately. Never remove guards or alter app evidence merely to demonstrate a UI failure. Preserve a broken test DB as a finding; do not rebuild a fake intact history.
12. Test offline operation after build prerequisites are available; confirm local assets/bridge/persistence without CORE external calls. Separate WebView2 runtime-owned connections from inactive PH-07/PH-08 adapters. Observe minimum window/scroll/keyboard behavior, readable tables and visible errors; record failures rather than declaring UI acceptance from source inspection.

Keep bounds honest: 1000 points per each of 33 named public series, last 200 diffs, 200 events, 50 sessions; keep full SQLite/ledger history indefinitely. Expect chart <=120 points, table <=12 recent chart points, and session table <=8 rows as separate UI limits. Treat absence from a view as no deletion. Exercise persisted over-window fixtures in tests, not by manually forging production counters.

For a second isolated GUI launch, use the SAME stage TestAppData and restore APPDATA afterward. Set stage path to the actual printed stage; never infer a newer build by deleting older stages.

```powershell
$Stage = (Resolve-Path -LiteralPath '<actual unique stage path>').Path
$Exe = Join-Path $Stage 'build\bin\LYKOS-PRO5.exe'
$SavedAppData = [Environment]::GetEnvironmentVariable('APPDATA', 'Process')
try {
    $env:APPDATA = Join-Path $Stage 'TestAppData'
    $Run = Start-Process -FilePath $Exe -WorkingDirectory (Split-Path -Parent $Exe) -PassThru -Wait
    if ($Run.ExitCode -ne 0) { throw "Native test launch failed: $($Run.ExitCode)" }
}
finally {
    [Environment]::SetEnvironmentVariable('APPDATA', $SavedAppData, 'Process')
}
```

Use ordinary native tests as required evidence. Run optional `go test -race` only when a compatible Windows C compiler and CGO are explicitly available; save/restore environment, record actual configuration, install no compiler silently. Do not contaminate native testing with inherited Linux cross-target variables or claim race execution with the script's CGO=0.

## Disclose evidence limits before release

Keep events/measurements/ledger append-only with SQLite UPDATE/DELETE ABORT guards and transactional private CORE inserts. Reconstruct checks from immutable evidence; classify mutable settings/session lifecycle/checks materializations outside chain proof. Keep schema 2 refusal for unsupported nonzero versions; reset/migrate nothing silently.

Reproduce `SHA256(prev_hash_ASCII_64_lowerhex || canonical_entry_UTF8)` with genesis 64 zeroes and project `LYKOS-CJSON-1` typed fixed-order integer JSON, no whitespace/trailing newline, `SetEscapeHTML(false)` and normal Go Unicode/string escaping. Claim no RFC 8785/JCS. Verify all rows, not only UI windows. Explain full rewrite/truncation risk from database-owner control. Treat an intact local chain/head export as no truth, authenticity, completeness or trusted-timestamp proof.

Retain exported prefix text independently outside the database only through explicit approved copying/anchoring. Require an externally protected prior anchor, for example separately protected Git history, before claiming detection relative to that prior prefix. Perform no automatic Git/signing/time service; keep Ed25519 PH-12 placeholder. Treat export preparation commit versus file write failure honestly; preserve findings without overwriting files.

## Create the shortcut only after manual acceptance

Run the separate shortcut script only after native tests/checklist acceptance, using the reported tested EXE location. Keep that stable stage/EXE location intact; a shortcut does not copy/install the executable. Never replace an existing `LYKOS-PRO5.lnk`. Do not create a shortcut during build or use its existence as acceptance evidence.

```powershell
# Use the accepted actual stage; leave normal APPDATA restored.
& (Join-Path $Stage 'scripts\create-shortcut.ps1') -ExePath $Exe
```

Inspect behavior: resolve actual leaf EXE named `LYKOS-PRO5.exe`; create a uniquely named temporary `.lnk` on Desktop; set target/working directory/icon; save and verify nonempty; publish via same-folder two-argument `[IO.File]::Move` that refuses an existing destination atomically. Permit finally cleanup only of this invocation's temporary link; delete/overwrite no existing shortcut. Record actual final Desktop path. First later production shortcut launch uses normal `%APPDATA%\LYKOS-PRO5`, distinct from all TestAppData records; create no synthetic migration.

## Integrate only approved diffs; retain future boundaries

Inventory the existing repository read-only, e.g. `git -C 'C:\Users\RPC\Documents\GitHub\LYKOS-OS' status --short` and file/diff inspection; do not assume it is clean or matches this package. Propose an allowlist of exact new/changed destination files, collisions, old/new hashes and unified diffs. Stop for authorization before changing any existing file. Include no test database, profile, export, tools, transcript or build output. Preserve user edits. Treat commit/push as separate authorization, never part of this handoff's default execution.

Keep future parity/order: PH-01 Textueller Diff-Editor; PH-02 Rap-Lab / Reimarchiv; PH-03 Fragmente / Bausteine; PH-04 Grimoire / Befehlsarchiv; PH-05 Automationen; PH-06 Produkte / Ressourcen; PH-07 Socket-Anbindungen; PH-08 Externe APIs / Proxys; PH-09 Kernel / Modulverkettung; PH-10 Watcher / Langzeitanalyse; PH-11 Selbstverbesserung / Updates; PH-12 Ed25519-Signaturen. Keep every row PLANNED/PLATZHALTER with no own UI; read `produktionsplan.md` before separately approved work. Distinguish live manual SHA/history/targets from future text editor/watchers/resource planner.

Return actual source/stage/EXE/test-profile/transcript/report/optional-shortcut paths, commands, exit codes, observed manual outcomes and unresolved findings. State whether normal AppData/repository remained untouched. State any remaining Windows gate as NOT RUN/FAILED; fabricate no completion.
