// App wiring: load data, build windows, connect search and toolbar, dashboard tab.
import { getAll, connectAgent, getHealth, getLayout, putLayout, inventory, lyrics, tasks as taskApi } from './api.js'
import { families, match } from './rhyme.js'
import { createCanvas } from './canvas.js'

const $ = s => document.querySelector(s)
const world = $('#world'), statusLine = $('#status'), input = $('#q')
const canvas = createCanvas($('#viewport'), world, $('#map'), $('#lines'))
const COLS = 4, GAP_X = 340, GAP_Y = 500
// SONG_GAP separates the song zone from the vowel windows, so both areas stay apart on the canvas.
const SONG_GAP = 160
// CLASSES mirrors the API field classes; "all" shows the whole list.
const CLASSES = [['all', 'Alle'], ['noun', 'Nomen'], ['verb', 'Verben'], ['adj', 'Adjektive'], ['other', 'Sonstige']]
const EDGE_STATE = { connecting: 'Ziel-Anker wählen …', detaching: 'Loslassen löst die Kante' }
const EDGE_RESULT = { connected: 'verbunden', released: 'gelöst' }
let cls = 'all'

// html builds one window body as a single string, so each render costs one DOM write per window.
const html = (groups, pos) => groups.length
  ? groups.map(([k, ws]) => `<section class="fam"><h3>-${k}<small>${ws.length}</small></h3><p>${ws.map(w => `<button class="w" data-pos="${pos.get(w)}">${w}</button>`).join('')}</p></section>`).join('')
  : '<p class="none">Kein Reim in dieser Gruppe.</p>'

// createSongWindow shows one LyricProject as a window; the text goes in via textContent, never as HTML.
const createSongWindow = rec => {
  const el = $('#win-tpl').content.firstElementChild.cloneNode(true)
  el.dataset.id = `song-${rec.id}`
  el.classList.add('win-song')
  el.querySelector('.win-vowel').textContent = rec.title
  el.querySelector('.win-count').textContent = `${rec.content.split('\n').length} Zeilen`
  const text = document.createElement('pre')
  text.className = 'song'
  text.textContent = rec.content
  el.querySelector('.win-body').append(text)
  return { label: rec.title, el }
}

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

// --- Dashboard (tab Status) ---
// Set up before the word lists load, so it works even when they fail.
const VIEW_STORE = 'einsilber-view', VIEWS = ['status', 'canvas']
const POLL_MS = 5000, HISTORY = 60, RECENT_ROWS = 10, MB = 1048576
const MODULE = 'github.com/LYKOS68/werkstatt'

// flow turns task times into a cumulative flow diagram: at FLOW_POINTS moments from the first task until
// now, how many tasks were done, in progress or still in the backlog. cycle is the mean time from start to done.
const FLOW_POINTS = 24
const flow = tasks => {
  const at = iso => (iso ? Date.parse(iso) : Infinity)
  const ts = tasks.map(t => ({ c: at(t.created_at), s: at(t.started_at), d: at(t.done_at) })).filter(t => t.c < Infinity)
  const out = { times: [], done: [], in_progress: [], backlog: [], cycleMs: 0, cycleN: 0 }
  if (!ts.length) return out
  const end = Date.now(), first = Math.min(...ts.map(t => t.c)), span = Math.max(end - first, 60000)
  for (let i = 0; i < FLOW_POINTS; i++) {
    const t = first + (span * i) / (FLOW_POINTS - 1)
    let d = 0, p = 0, b = 0
    for (const x of ts) {
      if (x.c > t) continue
      if (x.d <= t) d++
      else if (x.s <= t) p++
      else b++
    }
    out.times.push(t); out.done.push(d); out.in_progress.push(p); out.backlog.push(b)
  }
  const finished = ts.filter(t => t.d < Infinity && t.s < Infinity)
  out.cycleN = finished.length
  out.cycleMs = finished.length ? finished.reduce((sum, t) => sum + (t.d - t.s), 0) / finished.length : 0
  return out
}

// createStore polls health and the three tables in parallel and normalizes them into one flat, frozen
// state. The UI only reads it, so a poll can never change what a frame is drawing. The next poll starts
// only after the last one finished, so a slow phone never stacks requests; it only runs while the status
// tab is visible. history keeps the last HISTORY heap samples (5 min).
const createStore = () => {
  const subs = new Set(), history = []
  let state = null, timer = 0, active = false, inFlight = false
  const normalize = (h, items, songs, tasks) => {
    history.push(h.runtime.heap_bytes / MB)
    if (history.length > HISTORY) history.shift()
    return Object.freeze({
      error: '', uptime: h.runtime.uptime_s, goroutines: h.runtime.goroutines, heapMB: h.runtime.heap_bytes / MB,
      errors: h.errors, coverage: h.coverage, recent: h.runtime.recent, history: history.slice(), flow: flow(tasks),
      counts: { inventory: items.length, lyrics: songs.length, tasks: tasks.length },
    })
  }
  const tick = async () => {
    inFlight = true
    try {
      const [h, items, songs, tasks] = await Promise.all([getHealth(), inventory.list(), lyrics.list(), taskApi.list()])
      state = normalize(h, items, songs, tasks)
    } catch (err) {
      // Keep the last good numbers on screen and only add the error line.
      state = Object.freeze({ ...(state ?? {}), error: err.message })
    }
    inFlight = false
    subs.forEach(fn => fn(state))
    if (active) timer = setTimeout(() => { timer = 0; tick() }, POLL_MS)
  }
  return {
    subscribe: fn => { subs.add(fn); if (state) fn(state) },
    start: () => { active = true; if (!inFlight && !timer) tick() },
    stop: () => { active = false; clearTimeout(timer); timer = 0 },
  }
}

// niceMax rounds up to 1, 2 or 5 times a power of ten, so grid labels stay readable.
const niceMax = v => {
  if (v <= 0) return 1
  const p = 10 ** Math.floor(Math.log10(v)), f = v / p
  return (f <= 1 ? 1 : f <= 2 ? 2 : f <= 5 ? 5 : 10) * p
}
const fmtNum = v => (Math.abs(v) < 10 && v % 1 ? v.toFixed(1) : String(Math.round(v)))

// fitText shortens a label with … until it fits width, so long package names never overlap.
const fitText = (ctx, text, width) => {
  if (ctx.measureText(text).width <= width) return text
  let t = text
  while (t.length > 1 && ctx.measureText(t + '…').width > width) t = t.slice(1)
  return '…' + t
}

// smoothTo adds a monotone cubic curve through pts (Fritsch–Carlson): smooth like a spline, but it never
// swings above or below the measured points, so a peak in the chart is a real peak.
const smoothTo = (ctx, pts) => {
  const n = pts.length
  if (n < 3) { for (const [x, y] of pts.slice(1)) ctx.lineTo(x, y); return }
  const d = [], m = []
  for (let i = 0; i < n - 1; i++) d.push((pts[i + 1][1] - pts[i][1]) / (pts[i + 1][0] - pts[i][0]))
  m[0] = d[0]
  m[n - 1] = d[n - 2]
  for (let i = 1; i < n - 1; i++) m[i] = d[i - 1] * d[i] <= 0 ? 0 : (d[i - 1] + d[i]) / 2
  for (let i = 0; i < n - 1; i++) {
    if (d[i] === 0) { m[i] = m[i + 1] = 0; continue }
    const a = m[i] / d[i], b = m[i + 1] / d[i], r = a * a + b * b
    if (r > 9) { const t = 3 / Math.sqrt(r); m[i] = t * a * d[i]; m[i + 1] = t * b * d[i] }
  }
  for (let i = 0; i < n - 1; i++) {
    const [x0, y0] = pts[i], [x1, y1] = pts[i + 1], h = (x1 - x0) / 3
    ctx.bezierCurveTo(x0 + h, y0 + m[i] * h, x1 - h, y1 - m[i + 1] * h, x1, y1)
  }
}

// drawChart draws one chart sized to the canvas. Offsets and scale come from the CSS size times
// devicePixelRatio, so it stays sharp on phones and follows the card width.
// spec: { type: 'stack' | 'line' | 'flow', labels: string[], series: [{ color, values }], max?, unit?, notes? }
//   stack: one bar per label, series stacked bottom to top; color may be one token per bar.
//   line:  series[0] as a smooth line with a light fill, last value annotated.
//   flow:  series stacked as areas bottom to top (cumulative flow diagram), totals annotated at the end.
const drawChart = (cv, spec) => {
  const w = cv.clientWidth, h = cv.clientHeight, dpr = devicePixelRatio || 1
  if (!w || !h) return
  if (cv.width !== Math.round(w * dpr) || cv.height !== Math.round(h * dpr)) {
    cv.width = Math.round(w * dpr)
    cv.height = Math.round(h * dpr)
  }
  const ctx = cv.getContext('2d'), css = getComputedStyle(document.documentElement)
  const color = name => css.getPropertyValue(name).trim()
  const paint = (c, i) => color(Array.isArray(c) ? c[i] : c)
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
  ctx.clearRect(0, 0, w, h)
  const { labels = [], series, unit = '' } = spec, n = labels.length
  const pad = { l: 38, r: spec.type === 'flow' ? 30 : 12, t: 18, b: 24 }, pw = w - pad.l - pad.r, ph = h - pad.t - pad.b
  const tops = labels.map((_, i) => (spec.type === 'line' ? series[0].values[i] : series.reduce((sum, se) => sum + se.values[i], 0)))
  // The grid step is rounded, not the top, so all four axis labels are round numbers (0, 1, 2, 3, 4).
  const max = spec.max ?? niceMax(Math.max(0, ...tops) / 4) * 4
  const y = v => pad.t + ph - Math.min(1, Math.max(0, v / max)) * ph
  const base = pad.t + ph
  ctx.font = '11px system-ui, sans-serif'
  ctx.lineWidth = 1

  // Grid: 4 steps with value labels on the left axis.
  ctx.strokeStyle = color('--line')
  ctx.fillStyle = color('--muted')
  ctx.textAlign = 'right'
  ctx.textBaseline = 'middle'
  for (let i = 0; i <= 4; i++) {
    const v = (max * i) / 4, gy = Math.round(y(v)) + 0.5
    ctx.beginPath(); ctx.moveTo(pad.l, gy); ctx.lineTo(pad.l + pw, gy); ctx.stroke()
    ctx.fillText(fmtNum(v), pad.l - 6, gy)
  }
  ctx.textAlign = 'center'
  if (!n) {
    ctx.fillText('noch keine Daten', pad.l + pw / 2, pad.t + ph / 2)
    return
  }

  if (spec.type === 'stack') {
    const slot = pw / n, bw = Math.max(4, Math.min(56, slot * 0.6))
    labels.forEach((label, i) => {
      const x = pad.l + slot * i + (slot - bw) / 2
      let sum = 0
      for (const se of series) {
        const v = se.values[i]
        if (v > 0) {
          ctx.fillStyle = paint(se.color, i)
          ctx.fillRect(x, y(sum + v), bw, y(sum) - y(sum + v))
        }
        sum += v
      }
      // Annotation above the stack: a note per bar, or its total.
      ctx.fillStyle = color('--fg')
      ctx.textBaseline = 'bottom'
      ctx.fillText(spec.notes?.[i] ?? fmtNum(tops[i]) + unit, x + bw / 2, y(tops[i]) - 3)
      ctx.fillStyle = color('--muted')
      ctx.textBaseline = 'top'
      ctx.fillText(fitText(ctx, label, slot - 4), pad.l + slot * i + slot / 2, base + 6)
    })
    return
  }

  const x = i => pad.l + (n === 1 ? pw / 2 : (pw * i) / (n - 1))
  const xLabels = () => {
    ctx.fillStyle = color('--muted')
    ctx.textBaseline = 'top'
    ctx.textAlign = 'left'
    ctx.fillText(labels[0], pad.l, base + 6)
    ctx.textAlign = 'right'
    ctx.fillText(labels[n - 1], pad.l + pw, base + 6)
  }

  if (spec.type === 'flow') {
    // Each band lies on the one below; drawn as straight segments, since counts change in steps.
    let lower = labels.map(() => 0)
    for (const se of series) {
      const upper = lower.map((v, i) => v + se.values[i])
      ctx.beginPath()
      upper.forEach((v, i) => (i ? ctx.lineTo(x(i), y(v)) : ctx.moveTo(x(i), y(v))))
      for (let i = n - 1; i >= 0; i--) ctx.lineTo(x(i), y(lower[i]))
      ctx.closePath()
      ctx.fillStyle = color(se.color)
      ctx.fill()
      // Annotation: current count of this band at the right edge, if the band is tall enough to hold it.
      const now = se.values[n - 1], mid = (y(upper[n - 1]) + y(lower[n - 1])) / 2
      if (now && y(lower[n - 1]) - y(upper[n - 1]) >= 11) {
        ctx.fillStyle = color('--fg')
        ctx.textAlign = 'left'
        ctx.textBaseline = 'middle'
        ctx.fillText(String(now), pad.l + pw + 5, mid)
      }
      lower = upper
    }
    xLabels()
    return
  }

  // Line: smooth curve with a light fill below; the last point marked and annotated.
  const values = series[0].values, pts = values.map((v, i) => [x(i), y(v)]), c = color(series[0].color)
  ctx.beginPath()
  ctx.moveTo(...pts[0])
  smoothTo(ctx, pts)
  ctx.lineTo(x(n - 1), base)
  ctx.lineTo(x(0), base)
  ctx.closePath()
  ctx.globalAlpha = 0.12
  ctx.fillStyle = c
  ctx.fill()
  ctx.globalAlpha = 1
  ctx.beginPath()
  ctx.moveTo(...pts[0])
  smoothTo(ctx, pts)
  ctx.strokeStyle = c
  ctx.lineWidth = 2
  ctx.lineJoin = 'round'
  ctx.stroke()
  const [lx, ly] = pts[n - 1]
  ctx.fillStyle = c
  ctx.beginPath(); ctx.arc(lx, ly, 3.5, 0, Math.PI * 2); ctx.fill()
  ctx.fillStyle = color('--fg')
  ctx.textAlign = 'right'
  ctx.textBaseline = 'bottom'
  ctx.fillText(fmtNum(values[n - 1]) + unit, lx - 4, ly - 4)
  xLabels()
}

// updateRows syncs a tbody with rows [{ key, cells, fail? }]: rows are reused by key and a cell is only
// written when its text changed, so polling never rebuilds the table.
const updateRows = (tbody, rows) => {
  const old = new Map([...tbody.rows].map(tr => [tr.dataset.key, tr]))
  rows.forEach(({ key, cells, fail = [] }, i) => {
    let tr = old.get(key)
    old.delete(key)
    if (!tr) {
      tr = document.createElement('tr')
      tr.dataset.key = key
      for (const _ of cells) tr.insertCell()
    }
    cells.forEach((c, j) => {
      const td = tr.cells[j], text = String(c)
      if (td.textContent !== text) td.textContent = text
      td.classList.toggle('fail', fail.includes(j))
    })
    if (tbody.rows[i] !== tr) tbody.insertBefore(tr, tbody.rows[i] ?? null)
  })
  for (const tr of old.values()) tr.remove()
}

const shortPkg = name => name === MODULE ? 'werkstatt' : name.replace(MODULE + '/', '').replace(/^.*\//, '')
const fmtUptime = s => s < 60 ? `${s} s` : s < 3600 ? `${Math.floor(s / 60)} min` : `${Math.floor(s / 3600)} h ${Math.floor(s / 60) % 60} min`
const fmtTime = iso => iso ? new Date(iso).toLocaleTimeString('de-DE') : ''
const fmtDuration = ms => ms < 86400000 ? fmtUptime(Math.round(ms / 1000)) : `${(ms / 86400000).toFixed(1)} Tage`
// fmtMoment labels the time axis: clock time within a day, date beyond.
const fmtMoment = (t, span) => new Date(t).toLocaleString('de-DE', span > 86400000 ? { day: '2-digit', month: '2-digit' } : { hour: '2-digit', minute: '2-digit' })

// createDashboard renders the frozen store state. Its own view state (last data per chart, pending frame)
// stays in here and never in the store: each chart keeps the JSON of its last spec and redraws only when
// that changed, or when its size or the color scheme changed (dirty). One frame per update.
const createDashboard = root => {
  const charts = Object.fromEntries([...root.querySelectorAll('canvas[data-chart]')].map(c => [c.dataset.chart, { el: c, last: '' }]))
  const tiles = Object.fromEntries([...root.querySelectorAll('[data-k]')].map(el => [el.dataset.k, el]))
  const tables = Object.fromEntries([...root.querySelectorAll('tbody[data-table]')].map(el => [el.dataset.table, el]))
  const errLine = root.querySelector('#dash-error')
  let state = null, frame = 0

  const setText = (k, text) => { if (tiles[k] && tiles[k].textContent !== text) tiles[k].textContent = text }
  const chart = (name, spec) => {
    const c = charts[name], key = JSON.stringify(spec)
    if (key === c.last) return
    c.last = key
    drawChart(c.el, spec)
  }

  const render = () => {
    frame = 0
    const s = state
    if (!s) return
    errLine.hidden = !s.error
    errLine.textContent = s.error ? `API nicht erreichbar: ${s.error}` : ''
    if (!s.counts) return
    setText('uptime', fmtUptime(s.uptime))
    setText('goroutines', String(s.goroutines))
    setText('heap', `${s.heapMB.toFixed(1)} MB`)
    setText('errors', `${s.errors.total} (${s.errors.web} · ${s.errors.agent})`)
    setText('counts', `${s.counts.inventory} · ${s.counts.lyrics} · ${s.counts.tasks}`)

    // Coverage: covered and uncovered share stacked to 100 %, one bar per package.
    const pkgs = s.coverage.packages
    setText('covtime', s.coverage.time
      ? `Stand ${new Date(s.coverage.time).toLocaleString('de-DE')} · neu messen: go run . coverage`
      : 'Noch nicht gemessen: go run . coverage')
    chart('coverage', {
      type: 'stack', max: 100, labels: pkgs.map(p => shortPkg(p.name)),
      series: [
        { color: pkgs.map(p => (p.failed || !p.ok ? '--accent' : '--verb')), values: pkgs.map(p => (p.has_tests ? p.coverage : 0)) },
        { color: '--other', values: pkgs.map(p => (p.has_tests ? 100 - p.coverage : 0)) },
      ],
      notes: pkgs.map(p => (p.has_tests ? `${fmtNum(p.coverage)}%` : 'keine Tests')),
    })

    const span = s.history.length > 1 ? '−' + fmtUptime(((s.history.length - 1) * POLL_MS) / 1000) : ''
    chart('heap', { type: 'line', unit: ' MB', labels: s.history.map((_, i) => (i ? 'jetzt' : span)), series: [{ color: '--accent', values: s.history }] })

    // Kanban: cumulative flow, done at the bottom, then in progress, backlog on top.
    const f = s.flow, fspan = f.times.length ? f.times.at(-1) - f.times[0] : 0
    chart('flow', {
      type: 'flow', max: niceMax(Math.max(4, s.counts.tasks) / 4) * 4,
      labels: f.times.map(t => fmtMoment(t, fspan)),
      series: [{ color: '--verb', values: f.done }, { color: '--adj', values: f.in_progress }, { color: '--other', values: f.backlog }],
    })
    setText('cycle', f.cycleN
      ? `Ø Durchlaufzeit (In Arbeit → Fertig): ${fmtDuration(f.cycleMs)} · ${f.cycleN} ${f.cycleN === 1 ? 'Aufgabe' : 'Aufgaben'}`
      : 'Ø Durchlaufzeit: noch keine fertige Aufgabe')

    updateRows(tables.tests, pkgs.map(p => ({
      key: p.name, fail: p.failed ? [2] : [],
      cells: [shortPkg(p.name), p.passed, p.failed, p.has_tests ? `${p.coverage.toFixed(1)} %` : 'keine Tests'],
    })))
    updateRows(tables.recent, s.recent.slice(-RECENT_ROWS).reverse().map(e => ({
      key: `${e.time}|${e.what}|${e.result}|${e.ms}`, fail: Number(e.result) >= 500 ? [2] : [],
      cells: [fmtTime(e.time), e.what, e.result, e.ms],
    })))
  }
  const schedule = () => { frame ||= requestAnimationFrame(render) }
  const dirty = () => { for (const c of Object.values(charts)) c.last = ''; schedule() }
  // Card width changes (rotation, window resize) and dark mode need a redraw although the data is the same.
  new ResizeObserver(dirty).observe(root)
  matchMedia('(prefers-color-scheme: dark)').addEventListener('change', dirty)
  return { update: s => { state = s; schedule() }, dirty }
}

const dash = $('#dash'), tabs = $('#tabs'), bar = $('.bar')
// The toolbar wraps to two rows on phones; the dashboard starts below its real bottom edge.
new ResizeObserver(() => document.documentElement.style.setProperty('--bar-bottom', `${bar.getBoundingClientRect().bottom + 12}px`)).observe(bar)
const store = createStore(), dashboard = createDashboard(dash)
store.subscribe(dashboard.update)

// setView switches tabs with CSS only: the canvas keeps its layout, zoom and pan while hidden.
// Polling runs only on the visible status tab, which saves battery on the phone.
const setView = view => {
  document.body.dataset.view = view
  dash.hidden = view !== 'status'
  for (const b of tabs.children) b.setAttribute('aria-selected', b.dataset.view === view)
  if (view === 'status' && !document.hidden) { store.start(); dashboard.dirty() } else store.stop()
  try { localStorage.setItem(VIEW_STORE, view) } catch {}
}
let startView = 'status'
try { const v = localStorage.getItem(VIEW_STORE); if (VIEWS.includes(v)) startView = v } catch {}
// onTabClick: delegated on #tabs.
tabs.addEventListener('click', e => { const b = e.target.closest('button[data-view]'); if (b) setView(b.dataset.view) })
document.addEventListener('visibilitychange', () => setView(document.body.dataset.view))
setView(startView)

// createLayoutSync sends one PUT at a time; a newer layout replaces a waiting one, so the server always ends on the last drop.
const createLayoutSync = onError => {
  let busy = false, next = null
  return async layout => {
    next = layout
    if (busy) return
    busy = true
    while (next) {
      const body = next
      next = null
      try { await putLayout(body) } catch (err) { onError(err) }
    }
    busy = false
  }
}

try {
  // A missing layout is no reason to block the words: windows then start on the grid.
  // Songs are optional like the layout: without them the vowel windows still load.
  const [all, layout, songRecs] = await Promise.all([getAll(), getLayout().catch(() => null), lyrics.list().catch(() => [])])
  canvas.setLayout(layout)
  canvas.onLayout(createLayoutSync(err => { statusLine.textContent = `Layout nicht gespeichert: ${err.message}` }))
  const wins = all.map(createWindow)
  const frag = document.createDocumentFragment()
  wins.forEach(w => frag.append(w.el))
  world.append(frag)
  wins.forEach((w, i) => canvas.add(w.el, (i % COLS) * GAP_X, Math.floor(i / COLS) * GAP_Y))
  // Song zone: own area below the vowels with a label; positions after the first drag come from the layout.
  const songs = songRecs.map(createSongWindow), songY = Math.ceil(wins.length / COLS) * GAP_Y + SONG_GAP
  if (songs.length) {
    const zone = document.createElement('h2')
    zone.className = 'zone'
    zone.textContent = 'Songs'
    zone.style.top = `${songY - 56}px`
    world.append(zone, ...songs.map(w => w.el))
    songs.forEach((w, i) => canvas.add(w.el, (i % COLS) * GAP_X, songY + Math.floor(i / COLS) * GAP_Y))
  }
  renderWindows(wins)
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
  // Window bar: one toggle per window; pressed = open. Opening also focuses the window.
  const winBar = $('#wins')
  const barItems = [...wins.map(w => ({ label: w.data.vowel, el: w.el })), ...songs]
  const button = w => {
    const b = document.createElement('button')
    b.textContent = w.label
    b.dataset.id = w.el.dataset.id
    b.setAttribute('aria-pressed', 'true')
    b.title = 'Fenster schließen'
    return b
  }
  const sep = document.createElement('span')
  sep.className = 'sep'
  winBar.append(...wins.map((w, i) => button(barItems[i])), ...(songs.length ? [sep, ...songs.map(button)] : []))
  // onWinBarClick: delegated on #wins.
  winBar.addEventListener('click', e => {
    const b = e.target.closest('button[data-id]'), win = b && barItems.find(w => w.el.dataset.id === b.dataset.id)
    if (!win) return
    const open = b.getAttribute('aria-pressed') !== 'true'
    canvas.setClosed(win.el, !open)
    b.setAttribute('aria-pressed', open)
    b.title = open ? 'Fenster schließen' : 'Fenster öffnen'
    if (open) canvas.focus(win.el)
  })
  const zoom = { in: () => canvas.zoomBy(1.25), out: () => canvas.zoomBy(0.8), fit: () => canvas.fit() }
  // onZoomClick: delegated on .zoom.
  $('.zoom').addEventListener('click', e => zoom[e.target.dataset.zoom]?.())
} catch (err) {
  statusLine.textContent = `Fehler beim Laden: ${err.message}`
}

// Agent chat: independent of the word data, so it also works when the lists fail to load.
// The log lives in sessionStorage, so Browser-Sync reloads keep the conversation visible.
const CHAT_STORE = 'einsilber-chat', CHAT_MAX = 300
const RUN_STATE = { running: 'läuft', done: 'fertig', failed: 'Fehler', cancelled: 'abgebrochen' }
const chat = $('#chat'), log = $('#chat-log'), chatInput = $('#chat-input'), chatState = $('#chat-state')
const backendSel = $('#chat-backend'), cancelBtn = $('#chat-cancel')
let entries = []
try { entries = JSON.parse(sessionStorage.getItem(CHAT_STORE)) ?? [] } catch {}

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
  try { sessionStorage.setItem(CHAT_STORE, JSON.stringify(entries)) } catch {}
  log.scrollTop = log.scrollHeight
}
for (const { kind, text } of entries.splice(0)) addEntry(kind, text)

// cleanMarkdown strips Markdown artifacts (fences, headings, emphasis, inline code) so plain CLI text reads cleanly.
const cleanMarkdown = text => text
  .split('\n').filter(l => !/^\s*```/.test(l)).join('\n')
  .replace(/^#{1,6}\s+/gm, '')
  .replace(/(\*\*|__)(.+?)\1/g, '$2')
  .replace(/`([^`\n]+)`/g, '$1')

// detailLines renders error details as "key: value" lines; lists become one indented line per item.
const detailLines = details => Object.entries(details ?? {}).flatMap(([k, v]) =>
  k === 'question' ? [] : Array.isArray(v) ? [`  ${k}:`, ...v.map(x => `    – ${typeof x === 'object' ? JSON.stringify(x) : x}`)]
    : [`  ${k}: ${typeof v === 'object' && v ? JSON.stringify(v) : v}`])

// formatResult turns the agent's JSON answer (prime_directive.md §3) into readable lines.
// Without such JSON it returns the text with Markdown artifacts removed, or null if nothing changes.
const formatResult = text => {
  const i = text.indexOf('{'), j = text.lastIndexOf('}')
  let r = null
  if (i >= 0 && j > i) try { r = JSON.parse(text.slice(i, j + 1)) } catch {}
  if (r?.status === 'error' && r.error) {
    const q = r.error.details?.question
    const lines = [`✖ ${r.error.code}: ${r.error.message}`, ...detailLines(r.error.details), q ? `❓ ${q}` : '']
    return { kind: 'stderr', text: lines.filter(Boolean).join('\n') }
  }
  if (r?.status !== 'ok' || !r.result) {
    const clean = cleanMarkdown(text)
    return clean === text ? null : { kind: 'stdout', text: clean }
  }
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
  try { sessionStorage.setItem(CHAT_STORE, JSON.stringify(entries)) } catch {}
}

const setChatState = (state, label) => { chatState.dataset.state = state; chatState.textContent = label }

// onAgentMessage maps the bridge protocol (see json_serialization.md) onto log entries and the status chip.
const onAgentMessage = m => {
  switch (m.type) {
    case 'hello':
      backendSel.length = 1
      for (const b of m.backends) backendSel.add(new Option(`${b.label}${b.available ? '' : ' (fehlt)'}`, b.name, false, false))
      for (const o of backendSel.options) o.title = m.backends.find(b => b.name === o.value)?.use ?? 'wählt nach Aufgabe: Architektur → Claude, sonst opencode'
      break
    case 'status':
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
    if (s !== lastAgentState && s !== 'open') addEntry('stderr', 'Agent nicht erreichbar: go run . agent starten')
    lastAgentState = s
    cancelBtn.hidden = true
  },
})

// sendChat: "/lies <pfad>" reads a file, everything else is a prompt for the selected backend.
const sendChat = () => {
  const text = chatInput.value.trim()
  if (!text) return
  const read = text.match(/^\/(?:lies|read)\s+(\S+)$/)
  const msg = read ? { type: 'read', path: read[1] } : { type: 'prompt', backend: backendSel.value, text }
  if (!agent.send(msg)) return addEntry('stderr', 'Agent nicht erreichbar: go run . agent')
  addEntry('user', text)
  chatInput.value = ''
}
$('#chat-form').addEventListener('submit', e => { e.preventDefault(); sendChat() })
chatInput.addEventListener('keydown', e => { if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); sendChat() } })
cancelBtn.addEventListener('click', () => agent.send({ type: 'cancel' }))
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
