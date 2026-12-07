# Enforce the LYKOS-PRO5 production contract

## Apply scope precedence

Apply the latest explicit user instructions over conflicting passages in the attached `bauauftrag.md`: deliver exactly ONE complete cockpit, **Messen über Zeit**; retain every other station only as a simple `PLATZHALTER` docking row. Create no secondary station UI, empty form scaffold or hidden routed view. Use the supplied attachment and latest user text; record the referenced separate vision/`pasted_content.txt` attachment as NOT VISIBLE / NOT SUPPLIED. Invent no file or missing vision content; request no replacement attachment as a delivery prerequisite.

Keep identity `LYKOS-PRO5`, executable `LYKOS-PRO5.exe`, shortcut `LYKOS-PRO5.lnk`, Windows data root `%APPDATA%\LYKOS-PRO5`, anchor `LYKOS`, owner `Roman`. Permit `HAWKING` only as the internal CORE event-source label. Treat identity labels as metadata, not authentication. Build Windows 11 amd64; require the separate WebView2 Runtime, not the Microsoft Edge browser. Use Go language directive `1.24.0`, toolchain `go1.24.13`, Wails `v2.12.0`, `modernc.org/sqlite v1.36.3`, embedded HTML/CSS/JavaScript. Require no Node, framework, frontend build, LLM, cloud inference or GPU-vendor dependency.

Keep one retro-dark pixel-wolf layout with static embedded rain texture and restrained CRT treatment. Allow `red`, `green`, `blue`, `purple`; change accent-derived tokens only. Preserve identical geometry, assets and component hierarchy across palettes. Render no fixture statistics, synthetic measurements, automatic sensors or invented test results.

## Separate implemented CORE from future tickets

Operate the cockpit through the ten typed methods in `API.md`: `Snapshot`, legacy cockpit-only `OpenStation`, `SetTheme`, `SubmitSignal`, `FindEvents`, `RunChecks`, `MeasureCode`, `SetTarget`, `VerifyChain`, `ExportHead`. Keep signal processing deterministic; never execute signal text. Display actual SQLite-derived I/O counts, errors, application starts, limited check results, manual raw-byte source-hash comparisons, measurement histories, configured targets, actuals and signed target gaps. Keep persistence across application restarts; do not confuse app usage with coding hours or source quality.

Keep exactly these manifest entries and ticket purposes. Treat `kind: planned` as a disabled row, never an enabled module or separate UI. Keep `columns` and `fields` empty for all current rows.

| ID | Exact docking name | Ticket | Boundary |
|---|---|---|---|
| `cockpit` | Messen über Zeit | — | Keep the sole live UI. |
| `code` | Textueller Diff-Editor | PH-01 | Reserve text-diff editing; keep existing SHA inventory/diffs live inside the cockpit. |
| `rap` | Rap-Lab / Reimarchiv | PH-02 | Reserve owned/authorized rhyme archives. |
| `blocks` | Fragmente / Bausteine | PH-03 | Reserve deterministic owned-fragment composition. |
| `grimoire` | Grimoire / Befehlsarchiv | PH-04 | Reserve inert command/version/tag/context records. |
| `automation` | Automationen | PH-05 | Reserve approved dry-run workflows. |
| `goals` | Produkte / Ressourcen | PH-06 | Reserve product/budget/resource planning; keep current numeric targets in the cockpit. |
| `sockets` | Socket-Anbindungen | PH-07 | Keep socket adapters inactive. |
| `external_api` | Externe APIs / Proxys | PH-08 | Keep remote adapters and proxies inactive. |
| `kernel` | Kernel / Modulverkettung | PH-09 | Reserve application-level deterministic composition. |
| `watcher` | Watcher / Langzeitanalyse | PH-10 | Reserve automatic observation; keep manual longitudinal measurement live. |
| `self_improvement` | Selbstverbesserung / Updates | PH-11 | Reserve human-approved proposals, not autonomous mutation. |
| `signatures` | Ed25519-Signaturen | PH-12 | Reserve signing/key-custody design only. |

## Preserve actual measurement semantics

Derive `app_starts` from session rows; derive `signals_in` from `signal_received`, `signals_ok` from successful `signal_processed`, `signals_error` from ERROR `signal_validation`, and `errors` from every ERROR event. Sample counters through explicit CORE action transactions; retain repeated equal samples as real observations, not continuous monitoring. Keep current snapshot counters distinct from previously sampled history. Record `checks_passed` only after an actual `RunChecks`; keep pre-run checks `UNKNOWN` and unmeasured metrics absent.

Allow target metrics only `app_starts`, `signals_in`, `signals_ok`, `signals_error`, `errors`, `checks_passed`, `files_scanned`, `code_changes`. Allow operators `gte`/`lte` and integer thresholds `0..1000000000000`. Append target revisions; evaluate each latest revision against the latest actual measurement. Preserve missing actual/time as null and status `OPEN`, never zero or `PASS`. Preserve observed zero as a measured value. Record historical target/actual context and target gaps without rewriting earlier criteria. Calculate gap as `target − actual` for `gte`, `actual − target` for `lte`; interpret positive as shortfall/violation, zero as boundary, negative as surplus/reserve.

Interpret `maturity` solely as integer `floor(100 × passing configured criteria / all configured criteria)`. Include OPEN criteria in the denominator with no passing credit. Produce no maturity point without configured criteria. Claim neither intelligence, general software quality, repository completeness nor production readiness. Treat stale actuals as last observed values with their timestamps; invent no observations between explicit actions.

Retain all persisted events, measurements, scan manifests, diffs and ledger entries indefinitely; implement no history-pruning policy. Bound only returned views: latest **1000 points per named public metric**, latest **200 code-change records**, latest **200 events**, latest **50 sessions**. Keep the source history larger than those windows. Keep the 60-minute signal activity aggregation distinct from long-term persisted measurement history. Keep frontend plotting/subtables smaller where documented; never imply that an omitted plotted point was deleted.

## Bound manual code observation

Require explicit `MeasureCode({root})` consent for an absolute local directory; implement no watcher, timer, background scan, network request, source execution or source write. Hash raw file bytes using SHA-256; perform no CRLF/LF normalization, decoding or text canonicalization. Store canonical absolute root attribution, relative paths, byte sizes, hashes and metadata, not file contents. Compare each complete inventory with the previous inventory for the same canonical root. Record the first inventory as `BASELINE` with zero change contribution; do not claim that initial discovery proves editing. Record subsequent `ADDED`, `CHANGED`, `DELETED`; classify rename as deletion plus addition. Accumulate `code_changes` globally across opted-in roots from real non-baseline change records; do not reset it to the last scan's count. Report `files_scanned` as the last completed scan's eligible-file count, not all files on the machine.

Enforce maximum 2000 eligible files, 10000 visited entries, 32 MiB aggregate eligible bytes and 2 MiB per file. Allow `go.mod`, `go.sum`, `.go`, `.c`, `.h`, `.html`, `.css`, `.js`, `.json`, `.md`, `.ps1`, `.txt`; reject database/WAL/SHM names. Skip `.git`, `node_modules`, `build`, `dist`, `.idea`, `.vscode`, `data` subdirectories. Reject root/ancestor/visited symlinks, special files, private-app-data overlap in either direction and detected file/root replacement or size/mtime changes. Abort a failed scan without a partial manifest or baseline; permit an audited rejection. Disclose bounded filesystem traversal latency, non-atomic snapshots, ordinary race detection limits and unresolved hostile namespace/reparse-point attacks. Claim no security-scanner guarantee.

## Preserve immutable evidence and disclose proof limits

Keep events, measurements and ledger append-only. Insert source row plus corresponding ledger entry atomically through private CORE code. Install SQLite BEFORE UPDATE/DELETE triggers that raise ABORT on all three tables. Preserve the legacy mutable `checks` cache only as a compatibility materialization; reconstruct UI checks from the latest immutable `checks_result` measurement. Permit mutable settings/preferences and session lifecycle materializations; explicitly exclude them from the hash-chain proof. Do not present a session-table-derived counter as independently authenticated session evidence.

Apply `LYKOS-CJSON-1`, not RFC 8785/JCS: encode typed structs with fixed field order, UTF-8, integer numeric fields, no insignificant whitespace or trailing newline, Go `encoding/json` with `SetEscapeHTML(false)` and normal Go JSON string escaping, including escaped U+2028/U+2029. Canonicalize envelope fields `sequence`, `kind`, `payload`; allow kinds only `event` and `measurement`. Preserve exact payload order from `API.md`. Hash `SHA256(prev_hash_ASCII_64_lowerhex || canonical_entry_UTF8)` without a separator or binary decoding of the previous digest. Use 64 ASCII zeroes as genesis.

Verify contiguous ledger sequence, parent digest, typed source-payload reconstruction, exact canonical bytes, own digest and event/measurement source counts. Return the first detected broken position and the valid checked prefix. Treat `VerifyChain`'s head as captured BEFORE its own `chain_verified` audit event and counter/goal samples; later actions advance the current head. Verify before export, append `head_export_prepared` and counter/goal samples, capture and commit that prefix's sequence/hash, then create a NEW `O_EXCL` text file under `%APPDATA%\LYKOS-PRO5\exports`; never overwrite. Treat subsequent snapshots/actions as legitimate head advancement. Disclose the database/file two-phase boundary: file failure may follow a committed preparation event; report no successful file export without a successful write/sync/close.

Treat local integrity as consistency only. Demonstrate tampering only in an isolated test database: drop relevant guard triggers, alter records and require first-break detection. Never weaken production guards for a demonstration. Disclose that a database owner can drop triggers, rewrite the entire chain or truncate matching ledger/source suffixes. Require an independently retained, externally protected anchor, for example separately protected Git history, to detect replacement/truncation relative to a known prior prefix. Perform no automatic Git, signing, trusted timestamping or publication. Treat a head export as neither a truth proof, authenticity proof nor trusted-time proof. Keep Ed25519 solely PH-12.

## Construct chronologically

Complete S1 CORE/SQLite/immutable evidence/contracts/tests → S2 single cockpit and simple docking rows → S3 matching PH contracts → S4 real measurement bindings → S5 isolated native build/manual gate/handoff. Treat source implementation and test execution as separate facts. Read `TESTBERICHT.txt` for actual external test evidence; mark native Windows execution **NOT TESTED HERE — MANDATORY LOCAL GATE** until observed locally.

Keep runtime Go construction chain `Main.go` only, `package main`. Classify `Main_test.go` as verification, not runtime extraction. Before adding a `.go` file, identify lifecycle, dependency direction, control-state ownership and injected effects. Retain desktop lifecycle, identity, bridge registration and shutdown coordination in main. Extract a cohesive private capability to `internal/` only after demonstrating independent ownership, bounded dependencies and tests. Record predecessor, reason, owner, inputs, outputs and verification; never split by arbitrary line count.

Execute future ticket order **PH-01 → PH-02 → PH-03 → PH-04 → PH-05 → PH-06 → PH-07 → PH-08 → PH-09 → PH-10 → PH-11 → PH-12**. Require separate approval and acceptance before changing any row status. Do not infer authorization from predecessor completion.

## PH-01 — Textueller Diff-Editor

**Task:** Compare text under separately approved editing boundaries; distinguish this future editor from implemented read-only SHA baseline/diffs.

**Input:** Accept an approved absolute root, explicit file selections and baseline/version references; treat source as untrusted bytes; specify text encodings and line-ending display policy without changing raw-byte hashes.

**State:** Read approved source/baseline records; append comparison metadata. Permit no source write until a separate exact-diff approval defines destination, backup and conflict policy.

**Effect:** Return bounded text hunks and provenance; perform no implicit source edit, deletion or Git operation.

**Dependencies:** Require accepted current CORE/manual scanner, path policy and PH-01-specific ownership/API review; require no new station UI in this scope.

**Acceptance:** Compare unchanged/added/changed/deleted fixtures, CRLF/LF and Unicode paths; preserve fixture and `.git` hashes during read-only operation; reject symlink/traversal/oversize inputs; prove write denial without consent.

**Status / predecessor:** Keep `PLANNED · PLATZHALTER`; execute first after S1–S5 acceptance.

## PH-02 — Rap-Lab / Reimarchiv

**Task:** Archive owned rhymes separately from authorized reference material.

**Input:** Accept manual UTF-8 entries and explicitly authorized local imports with source, owner and rights metadata; ingest no unapproved web corpus.

**State:** Read approved inputs; append versions/provenance and indexes in app-owned storage; retain originals.

**Effect:** Return searchable entries, duplicates and explicit relations; publish nothing and log no lyric body by default.

**Dependencies:** Require PH-01 acceptance, validation, rights policy and private archive ownership.

**Acceptance:** Round-trip Unicode/reopen; preserve owned/reference separation and all duplicate versions; reject malformed/unknown-rights imports atomically; prove no network effects.

**Status / predecessor:** Keep `PLANNED · PLATZHALTER`; require PH-01; precede PH-03.

## PH-03 — Fragmente / Bausteine

**Task:** Combine owned fragments using explicit deterministic rules.

**Input:** Accept selected owned source versions, split boundaries, rhyme anchors, tags and rule configuration; allow a seed only if explicitly specified.

**State:** Read owned originals; append confirmed fragment provenance/saved combinations; keep pure generation free of clocks, database effects and hidden mutation.

**Effect:** Return bounded ordered combinations and rule/source traces; execute no text and claim no intelligence or semantic-quality proof.

**Dependencies:** Require PH-02 acceptance, ownership validation and pure transformation contracts.

**Acceptance:** Reproduce exact output for identical inputs/rules/seed; preserve provenance; reject unknown IDs/incompatible rules; enforce length/count bounds; prove original records remain unchanged.

**Status / predecessor:** Keep `PLANNED · PLATZHALTER`; require PH-02; precede PH-04.

## PH-04 — Grimoire / Befehlsarchiv

**Task:** Relate inert versioned command text through tags and explicit context edges.

**Input:** Accept UTF-8 command text, title/version, tags and typed parent/context/source references; define fractal organization as bounded recursive relations, not intelligence.

**State:** Read selected local versions; append immutable revisions and validated edges; preserve prior versions.

**Effect:** Return bounded traversals and provenance; invoke no model, shell, automation or remote service.

**Dependencies:** Require PH-03 acceptance and explicit version/graph ownership.

**Acceptance:** Round-trip multiline Unicode; preserve revisions; reject dangling/invalid relations; bound cycles/depth; prove renderer cannot execute archived text.

**Status / predecessor:** Keep `PLANNED · PLATZHALTER`; require PH-03; precede PH-05.

## PH-05 — Automationen

**Task:** Preview opt-in workflows before separately authorized execution.

**Input:** Accept typed workflow steps, path/action allowlists, consent, cancellation and explicit dry-run mode; default triggers disabled.

**State:** Read approved inputs; append definitions/previews/audits. Authorize effect-state writes only through a separately reviewed executor.

**Effect:** Return proposed operations, permissions and partial/cancelled outcomes; require action-specific consent for deletion, publication, commit and push. Add no unattended scheduling to this MVP.

**Dependencies:** Require PH-04 acceptance, read-only inventories, injected effects and cancellation/rollback policy.

**Acceptance:** Prove dry-run changes no source; deny out-of-scope paths/injection; deny deletion/push without approval; cancel between steps; report partial effects honestly; redact secrets; preserve disabled defaults.

**Status / predecessor:** Keep `PLANNED · PLATZHALTER`; require PH-04; precede PH-06.

## PH-06 — Produkte / Ressourcen

**Task:** Track products, budgets and resources against evidence-backed acceptance criteria.

**Input:** Accept product/resource plans, typed quantities/units, source references and explicitly recorded observations; distinguish this broader planning feature from live numeric `SetTarget`.

**State:** Read approved records; append plan/commitment/observation versions; mutate no financial account.

**Effect:** Return traceable SOLL–IST differences; keep missing actuals OPEN/UNKNOWN and planned budgets distinct from spent amounts; make no income forecast or transaction by inference.

**Dependencies:** Require PH-05 acceptance, quantity validation and evidence provenance.

**Acceptance:** Preserve units/currencies and revisions; reject incompatible arithmetic; calculate fixture gaps exactly; retain missing actuals; verify reopen persistence and absence of purchases/publication.

**Status / predecessor:** Keep `PLANNED · PLATZHALTER`; require PH-05; precede PH-07.

## PH-07 — Socket-Anbindungen

**Task:** Specify a future socket boundary without activating a listener.

**Input:** Accept a separately approved transport/address/authentication/schema/rate/size/consent threat model; accept no socket input now.

**State:** Read design proposals only; keep adapter/runtime activation absent.

**Effect:** Return a disabled protocol proposal; open no application socket/listener/background connection.

**Dependencies:** Require PH-06 acceptance and dedicated protocol/security approval; distinguish WebView2 runtime-owned traffic from CORE capabilities.

**Acceptance:** Confirm no current adapter activation; define malformed/authentication/limit tests; require native Windows bind/denial tests before enabling any future adapter.

**Status / predecessor:** Keep `PLANNED · PLATZHALTER`; require PH-06; precede PH-08.

## PH-08 — Externe APIs / Proxys

**Task:** Specify remote-service/secret boundaries without enabling requests or a proxy.

**Input:** Accept approved endpoint/origin/redirect allowlists, schemas, timeout/size limits, secret handling, offline behavior and consent.

**State:** Read proposals; store design metadata only; keep secrets out of source, ordinary logs and archive records.

**Effect:** Return a disabled adapter design; send no external request and expose no HTTP proxy/listener. Do not mistake Wails internal asset interception for a network API.

**Dependencies:** Require PH-07 acceptance, credential custody and separate network approval.

**Acceptance:** Verify disconnected CORE operation; define endpoint/redirect denial, redaction, timeout and size tests; require Windows evidence before activation.

**Status / predecessor:** Keep `PLANNED · PLATZHALTER`; require PH-07; precede PH-09.

## PH-09 — Kernel / Modulverkettung

**Task:** Chain approved deterministic application modules through explicit contracts.

**Input:** Accept typed contracts, dependency DAG, immutable inputs, module versions and bounded execution budgets; review supplied Go/C monoliths block by block as untrusted proposals.

**State:** Assign one mutable-state owner per capability; inject effects; retain lifecycle/bridge control in main until a justified private extraction.

**Effect:** Return correlated intermediate/results and deterministic failure/cancellation traces; enable no model, shell, network or autonomous source mutation. Treat kernel as an architectural ambition, not a Windows replacement or intelligence claim.

**Dependencies:** Require PH-08 acceptance, pure units, permission executor and cycle/budget policy.

**Acceptance:** Reproduce fixture DAG output; reject missing dependencies/cycles; bound steps/time/output; propagate failure; prove denied modules have no effects; document extraction ownership before adding runtime files.

**Status / predecessor:** Keep `PLANNED · PLATZHALTER`; require PH-08; precede PH-10.

## PH-10 — Watcher / Langzeitanalyse

**Task:** Specify automatic observation and deeper analysis without reclassifying current manual history as unimplemented.

**Input:** Accept a separately approved path allowlist, observation policy, explicit opt-in, evidence schema and metric definitions; require an appropriate persistent execution design before unattended work.

**State:** Read approved repository/evidence only; append observations/provenance; edit no source or Git state; invent no missed samples.

**Effect:** Return coverage-bounded histories and SOLL–IST analysis; retain missing observations as OPEN/UNKNOWN; derive no coding time or intelligence from starts/signals. Keep watchers inactive now.

**Dependencies:** Require PH-09 acceptance, existing manual inventories and separate observation/permission review.

**Acceptance:** Distinguish manual and automatic samples; prove denied paths unread; test rename/atomic writes/Unicode/Windows lifecycle; verify no source mutation, no synthetic backfill and complete persisted history.

**Status / predecessor:** Keep `PLANNED · PLATZHALTER`; require PH-09; precede PH-11.

## PH-11 — Selbstverbesserung / Updates

**Task:** Propose human-reviewable changes without self-modification.

**Input:** Accept approved observation evidence, versioned inert commands, traces and measurable improvement criteria; treat failures as evidence, not automatic training or permission.

**State:** Read selected evidence; append rationale, bounded proposed diff, tests and approval state; write no product source/dependency/Git policy autonomously.

**Effect:** Return a proposal; require approval, isolated staging, exact-diff acceptance and native regression before separate integration. Commit/push/delete nothing automatically.

**Dependencies:** Require PH-10 acceptance, provenance, permissions and bounded composition; keep secondary triggers inactive.

**Acceptance:** Generate fixture proposals without source changes; retain rejected/failed proposals; reject recursive/unbounded loops; prove consent gates and unchanged source/Git hashes; require observed Windows regression results.

**Status / predecessor:** Keep `PLANNED · PLATZHALTER`; require PH-10; precede PH-12.

## PH-12 — Ed25519-Signaturen

**Task:** Specify a future authenticity boundary; implement no signing.

**Input:** Accept a separately approved exact signing payload, key-custody/revocation/verification threat model; accept no private key in this MVP.

**State:** Read design metadata only; create no signing key, signature storage or enabled signing state.

**Effect:** Keep one disabled docking row; perform no Ed25519 key generation, signing or automatic external anchoring. Do not relabel SHA-256 chaining as a signature.

**Dependencies:** Require PH-11 review, stable canonicalization and independently protected anchor/key policy.

**Acceptance:** Confirm no signing method/key/control exists; confirm PH-12 remains a placeholder; reject truth/author/trusted-time claims; require a separate approved signature test plan before implementation.

**Status / predecessor:** Keep `PLANNED · PLATZHALTER`; require PH-11; execute last. Treat current append-only ledger verification as CORE, not PH-12 completion.

## Gate delivery without destructive integration

Apply the six-point unit contracts, guard clauses, named constants, injected time/IDs/effects and security flags in `Anleitung.md`. Run actual tests and keep outcomes only in `TESTBERICHT.txt`; fabricate no counts, coverage, native GUI evidence or pass status. Keep runtime `core_status: OK` distinct from externally observed acceptance.

Deliver a source-only ZIP: include source, embedded assets, scripts and documents; exclude binaries, database/WAL/SHM files, WebView profiles, exports, logs, staged tools and build output. Follow `CLI-UEBERGABE.md`: build in a unique directory outside `C:\Users\RPC\Documents\GitHub\LYKOS-OS`; set pinned toolchain and isolated APPDATA before Wails binding generation/build/first launch; create the optional new shortcut only after manual acceptance. Preserve repository files/uncommitted work; require approved per-file diffs. Perform no blind overwrite, reset, clean, deletion, automatic commit or push.
