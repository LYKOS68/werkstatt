// App wiring: load data, build windows, connect search and toolbar.
import { getAll } from './api.js'
import { families, match } from './rhyme.js'
import { createCanvas } from './canvas.js'
import { initEco } from './eco.js'

const $ = s => document.querySelector(s)
const world = $('#world'), statusLine = $('#status'), input = $('#q')
const canvas = createCanvas($('#viewport'), world, $('#map'))
const COLS = 4, GAP_X = 340, GAP_Y = 500
// CLASSES mirrors the API field classes; "all" shows the whole list.
const CLASSES = [['all', 'Alle'], ['noun', 'Nomen'], ['verb', 'Verben'], ['adj', 'Adjektive'], ['other', 'Sonstige']]
const EDGE_STATE = { connecting: 'Ziel-Anker wählen …', detaching: 'Loslassen löst die Kante' }
const EDGE_RESULT = { connected: 'verbunden', released: 'gelöst' }
let cls = 'all'

// VIEWS lists the reachable areas; the URL hash picks one, so reload and the browser back button keep working.
// HOME is the start page; RAP and ECO stay loaded underneath, so switching back keeps zoom, search and edges.
const VIEWS = ['home', 'rap', 'eco']
const EDGE_STATE_DEFAULT = { status: 'idle', count: 0 }
let eco = null
const activeCanvas = () => (document.body.dataset.view === 'eco' && eco ? eco.canvas : canvas)
const showEdgeInfo = ({ status, count, result }) => {
  const edgeState = $('#edge-state')
  const base = `${count} ${count === 1 ? 'Kante' : 'Kanten'}`
  edgeState.textContent = EDGE_STATE[status] ?? (EDGE_RESULT[result] ? `${base} · ${EDGE_RESULT[result]}` : base)
  edgeState.dataset.status = status
  $('#edge-clear').disabled = !count
}
const showView = () => {
  const view = VIEWS.find(v => `#${v}` === location.hash) ?? 'home'
  document.body.dataset.view = view
  for (const b of $('#tabs').children) b.setAttribute('aria-pressed', String(b.dataset.tab === view))
  if (view === 'eco' && eco) eco.onShow()
  const c = activeCanvas()
  if (c?.edgeState) showEdgeInfo(c.edgeState())
}
// onTabClick: delegated on #tabs.
$('#tabs').addEventListener('click', e => {
  const tab = e.target.closest('button')?.dataset.tab
  if (VIEWS.includes(tab)) location.hash = tab
})
addEventListener('hashchange', showView)
eco = initEco({ onEdges: info => { if (document.body.dataset.view === 'eco') showEdgeInfo(info) } })
showView()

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

  // Edge controls: line style for new edges, status from the active canvas connection manager.
  $('#line-style').addEventListener('change', e => activeCanvas().setLineStyle(e.target.value))
  $('#edge-clear').addEventListener('click', () => activeCanvas().clearEdges())
  canvas.onEdges(info => {
    if (document.body.dataset.view === 'rap') showEdgeInfo(info)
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
  const zoom = {
    in: () => activeCanvas().zoomBy(1.25),
    out: () => activeCanvas().zoomBy(0.8),
    fit: () => activeCanvas().fit(),
  }
  // onZoomClick: delegated on .zoom.
  $('.zoom').addEventListener('click', e => zoom[e.target.dataset.zoom]?.())
} catch (err) {
  statusLine.textContent = `Fehler beim Laden: ${err.message}`
}
