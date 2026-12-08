"use strict";

const API = {
  cockpit: "/api/cockpit", goal: "/api/goal", preview: "/api/goal/preview", measurement: "/api/measurement",
  rhymes: "/api/rhymes", tree: "/api/library/tree", file: "/api/library/file", create: "/api/library/new",
};
const HEADERS = { "Content-Type": "application/json", "X-Lykos": "1" };
const REFRESH_MS = 5000;
const PREVIEW_DELAY_MS = 300;
const ROOT_AREA = "cockpit";
const THEMES = ["blue", "red", "green", "purple"];
const THEME_LABELS = { blue: "BLAU", red: "ROT", green: "GRÜN", purple: "LILA" };
const STORAGE = { theme: "lykos-theme", area: "lykos-area", collapsed: "lykos-collapsed", open: "lykos-open", branch: "lykos-branch" };
const LIBRARY_AREA = "rap";
const RHYMES_AREA = "reime";
const RHYME_CLASSES = [["all", "ALLE"], ["noun", "NOMEN"], ["verb", "VERBEN"], ["adj", "ADJEKTIVE"], ["other", "SONSTIGE"]];
const RHYME_VOWELS = "aeiouyäöü";
const RHYME_INPUT_DELAY_MS = 120;
const RHYME_COLUMNS = 4;
const RHYME_GAP = { x: 340, y: 500 };
const RHYME_ZOOM_STEP = 1.25;
const RHYME_EDGE_STATE = { connecting: "ZIEL-ANKER WÄHLEN …", detaching: "LOSLASSEN LÖST DIE LINIE" };
const RHYME_EDGE_RESULT = { connected: "VERBUNDEN", released: "GELÖST" };
const INDENT_PX = 16;
const FILTER_KEY = "k";
const SAVE_KEY = "s";
const FOLDER_SUFFIX = "/";
const COLLAPSED_DEFAULT = ["technical"];
const SYSTEM_PREFIX = "SYS·";
const ROOT_HOTSPOT = ".";
const DIRECTION_MAX = "MAX";
const FULL_FULFILMENT = 100;
const STEP = 1;
const STATUS_CONFLICT = 409;
const NUMBER = new Intl.NumberFormat("de-DE", { maximumFractionDigits: 2 });
const REASON_LABELS = {
  kind: "unbekannte Art", source: "falsche Quelle", target: "Name fehlt oder zu lang", value: "Wert ungültig oder zu groß",
  direction: "Richtung ungültig", unit: "Einheit zu lang", unknown_goal: "Ziel unbekannt",
  system_prefix: "SYS· ist dem Kern vorbehalten", text: "Titel oder Text fehlt oder zu lang", period: "Zeitraum ungültig",
  no_number: "Keine Zahl im Satz gefunden",
  conflict: "Die Datei wurde außerhalb geändert. Neu öffnen, dann speichern.",
  "text unchanged": "Keine Änderung, nichts gespeichert.", exists: "Name gibt es schon, nichts überschrieben.",
  path_outside: "Pfad liegt außerhalb der Bibliothek.", not_text: "Keine Textdatei, kann nicht geöffnet werden.",
  too_large: "Datei zu groß (über 1 MB).", "file does not exist": "Datei gibt es nicht mehr.",
};
const PERIOD_LABELS = { TAG: "PRO TAG", WOCHE: "PRO WOCHE", "": "GESAMT" };
const STATE_LABELS = { done: "GESCHAFFT", open: "OFFEN", risk: "KNAPP", over: "ÜBER GRENZE", missed: "VERFEHLT" };
const WORK_LABELS = { cockpit: "ZIELE", rap: "DATEIEN MIT FASSUNG", reime: "WÖRTER" };
const TEXT = {
  offline: "KERN OFFLINE", chainOK: "KERN ONLINE · KETTE OK", chainBroken: (seq) => `KERN ONLINE · BRUCH BEI #${seq}`,
  theme: (name) => `FARBE: ${name}`, rootHotspot: "HAUPTORDNER", healthy: "ALLES OK", unhealthy: "PRÜFEN",
  rejected: (reasons) => `Abgelehnt: ${reasons.map((r) => REASON_LABELS[r] || r).join(", ")} · als FAIL in der Kette`,
  unchanged: "Keine Änderung, nichts gespeichert.", saved: (seq) => `Gespeichert als Glied #${seq}.`,
  lines: (count) => `${count} ZEILEN`, fileSaved: (count) => `Gespeichert · Fassung ${count} in der Kette.`,
  noFile: "KEINE DATEI GEÖFFNET", allBranches: "ALLE", discard: "Ungespeicherte Änderungen verwerfen?",
  versionLoaded: (seq) => `Fassung #${seq} geladen. SPEICHERN macht sie zur neuen Fassung.`,
  created: (path) => `Angelegt: ${path}`,
  understood: (draft) => `Verstanden: ${draft.name} · ${draft.direction === DIRECTION_MAX ? "höchstens" : "mindestens"} ${withUnit(draft.target, draft.unit)} · ${PERIOD_LABELS[draft.period]}`,
  work: (area) => `${area.work} ${WORK_LABELS[area.id] || ""}${area.last ? ` · zuletzt ${dateText(area.last)}` : " · noch leer"}`,
  rhymeCount: (count, query) => (query ? `${count} TREFFER` : `${count} WÖRTER`),
  rhymeHits: (count) => `${count} TREFFER · WORT ANKLICKEN = SEINE REIME`,
  rhymeHelp: "KOPF ZIEHEN = FENSTER VERSCHIEBEN · FREIE FLÄCHE ZIEHEN = BEWEGEN · MAUSRAD = ZOOM · PUNKT AM RAND ZU PUNKT ZIEHEN = LINIE · DOPPELKLICK AUF PUNKT = LINIE WEG · − + × AM KOPF · VOKAL = WIEDER ÖFFNEN",
  rhymeNone: "KEIN REIM IN DIESER GRUPPE.",
  rhymeJump: "Fenster öffnen und hinspringen",
  rhymeEdges: (count) => `${count} ${count === 1 ? "LINIE" : "LINIEN"}`,
  streak: (days) => `SERIE ${days}`,
  identity: (system) => `ANKER ${system.owner} · ARCHITEKT ${system.architect} · ${system.counters.links} GLIEDER`,
};
const ALERT_TEXT = {
  chain: (alert) => `KETTE GEBROCHEN BEI GLIED #${alert.seq}`,
  system: (alert) => `SYSTEMPRÜFUNG VERFEHLT: ${alert.name.slice(SYSTEM_PREFIX.length)}`,
  risk: (alert) => `${alert.name}: HEUTE NOCH OFFEN`,
  over: (alert) => `${alert.name}: GRENZE ÜBERSCHRITTEN`,
};
const STORY_TEXT = {
  goal: (e) => `Neues Ziel: ${e.name} · ${withUnit(e.target, e.unit)} ${PERIOD_LABELS[e.period]}`,
  progress: (e) => `${e.name}: +${withUnit(e.value, e.unit)} → ${number(e.total)} von ${number(e.target)}`,
  reached: (e) => `${e.name} geschafft: ${number(e.total)} von ${number(e.target)} ${e.unit}`,
  text: (e) => `BIBLIOTHEK: neue Fassung von „${e.name}“`,
  rejected: (e) => `Abgelehnt${e.name ? `: ${e.name}` : ""}`,
};
const PIXEL = 3;
const MARGIN = { left: 46, right: 12, top: 12, bottom: 22 };
const WOLF = [
  "1...........1", "11.........11", "111.......111", "1111111111111", "1111111111111", "1122211122211", "1111111111111",
  ".11111111111.", "..111111111..", "...1111111...", "....11111....", ".....111.....", "......1......",
];
const TITLE = "LYKOS-OS";
const FONT = {
  L: ["10000", "10000", "10000", "10000", "10000", "10000", "11111"],
  Y: ["10001", "10001", "01010", "00100", "00100", "00100", "00100"],
  K: ["10001", "10010", "10100", "11000", "10100", "10010", "10001"],
  O: ["01110", "10001", "10001", "10001", "10001", "10001", "01110"],
  S: ["01111", "10000", "10000", "01110", "00001", "00001", "11110"],
  "-": ["00000", "00000", "00000", "11111", "00000", "00000", "00000"],
};
const GLYPH_WIDTH = 6;
const GLYPH_HEIGHT = 7;
const RAIN = { drops: 240, runners: 14, streaks: 70, minRadius: 1.2, maxRadius: 7, trailGap: 18, trailLifeMs: 9000 };

const view = { areas: [], area: "", cockpit: null, previewTimer: 0 };
const rhymes = { canvas: null, wins: [], cls: "all", timer: 0, loading: false };
const library = { tree: null, branch: "", open: new Set(), filter: "", visible: null, rows: [], cursor: "", file: null, dirty: false };

// --- Helpers ------------------------------------------------------------------

function element(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

function byId(id) {
  return document.getElementById(id);
}

function setText(id, text) {
  byId(id).textContent = text;
}

function show(id, visible) {
  byId(id).hidden = !visible;
}

function number(value) {
  return NUMBER.format(value);
}

function withUnit(value, unit) {
  return unit ? `${number(value)} ${unit}` : number(value);
}

function dateText(iso) {
  return new Date(iso).toLocaleString("de-DE", { dateStyle: "short", timeStyle: "short" });
}

function cssVar(name) {
  return getComputedStyle(document.documentElement).getPropertyValue(name).trim();
}

function random(min, max) {
  return min + Math.random() * (max - min);
}

function readStored(key, fallback) {
  try {
    return JSON.parse(localStorage.getItem(key)) ?? fallback;
  } catch {
    return fallback;
  }
}

function writeStored(key, value) {
  try {
    localStorage.setItem(key, JSON.stringify(value));
  } catch {
    return;
  }
}

function countLines(content) {
  return content.split("\n").filter((line) => line.trim() !== "").length;
}

// --- Theme ----------------------------------------------------------------------

function nextTheme(current) {
  return THEMES[(THEMES.indexOf(current) + 1) % THEMES.length];
}

function applyTheme(theme) {
  document.documentElement.dataset.theme = theme;
  setText("theme", TEXT.theme(THEME_LABELS[theme]));
  writeStored(STORAGE.theme, theme);
  rain.color = cssVar("--accent-light");
  rhymes.canvas?.refresh();
  if (view.cockpit) drawActivity(byId("activity"), view.cockpit.system.activity);
}

function storedTheme() {
  const theme = readStored(STORAGE.theme, THEMES[0]);
  return THEMES.includes(theme) ? theme : THEMES[0];
}

// --- Pixel art -------------------------------------------------------------------

function pixel(x, y, className) {
  const rect = document.createElementNS("http://www.w3.org/2000/svg", "rect");
  rect.setAttribute("x", x);
  rect.setAttribute("y", y);
  rect.setAttribute("width", 1);
  rect.setAttribute("height", 1);
  rect.setAttribute("class", className);
  return rect;
}

function drawWolf() {
  const svg = byId("wolf");
  WOLF.forEach((row, y) => {
    [...row].forEach((cell, x) => {
      if (cell === ".") return;
      svg.appendChild(pixel(x, y, cell === "2" ? "eye" : "fur"));
    });
  });
}

function drawTitle() {
  const svg = byId("title");
  svg.setAttribute("viewBox", `0 0 ${TITLE.length * GLYPH_WIDTH - 1} ${GLYPH_HEIGHT}`);
  [...TITLE].forEach((letter, position) => {
    FONT[letter].forEach((row, y) => {
      [...row].forEach((bit, x) => {
        if (bit === "1") svg.appendChild(pixel(position * GLYPH_WIDTH + x, y, "fur"));
      });
    });
  });
}

// --- Navigation: COCKPIT is the root, every area hangs directly below it ----------------

function areaById(id) {
  return view.areas.find((area) => area.id === id);
}

function tabFor(area) {
  const tab = element("button", area.parent ? "tab child" : "tab root", area.name);
  tab.type = "button";
  tab.setAttribute("role", "tab");
  tab.dataset.area = area.id;
  tab.addEventListener("click", () => openArea(area.id));
  return tab;
}

function buildAreas(areas) {
  view.areas = areas;
  byId("tabs").replaceChildren(...areas.map(tabFor));
  areas.forEach((area) => {
    if (!byId(`area-${area.id}`)) console.error(`area without screen: ${area.id}`);
  });
}

function drawWhere(area) {
  const parent = area.parent ? areaById(area.parent) : undefined;
  setText("crumb", parent ? `${parent.name} › ${area.name}` : area.name);
  setText("task", area.task);
}

function openArea(id) {
  const area = areaById(id) || areaById(ROOT_AREA);
  view.area = area.id;
  view.areas.forEach((item) => show(`area-${item.id}`, item.id === area.id));
  document.querySelectorAll(".tab").forEach((tab) => tab.setAttribute("aria-selected", String(tab.dataset.area === area.id)));
  drawWhere(area);
  writeStored(STORAGE.area, area.id);
  if (area.id === LIBRARY_AREA) loadTree();
  if (area.id === RHYMES_AREA) loadRhymes();
  if (area.id === ROOT_AREA && view.cockpit) drawActivity(byId("activity"), view.cockpit.system.activity);
}

function setCollapsed(panel, collapsed) {
  panel.classList.toggle("collapsed", collapsed);
  panel.querySelector(".panel-toggle").setAttribute("aria-expanded", String(!collapsed));
}

function togglePanel(panel) {
  const collapsed = readStored(STORAGE.collapsed, COLLAPSED_DEFAULT);
  const name = panel.dataset.panel;
  const next = collapsed.includes(name) ? collapsed.filter((item) => item !== name) : [...collapsed, name];
  writeStored(STORAGE.collapsed, next);
  setCollapsed(panel, next.includes(name));
  if (!next.includes(name) && view.cockpit) drawActivity(byId("activity"), view.cockpit.system.activity);
}

function connectPanels() {
  const collapsed = readStored(STORAGE.collapsed, COLLAPSED_DEFAULT);
  document.querySelectorAll(".panel").forEach((panel) => {
    setCollapsed(panel, collapsed.includes(panel.dataset.panel));
    panel.querySelector(".panel-toggle").addEventListener("click", () => togglePanel(panel));
  });
}

// --- Cockpit ------------------------------------------------------------------------

function drawStatus(cockpit) {
  const status = byId("status");
  status.textContent = cockpit.chainOK ? TEXT.chainOK : TEXT.chainBroken(cockpit.breakAt);
  status.classList.toggle("broken", !cockpit.chainOK);
}

function drawAlerts(alerts) {
  show("alerts", alerts.length > 0);
  byId("alerts").replaceChildren(...alerts.map((alert) => element("p", "", (ALERT_TEXT[alert.kind] || (() => alert.kind))(alert))));
}

function targetText(goal) {
  const sign = goal.direction === DIRECTION_MAX ? "≤" : "≥";
  return `${sign} ${withUnit(goal.target, goal.unit)}`;
}

function progressBar(goal) {
  const bar = element("span", "bar");
  const fill = element("span");
  fill.style.width = `${Math.min(FULL_FULFILMENT, goal.fulfilment)}%`;
  bar.appendChild(fill);
  return bar;
}

function goalCard(goal) {
  const card = element("article", `card state-${goal.state}`);
  const head = element("header");
  head.appendChild(element("h3", "", goal.name));
  head.appendChild(element("span", "state", STATE_LABELS[goal.state] || goal.state));
  card.appendChild(head);
  card.appendChild(element("p", "numbers", `${number(goal.actual)} / ${targetText(goal)} · ${PERIOD_LABELS[goal.period]}`));
  card.appendChild(progressBar(goal));
  const foot = element("footer");
  foot.appendChild(element("small", "", goal.streak > 0 ? TEXT.streak(goal.streak) : ""));
  const plus = element("button", "plus", `+${STEP}`);
  plus.type = "button";
  plus.addEventListener("click", () => submit(API.measurement, { goal: goal.name, value: STEP }, "goal-message", () => {}));
  foot.appendChild(plus);
  card.appendChild(foot);
  return card;
}

function drawGoals(goals) {
  show("panel-goals", goals.length > 0);
  byId("goals").replaceChildren(...goals.map(goalCard));
}

function workRow(area) {
  const row = element("li");
  const button = element("button");
  button.type = "button";
  button.appendChild(element("strong", "", area.name));
  button.appendChild(element("span", "", area.task));
  button.appendChild(element("small", "", TEXT.work(area)));
  button.addEventListener("click", () => openArea(area.id));
  row.appendChild(button);
  return row;
}

function drawWork(areas) {
  const children = areas.filter((area) => area.parent === ROOT_AREA);
  show("panel-work", children.length > 0);
  byId("work").replaceChildren(...children.map(workRow));
}

function storyRow(event) {
  const row = element("li", `event-${event.kind}`);
  row.appendChild(element("span", "", (STORY_TEXT[event.kind] || (() => event.kind))(event)));
  row.appendChild(element("small", "", dateText(event.time)));
  return row;
}

function drawStory(events) {
  show("panel-story", events.length > 0);
  byId("story").replaceChildren(...events.map(storyRow));
}

function drawCounters(counters) {
  setText("count-starts", counters.starts);
  setText("count-goals", counters.goals);
  setText("count-measurements", counters.measurements);
  setText("count-rejected", counters.rejected);
  setText("count-scans", counters.scans);
  setText("count-reactions", counters.reactions);
  setText("count-texts", counters.texts);
}

function systemGoalRow(goal) {
  const row = element("tr");
  row.appendChild(element("td", "", goal.name.slice(SYSTEM_PREFIX.length)));
  row.appendChild(element("td", "", targetText(goal)));
  row.appendChild(element("td", "", goal.hasActual ? withUnit(goal.actual, goal.unit) : ""));
  row.appendChild(element("td", goal.state === "done" ? "good" : "bad", goal.hasActual ? `${number(goal.fulfilment)} %` : ""));
  return row;
}

function hotspotText(folder) {
  return folder === ROOT_HOTSPOT ? TEXT.rootHotspot : folder;
}

function reactionRow(link) {
  const row = element("li");
  row.appendChild(element("span", "kind", link.target.slice(SYSTEM_PREFIX.length)));
  row.appendChild(element("span", "", dateText(link.time)));
  return row;
}

function drawTechnical(system) {
  setText("technical-summary", system.healthy ? TEXT.healthy : TEXT.unhealthy);
  byId("technical-summary").classList.toggle("bad", !system.healthy);
  byId("system-goals").replaceChildren(...system.goals.map(systemGoalRow));
  const scan = system.lastScan;
  show("scan-values", scan !== null);
  if (scan) {
    setText("scan-time", dateText(scan.time));
    setText("scan-changes", number(scan.value));
    setText("scan-hotspot", scan.unit ? hotspotText(scan.unit) : "");
  }
  const hasReactions = system.reactions.length > 0;
  show("reactions-title", hasReactions);
  show("reactions", hasReactions);
  byId("reactions").replaceChildren(...system.reactions.map(reactionRow));
  drawCounters(system.counters);
  setText("identity", TEXT.identity(system));
  drawActivity(byId("activity"), system.activity);
}

function drawCockpit(cockpit) {
  if (view.areas.length === 0) {
    buildAreas(cockpit.areas);
    openArea(storedArea());
  }
  drawStatus(cockpit);
  drawAlerts(cockpit.alerts);
  drawGoals(cockpit.goals);
  drawWork(cockpit.areas);
  drawStory(cockpit.events);
  drawTechnical(cockpit.system);
}

function storedArea() {
  return readStored(STORAGE.area, ROOT_AREA);
}

// --- Charts (pixel style) -----------------------------------------------------------

function prepareCanvas(canvas) {
  const width = Math.max(1, Math.floor(canvas.clientWidth / PIXEL));
  const height = Math.max(1, Math.floor(canvas.clientHeight / PIXEL));
  canvas.width = width * PIXEL;
  canvas.height = height * PIXEL;
  const context = canvas.getContext("2d");
  context.imageSmoothingEnabled = false;
  context.clearRect(0, 0, canvas.width, canvas.height);
  context.font = `11px ${cssVar("--font")}`;
  return context;
}

function snap(value) {
  return Math.round(value / PIXEL) * PIXEL;
}

function drawAxes(context, canvas, range) {
  context.fillStyle = cssVar("--accent-dark");
  context.fillRect(MARGIN.left, canvas.height - MARGIN.bottom, canvas.width - MARGIN.left - MARGIN.right, PIXEL);
  context.fillStyle = cssVar("--accent");
  context.fillText(number(range.max), 4, MARGIN.top + 8);
  context.fillText(number(range.min), 4, canvas.height - MARGIN.bottom);
}

function drawActivity(canvas, days) {
  const context = prepareCanvas(canvas);
  const highest = Math.max(1, ...days.map((day) => day.count));
  const width = canvas.width - MARGIN.left - MARGIN.right;
  const height = canvas.height - MARGIN.top - MARGIN.bottom;
  const column = width / days.length;
  drawAxes(context, canvas, { min: 0, max: highest });
  context.fillStyle = cssVar("--accent");
  days.forEach((day, i) => {
    const barHeight = snap((day.count / highest) * height);
    const x = snap(MARGIN.left + i * column + PIXEL);
    context.fillRect(x, canvas.height - MARGIN.bottom - barHeight, snap(column - PIXEL * 2), barHeight);
  });
  context.textBaseline = "bottom";
  context.fillText(days[0].day.slice(5), MARGIN.left, canvas.height - 2);
  context.textAlign = "right";
  context.fillText("HEUTE", canvas.width - MARGIN.right, canvas.height - 2);
}

// --- RAP · Bibliothek: explorer (tree) and editor with versions -----------------------

function parentPath(path) {
  const cut = path.lastIndexOf("/");
  return cut < 0 ? "" : path.slice(0, cut);
}

function findNode(node, path) {
  if (node.path === path) return node;
  for (const child of node.children || []) {
    const found = findNode(child, path);
    if (found) return found;
  }
  return null;
}

function branchRoot() {
  return (library.branch && findNode(library.tree, library.branch)) || library.tree;
}

// filterSet holds every matching node plus all of its parent folders.
function filterSet(node, query, found) {
  let hit = node.name.toLowerCase().includes(query);
  for (const child of node.children || []) {
    if (filterSet(child, query, found)) hit = true;
  }
  if (hit) found.add(node.path);
  return hit;
}

function isOpen(node) {
  return library.visible ? library.visible.has(node.path) : library.open.has(node.path);
}

function isShown(node) {
  return !library.visible || library.visible.has(node.path);
}

function nameWithMark(name) {
  const span = element("span", "name");
  const at = library.filter ? name.toLowerCase().indexOf(library.filter) : -1;
  if (at < 0) {
    span.textContent = name;
    return span;
  }
  span.append(name.slice(0, at), element("mark", "", name.slice(at, at + library.filter.length)), name.slice(at + library.filter.length));
  return span;
}

// renderNode is the one recursive drawing function: one row per node, indent = depth × INDENT_PX.
function renderNode(node, depth, rows) {
  const row = element("div", `row ${node.type}`);
  row.setAttribute("role", "treeitem");
  row.dataset.path = node.path;
  for (let level = 0; level < depth; level++) row.appendChild(element("span", "guide"));
  const folder = node.type === "dir";
  if (folder) row.setAttribute("aria-expanded", String(isOpen(node)));
  row.appendChild(element("span", "twist", folder ? (isOpen(node) ? "▾" : "▸") : "·"));
  row.appendChild(nameWithMark(node.name));
  row.classList.toggle("cursor", node.path === library.cursor);
  row.classList.toggle("opened", library.file !== null && node.path === library.file.path);
  row.addEventListener("click", () => activate(node));
  rows.push({ node, row });
  if (!folder || !isOpen(node)) return;
  node.children.filter(isShown).forEach((child) => renderNode(child, depth + 1, rows));
}

function drawTree() {
  if (!library.tree) return;
  const root = branchRoot();
  library.visible = null;
  if (library.filter) {
    library.visible = new Set();
    filterSet(root, library.filter, library.visible);
  }
  const rows = [];
  root.children.filter(isShown).forEach((child) => renderNode(child, 0, rows));
  library.rows = rows;
  byId("tree").replaceChildren(...rows.map((item) => item.row));
  const current = byId("tree").querySelector(".cursor");
  if (current) current.scrollIntoView({ block: "nearest" });
}

function drawBranches() {
  const select = byId("branch");
  const folders = library.tree.children.filter((node) => node.type === "dir");
  const all = element("option", "", TEXT.allBranches);
  all.value = "";
  select.replaceChildren(all, ...folders.map((node) => {
    const option = element("option", "", node.name);
    option.value = node.path;
    return option;
  }));
  if (!folders.some((node) => node.path === library.branch)) library.branch = "";
  select.value = library.branch;
}

async function loadTree() {
  try {
    library.tree = await getJSON(API.tree);
  } catch (error) {
    showMessage("lib-message", error.message, true);
    return;
  }
  drawBranches();
  drawTree();
}

function saveOpenFolders() {
  writeStored(STORAGE.open, [...library.open]);
}

function setFolder(node, open) {
  if (open) library.open.add(node.path);
  else library.open.delete(node.path);
  saveOpenFolders();
}

function activate(node) {
  library.cursor = node.path;
  if (node.type === "dir") {
    if (!library.visible) setFolder(node, !library.open.has(node.path));
    drawTree();
    return;
  }
  drawTree();
  openFile(node.path);
}

function moveCursor(step) {
  if (library.rows.length === 0) return;
  const index = library.rows.findIndex((item) => item.node.path === library.cursor);
  const next = Math.min(library.rows.length - 1, Math.max(0, index + step));
  library.cursor = library.rows[index < 0 ? 0 : next].node.path;
  drawTree();
}

function cursorNode() {
  const item = library.rows.find((row) => row.node.path === library.cursor);
  return item ? item.node : null;
}

function openOrEnter(node) {
  if (node.type !== "dir") return;
  if (!isOpen(node)) {
    setFolder(node, true);
  } else if (node.children.some(isShown)) {
    library.cursor = node.children.find(isShown).path;
  }
  drawTree();
}

function closeOrLeave(node) {
  if (node.type === "dir" && isOpen(node) && !library.visible) {
    setFolder(node, false);
  } else if (parentPath(node.path) !== branchRoot().path) {
    library.cursor = parentPath(node.path);
  }
  drawTree();
}

function treeKey(event) {
  const node = cursorNode();
  const keys = {
    ArrowDown: () => moveCursor(1),
    ArrowUp: () => moveCursor(-1),
    ArrowRight: () => node && openOrEnter(node),
    ArrowLeft: () => node && closeOrLeave(node),
    Enter: () => node && activate(node),
  };
  if (!keys[event.key]) return;
  event.preventDefault();
  keys[event.key]();
}

function focusFilter() {
  const filter = byId("lib-filter");
  filter.focus();
  filter.select();
}

function setFilter(text) {
  library.filter = text.trim().toLowerCase();
  drawTree();
}

// --- Editor ---

function confirmDiscard() {
  return !library.dirty || window.confirm(TEXT.discard);
}

function versionRow(version, index, all) {
  const row = element("li");
  const button = element("button");
  button.type = "button";
  button.appendChild(element("span", "", `FASSUNG ${all.length - index} · #${version.seq}`));
  button.appendChild(element("small", "", `${dateText(version.time)} · ${TEXT.lines(version.lines)}`));
  button.addEventListener("click", () => loadVersion(version));
  row.appendChild(button);
  return row;
}

function drawFile(file) {
  library.file = file;
  library.dirty = false;
  const content = byId("file-content");
  content.value = file.content;
  content.disabled = false;
  setText("file-path", file.path);
  byId("file-save").disabled = false;
  byId("versions").replaceChildren(...file.versions.map(versionRow));
  updateLineCount();
}

async function openFile(path) {
  if (library.file && library.file.path === path) return;
  if (!confirmDiscard()) return;
  hideMessage("file-message");
  try {
    drawFile(await getJSON(`${API.file}?path=${encodeURIComponent(path)}`));
  } catch (error) {
    showMessage("file-message", error.message, true);
  }
  drawTree();
}

function loadVersion(version) {
  byId("file-content").value = version.content;
  library.dirty = true;
  updateLineCount();
  showMessage("file-message", TEXT.versionLoaded(version.seq), false);
}

async function saveFile() {
  if (!library.file) return;
  const data = { path: library.file.path, content: byId("file-content").value, baseHash: library.file.hash };
  try {
    const file = await send(API.file, data);
    drawFile(file);
    showMessage("file-message", TEXT.fileSaved(file.versions.length), false);
  } catch (error) {
    showMessage("file-message", error.message, true);
  }
  await refresh();
}

function updateLineCount() {
  setText("file-lines", TEXT.lines(countLines(byId("file-content").value)));
}

// --- New file or folder ---

function createTarget() {
  const node = cursorNode();
  if (!node) return branchRoot().path;
  return node.type === "dir" ? node.path : parentPath(node.path);
}

function toggleCreate() {
  const form = byId("lib-create");
  form.hidden = !form.hidden;
  if (!form.hidden) form.elements.name.focus();
}

async function createEntry(name) {
  const folder = name.endsWith(FOLDER_SUFFIX);
  const clean = name.replace(/\/+$/, "").trim();
  if (!clean) return;
  const base = createTarget();
  const path = base ? `${base}/${clean}` : clean;
  try {
    await send(API.create, { path, folder });
  } catch (error) {
    showMessage("lib-message", error.message, true);
    return;
  }
  showMessage("lib-message", TEXT.created(path), false);
  if (base) library.open.add(base);
  library.cursor = path;
  saveOpenFolders();
  await loadTree();
  if (!folder) openFile(path);
}

function connectLibrary() {
  library.open = new Set(readStored(STORAGE.open, []));
  library.branch = readStored(STORAGE.branch, "");
  const tree = byId("tree");
  tree.addEventListener("keydown", treeKey);
  byId("branch").addEventListener("change", (event) => {
    library.branch = event.target.value;
    writeStored(STORAGE.branch, library.branch);
    library.cursor = "";
    drawTree();
  });
  byId("lib-search").addEventListener("click", focusFilter);
  byId("lib-key").addEventListener("click", focusFilter);
  byId("lib-new").addEventListener("click", toggleCreate);
  const filter = byId("lib-filter");
  filter.addEventListener("input", () => setFilter(filter.value));
  filter.addEventListener("keydown", (event) => {
    if (event.key === "Escape") {
      filter.value = "";
      setFilter("");
      tree.focus();
    }
    if (event.key === "ArrowDown" || event.key === "Enter") {
      event.preventDefault();
      if (!library.cursor && library.rows.length > 0) library.cursor = library.rows[0].node.path;
      drawTree();
      tree.focus();
    }
  });
  const create = byId("lib-create");
  create.addEventListener("submit", (event) => {
    event.preventDefault();
    createEntry(create.elements.name.value);
    create.reset();
    create.hidden = true;
  });
  const content = byId("file-content");
  content.addEventListener("input", () => {
    library.dirty = true;
    updateLineCount();
  });
  byId("file-save").addEventListener("click", saveFile);
  document.addEventListener("keydown", (event) => {
    if (view.area !== LIBRARY_AREA || !event.ctrlKey) return;
    const key = event.key.toLowerCase();
    if (key === FILTER_KEY) {
      event.preventDefault();
      focusFilter();
    }
    if (key === SAVE_KEY) {
      event.preventDefault();
      saveFile();
    }
  });
  window.addEventListener("beforeunload", (event) => {
    if (library.dirty) event.preventDefault();
  });
}

// --- Network ------------------------------------------------------------------------

function setOffline() {
  const status = byId("status");
  status.textContent = TEXT.offline;
  status.classList.add("broken");
}

async function refresh() {
  try {
    const response = await fetch(API.cockpit, { cache: "no-store" });
    if (!response.ok) throw new Error(`cockpit ${response.status}`);
    view.cockpit = await response.json();
  } catch {
    setOffline();
    return;
  }
  drawCockpit(view.cockpit);
}

function errorText(status, body) {
  if (body.reasons) return TEXT.rejected(body.reasons);
  if (REASON_LABELS[body.error]) return REASON_LABELS[body.error];
  if (status === STATUS_CONFLICT) return TEXT.unchanged;
  return body.error || `Status ${status}`;
}

async function getJSON(url) {
  const response = await fetch(url, { cache: "no-store" });
  const body = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(errorText(response.status, body));
  return body;
}

async function send(url, data) {
  const response = await fetch(url, { method: "POST", headers: HEADERS, body: JSON.stringify(data) });
  const body = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(errorText(response.status, body));
  return body;
}

function showMessage(id, text, isError) {
  const message = byId(id);
  message.textContent = text;
  message.classList.toggle("error", isError);
  message.hidden = false;
}

function hideMessage(id) {
  byId(id).hidden = true;
}

async function submit(url, data, messageId, onSuccess) {
  try {
    const link = await send(url, data);
    showMessage(messageId, TEXT.saved(link.seq), false);
    onSuccess();
  } catch (error) {
    showMessage(messageId, error.message, true);
  }
  await refresh();
}

async function previewGoal(sentence) {
  if (sentence.trim() === "") {
    show("goal-preview", false);
    return;
  }
  try {
    setText("goal-preview", TEXT.understood(await send(API.preview, { sentence })));
  } catch (error) {
    setText("goal-preview", error.message);
  }
  show("goal-preview", true);
}

function connectForms() {
  const goalForm = byId("goal-form");
  goalForm.elements.sentence.addEventListener("input", () => {
    clearTimeout(view.previewTimer);
    view.previewTimer = setTimeout(() => previewGoal(goalForm.elements.sentence.value), PREVIEW_DELAY_MS);
  });
  goalForm.addEventListener("submit", (event) => {
    event.preventDefault();
    submit(API.goal, { sentence: goalForm.elements.sentence.value }, "goal-message", () => {
      goalForm.reset();
      show("goal-preview", false);
    });
  });
  connectLibrary();
}

// --- Rain on glass ----------------------------------------------------------------------

const rain = { context: null, width: 0, height: 0, drops: [], runners: [], streaks: [], color: "#a8e6ff", moving: true };

function newDrop(x, y, radius, life) {
  return { x, y, radius, life, born: performance.now() };
}

function randomDrop() {
  const radius = Math.pow(Math.random(), 2.6) * (RAIN.maxRadius - RAIN.minRadius) + RAIN.minRadius;
  return newDrop(random(0, rain.width), random(0, rain.height), radius, Infinity);
}

function newRunner() {
  return { x: random(0, rain.width), y: random(-rain.height, 0), radius: random(2.4, 4.2), speed: random(0.4, 1.2), lastTrail: 0 };
}

function newStreak() {
  return { x: random(0, rain.width), y: random(0, rain.height), length: random(12, 34), speed: random(9, 16) };
}

function resizeRain(canvas) {
  rain.width = canvas.width = window.innerWidth;
  rain.height = canvas.height = window.innerHeight;
  rain.drops = Array.from({ length: RAIN.drops }, randomDrop);
  rain.runners = Array.from({ length: RAIN.runners }, newRunner);
  rain.streaks = Array.from({ length: RAIN.streaks }, newStreak);
}

function drawGlassDrop(context, x, y, radius, stretch, opacity) {
  context.save();
  context.globalAlpha = opacity;
  context.translate(x, y);
  context.scale(1, stretch);
  const body = context.createRadialGradient(-radius * 0.3, -radius * 0.4, radius * 0.1, 0, 0, radius);
  body.addColorStop(0, "rgba(255,255,255,0.75)");
  body.addColorStop(0.35, "rgba(120,160,190,0.25)");
  body.addColorStop(1, "rgba(0,0,0,0.65)");
  context.fillStyle = body;
  context.beginPath();
  context.arc(0, 0, radius, 0, Math.PI * 2);
  context.fill();
  context.strokeStyle = rain.color;
  context.globalAlpha = opacity * 0.9;
  context.lineWidth = Math.max(0.6, radius * 0.22);
  context.beginPath();
  context.arc(0, 0, radius * 0.82, Math.PI * 0.15, Math.PI * 0.85);
  context.stroke();
  context.restore();
}

function drawStreaks(context) {
  context.strokeStyle = rain.color;
  context.globalAlpha = 0.08;
  context.lineWidth = 1;
  context.beginPath();
  rain.streaks.forEach((streak) => {
    context.moveTo(streak.x, streak.y);
    context.lineTo(streak.x - streak.length * 0.08, streak.y + streak.length);
  });
  context.stroke();
  context.globalAlpha = 1;
}

function moveStreaks() {
  rain.streaks.forEach((streak) => {
    streak.y += streak.speed;
    if (streak.y > rain.height) Object.assign(streak, newStreak(), { y: -streak.length });
  });
}

function moveRunners(now) {
  rain.runners.forEach((runner) => {
    runner.speed = Math.min(runner.speed * 1.012, 6);
    runner.y += runner.speed;
    runner.x += Math.sin(runner.y * 0.05) * 0.3;
    if (runner.y - runner.lastTrail > RAIN.trailGap) {
      rain.drops.push(newDrop(runner.x + random(-1, 1), runner.y - runner.radius * 2, random(0.6, 1.4), RAIN.trailLifeMs));
      runner.lastTrail = runner.y;
    }
    if (runner.y > rain.height + 20) Object.assign(runner, newRunner(), { y: random(-200, 0), lastTrail: 0 });
  });
  rain.drops = rain.drops.filter((drop) => now - drop.born < drop.life);
}

function drawRain(now) {
  const context = rain.context;
  context.clearRect(0, 0, rain.width, rain.height);
  drawStreaks(context);
  rain.drops.forEach((drop) => {
    const opacity = drop.life === Infinity ? 1 : Math.max(0, 1 - (now - drop.born) / drop.life);
    drawGlassDrop(context, drop.x, drop.y, drop.radius, 1.1, opacity);
  });
  rain.runners.forEach((runner) => drawGlassDrop(context, runner.x, runner.y, runner.radius, 1.45, 1));
}

function rainLoop(now) {
  if (rain.moving) {
    moveStreaks();
    moveRunners(now);
  }
  drawRain(now);
  if (rain.moving) requestAnimationFrame(rainLoop);
}

function startRain() {
  const canvas = byId("rain");
  rain.context = canvas.getContext("2d");
  rain.moving = !window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  resizeRain(canvas);
  window.addEventListener("resize", () => {
    resizeRain(canvas);
    if (!rain.moving) drawRain(performance.now());
  });
  requestAnimationFrame(rainLoop);
}

// --- REIME: one window per vowel on a free canvas (drag, zoom, lines) -------------------

function isRhymeVowel(word, index) {
  return RHYME_VOWELS.includes(word[index]) && !(word[index] === "u" && word[index - 1] === "q");
}

// rhymeKey is the word from its last vowel group to the end: Nacht -> acht, Haus -> aus.
function rhymeKey(word) {
  const low = word.toLowerCase();
  let index = low.length - 1;
  while (index >= 0 && !isRhymeVowel(low, index)) index--;
  while (index > 0 && isRhymeVowel(low, index - 1)) index--;
  return index < 0 ? low : low.slice(index);
}

// rhymeFamilies groups words by rhyme key, largest family first; Nacht/nacht count once.
function rhymeFamilies(words) {
  const families = new Map();
  const seen = new Set();
  words.forEach((word) => {
    const low = word.toLowerCase();
    if (seen.has(low)) return;
    seen.add(low);
    const key = rhymeKey(word);
    if (!families.has(key)) families.set(key, []);
    families.get(key).push(word);
  });
  families.forEach((list) => list.sort((a, b) => a.localeCompare(b, "de")));
  return [...families].sort((a, b) => b[1].length - a[1].length || a[0].localeCompare(b[0], "de"));
}

// matchFamilies keeps families whose key starts with the query's key, exact rhyme first.
function matchFamilies(families, query) {
  const key = query ? rhymeKey(query) : "";
  if (!key) return families;
  return families.filter(([k]) => k.startsWith(key)).sort((a, b) => (b[0] === key) - (a[0] === key));
}

function rhymeWindow(list) {
  const classOf = new Map(Object.entries(list.classes).flatMap(([cls, words]) => words.map((word) => [word, cls])));
  const families = { all: rhymeFamilies(list.words) };
  RHYME_CLASSES.slice(1).forEach(([cls]) => { families[cls] = rhymeFamilies(list.classes[cls]); });
  const el = byId("rhyme-win").content.firstElementChild.cloneNode(true);
  el.dataset.id = list.id;
  el.querySelector(".win-vowel").textContent = list.vowel;
  return { list, classOf, families, el, body: el.querySelector(".win-body"), count: el.querySelector(".win-count") };
}

function familyBlock(win, [key, words]) {
  const block = element("section", "fam");
  const head = element("h3", "", `-${key}`);
  head.appendChild(element("small", "", String(words.length)));
  block.appendChild(head);
  const row = element("p");
  words.forEach((word) => {
    const button = element("button", "w", word);
    button.type = "button";
    button.dataset.pos = win.classOf.get(word) || "other";
    row.appendChild(button);
  });
  block.appendChild(row);
  return block;
}

function drawRhymeWindow(win, query) {
  const shown = matchFamilies(win.families[rhymes.cls], query);
  const words = shown.reduce((sum, [, list]) => sum + list.length, 0);
  win.body.replaceChildren(...(shown.length ? shown.map((family) => familyBlock(win, family)) : [element("p", "none", TEXT.rhymeNone)]));
  win.body.scrollTop = 0;
  win.count.textContent = TEXT.rhymeCount(words, query);
  win.el.classList.toggle("is-empty", shown.length === 0);
  return words;
}

function drawRhymes() {
  const query = byId("rhyme-query").value.trim();
  const total = rhymes.wins.reduce((sum, win) => sum + drawRhymeWindow(win, query), 0);
  setText("rhyme-hint", query ? TEXT.rhymeHits(total) : TEXT.rhymeHelp);
}

function classButton([cls, label]) {
  const button = element("button", "chip", "");
  button.type = "button";
  button.setAttribute("aria-pressed", String(cls === rhymes.cls));
  if (cls !== "all") button.appendChild(element("i", "dot", "")).dataset.pos = cls;
  button.append(label);
  button.addEventListener("click", () => {
    rhymes.cls = cls;
    byId("rhyme-classes").querySelectorAll("button").forEach((item) => item.setAttribute("aria-pressed", String(item === button)));
    drawRhymes();
  });
  return button;
}

// jumpButton opens a closed or collapsed window and centers it; pressed = window is on the canvas.
function jumpButton(win) {
  const button = element("button", "chip", win.list.vowel);
  button.type = "button";
  button.dataset.id = win.list.id;
  button.title = TEXT.rhymeJump;
  button.addEventListener("click", () => {
    rhymes.canvas.open(win.el);
    rhymes.canvas.focus(win.el);
  });
  return button;
}

function markJumpButtons() {
  rhymes.wins.forEach((win) => {
    const button = byId("rhyme-jump").querySelector(`[data-id="${win.list.id}"]`);
    if (button) button.setAttribute("aria-pressed", String(!rhymes.canvas.isClosed(win.el)));
  });
}

function showEdges({ status, count, result }) {
  const base = TEXT.rhymeEdges(count);
  setText("rhyme-edges", RHYME_EDGE_STATE[status] || (RHYME_EDGE_RESULT[result] ? `${base} · ${RHYME_EDGE_RESULT[result]}` : base));
  byId("rhyme-edges-clear").disabled = count === 0;
}

function connectRhymes() {
  const input = byId("rhyme-query");
  input.addEventListener("input", () => {
    clearTimeout(rhymes.timer);
    rhymes.timer = setTimeout(drawRhymes, RHYME_INPUT_DELAY_MS);
  });
  byId("rhyme-world").addEventListener("click", (event) => {
    const word = event.target.closest(".w");
    if (!word) return;
    input.value = word.textContent;
    drawRhymes();
  });
  byId("rhyme-line").addEventListener("change", (event) => rhymes.canvas?.setLineStyle(event.target.value));
  byId("rhyme-edges-clear").addEventListener("click", () => rhymes.canvas?.clearEdges());
  byId("rhyme-zoom").addEventListener("click", (event) => {
    const zoom = event.target.closest("button")?.dataset.zoom;
    if (!rhymes.canvas || !zoom) return;
    if (zoom === "fit") rhymes.canvas.fit();
    else rhymes.canvas.zoomBy(zoom === "in" ? RHYME_ZOOM_STEP : 1 / RHYME_ZOOM_STEP);
  });
}

function placeRhymeWindows() {
  const world = byId("rhyme-world");
  world.replaceChildren(...rhymes.wins.map((win) => win.el));
  rhymes.wins.forEach((win, index) => {
    rhymes.canvas.add(win.el, (index % RHYME_COLUMNS) * RHYME_GAP.x, Math.floor(index / RHYME_COLUMNS) * RHYME_GAP.y);
  });
  rhymes.canvas.onEdges(showEdges);
  rhymes.canvas.onWindows(markJumpButtons);
  markJumpButtons();
}

async function loadRhymes() {
  if (rhymes.canvas) {
    rhymes.canvas.refresh();
    return;
  }
  if (rhymes.loading) return;
  rhymes.loading = true;
  let lists;
  try {
    lists = await getJSON(API.rhymes);
  } catch (error) {
    showMessage("rhyme-message", error.message, true);
    rhymes.loading = false;
    return;
  }
  const bar = byId("rhyme-bar");
  rhymes.canvas = window.createCanvas(byId("rhyme-viewport"), byId("rhyme-world"), byId("rhyme-map"), { top: () => bar.getBoundingClientRect().bottom });
  rhymes.wins = lists.map(rhymeWindow);
  byId("rhyme-classes").replaceChildren(...RHYME_CLASSES.map(classButton));
  byId("rhyme-jump").replaceChildren(...rhymes.wins.map(jumpButton));
  drawRhymes();
  placeRhymeWindows();
  rhymes.canvas.fit();
}

// --- Start ----------------------------------------------------------------------------

function start() {
  drawWolf();
  drawTitle();
  startRain();
  applyTheme(storedTheme());
  byId("theme").addEventListener("click", () => applyTheme(nextTheme(document.documentElement.dataset.theme)));
  connectPanels();
  connectForms();
  connectRhymes();
  window.addEventListener("resize", () => view.cockpit && drawActivity(byId("activity"), view.cockpit.system.activity));
  refresh();
  setInterval(refresh, REFRESH_MS);
}

start();
