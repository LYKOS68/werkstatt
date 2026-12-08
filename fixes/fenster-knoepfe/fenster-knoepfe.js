"use strict";
// fenster-knoepfe.js — LYKOS-FIX "fenster-knoepfe", eigenständig, ohne Abhängigkeiten.
// Gibt jedem Fenster − / + (einklappen) und × (schließen); geschlossene Fenster kommen über die
// Leiste unten rechts zurück. Zustand bleibt nach Neustart (localStorage).
// Welche Elemente Fenster sind: data-fenster am <script>-Tag, Standard ".win".
// Fenster, deren Kopf schon .win-ctls hat (eigene Engine), werden nicht angefasst.
// Jede Änderung meldet das Ereignis "fenster:change" am Fenster (z. B. für Canvas-Linien).
(() => {
  const script = document.currentScript;
  const SELECTOR = script?.dataset.fenster || ".win";
  const HEAD = ".win-head, header, h2, h3";
  const KEY = `fenster-knoepfe:${location.pathname}`;
  const state = (() => { try { return JSON.parse(localStorage.getItem(KEY)) ?? {}; } catch { return {}; } })();
  const save = () => { try { localStorage.setItem(KEY, JSON.stringify(state)); } catch {} };
  const names = new Map();
  let dock = null;

  const css = `
.fk-ctls { display: inline-flex; gap: 4px; margin-left: auto; }
.fk-ctl { width: 24px; height: 24px; padding: 0; font: inherit; font-size: 15px; line-height: 1; cursor: pointer;
  color: var(--accent-light, #cfe); background: rgba(0,0,0,.45); border: 1px solid var(--accent, #3cc4ff); }
.fk-ctl:hover, .fk-ctl:focus-visible { outline: none; border-color: var(--accent-light, #fff); }
.fk-closed { display: none !important; }
.fk-collapsed { height: auto !important; min-height: 0 !important; }
.fk-collapsed > :not(.fk-head):not(.anchor) { display: none !important; }
.fk-dock { position: fixed; right: 12px; bottom: 12px; z-index: 99; display: flex; flex-wrap: wrap; gap: 4px; align-items: center;
  padding: 6px 8px; font-size: 11px; color: var(--accent-light, #cfe); background: rgba(1,5,9,.9); border: 1px dashed var(--accent, #3cc4ff); }
.fk-dock button { font: inherit; padding: 4px 8px; cursor: pointer; color: inherit; background: rgba(0,0,0,.5); border: 1px solid var(--accent, #3cc4ff); }`;

  const idOf = (el, index) => el.id || el.dataset.id || el.dataset.fensterId || (el.dataset.fensterId = `fenster-${index}`);
  const titleOf = (el, head) => (head.querySelector(".win-vowel, .title, h2, h3") || head).textContent.trim().slice(0, 24) || "Fenster";

  const button = (ctl, label, title) => {
    const b = document.createElement("button");
    b.type = "button";
    b.className = "fk-ctl";
    b.dataset.ctl = ctl;
    b.textContent = label;
    b.title = title;
    b.setAttribute("aria-label", title);
    return b;
  };

  const drawDock = () => {
    const closed = [...names].filter(([id]) => state[id]?.closed);
    if (!closed.length) { dock?.remove(); dock = null; return; }
    if (!dock) { dock = document.createElement("div"); dock.className = "fk-dock"; document.body.append(dock); }
    dock.replaceChildren("GESCHLOSSEN:", ...closed.map(([id, { title }]) => {
      const b = document.createElement("button");
      b.type = "button";
      b.textContent = title;
      b.title = "Wieder öffnen";
      b.addEventListener("click", () => set(id, { closed: false, collapsed: false }));
      return b;
    }));
  };

  const apply = (id) => {
    const entry = names.get(id);
    if (!entry) return;
    const st = state[id] ?? {};
    entry.el.hidden = !!st.closed;
    entry.el.classList.toggle("fk-closed", !!st.closed);
    entry.el.classList.toggle("fk-collapsed", !!st.collapsed);
    entry.min.textContent = st.collapsed ? "+" : "−";
    entry.min.title = st.collapsed ? "Ausklappen" : "Einklappen";
    entry.min.setAttribute("aria-label", entry.min.title);
    entry.min.setAttribute("aria-expanded", String(!st.collapsed));
    entry.el.dispatchEvent(new CustomEvent("fenster:change", { bubbles: true, detail: { id, ...st } }));
  };

  const set = (id, patch) => {
    state[id] = { ...state[id], ...patch };
    save();
    apply(id);
    drawDock();
  };

  // equip returns true when it added buttons, so the dock is only redrawn when something changed.
  const equip = (el, index) => {
    if (el.dataset.fk) return false;
    const head = el.querySelector(HEAD);
    if (!head || head.querySelector(".win-ctls, .fk-ctls")) return false;
    el.dataset.fk = "1";
    const id = idOf(el, index);
    const title = titleOf(el, head);
    head.classList.add("fk-head");
    if (head.parentElement !== el) head.parentElement.classList.add("fk-head");
    const box = document.createElement("span");
    box.className = "fk-ctls";
    const min = button("min", "−", "Einklappen");
    box.append(min, button("close", "×", "Schließen"));
    head.append(box);
    box.addEventListener("pointerdown", (e) => e.stopPropagation());
    box.addEventListener("click", (e) => {
      const ctl = e.target.closest(".fk-ctl")?.dataset.ctl;
      if (ctl === "min") set(id, { collapsed: !state[id]?.collapsed });
      if (ctl === "close") set(id, { closed: true });
    });
    names.set(id, { el, min, title });
    apply(id);
    return true;
  };

  const scan = () => {
    const added = [...document.querySelectorAll(SELECTOR)].map(equip).some(Boolean);
    if (added) drawDock();
  };
  // Own changes (buttons, dock) must not trigger a new scan, else the dock redraws every frame.
  const ours = (m) => (dock && dock.contains(m.target)) || m.target.closest?.(".fk-ctls") ||
    [...m.addedNodes].every((n) => n.nodeType !== 1 || n.classList.contains("fk-ctls") || n.classList.contains("fk-dock"));

  const start = () => {
    const style = document.createElement("style");
    style.textContent = css;
    document.head.append(style);
    scan();
    drawDock();
    let pending = 0;
    new MutationObserver((list) => {
      if (list.every(ours)) return;
      pending ||= requestAnimationFrame(() => { pending = 0; scan(); });
    })
      .observe(document.body, { childList: true, subtree: true });
  };

  document.readyState === "loading" ? document.addEventListener("DOMContentLoaded", start) : start();
})();
