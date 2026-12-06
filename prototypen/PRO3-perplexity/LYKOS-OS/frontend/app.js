"use strict";
const API = () => window.go.main.API;
const EMPTY = "—";
const view = document.getElementById("view");
const menu = document.getElementById("menu");
const esc = s => String(s ?? EMPTY).replace(/[&<>"']/g, c => ({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));

function phBlock(p) {
  return `<div class="ph"><b>${esc(p.id)} · GEPLANT</b> — ${esc(p.title)}<br>${esc(p.purpose)}<br>Ticket: <a href="#" onclick="return false">${esc(p.ticket)}</a><br><span class="empty">${EMPTY} (keine Daten)</span></div>`;
}
function eventTable(events) {
  if (!events.length) return `<p class="empty">${EMPTY} keine Ereignisse</p>`;
  const rows = events.map(e => `<tr><td>${esc(e.timestamp)}</td><td>${esc(e.source)}</td><td>${esc(e.event_type)}</td><td class="${esc(e.status)}">${esc(e.status)}</td><td>${esc(e.correlation_id)}</td><td>${esc(e.duration_ms)}</td><td>${esc(e.message)}</td></tr>`).join("");
  return `<table><tr><th>timestamp</th><th>source</th><th>event_type</th><th>status</th><th>correlation_id</th><th>duration_ms</th><th>message</th></tr>${rows}</table>`;
}
async function safe(fn) { try { return await fn(); } catch (e) { return { __err: String(e) }; } }

const renderers = {
  async cockpit() {
    const [info, usage, ev] = await Promise.all([safe(() => API().GetInfo()), safe(() => API().GetUsage()), safe(() => API().ListEvents(8))]);
    if (info.__err || usage.__err || ev.__err) return `<p class="error">Core nicht erreichbar: ${esc(info.__err || usage.__err || ev.__err)}</p>`;
    return `<div class="grid"><div class="panel"><h2>LETZTE EREIGNISSE</h2>${eventTable(ev)}</div>
    <div class="panel"><h2>NUTZUNG</h2>App-Starts: ${usage.app_starts}<br>Signal ok: ${usage.signals_ok}<br>Signalfehler: ${usage.signal_errors}<br><br>Core: ${info.online ? "ONLINE" : "UNKNOWN"}<br>${esc(info.data_path)}</div></div>`;
  },
  async signalfluss() {
    setTimeout(() => {
      document.getElementById("go").onclick = async () => {
        const r = await safe(() => API().SubmitSignal(document.getElementById("sig").value));
        document.getElementById("res").textContent = r.__err ? r.__err : `${r.accepted ? "OK" : "FEHLER"}: ${r.message} [${r.correlation_id}]`;
      };
    }, 0);
    return `<div class="panel"><h2>SIGNALFLUSS: Signal → Validierung → Verarbeitung → Ergebnis</h2><input id="sig" placeholder="Signal testen …" maxlength="2000"> <button id="go">VERARBEITEN</button><p id="res" class="empty">${EMPTY}</p></div>`;
  },
  async ereignisse() {
    const ev = await safe(() => API().ListEvents(200));
    return `<div class="panel"><h2>EREIGNISSE (letzte 200)</h2>${ev.__err ? `<p class="error">${esc(ev.__err)}</p>` : eventTable(ev)}</div>`;
  },
  async einstellungen() {
    const info = await safe(() => API().GetInfo());
    return `<div class="panel"><h2>CORE-INFO (nur lesen)</h2>${info.__err ? esc(info.__err) : `Name: ${esc(info.app_name)}<br>Session: ${esc(info.session_id)}<br>Datenpfad: ${esc(info.data_path)}`}</div>`;
  },
};

async function show(area) {
  document.querySelectorAll("#menu a").forEach(a => a.classList.toggle("on", a.dataset.id === area.id));
  const r = await safe(() => API().RecordNavigation(area.id));
  const head = `<h1>${esc(area.name.toUpperCase())}</h1><p class="empty">${esc(area.purpose)}</p>`;
  if (r?.__err) { view.innerHTML = head + `<p class="error">Core nicht erreichbar: ${esc(r.__err)}</p>`; return; }
  const body = renderers[area.id] ? await renderers[area.id]() : `<div class="panel"><h2>${esc(area.name)} · Layout-Gerüst</h2><p class="empty">${EMPTY} leer</p></div>`;
  view.innerHTML = head + body + `<h2>GEPLANT</h2>` + area.ph.map(phBlock).join("");
}
window.AREAS.forEach(a => {
  const el = document.createElement("a"); el.textContent = a.name; el.dataset.id = a.id; el.onclick = () => show(a); menu.appendChild(el);
});
window.addEventListener("load", () => setTimeout(() => show(window.AREAS[0]), 100));
