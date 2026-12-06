// LYKOS-OS cockpit. Renders CORE-confirmed state only. No domain logic here.
"use strict";

const THEMES = ["RED", "BLUE", "GREEN"];
const THEME_LABEL = { RED: "ROT", BLUE: "BLAU", GREEN: "GRÜN" };
const STATUS_SYMBOL = { OK: "●", WARNING: "▲", CRITICAL: "✖", UNKNOWN: "?" };
const GOAL_LABEL = { open: "offen", implemented: "umgesetzt", verified: "geprüft" };
const GOAL_STATES = Object.keys(GOAL_LABEL);
const REFRESH_DEBOUNCE_MS = 250;
const UPTIME_TICK_MS = 1000;
const SVG_NS = "http://www.w3.org/2000/svg";
const NOT_RECORDED = "nicht erfasst";

const $ = (id) => document.getElementById(id);
const state = { status: null, uptimeBase: 0, uptimeAt: 0 };

// ---------- helpers ----------
function el(tag, attrs = {}, text) {
  const n = tag.startsWith("svg:") ? document.createElementNS(SVG_NS, tag.slice(4)) : document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) n.setAttribute(k, v);
  if (text !== undefined) n.textContent = text;
  return n;
}
const clear = (n) => { while (n.firstChild) n.removeChild(n.firstChild); return n; };
const fmtTime = (ms) => new Date(ms).toLocaleString("de-DE", { dateStyle: "short", timeStyle: "medium" });
const fmtMs = (v) => (v === null || v === undefined ? NOT_RECORDED : `${v.toFixed(2)} ms`);
function fmtDuration(sec) {
  const s = Math.floor(sec), h = Math.floor(s / 3600), m = Math.floor((s % 3600) / 60);
  return `${h}h ${String(m).padStart(2, "0")}m ${String(s % 60).padStart(2, "0")}s`;
}

async function api(path, opts = {}) {
  const init = { method: opts.method || "GET", headers: {} };
  if (opts.body !== undefined) {
    init.headers["Content-Type"] = "application/json";
    init.body = JSON.stringify(opts.body);
  }
  const res = await fetch(path, init);
  const data = await res.json().catch(() => ({}));
  return { ok: res.ok, status: res.status, data };
}

function showBanner(id, text) {
  const b = $(id);
  b.hidden = !text;
  b.textContent = text || "";
}

// ---------- header ----------
const GLYPHS = {
  L: ["10000", "10000", "10000", "10000", "10000", "10000", "11111"],
  Y: ["10001", "10001", "01010", "00100", "00100", "00100", "00100"],
  K: ["10001", "10010", "10100", "11000", "10100", "10010", "10001"],
  O: ["01110", "10001", "10001", "10001", "10001", "10001", "01110"],
  S: ["01111", "10000", "10000", "01110", "00001", "00001", "11110"],
  "-": ["00000", "00000", "00000", "11111", "00000", "00000", "00000"],
};
function renderPixelTitle(text) {
  const cell = 6, glyphW = 5 * cell + cell, h = 7 * cell;
  const svg = el("svg:svg", { viewBox: `0 0 ${text.length * glyphW} ${h}`, "aria-hidden": "true" });
  [...text].forEach((ch, i) => {
    (GLYPHS[ch] || []).forEach((row, y) => [...row].forEach((bit, x) => {
      if (bit === "1") svg.appendChild(el("svg:rect", { x: i * glyphW + x * cell, y: y * cell, width: cell - 1, height: cell - 1 }));
    }));
  });
  clear($("title")).appendChild(svg);
}

function applyTheme(theme) {
  document.documentElement.dataset.theme = theme;
  $("theme-btn").title = `Akzent: ${THEME_LABEL[theme]} — klicken für nächste Farbe`;
}

async function cycleTheme() {
  const current = document.documentElement.dataset.theme;
  const next = THEMES[(THEMES.indexOf(current) + 1) % THEMES.length];
  const r = await api("/api/settings/theme", { method: "PUT", body: { theme: next } });
  if (!r.ok) { showBanner("storage-banner", `Theme nicht gespeichert: ${r.data.message || r.status}`); return; }
  applyTheme(r.data.theme); // only CORE-confirmed value is shown
}

// ---------- status ----------
async function loadStatus() {
  const r = await api("/api/status");
  if (!r.ok) { showBanner("fatal", `Status nicht abrufbar (${r.status})`); return; }
  const s = (state.status = r.data);
  applyTheme(s.theme);
  showBanner("fatal", s.fatal ? `CORE nicht verfügbar: ${s.fatal} — Daten wurden NICHT verändert. Siehe ${s.dataDir}` : "");
  $("s-user").textContent = s.user;
  $("s-anchor").textContent = s.anchor;
  $("s-datadir").textContent = s.dbPath || s.dataDir;
  if (!s.meta) return;
  $("s-sysid").textContent = s.meta.systemId.slice(0, 12);
  $("s-session").textContent = s.sessionId;
  $("s-schema").textContent = `v${s.meta.schemaVersion}`;
  const st = s.storage;
  $("s-storage").textContent = st.ok ? "● OK" : "✖ FEHLER";
  showBanner("storage-banner", st.ok ? "" : `Speicherfehler (${fmtTime(st.atMs)}): ${st.lastError}`);
  state.uptimeBase = s.uptimeSec;
  state.uptimeAt = performance.now();
}
function tickUptime() {
  if (!state.status || !state.status.meta) return;
  $("s-uptime").textContent = fmtDuration(state.uptimeBase + (performance.now() - state.uptimeAt) / 1000);
}

// ---------- 01 flow ----------
async function loadFlow() {
  const r = await api("/api/flow");
  if (!r.ok) return;
  const svg = clear($("flow"));
  const { stations, counts } = r.data;
  const impl = stations.filter((s) => s.implemented);
  const w = 130, h = 46, gap = 30, y = 20;
  impl.forEach((s, i) => {
    const x = 10 + i * (w + gap);
    const c = counts[s.id] || (s.id === "EVENTLOG" ? null : { events: 0, issues: 0 });
    svg.appendChild(el("svg:rect", { class: "box", x, y, width: w, height: h, rx: 2 }));
    svg.appendChild(el("svg:text", { class: "strong", x: x + 8, y: y + 17 }, s.id));
    const line = s.id === "EVENTLOG" ? "alle Einheiten" : `${c.events} Ereignisse · ${c.issues} ▲✖`;
    svg.appendChild(el("svg:text", { x: x + 8, y: y + 34 }, line));
    if (i > 0) svg.appendChild(el("svg:path", { class: "wire", d: `M${x - gap} ${y + h / 2} H${x - 4} m-5 -4 l5 4 l-5 4` }));
  });
  const logX = 10 + (impl.length - 1) * (w + gap);
  ["PH-01", "PH-02"].forEach((id, i) => {
    const x = 10 + i * (w + gap) * 1.4, py = 108;
    const st = stations.find((s) => s.id === id);
    svg.appendChild(el("svg:rect", { class: "box planned", x, y: py, width: w + 40, height: h, rx: 2 }));
    svg.appendChild(el("svg:text", { x: x + 8, y: py + 17 }, `${id} · geplant`));
    svg.appendChild(el("svg:text", { x: x + 8, y: py + 34 }, st ? st.name : id));
    svg.appendChild(el("svg:path", { class: "wire planned", d: `M${x + w + 40} ${py + h / 2} H${logX + w / 2} V${y + h + 4}` }));
  });
}

// ---------- 02 events ----------
async function loadEvents() {
  const range = $("ev-range").value, status = $("ev-status").value;
  const r = await api(`/api/events?range=${encodeURIComponent(range)}&status=${encodeURIComponent(status)}`);
  const body = clear($("ev-body"));
  if (!r.ok) { body.appendChild(el("tr")).appendChild(el("td", { colspan: 7, class: "empty" }, `Fehler: ${r.data.message || r.status}`)); return; }
  const { events, limit, timeZone } = r.data;
  $("ev-meta").textContent = `Zeitzone ${timeZone} · max. ${limit} neueste`;
  if (!events.length) { body.appendChild(el("tr")).appendChild(el("td", { colspan: 7, class: "empty" }, "Keine Ereignisse im Zeitraum.")); return; }
  for (const e of events) {
    const tr = el("tr");
    [fmtTime(e.tsMs), e.unit, e.type, `${STATUS_SYMBOL[e.status] || "?"} ${e.status}`,
      e.durationMs === undefined ? "—" : fmtMs(e.durationMs), e.correlationId, e.detail]
      .forEach((v) => tr.appendChild(el("td", {}, v)));
    body.appendChild(tr);
  }
}

// ---------- 03 checks + stations ----------
function phCard(s) {
  const card = el("div", { class: "ph" });
  card.append(el("div", { class: "id" }, s.id), el("div", { class: "name" }, s.name),
    el("div", { class: "state" }, "NICHT IMPLEMENTIERT · noch nicht erfasst"),
    el("p", {}, s.purpose), el("p", {}, `Tickets: ${s.tickets.join(", ")}`));
  return card;
}
async function loadStations() {
  const r = await api("/api/flow");
  if (!r.ok) return;
  const ph = r.data.stations.filter((s) => !s.implemented);
  clear($("checks")).append(...ph.filter((s) => s.id === "PH-01" || s.id === "PH-02").map(phCard));
  clear($("stations")).append(...ph.filter((s) => s.id !== "PH-01" && s.id !== "PH-02").map(phCard));
}

// ---------- 04 usage ----------
function kpi(value, label) {
  const k = el("div", { class: "kpi" });
  k.append(el("div", { class: "v" }, value), el("div", { class: "k" }, label));
  return k;
}
async function loadUsage() {
  const r = await api(`/api/metrics/usage?days=${$("us-days").value}`);
  if (!r.ok) return;
  const u = r.data.usage;
  $("us-tz").textContent = `Zeitzone ${u.timeZone} · ${fmtTime(u.fromMs)} – ${fmtTime(u.toMs)}`;
  clear($("kpis")).append(
    kpi(u.appStarts, "APP-STARTS"), kpi(u.completed, "TESTS ABGESCHLOSSEN"), kpi(u.failed, "TESTS FEHLGESCHLAGEN"),
    kpi(fmtMs(u.startupMs), "LETZTE STARTZEIT"), kpi(fmtMs(u.signalP95Ms), "VERARBEITUNG P95"),
    kpi(fmtDuration(r.data.uptimeSec), "PROZESSLAUFZEIT (bei Abruf)"));
  drawUsage(u.days);
}
function hatchDefs(svg) {
  const defs = el("svg:defs");
  const p = el("svg:pattern", { id: "hatch", width: 4, height: 4, patternUnits: "userSpaceOnUse", patternTransform: "rotate(45)" });
  p.appendChild(el("svg:line", { class: "hatch-line", x1: 0, y1: 0, x2: 0, y2: 4 }));
  defs.appendChild(p);
  svg.appendChild(defs);
}
function drawUsage(days) {
  const svg = clear($("usage"));
  hatchDefs(svg);
  const W = 640, H = 150, base = 125, top = 10, left = 24;
  const maxV = Math.max(1, ...days.flatMap((d) => [d.starts, d.completed, d.failed]));
  const slot = (W - left) / days.length, bw = Math.max(1, Math.min(10, slot / 4));
  svg.appendChild(el("svg:line", { class: "axis", x1: left, y1: base, x2: W, y2: base }));
  svg.appendChild(el("svg:text", { x: 0, y: top + 8 }, String(maxV)));
  svg.appendChild(el("svg:text", { x: 0, y: base }, "0"));
  const labelEvery = Math.ceil(days.length / 10);
  days.forEach((d, i) => {
    const x0 = left + i * slot + slot / 2 - 1.5 * bw;
    if (!d.recorded) { svg.appendChild(el("svg:text", { x: x0 + bw, y: base - 4 }, "·")); }
    [["bar-outline", d.starts], ["bar-solid", d.completed], ["bar-hatch", d.failed]].forEach(([cls, v], k) => {
      if (!d.recorded || v === 0) return;
      const bh = ((base - top) * v) / maxV;
      svg.appendChild(el("svg:rect", { class: cls, x: x0 + k * bw, y: base - bh, width: bw - 0.5, height: bh }));
    });
    if (i % labelEvery === 0) svg.appendChild(el("svg:text", { x: x0 - 4, y: H - 4 }, d.date.slice(5)));
  });
}

// ---------- 05 goals ----------
async function loadGoals() {
  const r = await api("/api/goals");
  if (!r.ok) return;
  drawGoalHistory(r.data.history);
  const last = {};
  r.data.transitions.forEach((t) => { last[t.goalId] = t; });
  const body = clear($("goal-body"));
  for (const g of r.data.goals) {
    const tr = el("tr");
    const lt = last[g.goalId || g.id];
    const statusText = `${GOAL_LABEL[g.status]}${lt ? ` · ${fmtTime(lt.tsMs)}${lt.manual ? " · MANUELL" : ""}` : ""}`;
    tr.append(el("td", {}, g.id), el("td", {}, g.title), el("td", {}, g.criterion), el("td", {}, statusText));
    const cell = el("td");
    const wrap = el("div", { class: "cell-actions" });
    const sel = el("select", { "aria-label": `Neuer Status ${g.id}` });
    GOAL_STATES.filter((s) => s !== g.status).forEach((s) => sel.appendChild(el("option", { value: s }, GOAL_LABEL[s])));
    const ev = el("input", { placeholder: "Prüfnachweis (Pflicht für geprüft)", maxlength: 240 });
    const btn = el("button", { class: "btn", type: "button" }, "SETZEN");
    btn.addEventListener("click", () => transitionGoal(g.id, sel.value, ev.value));
    wrap.append(sel, ev, btn);
    cell.appendChild(wrap);
    tr.appendChild(cell);
    body.appendChild(tr);
  }
}
async function transitionGoal(goalId, to, evidence) {
  const r = await api("/api/goals/transition", { method: "POST", body: { goalId, to, evidence } });
  $("goal-msg").textContent = r.ok ? `${goalId}: ${GOAL_LABEL[r.data.from]} → ${GOAL_LABEL[r.data.to]} gespeichert (manuell).`
    : `${goalId}: abgelehnt — ${r.data.message || r.status}`;
  if (r.ok) scheduleRefresh();
}
function drawGoalHistory(points) {
  const svg = clear($("goal-chart"));
  if (!points.length) { svg.appendChild(el("svg:text", { x: 10, y: 60 }, "Kein Verlauf erfasst.")); return; }
  const W = 1280, base = 105, top = 8, left = 24;
  const total = Math.max(1, ...points.map((p) => p.open + p.implemented + p.verified));
  const step = (W - left) / Math.max(1, points.length - 1);
  const y = (v) => base - ((base - top) * v) / total;
  svg.appendChild(el("svg:line", { class: "axis", x1: left, y1: base, x2: W, y2: base }));
  svg.appendChild(el("svg:text", { x: 0, y: top + 8 }, String(total)));
  [["open", "dotted"], ["implemented", "dashed"], ["verified", ""]].forEach(([key, cls]) => {
    let d = "";
    points.forEach((p, i) => {
      const x = left + i * step;
      d += i === 0 ? `M${x} ${y(p[key])}` : ` H${x} V${y(p[key])}`;
    });
    svg.appendChild(el("svg:path", { class: `line ${cls}`, d }));
  });
  svg.appendChild(el("svg:text", { x: left, y: 118 }, fmtTime(points[0].tsMs)));
  svg.appendChild(el("svg:text", { x: W - 130, y: 118 }, fmtTime(points[points.length - 1].tsMs)));
}

// ---------- signal ----------
async function sendSignal(ev) {
  ev.preventDefault();
  const out = $("signal-out");
  const r = await api("/api/signal", { method: "POST", body: { text: $("signal-in").value } });
  if (r.status === 422) { out.textContent = `▲ ABGELEHNT · ${r.data.errorCode} · Korrelation ${r.data.correlationId}`; return; }
  if (!r.ok) { out.textContent = `✖ SYSTEMFEHLER · ${r.data.message || r.status}`; loadStatus(); return; }
  const s = r.data.stats;
  out.textContent = `● OK · Wörter ${s.words} · Zeichen ${s.runes} · Zeilen ${s.lines} · ${fmtMs(r.data.durationMs)} · Korrelation ${r.data.correlationId}`;
}

// ---------- refresh + SSE ----------
let refreshTimer = 0;
function scheduleRefresh() {
  clearTimeout(refreshTimer);
  refreshTimer = setTimeout(refreshAll, REFRESH_DEBOUNCE_MS);
}
async function refreshAll() {
  await loadStatus();
  if (!state.status || !state.status.meta) return;
  await Promise.all([loadFlow(), loadEvents(), loadUsage(), loadGoals()]);
}
function connectStream() {
  const es = new EventSource("/api/stream");
  es.addEventListener("changed", scheduleRefresh);
  es.onerror = () => { $("s-storage").textContent += " · Live-Verbindung getrennt"; };
}

async function quit() {
  $("quit-btn").disabled = true;
  await api("/api/shutdown", { method: "POST" }).catch(() => {});
  document.body.textContent = "LYKOS-OS beendet. Fenster kann geschlossen werden.";
}

// ---------- boot ----------
renderPixelTitle("LYKOS-OS");
$("theme-btn").addEventListener("click", cycleTheme);
$("quit-btn").addEventListener("click", quit);
$("signal-form").addEventListener("submit", sendSignal);
["ev-range", "ev-status"].forEach((id) => $(id).addEventListener("change", loadEvents));
$("us-days").addEventListener("change", loadUsage);
setInterval(tickUptime, UPTIME_TICK_MS);
loadStations();
refreshAll().then(() => { if (state.status && state.status.meta) connectStream(); });
