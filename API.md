# Bind the LYKOS-PRO5 local API

## Apply the transport and confirmation contract

Call only the native Wails facade `window.go.main.App`. Treat calls as JavaScript promises backed by the Go signatures below; treat non-nil Go errors as rejected promises. Expose no HTTP/REST service, socket, raw SQL, shell, generic filesystem writer or LLM. Keep the private `core` inaccessible. Treat standalone HTML without bindings as disconnected; inject no demo replies.

Use exactly ten exported methods. Retain `OpenStation` solely for legacy cockpit compatibility; do not use it to activate placeholder rows. Commit domain state only after a successful promise. Treat technical-error DTOs as unconfirmed; display no populated partial result as success. Distinguish committed validation-rejection audits from technical rollback. Render public text via text nodes. Read latest explicit user text plus attached `bauauftrag.md`; invent no contents for the separate unsupplied vision attachment.

| Go signature | JavaScript arguments | Success |
|---|---|---|
| `Snapshot() (Snapshot, error)` | none | Return consistent audited snapshot. |
| `OpenStation(id string) (Snapshot, error)` | string `"cockpit"` only | Return confirmed cockpit preference. |
| `SetTheme(theme string) (Snapshot, error)` | `"red"`, `"green"`, `"blue"`, `"purple"` | Return persisted accent and snapshot. |
| `SubmitSignal(input SignalInput) (SignalReply, error)` | `{text: string}` | Return deterministic result and snapshot. |
| `FindEvents(query EventQuery) (EventPage, error)` | `{status, correlation_id, limit}` | Return bounded event page and full matching count. |
| `RunChecks() (Snapshot, error)` | none | Return last actually executed limited checks. |
| `MeasureCode(input CodeInput) (Snapshot, error)` | `{root: absoluteLocalDirectory}` | Return accepted manual baseline/diffs and history. |
| `SetTarget(input TargetInput) (Snapshot, error)` | `{metric, target, operator}` | Return appended criterion revision and evaluated actual. |
| `VerifyChain() (ChainReport, error)` | none | Return checked-prefix consistency report. |
| `ExportHead() (HeadExport, error)` | none | Return NEW text-file path and captured prefix sequence/hash. |

Apply local timestamps as UTC RFC3339Nano strings, IDs as production 32-character lowercase crypto-random hexadecimal strings, digests as lowercase SHA-256 hexadecimal strings. Treat local clock metadata as untrusted time, not a timestamp authority. Keep Go `int`/`int64` fields as integer JSON numbers; require exact safe-integer handling in JavaScript and never silently round an unsafe value. Keep nullable fields explicitly null except fields marked `omitempty`, which disappear when empty/nil. Preserve source struct order shown below; use no extra DTO fields.

## Consume exact DTO shapes

Use this Go source-equivalent schema as the definitive field/key/type/order inventory. Treat comments here as contract explanation, not added payload keys.

```go
type Event struct {
    ID            string `json:"id"`
    Timestamp     string `json:"timestamp"`
    SessionID     string `json:"session_id"`
    CorrelationID string `json:"correlation_id"`
    Source        string `json:"source"`
    EventType     string `json:"event_type"`
    Status        string `json:"status"`
    DurationMS    *int64 `json:"duration_ms,omitempty"`
    Message       string `json:"message"`
}
type SignalInput struct {
    Text string `json:"text"`
}
type SignalResult struct {
    Normalized     string `json:"normalized"`
    Classification string `json:"classification"`
    WordCount      int    `json:"word_count"`
    CharacterCount int    `json:"character_count"`
    Digest         string `json:"digest"`
}
type SignalReply struct {
    Signal   SignalResult `json:"signal"`
    Snapshot Snapshot     `json:"snapshot"`
}
type EventQuery struct {
    Status        string `json:"status"`
    CorrelationID string `json:"correlation_id"`
    Limit         int    `json:"limit"`
}
type EventPage struct {
    Events []Event `json:"events"`
    Total  int64   `json:"total"`
}
type Station struct {
    ID      string   `json:"id"`
    Name    string   `json:"name"`
    Kind    string   `json:"kind"`
    Purpose string   `json:"purpose"`
    Ticket  string   `json:"ticket,omitempty"`
    Columns []string `json:"columns"`
    Fields  []string `json:"fields"`
}
type Session struct {
    SessionID string  `json:"session_id"`
    StartedAt string  `json:"started_at"`
    EndedAt   *string `json:"ended_at"`
    Status    string  `json:"status"`
}
type Metrics struct {
    AppStarts    int64 `json:"app_starts"`
    SignalsOK    int64 `json:"signals_ok"`
    SignalsError int64 `json:"signals_error"`
    EventsTotal  int64 `json:"events_total"`
}
type Check struct {
    ID      string `json:"id"`
    Name    string `json:"name"`
    Status  string `json:"status"`
    Message string `json:"message"`
}
type Boundary struct {
    ID         string `json:"id"`
    Kind       string `json:"kind"`
    Name       string `json:"name"`
    Direction  string `json:"direction"`
    Status     string `json:"status"`
    Protection string `json:"protection"`
    Risk       string `json:"risk"`
    Ticket     string `json:"ticket,omitempty"`
}
type Requirement struct {
    ID     string `json:"id"`
    Name   string `json:"name"`
    Target string `json:"target"`
    Actual string `json:"actual"`
    Status string `json:"status"`
    Ticket string `json:"ticket,omitempty"`
}
type ActivityBucket struct {
    Timestamp string `json:"timestamp"`
    Received  int    `json:"received"`
    Processed int    `json:"processed"`
    Rejected  int    `json:"rejected"`
}
type Snapshot struct {
    AppName       string           `json:"app_name"`
    Anchor        string           `json:"anchor"`
    Owner         string           `json:"owner"`
    Version       string           `json:"version"`
    Theme         string           `json:"theme"`
    ActiveStation string           `json:"active_station"`
    SessionID     string           `json:"session_id"`
    CoreStatus    string           `json:"core_status"`
    StartedAt     string           `json:"started_at"`
    DataPath      string           `json:"data_path"`
    UptimeSeconds int64            `json:"uptime_seconds"`
    Metrics       Metrics          `json:"metrics"`
    Events        []Event          `json:"events"`
    Sessions      []Session        `json:"sessions"`
    Stations      []Station        `json:"stations"`
    Checks        []Check          `json:"checks"`
    Boundaries    []Boundary       `json:"boundaries"`
    Requirements  []Requirement    `json:"requirements"`
    Activity      []ActivityBucket `json:"activity"`
    History       []Measurement    `json:"history"`
    Targets       []Target         `json:"targets"`
    CodeChanges   []CodeChange     `json:"code_changes"`
    ChainHead     ChainHead        `json:"chain_head"`
}
type Measurement struct {
    ID        string `json:"id"`
    Timestamp string `json:"timestamp"`
    SessionID string `json:"session_id"`
    Metric    string `json:"metric"`
    Value     int64  `json:"value"`
    Unit      string `json:"unit"`
    Source    string `json:"source"`
    Detail    string `json:"detail"`
}
type TargetInput struct {
    Metric   string `json:"metric"`
    Target   int64  `json:"target"`
    Operator string `json:"operator"`
}
type Target struct {
    Metric     string  `json:"metric"`
    Target     int64   `json:"target"`
    Operator   string  `json:"operator"`
    Actual     *int64  `json:"actual"`
    Status     string  `json:"status"`
    MeasuredAt *string `json:"measured_at"`
}
type CodeInput struct {
    Root string `json:"root"`
}
type CodeChange struct {
    Root       string `json:"root"`
    Path       string `json:"path"`
    Change     string `json:"change"`
    BeforeHash string `json:"before_hash"`
    AfterHash  string `json:"after_hash"`
    Timestamp  string `json:"timestamp"`
}
type ChainHead struct {
    Sequence int64  `json:"sequence"`
    Hash     string `json:"hash"`
}
type ChainReport struct {
    Intact      bool      `json:"intact"`
    Checked     int64     `json:"checked"`
    FirstBroken *int64    `json:"first_broken"`
    Reason      string    `json:"reason"`
    Head        ChainHead `json:"head"`
}
type HeadExport struct {
    Path     string `json:"path"`
    Sequence int64  `json:"sequence"`
    Hash     string `json:"hash"`
}
```

Preserve exactly eight mandatory Event keys: `id`, `timestamp`, `session_id`, `correlation_id`, `source`, `event_type`, `status`, `message`. Omit `duration_ms` when absent; include integer `duration_ms >= 0` when measured, in its declared position BEFORE `message`. Permit Event status only `OK`/`ERROR`; do not reuse Check `CRITICAL`, Target `PASS`/`FAIL`/`OPEN`, Session `ACTIVE`/`CLOSED`/`UNKNOWN` or boundary labels as event statuses.

## Apply individual method effects

### Inspect `Snapshot`

Append `desktop/ui_snapshot/OK`, sample counters/goals, then return the consistent transaction snapshot. Treat refresh as an evidence-producing action, not a side-effect-free read. Return identity `LYKOS-PRO5`, anchor `LYKOS`, owner `Roman`, version `0.1.0`; return actual database path, snapshot-time uptime and current chain head. Treat `core_status: OK` as an application-reported state, not native-test/security/intelligence certification. Keep `requirements` as the current empty compatibility array.

Derive `metrics.app_starts` from all session rows, `signals_ok` from OK `signal_processed`, `signals_error` from ERROR `signal_validation`, `events_total` from all event rows. Return newest 200 events by private SQLite sequence, newest 50 sessions by session insertion order; classify current session ACTIVE, recorded ended session CLOSED, historical missing end UNKNOWN. Return 60 minute buckets including current UTC minute, derived from persisted received/processed/rejected signal events. Distinguish real zero bucket counts from an unmeasured named metric.

Return history as latest 1000 points **per** named series, merged by measurement insertion sequence ascending: nine base names `app_starts`, `signals_in`, `signals_ok`, `signals_error`, `errors`, `checks_passed`, `files_scanned`, `code_changes`, `maturity`; plus `target.`, `goal_target.`, `goal_gap.` for each eight targetable metrics. Keep this 33-series allowlist distinct from internal evidence metrics. Return latest 200 code-change records in insertion order ascending. Retain all older source rows indefinitely; truncate no database history to meet a return bound. Keep `scan_manifest`, `code_change`, `checks_result` persisted/chained but outside generic `history`.

### Retain `OpenStation`

Accept only literal `cockpit`; update mutable `settings.active_station` and audit `desktop/ui_navigation/OK`, then sample/return. Reject every other string with `ui_navigation/ERROR` plus sampled counters; leave settings unchanged. Treat even manifest-known planned IDs as rejected. Keep no placeholder navigation button or independent view.

### Confirm `SetTheme`

Accept exact case-sensitive `red`, `green`, `blue`, `purple`; persist settings, append `desktop/theme_changed/OK`, sample/return. Reject other values with `theme_changed/ERROR` without preference mutation. Use no authoritative `localStorage`; recolor only after success. Preserve identical layout in all accents.

### Process `SubmitSignal`

Validate original text as UTF-8 and at most 500 Unicode runes; reject controls except LF/CR/tab; reject whitespace-only/empty text. Normalize using `strings.Fields` joined by one ASCII space, classify leading `/` as `command-text`, otherwise `text`; count normalized words/runes; compute SHA-256 of normalized UTF-8. Treat slash-prefixed text as inert data, never a command.

Append correlated `signal-input/signal_received/OK`, then `HAWKING/signal_validation/OK` and `HAWKING/signal_processed/OK` for success. Record nonnegative processing duration only on processed output. Persist classification/counts/digest in the safe message, not original/normalized body. Return normalized text only in the successful reply; treat the digest as linkable/guessable, not anonymization. For invalid input, append received plus `HAWKING/signal_validation/ERROR`, sample/commit, then reject the promise. On technical failure, roll back; claim no confirmed audit persistence. Keep deterministic transformation distinct from non-deterministic time/IDs/duration.

### Query `FindEvents`

Accept status `""`, `"OK"`, `"ERROR"`; exact correlation string of at most 32 bytes; limit 0 as default 200, otherwise integer 1..200. Treat correlation as an exact parameterized SQL filter, not a hex-validation or substring API. Reject invalid query with `desktop/events_queried/ERROR` and counter sampling. For valid query, append `desktop/events_queried/OK`, count matching rows, sample counters, then return newest-sequence-first events. Include the query's own audit row if its filters match. Return `total` before limit; provide no cursor/full-history export endpoint.

### Execute `RunChecks`

Execute only three checks: SQLite `PRAGMA quick_check`; count stored event rows violating required nonempty fields/status/nonnegative-duration rules; compare two identical deterministic fixture evaluations. Return Check IDs `sqlite`, `events`, `determinism`. Before execution return UNKNOWN descriptors, not zero passed measurements. After execution return OK or CRITICAL findings; do not equate completed `checks_completed/OK` action audit with all findings passing.

Append immutable `checks_result` (value = actual OK count, unit `checks`, source `core-self-check`, detail = serialized Check array) and `checks_passed` (same count/unit/source). Update legacy `checks` cache but reconstruct public checks from latest immutable `checks_result`, not cache. Append `desktop/checks_completed/OK`, sample/return. Treat this as limited self-testing, not malware, repository, network or universal intrusion detection; run no chain verification implicitly as a fourth check.

### Observe `MeasureCode`

Accept an explicit absolute local root; canonicalize approved root and compare against prior same-root manifest. Read outside database lock, then atomically append a complete accepted scan/diffs plus `desktop/code_scan_completed/OK` and samples. Persist CodeChange canonical absolute `root`, relative slash-separated `path`, change label, before/after SHA-256 and measurement timestamp. Preserve empty before hash for baseline/added, empty after hash for deleted. Store an empty timestamp inside `code_change.detail`; restore public timestamp from its enclosing immutable Measurement row. Store no source-file contents.

Hash raw bytes without line-ending/Unicode normalization. First same-root observation produces BASELINE records of value 0; unchanged rescan produces no new per-file change records; subsequent ADDED/CHANGED/DELETED contribute value 1 each. Treat rename as delete/add. Record `scan_manifest` detail as ordered `{path,hash,size}` objects with canonical root in source, `files_scanned` as last eligible-file count, `code_changes` as global cumulative non-baseline change count across roots. Keep every manifest/diff forever, not just the display window. Treat source size/hash metadata as evidence of observed bytes, not authorship, coding time or semantic quality.

Enforce 2000 eligible files, 10000 visited entries, 32 MiB total eligible bytes, 2 MiB per file. Allow `go.mod`, `go.sum`, `.go`, `.c`, `.h`, `.html`, `.css`, `.js`, `.json`, `.md`, `.ps1`, `.txt`; reject database/WAL/SHM names. Skip `.git`, `node_modules`, `build`, `dist`, `.idea`, `.vscode`, `data` subdirectories. Reject detected symlinks in root/ancestors/visited entries, special files, private-data overlap in either direction, detected replacement/size/mtime changes and bound violations. On scan failure persist no partial manifest/baseline; audit `desktop/code_scan_rejected/ERROR` plus normal counters, then reject. Disclose non-atomic filesystem snapshots, OS latency and hostile race/reparse-point limits. Run no automatic watcher/source execution/write/network access.

### Configure `SetTarget`

Allow only `app_starts`, `signals_in`, `signals_ok`, `signals_error`, `errors`, `checks_passed`, `files_scanned`, `code_changes`; reject `maturity`, unknown metrics, operators other than `gte`/`lte`, negative thresholds and thresholds above 1000000000000. Append `target.<metric>` value/`threshold`/`application`/operator and `desktop/target_set/OK`, then sample/return. Reject with `desktop/target_rejected/ERROR` without a target revision.

Read latest revision and latest actual by measurement sequence. Return absent actual/time as null, status OPEN; return PASS exactly when actual >= target for gte or <= target for lte, otherwise FAIL. Preserve actual zero as measured. Keep actual base-series history; append `goal_target.<metric>` and `goal_gap.<metric>` only for measured criteria. Use detail string with ordered keys `operator`, `measured_at`, `target`, `actual`; preserve original actual timestamp even if resampling old actual. Compute gap target−actual for gte, actual−target for lte; positive means unmet, negative means reserve. Do not invent a `goal_actual.*` metric: retain actual through base history and exact detail context.

Append maturity only with configured criteria: integer `passing*100/criteria_count`. Include OPEN criteria as not passing. Interpret exclusively as percentage of configured criteria satisfied, NOT intelligence or production readiness. Keep no-target maturity absent. Keep prior criterion revisions/context intact and draw no retroactive target history.

### Verify `VerifyChain`

Read the full chain and source rows in a consistent serialized transaction; do not restrict verification to display windows. Return `intact`, valid entries `checked`, nullable first broken position, safe reason and head captured BEFORE this action's audit/samples. For sequence gaps report the expected position; for source-count mismatch after traversing the ledger report the next expected position. Treat `head` as stored head of the examined state, not necessarily the end of the valid prefix when broken; treat `checked` as validated entries only.

Append `HAWKING/chain_verified/OK` when intact or ERROR when broken, then sample counters/goals. Return a broken report successfully if auditing/commit succeeds; distinguish `intact:false` from a rejected technical failure. Keep captured report separate from later current `snapshot.chain_head`; its own audit and measurements advance the head without changing the report's meaning.

### Export `ExportHead`

Verify full local chain first; reject broken-chain export without writing a file. Append `HAWKING/head_export_prepared/OK`, sample counters/goals, capture resulting head and commit. Create app-owned `exports` directory, reject its symlink leaf, then open a random NEW `LYKOS-PRO5-head-<id>.txt` using `O_WRONLY|O_CREATE|O_EXCL`, requested mode 0600. Write, sync and close; return exact path/sequence/hash only on success. Overwrite nothing. Treat database preparation and external file writing as two phases: later file failure may leave the committed preparation record, and a failed write may leave an incomplete newly created file; neither is successful export.

Write exact line structure below, replacing angle-bracket fields with captured values. Treat `exported_at` as local wall-clock metadata outside the chained head, not trusted time.

```text
LYKOS-PRO5 HEAD ANCHOR v1
canonical_format=LYKOS-CJSON-1
sequence=<captured integer sequence>
hash=<captured lowercase digest>
exported_at=<local UTC RFC3339Nano>
Scope: locally consistent prefix; no signature, trusted timestamp, or truth proof. Anchor this file independently outside this database.
```

Treat later actions/current head advancement as normal. Run no Git command, remote publication, signing or timestamp authority. Keep Ed25519 PH-12 disabled.

## Reproduce the canonical ledger contract

Keep private envelope fields in exact order `sequence`, `kind`, `payload`; permit kinds only `event`/`measurement`. Reconstruct event payload in the Event struct order above, omitting nil duration; reconstruct measurement payload in order `id`, `timestamp`, `session_id`, `metric`, `value`, `unit`, `source`, `detail`. Treat `detail` as an exact stored string, even when it contains JSON; do not parse/reformat it for the ledger digest. Do not add database `record_id`, source-table private sequence or hash columns to the envelope.

Apply project canonicalization **LYKOS-CJSON-1**, not RFC 8785/JCS. Use typed struct field order, UTF-8, integer numeric fields, no insignificant whitespace/newline; use Go `encoding/json.Encoder.SetEscapeHTML(false)` and remove its single trailing newline. Preserve normal Go JSON string escaping, including quote/backslash/control escapes and escaped U+2028/U+2029; leave `<`, `>` and `&` unescaped under this encoder setting. Apply no Unicode normalization or generic arbitrary-map canonicalization.

Compute `lowerhex(SHA256(prev_hash_ASCII_64_lowerhex || canonical_entry_UTF8))`; concatenate without separator and without decoding previous hexadecimal to 32 digest bytes. Use 64 ASCII zero characters for genesis, empty head sequence 0. Include envelope sequence/kind in hashed bytes. Preserve global ledger sequence contiguous across both source kinds, distinct from private event/measurement sequences.

Verify contiguous sequence, previous-hash equality, strict typed envelope decode, envelope/database sequence-kind equality, source-row reconstruction by kind/record ID, exact canonical-byte equality, own hash and event/measurement source-row counts. Keep source insertion and ledger insertion atomic. Install UPDATE/DELETE ABORT guards for events/measurements/ledger; write no application mutation of these rows. Keep mutable settings/session lifecycle/legacy-check caches outside proof coverage; reconstruct UI check truth from immutable evidence.

Demonstrate altered-row detection only in a TEST database after dropping relevant guard triggers; require the first break. Disclose that a database owner can remove guards, rewrite a whole chain or truncate matching source/ledger suffixes. Require independently retained externally protected prior anchor material, e.g. separately protected Git history, to detect such replacement/truncation relative to that prefix. Interpret local verification/export as no proof of truth, authorship, completeness or trusted time.

## Preserve manifest and platform boundaries

Keep sole live `cockpit`; keep these disabled row/ticket pairs: PH-01 `code`/Textueller Diff-Editor; PH-02 `rap`/Rap-Lab / Reimarchiv; PH-03 `blocks`/Fragmente / Bausteine; PH-04 `grimoire`/Grimoire / Befehlsarchiv; PH-05 `automation`/Automationen; PH-06 `goals`/Produkte / Ressourcen; PH-07 `sockets`/Socket-Anbindungen; PH-08 `external_api`/Externe APIs / Proxys; PH-09 `kernel`/Kernel / Modulverkettung; PH-10 `watcher`/Watcher / Langzeitanalyse; PH-11 `self_improvement`/Selbstverbesserung / Updates; PH-12 `signatures`/Ed25519-Signaturen. Keep `columns`/`fields` empty; create no own UI. Read full tickets in `produktionsplan.md` before any approved extension.

Keep schema version 2; refuse any other nonzero version and perform no automatic migration from prior HAWKING identity/data. Keep inherited Windows ACL/same-user/admin, symlink-ancestor/TOCTOU, unsafe-inline CSP and WebView2 runtime risks visible. Treat `TESTBERICHT.txt` as the separate execution record; claim no native Windows tests here. Follow isolated build/first-launch and optional atomic shortcut gates in `CLI-UEBERGABE.md`.
