/* Explorer + editor. Go (explorer.go → internal/workspace) is the only filesystem authority. */
(() => {
  'use strict';

  const METHODS = ['Workspace', 'PickWorkspace', 'ListDir', 'ReadFile', 'WriteFile', 'CreateEntry', 'MoveEntry', 'TrashEntry'];
  const STORE_EXPANDED = 'lykos.explorer.expanded';

  const treeNode = document.getElementById('explorer-tree');
  const rootLabel = document.getElementById('explorer-root');
  const cockpitView = document.getElementById('station-content');
  const editorView = document.getElementById('editor-view');
  const tabsNode = document.getElementById('editor-tabs');
  const editorBody = document.getElementById('editor-body');
  const crumb = document.getElementById('topbar-station');
  const toast = document.getElementById('toast');
  const cockpitLink = document.getElementById('cockpit-link');

  let api = null;
  let root = '';
  const children = new Map();          // folder path → entries
  const expanded = new Set(loadExpanded());
  let selected = '';
  let editing = null;                  // { mode: 'new-file'|'new-dir'|'rename', parent, path }
  let menu = null;
  const tabs = [];                     // { path, text, hash, eol, dirty }
  let activeTab = null;
  let view = 'cockpit';
  let armedDelete = '';

  // ---- small helpers (one job each) ----------------------------------------
  function el(tag, attributes = {}, ...kids) {
    const node = document.createElement(tag);
    for (const [key, value] of Object.entries(attributes)) {
      if (value === undefined || value === null || value === false) continue;
      if (key === 'class') node.className = value;
      else if (key.startsWith('on')) node.addEventListener(key.slice(2), value);
      else node.setAttribute(key, value === true ? '' : String(value));
    }
    kids.flat(Infinity).forEach(kid => { if (kid !== null && kid !== undefined && kid !== false) node.append(kid instanceof Node ? kid : document.createTextNode(String(kid))); });
    return node;
  }
  function notify(message, kind = 'success') { toast.dataset.kind = kind; toast.textContent = message; toast.hidden = false; }
  function errorText(error) { return error instanceof Error ? error.message : typeof error === 'string' ? error : 'Unbekannter Fehler.'; }
  async function call(operation, success) {
    try {
      const result = await operation();
      if (success) notify(success);
      return result;
    } catch (error) {
      notify(errorText(error), 'error');
      return undefined;
    }
  }
  function parentOf(path) { const index = path.lastIndexOf('/'); return index < 0 ? '' : path.slice(0, index); }
  function nameOf(path) { return path.slice(path.lastIndexOf('/') + 1); }
  function join(parent, name) { return parent ? `${parent}/${name}` : name; }
  function within(base, path) { return path === base || path.startsWith(`${base}/`); }
  function rebase(path, from, to) { return path === from ? to : to + path.slice(from.length); }
  function loadExpanded() { try { return JSON.parse(localStorage.getItem(STORE_EXPANDED) || '[]'); } catch { return []; } }
  function saveExpanded() { localStorage.setItem(STORE_EXPANDED, JSON.stringify([...expanded])); }
  function entryAt(path) { return (children.get(parentOf(path)) || []).find(entry => entry.path === path); }

  // ---- tree data -------------------------------------------------------------
  async function load(path) {
    const entries = await api.ListDir(path);
    children.set(path, entries);
    return entries;
  }
  async function reloadVisible() {
    children.clear();
    await call(() => load(''));
    for (const path of [...expanded].sort()) {
      if (!children.has(parentOf(path))) { expanded.delete(path); continue; }
      const ok = await call(() => load(path));
      if (ok === undefined) expanded.delete(path);
    }
    saveExpanded();
    renderTree();
  }
  async function toggle(path) {
    if (expanded.has(path)) { expanded.delete(path); }
    else {
      if (!children.has(path) && (await call(() => load(path))) === undefined) return;
      expanded.add(path);
    }
    saveExpanded();
    renderTree();
  }
  function collapseAll() { expanded.clear(); saveExpanded(); renderTree(); }

  // ---- tree rendering --------------------------------------------------------
  function renderTree() {
    if (!root) {
      treeNode.replaceChildren(el('div', { class: 'tree-empty' }, el('p', {}, 'Kein Arbeitsordner geöffnet.'), el('button', { class: 'button compact', type: 'button', onclick: pickRoot }, 'Ordner öffnen')));
      return;
    }
    const rows = [];
    if (editing && editing.parent === '' && editing.mode !== 'rename') rows.push(inputRow(0));
    renderLevel('', 0, rows);
    treeNode.replaceChildren(...rows);
    const input = treeNode.querySelector('.tree-input');
    if (input) { input.focus(); input.select(); }
  }
  function renderLevel(path, depth, rows) {
    for (const entry of children.get(path) || []) {
      rows.push(editing && editing.mode === 'rename' && editing.path === entry.path ? inputRow(depth, entry.name) : entryRow(entry, depth));
      if (entry.dir && expanded.has(entry.path)) {
        if (editing && editing.parent === entry.path && editing.mode !== 'rename') rows.push(inputRow(depth + 1));
        renderLevel(entry.path, depth + 1, rows);
      }
    }
  }
  function entryRow(entry, depth) {
    const open = entry.dir && expanded.has(entry.path);
    const dirty = tabs.some(tab => tab.path === entry.path && tab.dirty);
    return el('div', {
      class: `tree-row${entry.path === selected ? ' selected' : ''}${entry.dir ? ' dir' : ''}`,
      style: `padding-left:${8 + depth * 14}px`, draggable: 'true', title: entry.path, 'data-path': entry.path,
      role: 'treeitem', 'aria-expanded': entry.dir ? String(open) : undefined, tabindex: '-1',
      onclick: () => activate(entry), oncontextmenu: event => openMenu(event, entry),
      ondragstart: event => { event.dataTransfer.setData('text/lykos-path', entry.path); event.dataTransfer.effectAllowed = 'move'; },
      ondragover: event => dragOver(event, entry), ondragleave: event => event.currentTarget.classList.remove('drop'),
      ondrop: event => drop(event, entry.dir ? entry.path : parentOf(entry.path))
    }, el('span', { class: 'tree-chevron' }, entry.dir ? (open ? '▾' : '▸') : ''), el('span', { class: 'tree-icon' }, entry.dir ? '■' : '·'),
    el('span', { class: 'tree-name' }, entry.name), dirty ? el('span', { class: 'tree-dirty', title: 'Ungespeichert' }, '●') : null);
  }
  function inputRow(depth, value = '') {
    const input = el('input', { class: 'tree-input', value, 'aria-label': 'Name eingeben', spellcheck: 'false',
      onkeydown: event => { if (event.key === 'Enter') commitInput(input.value); if (event.key === 'Escape') cancelInput(); },
      onblur: () => cancelInput() });
    input.value = value;
    return el('div', { class: 'tree-row editing', style: `padding-left:${8 + depth * 14}px` }, el('span', { class: 'tree-chevron' }, ''), el('span', { class: 'tree-icon' }, editing && editing.mode === 'new-dir' ? '■' : '·'), input);
  }

  // ---- selection / activation ---------------------------------------------------
  function activate(entry) {
    selected = entry.path;
    if (entry.dir) toggle(entry.path); else { renderTree(); openFile(entry.path); }
  }
  function targetFolder() {
    if (!selected) return '';
    const entry = entryAt(selected);
    return entry && entry.dir ? entry.path : parentOf(selected);
  }

  // ---- create / rename -----------------------------------------------------------
  async function startCreate(mode, parent = targetFolder()) {
    closeMenu();
    if (!root) return;
    if (parent && !expanded.has(parent)) { if ((await call(() => load(parent))) === undefined) return; expanded.add(parent); saveExpanded(); }
    editing = { mode, parent };
    renderTree();
  }
  function startRename(path) { closeMenu(); editing = { mode: 'rename', path, parent: parentOf(path) }; renderTree(); }
  function cancelInput() { if (!editing) return; editing = null; renderTree(); }
  async function commitInput(name) {
    const job = editing;
    editing = null;
    name = name.trim();
    if (!job || !name) { renderTree(); return; }
    if (job.mode === 'rename') {
      if (name !== nameOf(job.path)) await moveTo(job.path, join(job.parent, name));
      else renderTree();
      return;
    }
    const path = join(job.parent, name);
    const created = await call(() => api.CreateEntry({ path, dir: job.mode === 'new-dir' }), `${job.mode === 'new-dir' ? 'Ordner' : 'Datei'} angelegt: ${path}`);
    await reloadVisible();
    if (created) { selected = path; renderTree(); if (!created.dir) openFile(path); }
  }

  // ---- move / drag & drop -------------------------------------------------------
  async function moveTo(from, to) {
    const moved = await call(() => api.MoveEntry({ from, to }), `Verschoben: ${from} → ${to}`);
    if (moved) {
      tabs.forEach(tab => { if (within(from, tab.path)) tab.path = rebase(tab.path, from, to); });
      [...expanded].forEach(path => { if (within(from, path)) { expanded.delete(path); expanded.add(rebase(path, from, to)); } });
      selected = to;
      renderTabs();
    }
    await reloadVisible();
  }
  function dragOver(event, entry) {
    if (!event.dataTransfer.types.includes('text/lykos-path')) return;
    event.preventDefault();
    event.stopPropagation();
    event.dataTransfer.dropEffect = 'move';
    if (entry && entry.dir) event.currentTarget.classList.add('drop');
  }
  function drop(event, folder) {
    event.preventDefault();
    event.stopPropagation();
    treeNode.querySelectorAll('.drop').forEach(node => node.classList.remove('drop'));
    const from = event.dataTransfer.getData('text/lykos-path');
    if (!from) return;
    const to = join(folder, nameOf(from));
    if (to === from || within(from, folder)) return;
    moveTo(from, to);
  }

  // ---- trash ----------------------------------------------------------------------
  async function trash(path) {
    closeMenu();
    const target = await call(() => api.TrashEntry(path), `In Papierkorb: ${path}`);
    if (target === undefined) return;
    for (let i = tabs.length - 1; i >= 0; i--) if (within(path, tabs[i].path)) closeTab(tabs[i], true);
    if (within(path, selected)) selected = '';
    await reloadVisible();
  }

  // ---- context menu ---------------------------------------------------------------
  function openMenu(event, entry) {
    event.preventDefault();
    closeMenu();
    selected = entry ? entry.path : '';
    renderTree();
    const folder = entry ? (entry.dir ? entry.path : parentOf(entry.path)) : '';
    const items = [['Neue Datei', () => startCreate('new-file', folder)], ['Neuer Ordner', () => startCreate('new-dir', folder)]];
    if (entry) {
      items.push(['Umbenennen  F2', () => startRename(entry.path)]);
      items.push(['Pfad kopieren', () => { navigator.clipboard.writeText(entry.path); closeMenu(); notify(`Kopiert: ${entry.path}`); }]);
      items.push(['In Papierkorb  Entf', null]);
    }
    menu = el('div', { class: 'context-menu', role: 'menu', style: `left:${event.clientX}px;top:${event.clientY}px` },
      items.map(([label, action]) => {
        const item = el('button', { type: 'button', role: 'menuitem', class: action ? '' : 'danger' }, label);
        item.addEventListener('click', clickEvent => {
          clickEvent.stopPropagation();
          if (action) { action(); return; }
          if (item.dataset.armed) trash(entry.path);
          else { item.dataset.armed = '1'; item.textContent = 'Wirklich? Nochmal klicken'; }
        });
        return item;
      }));
    document.body.append(menu);
    const box = menu.getBoundingClientRect();
    if (box.bottom > innerHeight) menu.style.top = `${Math.max(4, innerHeight - box.height - 4)}px`;
    if (box.right > innerWidth) menu.style.left = `${Math.max(4, innerWidth - box.width - 4)}px`;
  }
  function closeMenu() { if (menu) { menu.remove(); menu = null; } }

  // ---- editor tabs ------------------------------------------------------------------
  async function openFile(path) {
    let tab = tabs.find(item => item.path === path);
    if (!tab) {
      const file = await call(() => api.ReadFile(path));
      if (!file) return;
      tab = { path: file.path, text: file.text, hash: file.hash, eol: file.eol, size: file.size, dirty: false };
      tabs.push(tab);
    }
    activeTab = tab;
    showView('editor');
  }
  async function saveTab(tab = activeTab) {
    if (!tab || !tab.dirty) return;
    const saved = await call(() => api.WriteFile({ path: tab.path, text: tab.text, base_hash: tab.hash, eol: tab.eol }), `Gespeichert: ${tab.path}`);
    if (!saved) return;
    Object.assign(tab, { text: saved.text, hash: saved.hash, eol: saved.eol, size: saved.size, dirty: false });
    const status = editorBody.querySelector('.editor-status');
    if (tab === activeTab && status) status.textContent = statusText(tab);
    renderTabs();
    renderTree();
  }
  async function reloadTab(tab = activeTab) {
    const file = await call(() => api.ReadFile(tab.path), `Neu geladen: ${tab.path}`);
    if (!file) return;
    Object.assign(tab, { text: file.text, hash: file.hash, eol: file.eol, size: file.size, dirty: false });
    renderEditor();
  }
  function closeTab(tab, force = false) {
    if (tab.dirty && !force) { notify(`Ungespeichert: ${tab.path}. Erst speichern oder mit Shift+Klick verwerfen.`, 'error'); return; }
    tabs.splice(tabs.indexOf(tab), 1);
    if (activeTab === tab) activeTab = tabs[tabs.length - 1] || null;
    if (!activeTab) showView('cockpit'); else renderEditor();
    renderTree();
  }
  function renderTabs() {
    tabsNode.replaceChildren(...tabs.map(tab => el('div', { class: `editor-tab${tab === activeTab ? ' active' : ''}`, title: tab.path, onclick: () => { activeTab = tab; renderEditor(); } },
      el('span', {}, nameOf(tab.path)), tab.dirty ? el('span', { class: 'tree-dirty' }, '●') : null,
      el('button', { type: 'button', class: 'tab-close', 'aria-label': `${tab.path} schließen`, onclick: event => { event.stopPropagation(); closeTab(tab, event.shiftKey); } }, '×'))));
  }
  function statusText(tab) { return `${tab.eol.toUpperCase()} · UTF-8 · ${tab.size} Bytes · sha256 ${tab.hash.slice(0, 12)}`; }
  function renderEditor() {
    renderTabs();
    if (!activeTab) { editorBody.replaceChildren(); return; }
    const tab = activeTab;
    crumb.textContent = tab.path;
    const status = el('span', { class: 'editor-status' }, statusText(tab));
    const area = el('textarea', { class: 'editor-area', spellcheck: 'false', wrap: 'off', 'aria-label': `Inhalt von ${tab.path}` });
    area.value = tab.text;
    area.addEventListener('input', () => {
      tab.text = area.value;
      if (!tab.dirty) { tab.dirty = true; renderTabs(); renderTree(); }
    });
    area.addEventListener('keydown', event => {
      if (event.key === 'Tab' && !event.ctrlKey) {
        event.preventDefault();
        area.setRangeText('\t', area.selectionStart, area.selectionEnd, 'end');
        area.dispatchEvent(new Event('input'));
      }
    });
    editorBody.replaceChildren(el('div', { class: 'editor-bar' }, el('code', { class: 'editor-path' }, tab.path), status,
      el('div', { class: 'editor-actions' },
        el('button', { class: 'button compact', type: 'button', onclick: () => reloadTab(tab) }, 'Neu laden'),
        el('button', { class: 'button compact', type: 'button', onclick: () => saveTab(tab) }, 'Speichern · Strg+S'))), area);
    area.focus();
  }

  // ---- views -------------------------------------------------------------------------
  function showView(next) {
    view = next;
    cockpitView.hidden = next !== 'cockpit';
    editorView.hidden = next !== 'editor';
    cockpitLink.classList.toggle('active', next === 'cockpit');
    if (next === 'editor') renderEditor(); else crumb.textContent = 'Messen über Zeit';
  }

  // ---- workspace -----------------------------------------------------------------------
  async function pickRoot() {
    const info = await call(() => api.PickWorkspace());
    if (!info || !info.root || info.root === root) return;
    if (tabs.some(tab => tab.dirty)) notify('Achtung: ungespeicherte Tabs gehören zum alten Ordner.', 'error');
    tabs.length = 0; activeTab = null; expanded.clear(); saveExpanded(); selected = '';
    setRoot(info.root);
    showView('cockpit');
    await reloadVisible();
    notify(`Arbeitsordner: ${info.root}`);
  }
  function setRoot(path) {
    root = path;
    rootLabel.textContent = path ? nameOf(path.replaceAll('\\', '/')) : '—';
    rootLabel.title = path;
  }

  // ---- wiring ------------------------------------------------------------------------------
  function wire() {
    document.getElementById('explorer-open').addEventListener('click', pickRoot);
    document.getElementById('explorer-new-file').addEventListener('click', () => startCreate('new-file'));
    document.getElementById('explorer-new-dir').addEventListener('click', () => startCreate('new-dir'));
    document.getElementById('explorer-refresh').addEventListener('click', reloadVisible);
    document.getElementById('explorer-collapse').addEventListener('click', collapseAll);
    cockpitLink.addEventListener('click', () => showView('cockpit'));
    treeNode.addEventListener('contextmenu', event => { if (event.target === treeNode && root) openMenu(event, null); });
    treeNode.addEventListener('dragover', event => dragOver(event, null));
    treeNode.addEventListener('drop', event => drop(event, ''));
    document.addEventListener('click', event => { if (menu && !menu.contains(event.target)) closeMenu(); });
    document.addEventListener('keydown', event => {
      if (event.key === 'Escape') closeMenu();
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 's' && view === 'editor') { event.preventDefault(); saveTab(); }
      if (document.activeElement && ['INPUT', 'TEXTAREA', 'SELECT'].includes(document.activeElement.tagName)) return;
      if (event.key === 'F2' && selected) { event.preventDefault(); startRename(selected); }
      if (event.key === 'Delete' && selected) {
        event.preventDefault();
        if (armedDelete === selected) { armedDelete = ''; trash(selected); return; }
        armedDelete = selected;
        notify(`Entf nochmal drücken: ${selected} in den Papierkorb.`);
        setTimeout(() => { armedDelete = ''; }, 3000);
      }
    });
    window.addEventListener('beforeunload', event => { if (tabs.some(tab => tab.dirty)) event.preventDefault(); });
  }

  async function bindings() {
    const deadline = performance.now() + 5000;
    while (performance.now() < deadline) {
      const binding = window.go && window.go.main && window.go.main.App;
      if (binding && METHODS.every(method => typeof binding[method] === 'function')) return binding;
      await new Promise(resolve => setTimeout(resolve, 50));
    }
    throw new Error('Explorer-Bindings fehlen.');
  }

  async function start() {
    wire();
    try { api = await bindings(); }
    catch (error) { treeNode.replaceChildren(el('p', { class: 'tree-empty' }, errorText(error))); return; }
    const info = await call(() => api.Workspace());
    if (info && info.root && !info.missing) { setRoot(info.root); await reloadVisible(); }
    else { if (info && info.missing) notify(`Arbeitsordner fehlt: ${info.root}`, 'error'); setRoot(''); renderTree(); }
  }
  start();
})();
