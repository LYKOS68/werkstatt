// App wiring: load data, build windows, connect search and toolbar.
import { getAll, connectAgent } from './api.js'
import { families, match } from './rhyme.js'
import { createCanvas } from './canvas.js'

const $ = s => document.querySelector(s)
const world = $('#world'), statusLine = $('#status'), input = $('#q')
const canvas = createCanvas($('#viewport'), world, $('#map'))
const COLS = 4, GAP_X = 340, GAP_Y = 500
// CLASSES mirrors the API field classes; "all" shows the whole list.
const CLASSES = [['all', 'Alle'], ['noun', 'Nomen'], ['verb', 'Verben'], ['adj', 'Adjektive'], ['other', 'Sonstige']]
const EDGE_STATE = { connecting: 'Ziel-Anker wählen …', detaching: 'Loslassen löst die Kante' }
const EDGE_RESULT = { connected: 'verbunden', released: 'gelöst' }
let cls = 'all'

// html builds one window body as a single string, so each render costs one DOM write per window.
const html = (groups, pos) => groups.length
  ? groups.map(([k, ws]) => `<section class="fam"><h3>-${k}<small>${ws.length}</small></h3><p>${ws.map(w => `<button class="w" data-pos="${pos.get(w)}">${w}</button>`).join('')}</p></section>`).join('')
  : '<p class="none">Kein Reim in dieser Gruppe.</p>'

// createWindow clones the template; data: { vowel, id, count, words, classes }.
// groups holds the rhyme families per class, built once, so switching the class costs no regrouping.
const createWindow = data => {
  const el = $('#win-tpl').content.firstElementChild.cloneNode(true)
  el.dataset.id = data.id
  el.querySelector('.win-vowel').textContent = data.vowel
  const pos = new Map(Object.entries(data.classes).flatMap(([c, ws]) => ws.map(w => [w, c])))
  const groups = { all: families(data.words) }
  for (const [c] of CLASSES.slice(1)) groups[c] = families(data.classes[c])
  return { data, pos, groups, el, body: el.querySelector('.win-body'), count: el.querySelector('.win-count') }
}

// sharedLinks counts words two vowels share (Haus: a and u) and returns { a, b, n } for the canvas.
const sharedLinks = wins => {
  const sets = wins.map(w => new Set(w.data.words.map(s => s.toLowerCase())))
  const links = []
  for (let i = 0; i < wins.length; i++)
    for (let j = i + 1; j < wins.length; j++) {
      let n = 0
      for (const s of sets[i]) if (sets[j].has(s)) n++
      if (n) links.push({ a: wins[i].el, b: wins[j].el, n })
    }
  return links
}

const renderWindows = wins => {
  const q = input.value.trim()
  for (const win of wins) {
    const shown = match(win.groups[cls], q)
    const n = shown.reduce((sum, [, ws]) => sum + ws.length, 0)
    win.body.innerHTML = html(shown, win.pos)
    win.body.scrollTop = 0
    const label = CLASSES.find(([c]) => c === cls)[1]
    win.count.textContent = q ? `${n} Treffer` : cls === 'all' ? `${win.data.count} Wörter` : `${n} ${label}`
    win.el.classList.toggle('is-empty', !shown.length)
  }
}

try {
  const wins = (await getAll()).map(createWindow)
  const frag = document.createDocumentFragment()
  wins.forEach(w => frag.append(w.el))
  world.append(frag)
  wins.forEach((w, i) => canvas.add(w.el, (i % COLS) * GAP_X, Math.floor(i / COLS) * GAP_Y))
  renderWindows(wins)
  canvas.setLinks(sharedLinks(wins))
  canvas.fit()
  statusLine.textContent = 'Ziehen = verschieben · Rad oder zwei Finger = Zoomen · Anker ziehen = Kante · belegter Anker = weiterer Anschluss'

  // Word class filter: one segmented control, same filter for every window.
  const posNav = $('#pos')
  posNav.append(...CLASSES.map(([c, label]) => {
    const b = document.createElement('button')
    b.dataset.pos = c
    b.setAttribute('aria-pressed', c === cls)
    b.innerHTML = c === 'all' ? label : `<i class="dot" data-pos="${c}"></i>${label}`
    return b
  }))
  // onPosClick: delegated on #pos.
  posNav.addEventListener('click', e => {
    const b = e.target.closest('button')
    if (!b) return
    cls = b.dataset.pos
    for (const x of posNav.children) x.setAttribute('aria-pressed', x === b)
    renderWindows(wins)
  })

  // Edge controls: line style for new edges, status from the canvas connection manager.
  const edgeState = $('#edge-state')
  $('#line-style').addEventListener('change', e => canvas.setLineStyle(e.target.value))
  $('#edge-clear').addEventListener('click', () => canvas.clearEdges())
  canvas.onEdges(({ status, count, result }) => {
    const base = `${count} ${count === 1 ? 'Kante' : 'Kanten'}`
    edgeState.textContent = EDGE_STATE[status] ?? (EDGE_RESULT[result] ? `${base} · ${EDGE_RESULT[result]}` : base)
    edgeState.dataset.status = status
    $('#edge-clear').disabled = !count
  })

  // onSearchInput re-renders at most once per frame.
  let frame = 0
  const onSearchInput = () => { frame ||= requestAnimationFrame(() => { frame = 0; renderWindows(wins) }) }
  input.addEventListener('input', onSearchInput)

  // onWordClick: delegated on #world, tapping a word searches its rhymes.
  const onWordClick = e => {
    if (!e.target.matches('.w')) return
    input.value = e.target.textContent
    renderWindows(wins)
  }
  world.addEventListener('click', onWordClick)

  $('#jump').append(...wins.filter(w => !'aeio'.includes(w.data.vowel)).map(w => {
    const b = document.createElement('button')
    b.textContent = w.data.vowel
    b.dataset.id = w.data.id
    return b
  }))
  // onJumpClick: delegated on #jump.
  $('#jump').addEventListener('click', e => {
    const win = wins.find(w => w.data.id === e.target.dataset.id)
    if (win) canvas.focus(win.el)
  })
  const zoom = { in: () => canvas.zoomBy(1.25), out: () => canvas.zoomBy(0.8), fit: () => canvas.fit() }
  // onZoomClick: delegated on .zoom.
  $('.zoom').addEventListener('click', e => zoom[e.target.dataset.zoom]?.())
} catch (err) {
  statusLine.textContent = `Fehler beim Laden: ${err.message}`
}

// Agent chat: independent of the word data, so it also works when the lists fail to load.
// The bridge keeps each chat's history; the page only remembers which chat is open (localStorage).
const CHAT_ID = 'einsilber-chat-id', CHAT_MAX = 300
const RUN_STATE = { running: 'läuft', done: 'fertig', failed: 'Fehler', cancelled: 'abgebrochen' }
const chat = $('#chat'), log = $('#chat-log'), chatInput = $('#chat-input'), chatState = $('#chat-state')
const backendSel = $('#chat-backend'), cancelBtn = $('#chat-cancel')
let entries = [], chatId = null
try { chatId = localStorage.getItem(CHAT_ID) } catch {}

// addEntry appends to the last entry when kind and stream match, so CLI output stays one block per run.
const addEntry = (kind, text) => {
  const last = entries.at(-1)
  if (last && last.kind === kind && (kind === 'stdout' || kind === 'stderr')) {
    last.text += '\n' + text
    log.lastElementChild.textContent = last.text
  } else {
    entries.push({ kind, text })
    const el = document.createElement('pre')
    el.className = `msg msg-${kind}`
    el.textContent = text
    log.append(el)
  }
  if (entries.length > CHAT_MAX) { entries = entries.slice(-CHAT_MAX); log.firstElementChild.remove() }
  log.scrollTop = log.scrollHeight
}

// formatResult turns the agent's JSON answer (prime_directive.md §3) into readable lines; null if it is no such JSON.
const formatResult = text => {
  const i = text.indexOf('{'), j = text.lastIndexOf('}')
  if (i < 0 || j < i) return null
  let r
  try { r = JSON.parse(text.slice(i, j + 1)) } catch { return null }
  if (r?.status === 'error' && r.error) {
    const d = r.error.details && Object.keys(r.error.details).length ? `\n${JSON.stringify(r.error.details, null, 2)}` : ''
    return { kind: 'stderr', text: `✖ ${r.error.code}: ${r.error.message}${d}` }
  }
  if (r?.status !== 'ok' || !r.result) return null
  const lines = [`✔ ${r.task ?? ''}`.trim(), r.result.summary ?? '']
  for (const c of r.result.changes ?? []) lines.push(`  ${c.action} ${c.file}${c.detail ? ' – ' + c.detail : ''}`)
  const checks = Object.entries(r.result.checks ?? {}).map(([k, v]) => `${k} ${v}`)
  if (checks.length) lines.push(`Checks: ${checks.join(' · ')}`)
  for (const w of r.warnings ?? []) lines.push(`⚠ ${typeof w === 'string' ? w : `${w.code} ${w.file ?? ''} – ${w.detail ?? ''}`}`)
  return { kind: 'result', text: lines.filter(Boolean).join('\n') }
}

// showResult replaces the run's last stdout block with its formatted form; entries[i] is log.children[i].
const showResult = () => {
  let i = entries.length - 1
  while (i >= 0 && entries[i].kind !== 'stdout' && entries[i].kind !== 'user') i--
  if (i < 0 || entries[i].kind !== 'stdout') return
  const r = formatResult(entries[i].text)
  if (!r) return
  Object.assign(entries[i], r)
  log.children[i].className = `msg msg-${r.kind}`
  log.children[i].textContent = r.text
}

const setChatState = (state, label) => { chatState.dataset.state = state; chatState.textContent = label }

// bindBackend shows the backend a chat is bound to; it cannot change inside the chat (only via "Neuer Chat").
const bindBackend = name => {
  backendSel.value = name || 'auto'
  backendSel.disabled = !!name
  backendSel.title = name ? 'Chat ist an dieses Backend gebunden · anderes Backend: Neuer Chat' : ''
}

// onAgentMessage maps the bridge protocol (see json_serialization.md) onto log entries and the status chip.
const onAgentMessage = m => {
  // Output of a run in a chat that is no longer open (after "Neuer Chat") stays in that chat's history.
  if (m.chat && m.chat !== chatId && m.type !== 'history') return
  switch (m.type) {
    case 'hello':
      backendSel.length = 1
      for (const b of m.backends) backendSel.add(new Option(`${b.label}${b.available ? '' : ' (fehlt)'}`, b.name, false, false))
      for (const o of backendSel.options) o.title = m.backends.find(b => b.name === o.value)?.use ?? 'wählt nach Aufgabe: Architektur → Claude, sonst opencode'
      agent.send({ type: 'chat', chat: chatId ?? '' })
      break
    case 'history':
      chatId = m.chat
      try { localStorage.setItem(CHAT_ID, chatId) } catch {}
      entries = []
      log.textContent = ''
      bindBackend(m.backend)
      for (const e of m.entries ?? []) onAgentMessage(e)
      setChatState(m.state === 'running' ? 'running' : 'open', m.state === 'running' ? 'läuft in anderem Tab' : 'bereit')
      cancelBtn.hidden = true
      break
    case 'user': addEntry('user', m.text); break
    case 'status':
      if (m.state === 'running') bindBackend(m.backend)
      if (m.state !== 'running') showResult()
      setChatState(m.state === 'running' ? 'running' : 'open', m.state === 'running' ? `läuft · ${m.backend}` : 'bereit')
      cancelBtn.hidden = m.state !== 'running'
      addEntry('sys', `${m.backend}: ${RUN_STATE[m.state] ?? m.state}${m.text ? ' · ' + m.text : ''}`)
      break
    case 'output': addEntry(m.stream, m.text); break
    case 'changes': addEntry('sys', m.files?.length ? `Geändert:\n${m.files.join('\n')}` : 'Keine Dateiänderungen'); break
    case 'build': addEntry(m.state === 'ok' ? 'sys' : 'stderr', m.state === 'ok' ? 'go build: ok' : `go build: Fehler\n${m.text}`); break
    case 'file': addEntry('file', `── ${m.path}\n${m.text}`); break
    case 'error': addEntry('stderr', m.text); break
  }
}

let lastAgentState = ''
const agent = connectAgent({
  onMessage: onAgentMessage,
  onState: s => {
    const label = { open: 'bereit', closed: 'getrennt · Bridge aus', notoken: 'Bridge aus' }[s]
    setChatState(s === 'open' ? 'open' : 'closed', label)
    // Reconnects repeat the state every 2 s; the hint is only logged when it changes.
    if (s !== lastAgentState && s !== 'open') addEntry('stderr', 'Agent nicht erreichbar: go run main.go agent starten')
    lastAgentState = s
    cancelBtn.hidden = true
  },
})

// sendChat: "/lies <pfad>" reads a file, everything else is a prompt for the selected backend.
const sendChat = () => {
  const text = chatInput.value.trim()
  if (!text) return
  const read = text.match(/^\/(?:lies|read)\s+(\S+)$/)
  if (!read && !chatId) return addEntry('stderr', 'Chat noch nicht geladen: Bridge-Verbindung abwarten')
  const msg = read ? { type: 'read', path: read[1] } : { type: 'prompt', chat: chatId, backend: backendSel.value, text }
  if (!agent.send(msg)) return addEntry('stderr', 'Agent nicht erreichbar: go run main.go agent')
  addEntry('user', text)
  chatInput.value = ''
}
$('#chat-form').addEventListener('submit', e => { e.preventDefault(); sendChat() })
chatInput.addEventListener('keydown', e => { if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); sendChat() } })
cancelBtn.addEventListener('click', () => agent.send({ type: 'cancel' }))
// onNewChat: the bridge creates the chat and answers with its (empty) history.
const onNewChat = () => { if (!agent.send({ type: 'new' })) addEntry('stderr', 'Agent nicht erreichbar: go run main.go agent') }
$('#chat-new').addEventListener('click', onNewChat)
// Chat panel state: open (visible), collapsed (header only), max (fills the screen), w/h in px (0 = default size).
// Stored per browser; sizes are clamped to the viewport on every apply, so a phone never inherits a desktop size.
const CHAT_UI = 'einsilber-chat-ui', CHAT_MIN_W = 280, CHAT_MIN_H = 200, EDGE = 24
const ui = { open: true, collapsed: false, max: false, w: 0, h: 0 }
try { Object.assign(ui, JSON.parse(localStorage.getItem(CHAT_UI))) } catch {}

const applyChat = () => {
  chat.hidden = !ui.open
  chat.classList.toggle('is-collapsed', ui.collapsed)
  chat.classList.toggle('is-max', ui.max)
  const size = (prop, v, limit) => v ? chat.style.setProperty(prop, `${Math.min(v, limit - EDGE)}px`) : chat.style.removeProperty(prop)
  size('--chat-w', ui.w, innerWidth)
  size('--chat-h', ui.h, innerHeight)
  $('#chat-toggle').setAttribute('aria-expanded', ui.open)
  $('#chat-min').setAttribute('aria-expanded', !ui.collapsed)
  $('#chat-min').title = ui.collapsed ? 'Ausklappen' : 'Einklappen'
  $('#chat-min').textContent = ui.collapsed ? '+' : '–'
  $('#chat-max').setAttribute('aria-pressed', ui.max)
  $('#chat-max').title = ui.max ? 'Wiederherstellen' : 'Maximieren'
  $('#chat-max').textContent = ui.max ? '❐' : '□'
  try { localStorage.setItem(CHAT_UI, JSON.stringify(ui)) } catch {}
}
const setChat = patch => { Object.assign(ui, patch); applyChat() }

$('#chat-toggle').addEventListener('click', () => setChat({ open: !ui.open, collapsed: false }))
$('#chat-close').addEventListener('click', () => setChat({ open: false }))
$('#chat-min').addEventListener('click', () => setChat({ collapsed: !ui.collapsed, max: false }))
$('#chat-max').addEventListener('click', () => setChat({ max: !ui.max, collapsed: false }))
// onChatHeadDblClick: double-click on the free header area collapses or expands.
$('.chat-head').addEventListener('dblclick', e => { if (!e.target.closest('button, select')) setChat({ collapsed: !ui.collapsed, max: false }) })
addEventListener('resize', applyChat)

// Resize grip (top left, since the panel is anchored bottom right): dragging left/up grows the panel.
// Pointer events instead of CSS resize, because CSS resize offers no touch handle.
const grip = $('#chat-grip')
let resize = null
grip.addEventListener('pointerdown', e => {
  e.preventDefault()
  grip.setPointerCapture(e.pointerId)
  resize = { x: e.clientX, y: e.clientY, w: chat.offsetWidth, h: chat.offsetHeight }
  chat.classList.add('is-resizing')
})
grip.addEventListener('pointermove', e => {
  if (!resize) return
  setChat({
    max: false,
    w: Math.max(CHAT_MIN_W, resize.w - (e.clientX - resize.x)),
    h: Math.max(CHAT_MIN_H, resize.h - (e.clientY - resize.y)),
  })
})
const endResize = () => { resize = null; chat.classList.remove('is-resizing') }
grip.addEventListener('pointerup', endResize)
grip.addEventListener('pointercancel', endResize)
grip.addEventListener('dblclick', () => setChat({ w: 0, h: 0, max: false }))
applyChat()
