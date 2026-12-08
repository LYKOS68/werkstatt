"use strict";

// Canvas engine, taken over from the old web version (branch web, web/canvas.js).
// Plain script: everything stays inside this function scope; only window.createCanvas is shared.
(() => {
// Canvas navigation. One view matrix drives both layers:
// #map via ctx.setTransform, #world via CSS matrix(). applyView writes both in the same frame.
const MIN = 0.2, MAX = 2, GRID = 24, EASE_MS = 350
// DASH holds the line styles in world pixels; they are divided by the zoom so dashes keep their screen size.
const DASH = { solid: [], dashed: [10, 7], dotted: [0.5, 7] }
const STORE = 'lykos-edges'
// A side can carry several anchors; slot 0 keeps the legacy "<id>:<side>" key.
const MAX_SLOTS = 8, SIDES = ['top', 'right', 'bottom', 'left']
const KEY = /^([^:]+):(top|right|bottom|left)(?::(\d+))?$/
const parseKey = key => {
  const m = KEY.exec(key)
  return m ? { id: m[1], side: m[2], slot: Number(m[3] ?? 0) } : null
}
const slotKey = (id, side, slot) => slot ? `${id}:${side}:${slot}` : `${id}:${side}`
const canonKey = key => {
  const p = parseKey(key)
  return p ? slotKey(p.id, p.side, p.slot) : null
}

// loadEdges and saveEdges keep user edges per browser; storage may be blocked, so both fail silently.
const loadEdges = store => {
  try {
    const list = JSON.parse(localStorage.getItem(store)) ?? [], out = []
    for (const e of list) {
      const a = canonKey(e.a), b = canonKey(e.b)
      if (a && b && Object.hasOwn(DASH, e.style)) out.push({ a, b, style: e.style })
    }
    return out
  } catch { return [] }
}
const saveEdges = (store, edges) => { try { localStorage.setItem(store, JSON.stringify(edges)) } catch {} }

// opts.store names the edge storage, so each canvas keeps its own edges; opts.onMove(el, rect) fires after a window drag.
// opts.top() returns the screen y below which the canvas is free (toolbar bottom).
function createCanvas(viewport, world, map, { store = STORE, onMove = () => {}, top: freeTop = () => 0 } = {}) {
  const ctx = map.getContext('2d')
  const view = { x: 0, y: 0, k: 1 }
  // wins maps each window element to its world rectangle; drag and drawLinks read it, never the layout.
  const wins = new Map()
  const pointers = new Map()
  let links = [], drag = null, frame = 0, top = 1, colors = {}, dpr = 1
  // Connection state manager: edges join two slot keys ("<id>:<side>[:slot]"); pending is the edge under the pointer.
  // status is idle, connecting (new edge from a free anchor) or detaching (existing edge picked up at one end).
  const byId = new Map()
  // slotCounts holds the number of anchors drawn per window side; edges are the source of truth.
  const slotCounts = new Map()
  let edges = loadEdges(store), pending = null, status = 'idle', lineStyle = 'solid', onEdges = () => {}, hovered = null

  const toWorld = (cx, cy) => ({ x: (cx - view.x) / view.k, y: (cy - view.y) / view.k })

  const readColors = () => {
    const css = getComputedStyle(document.documentElement)
    const v = name => css.getPropertyValue(name).trim()
    colors = { dot: v('--canvas-dot'), link: v('--accent'), edge: v('--accent-light') }
  }

  // drawGrid fills one path with dots; the step doubles when zoomed out so the dot count stays bounded.
  const drawGrid = () => {
    let step = GRID
    while (step * view.k < 12) step *= 2
    const a = toWorld(0, 0), b = toWorld(innerWidth, innerHeight)
    const r = 1 / view.k
    ctx.beginPath()
    for (let x = Math.floor(a.x / step) * step; x <= b.x; x += step)
      for (let y = Math.floor(a.y / step) * step; y <= b.y; y += step) ctx.rect(x - r, y - r, 2 * r, 2 * r)
    ctx.fillStyle = colors.dot
    ctx.fill()
  }

  // drawLinks connects window centers; line width grows with the number of shared words.
  const drawLinks = () => {
    ctx.strokeStyle = colors.link
    ctx.globalAlpha = 0.45
    for (const { a, b, n } of links) {
      const p = wins.get(a), q = wins.get(b)
      if (!p || !q || a.hidden || b.hidden) continue
      ctx.lineWidth = (1 + Math.log2(n)) / view.k
      ctx.beginPath()
      ctx.moveTo(p.x + p.w / 2, p.y + p.h / 2)
      ctx.lineTo(q.x + q.w / 2, q.y + q.h / 2)
      ctx.stroke()
    }
    ctx.globalAlpha = 1
  }

  const anchorKey = el => {
    const id = el.closest('.win').dataset.id, side = el.dataset.side
    return slotKey(id, side, Number(el.dataset.slot) || 0)
  }
  const sameEdge = (e, a, b) => (e.a === a && e.b === b) || (e.a === b && e.b === a)
  const sideKey = (id, side) => `${id}:${side}`
  const slotPos = (slot, count) => (Math.min(slot, count - 1) + 1) / (count + 1)

  // syncSlots derives anchor elements and their positions from the edge keys, never from layout reads.
  const syncSlots = () => {
    slotCounts.clear()
    for (const key of edges.flatMap(e => [e.a, e.b])) {
      const { id, side, slot } = parseKey(key)
      const k = sideKey(id, side)
      slotCounts.set(k, Math.min(MAX_SLOTS, Math.max(slotCounts.get(k) ?? 1, slot + 1)))
    }
    for (const [id, el] of byId) for (const side of SIDES) {
      const count = slotCounts.get(sideKey(id, side)) ?? 1
      const anchors = [...el.querySelectorAll(`.anchor[data-side="${side}"]`)]
      for (const a of anchors.slice(count)) a.remove()
      for (let slot = anchors.length; slot < count; slot++) {
        const a = document.createElement('span')
        a.className = 'anchor'
        a.dataset.side = side
        a.dataset.slot = slot
        el.append(a)
        anchors.push(a)
      }
      for (let slot = 0; slot < anchors.length; slot++) {
        const a = anchors[slot], t = slotPos(slot, anchors.length) * 100 + '%'
        a.dataset.slot = slot
        if (side === 'top' || side === 'bottom') {
          a.style.left = t
          a.style.top = side === 'top' ? '0' : '100%'
        } else {
          a.style.left = side === 'left' ? '0' : '100%'
          a.style.top = t
        }
      }
    }
  }

  // anchorAt returns an anchor's world point and outward normal, read from the stored rectangle.
  const anchorAt = key => {
    const parsed = parseKey(key), el = parsed && byId.get(parsed.id), r = el && !el.hidden && wins.get(el)
    if (!r) return null
    const { side, slot } = parsed, t = slotPos(slot, slotCounts.get(sideKey(parsed.id, side)) ?? 1)
    return {
      top: { x: r.x + r.w * t, y: r.y, nx: 0, ny: -1 },
      right: { x: r.x + r.w, y: r.y + r.h * t, nx: 1, ny: 0 },
      bottom: { x: r.x + r.w * t, y: r.y + r.h, nx: 0, ny: 1 },
      left: { x: r.x, y: r.y + r.h * t, nx: -1, ny: 0 },
    }[side] ?? null
  }

  // curve leaves each anchor along its normal, so edges never cut through their own window.
  const curve = (p, q) => {
    const c = Math.max(40, Math.hypot(q.x - p.x, q.y - p.y) / 3)
    ctx.beginPath()
    ctx.moveTo(p.x, p.y)
    ctx.bezierCurveTo(p.x + p.nx * c, p.y + p.ny * c, q.x + q.nx * c, q.y + q.ny * c, q.x, q.y)
    ctx.stroke()
  }

  const drawEdges = () => {
    ctx.strokeStyle = colors.edge
    ctx.lineWidth = 2 / view.k
    ctx.lineCap = 'round'
    for (const e of edges) {
      const p = anchorAt(e.a), q = anchorAt(e.b)
      if (!p || !q) continue
      ctx.setLineDash(DASH[e.style].map(d => d / view.k))
      curve(p, q)
    }
    if (pending) {
      const p = anchorAt(pending.from)
      ctx.globalAlpha = 0.6
      ctx.setLineDash(DASH[pending.style].map(d => d / view.k))
      if (p) curve(p, hovered ? anchorAt(anchorKey(hovered)) : { ...pending.to, nx: 0, ny: 0 })
      ctx.globalAlpha = 1
    }
    ctx.setLineDash([])
  }

  // emitEdges persists, marks linked anchors and reports { status, count, result } to the app.
  const emitEdges = result => {
    syncSlots()
    saveEdges(store, edges)
    const linked = new Set(edges.flatMap(e => [e.a, e.b]))
    for (const el of world.querySelectorAll('.anchor')) el.classList.toggle('is-linked', linked.has(anchorKey(el)))
    onEdges({ status, count: edges.length, result })
    update()
  }

  // startEdge picks up the newest edge at a linked anchor, or starts a new one at a free anchor.
  // preventDefault and the cleared selection stop text selection; a selection left over from one drag
  // would make the browser start native drag and drop on the next one and cancel the pointer.
  const startEdge = (el, e) => {
    e.preventDefault()
    getSelection()?.removeAllRanges()
    viewport.setPointerCapture(e.pointerId)
    viewport.classList.add('is-linking')
    const key = anchorKey(el), i = edges.findLastIndex(x => x.a === key || x.b === key)
    const to = toWorld(e.clientX, e.clientY)
    if (i < 0) {
      pending = { id: e.pointerId, from: key, style: lineStyle, to }
      status = 'connecting'
    } else {
      const [old] = edges.splice(i, 1)
      pending = { id: e.pointerId, from: old.a === key ? old.b : old.a, origin: key, style: old.style, to }
      status = 'detaching'
    }
    emitEdges()
  }

  const setHovered = el => {
    if (el === hovered) return
    hovered?.classList.remove('is-target')
    hovered = el
    hovered?.classList.add('is-target')
  }

  // targetAt finds a valid drop anchor: on another window. Occupied slots are resolved on drop.
  const targetAt = e => {
    const el = document.elementFromPoint(e.clientX, e.clientY)?.closest('.anchor')
    if (!el) return null
    const target = parseKey(anchorKey(el))
    return target && target.id !== parseKey(pending.from)?.id ? el : null
  }

  // nextSlot reuses a free anchor on the same side, so one side can carry several edges.
  const nextSlot = (id, side, used) => {
    for (let slot = 0; slot < MAX_SLOTS; slot++) {
      const key = slotKey(id, side, slot)
      if (!used.has(key) && !edges.some(x => sameEdge(x, pending.from, key))) return key
    }
    return null
  }

  // endEdge connects on a valid anchor and releases otherwise; a cancelled gesture restores a picked-up edge.
  const endEdge = e => {
    const el = e.type === 'pointercancel' ? null : targetAt(e)
    const used = new Set(edges.flatMap(x => [x.a, x.b]))
    let to = el ? anchorKey(el) : e.type === 'pointercancel' ? pending.origin : null
    if (to && (used.has(to) || edges.some(x => sameEdge(x, pending.from, to)))) {
      const { id, side } = parseKey(to)
      to = nextSlot(id, side, used)
    }
    let result = status === 'detaching' ? 'released' : 'cancelled'
    if (to) {
      edges.push({ a: pending.from, b: to, style: pending.style })
      result = to === pending.origin ? 'kept' : 'connected'
    }
    setHovered(null)
    viewport.classList.remove('is-linking')
    pending = null
    status = 'idle'
    emitEdges(result)
  }

  const applyView = () => {
    frame = 0
    world.style.transform = `matrix(${view.k}, 0, 0, ${view.k}, ${view.x}, ${view.y})`
    ctx.setTransform(1, 0, 0, 1, 0, 0)
    ctx.clearRect(0, 0, map.width, map.height)
    ctx.setTransform(view.k * dpr, 0, 0, view.k * dpr, view.x * dpr, view.y * dpr)
    drawGrid()
    drawLinks()
    drawEdges()
  }
  const update = () => { frame ||= requestAnimationFrame(applyView) }

  const onResize = () => {
    dpr = devicePixelRatio || 1
    map.width = innerWidth * dpr
    map.height = innerHeight * dpr
    update()
  }

  const zoomAt = (factor, cx, cy) => {
    const k = Math.min(MAX, Math.max(MIN, view.k * factor))
    view.x = cx - (cx - view.x) * (k / view.k)
    view.y = cy - (cy - view.y) * (k / view.k)
    view.k = k
    update()
  }

  // animateTo tweens the view in JS, so canvas and DOM stay in sync (a CSS transition would only move the DOM).
  const animateTo = target => {
    const from = { ...view }, t0 = performance.now()
    const step = now => {
      const t = Math.min(1, (now - t0) / EASE_MS), e = 1 - (1 - t) ** 3
      for (const key of ['x', 'y', 'k']) view[key] = from[key] + (target[key] - from[key]) * e
      applyView()
      if (t < 1) requestAnimationFrame(step)
    }
    requestAnimationFrame(step)
  }

  // area is the free screen space below the floating toolbar.
  const area = () => {
    const y = freeTop()
    return { x: 0, y, w: innerWidth, h: innerHeight - y }
  }

  const pair = () => {
    const [a, b] = pointers.values()
    return { d: Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY), x: (a.clientX + b.clientX) / 2, y: (a.clientY + b.clientY) / 2 }
  }

  // Central event delegation: every pointer event lands on the viewport and is routed by target.
  const onPointerDown = e => {
    const anchor = e.target.closest('.anchor')
    if (anchor && !pending) return startEdge(anchor, e)
    const win = e.target.closest('.win')
    if (win) win.style.zIndex = ++top
    // Form fields keep their own pointer handling (typing, selecting, clicking).
    if (e.target.closest('input, textarea, select, button')) return
    if (win && e.target.closest('.win-head')) {
      viewport.setPointerCapture(e.pointerId)
      drag = { el: win, id: e.pointerId, last: e }
      return
    }
    if (win) return
    viewport.setPointerCapture(e.pointerId)
    viewport.classList.add('is-panning')
    pointers.set(e.pointerId, e)
  }

  const onPointerMove = e => {
    if (pending && pending.id === e.pointerId) {
      pending.to = toWorld(e.clientX, e.clientY)
      setHovered(targetAt(e))
      update()
      return
    }
    if (drag && drag.id === e.pointerId) {
      const p = wins.get(drag.el)
      p.x += (e.clientX - drag.last.clientX) / view.k
      p.y += (e.clientY - drag.last.clientY) / view.k
      drag.el.style.left = `${p.x}px`
      drag.el.style.top = `${p.y}px`
      drag.last = e
      update()
      return
    }
    const prev = pointers.get(e.pointerId)
    if (!prev) return
    if (pointers.size === 2) {
      const before = pair()
      pointers.set(e.pointerId, e)
      const after = pair()
      view.x += after.x - before.x
      view.y += after.y - before.y
      zoomAt(after.d / before.d, after.x, after.y)
      return
    }
    view.x += e.clientX - prev.clientX
    view.y += e.clientY - prev.clientY
    pointers.set(e.pointerId, e)
    update()
  }

  const onPointerUp = e => {
    if (pending && pending.id === e.pointerId) return endEdge(e)
    if (drag && drag.id === e.pointerId) { onMove(drag.el, wins.get(drag.el)); drag = null }
    pointers.delete(e.pointerId)
    if (!pointers.size) viewport.classList.remove('is-panning')
  }

  // Window controls: every window gets − / + (collapse, expand) and × (close) in its head.
  // The state survives restarts; a closed window comes back through open(el).
  const STATE_KEY = `${store}:windows`
  const winState = (() => { try { return JSON.parse(localStorage.getItem(STATE_KEY)) ?? {} } catch { return {} } })()
  let onWindows = () => {}
  const saveWinState = () => { try { localStorage.setItem(STATE_KEY, JSON.stringify(winState)) } catch {} }
  const ctl = (name, label, title) => {
    const b = document.createElement('button')
    b.type = 'button'
    b.className = `win-ctl win-${name}`
    b.dataset.ctl = name
    b.textContent = label
    b.title = title
    b.setAttribute('aria-label', title)
    return b
  }
  const addControls = el => {
    const head = el.querySelector('.win-head')
    if (!head || head.querySelector('.win-ctls')) return
    const box = document.createElement('span')
    box.className = 'win-ctls'
    box.append(ctl('min', '−', 'Einklappen'), ctl('close', '×', 'Schließen'))
    head.append(box)
  }
  // remeasure stores the window size after a layout change, so lines and anchors stay on the edge.
  const remeasure = el => {
    const r = wins.get(el)
    if (r && !el.hidden) { r.w = el.offsetWidth; r.h = el.offsetHeight }
  }
  const applyWinState = el => {
    const st = winState[el.dataset.id] ?? {}
    el.hidden = !!st.closed
    el.classList.toggle('is-collapsed', !!st.collapsed)
    const min = el.querySelector('.win-min')
    if (min) {
      min.textContent = st.collapsed ? '+' : '−'
      min.title = st.collapsed ? 'Ausklappen' : 'Einklappen'
      min.setAttribute('aria-label', min.title)
      min.setAttribute('aria-expanded', String(!st.collapsed))
    }
    remeasure(el)
  }
  const setWinState = (el, patch) => {
    const id = el.dataset.id
    winState[id] = { ...winState[id], ...patch }
    saveWinState()
    applyWinState(el)
    emitEdges()
    onWindows(el, winState[id])
  }
  const onControlClick = e => {
    const b = e.target.closest('.win-ctl')
    if (!b) return
    const el = b.closest('.win'), st = winState[el.dataset.id] ?? {}
    if (b.dataset.ctl === 'min') setWinState(el, { collapsed: !st.collapsed })
    if (b.dataset.ctl === 'close') setWinState(el, { closed: true })
  }

  const onWheelZoom = e => {
    if (e.target.closest('.win-body') && !e.ctrlKey) return
    e.preventDefault()
    zoomAt(Math.exp(-e.deltaY * 0.0015), e.clientX, e.clientY)
  }

  viewport.addEventListener('pointerdown', onPointerDown)
  viewport.addEventListener('pointermove', onPointerMove)
  viewport.addEventListener('pointerup', onPointerUp)
  viewport.addEventListener('pointercancel', onPointerUp)
  viewport.addEventListener('wheel', onWheelZoom, { passive: false })
  viewport.addEventListener('click', onControlClick)
  // Double click on an anchor removes every line that ends there.
  viewport.addEventListener('dblclick', e => {
    const anchor = e.target.closest('.anchor')
    if (!anchor) return
    const key = anchorKey(anchor)
    edges = edges.filter(x => x.a !== key && x.b !== key)
    emitEdges('released')
  })
  window.addEventListener('resize', onResize)
  matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => { readColors(); update() })
  readColors()
  onResize()

  return {
    // add places a window in world coordinates; its size is read once here.
    add(el, x, y) {
      el.style.left = `${x}px`
      el.style.top = `${y}px`
      addControls(el)
      wins.set(el, { x, y, w: el.offsetWidth, h: el.offsetHeight })
      byId.set(el.dataset.id, el)
      applyWinState(el)
      syncSlots()
      update()
    },

    // remove deletes a window together with every edge on it.
    remove(el) {
      const id = el.dataset.id
      wins.delete(el)
      byId.delete(id)
      edges = edges.filter(e => parseKey(e.a).id !== id && parseKey(e.b).id !== id)
      el.remove()
      emitEdges('released')
    },

    // clear removes all window elements from the DOM without deleting saved edges.
    clear() {
      for (const el of wins.keys()) el.remove()
      wins.clear()
      byId.clear()
      update()
    },

    // refresh re-reads window dimensions after a hidden viewport becomes visible.
    refresh() {
      readColors()
      for (const [el, r] of wins) {
        if (el.offsetWidth > 0 && el.offsetHeight > 0) {
          r.w = el.offsetWidth
          r.h = el.offsetHeight
        }
      }
      syncSlots()
      onResize()
    },

    // getEdges returns the current edge list and setLineStyle/clearEdges control it.
    edgeState() { return { status, count: edges.length } },

    // center returns the world point in the middle of the free area, where new windows appear.
    center() { const a = area(); return toWorld(a.x + a.w / 2, a.y + a.h / 2) },

    // onEdges registers the status listener and reports the stored edges once.
    onEdges(fn) { onEdges = fn; emitEdges('loaded') },
    setLineStyle(style) { if (style in DASH) lineStyle = style },
    clearEdges() { edges = []; emitEdges('released') },

    setLinks(list) { links = list; update() },

    // open brings a closed or collapsed window back; isClosed answers for buttons outside the canvas.
    open(el) { setWinState(el, { closed: false, collapsed: false }) },
    isClosed(el) { return !!winState[el.dataset.id]?.closed },
    // onWindows(fn) is told (el, state) after every − / + / × or open.
    onWindows(fn) { onWindows = fn },

    zoomBy(f) { const a = area(); zoomAt(f, a.x + a.w / 2, a.y + a.h / 2) },

    // fit shows all windows inside the free area.
    fit() {
      const a = area(), pad = 24, rs = [...wins].filter(([el]) => !el.hidden).map(([, r]) => r)
      if (!rs.length) return animateTo({ x: a.x + a.w / 2, y: a.y + a.h / 2, k: 1 })
      const x0 = Math.min(...rs.map(r => r.x)), y0 = Math.min(...rs.map(r => r.y))
      const x1 = Math.max(...rs.map(r => r.x + r.w)), y1 = Math.max(...rs.map(r => r.y + r.h))
      const k = Math.min(MAX, Math.max(MIN, Math.min((a.w - 2 * pad) / (x1 - x0), (a.h - 2 * pad) / (y1 - y0))))
      animateTo({ x: a.x + (a.w - (x1 - x0) * k) / 2 - x0 * k, y: a.y + (a.h - (y1 - y0) * k) / 2 - y0 * k, k })
    },

    // focus centers one window at a readable zoom and brings it to the front.
    focus(el) {
      const a = area(), r = wins.get(el)
      const k = Math.min(1, (a.h - 32) / r.h, (a.w - 32) / r.w)
      el.style.zIndex = ++top
      animateTo({ x: a.x + a.w / 2 - (r.x + r.w / 2) * k, y: a.y + a.h / 2 - (r.y + r.h / 2) * k, k })
    },
  }
}

window.createCanvas = createCanvas;
})();
