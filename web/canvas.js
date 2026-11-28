// Canvas navigation. One view matrix drives both layers:
// #map (grid) and #lines (edges, above the windows) via setTransform, #world via CSS matrix(). applyView writes all in the same frame.
const MIN = 0.2, MAX = 2, GRID = 24, EASE_MS = 350
// DASH holds the line styles in world pixels; they are divided by the zoom so dashes keep their screen size.
const DASH = { solid: [], dashed: [10, 7], dotted: [0.5, 7] }
const STORE = 'einsilber-edges'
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
const loadEdges = () => {
  try {
    const list = JSON.parse(localStorage.getItem(STORE)) ?? [], out = []
    for (const e of list) {
      const a = canonKey(e.a), b = canonKey(e.b)
      if (a && b && Object.hasOwn(DASH, e.style)) out.push({ a, b, style: e.style })
    }
    return out
  } catch { return [] }
}
const saveEdges = edges => { try { localStorage.setItem(STORE, JSON.stringify(edges)) } catch {} }

// Layout: window positions and groups. SNAP_PX is screen pixels; TOUCH_EPS absorbs float drift from zoomed drags.
const SNAP_PX = 12, TOUCH_EPS = 0.5, DOUBLE_TAP_MS = 300
// DETACH_GAP_PX (screen pixels, > SNAP_PX) keeps a detached window out of snap range of its former group.
const DETACH_GAP_PX = 24
// TAP_PX: an anchor press that moves less than this (screen pixels) is a tap, not an edge drag.
const TAP_PX = 6

// overlap is the shared length of two ranges; borders that only meet give 0, so corner contact never groups.
const overlap = (a0, a1, b0, b1) => Math.min(a1, b1) - Math.max(a0, b0)
const meets = (a, b) => Math.abs(a - b) <= TOUCH_EPS
// touching: two rects share a border segment of positive length.
const touching = (a, b) =>
  (overlap(a.y, a.y + a.h, b.y, b.y + b.h) > 0 && (meets(a.x + a.w, b.x) || meets(b.x + b.w, a.x))) ||
  (overlap(a.x, a.x + a.w, b.x, b.x + b.w) > 0 && (meets(a.y + a.h, b.y) || meets(b.y + b.h, a.y)))

// snapOffset picks per axis the smallest correction that makes a moved border meet a fixed one;
// hits are the fixed rects touching after the correction, the only source of new group links.
const snapOffset = (moved, fixed, range) => {
  let dx = Infinity, dy = Infinity
  for (const m of moved) for (const o of fixed) {
    if (overlap(m.y, m.y + m.h, o.y, o.y + o.h) > 0)
      for (const c of [o.x - m.x - m.w, o.x + o.w - m.x]) if (Math.abs(c) < Math.abs(dx)) dx = c
    if (overlap(m.x, m.x + m.w, o.x, o.x + o.w) > 0)
      for (const c of [o.y - m.y - m.h, o.y + o.h - m.y]) if (Math.abs(c) < Math.abs(dy)) dy = c
  }
  if (Math.abs(dx) > range) dx = 0
  if (Math.abs(dy) > range) dy = 0
  const hits = new Set()
  for (const o of fixed) if (moved.some(m => touching({ ...m, x: m.x + dx, y: m.y + dy }, o))) hits.add(o.id)
  return { dx, dy, hits }
}

// separation returns the shortest offset that moves r at least gap away from the bounding box of rs; {0, 0} if already clear.
const separation = (r, rs, gap) => {
  const x0 = Math.min(...rs.map(o => o.x)) - gap, y0 = Math.min(...rs.map(o => o.y)) - gap
  const x1 = Math.max(...rs.map(o => o.x + o.w)) + gap, y1 = Math.max(...rs.map(o => o.y + o.h)) + gap
  if (overlap(r.x, r.x + r.w, x0, x1) <= 0 || overlap(r.y, r.y + r.h, y0, y1) <= 0) return { dx: 0, dy: 0 }
  const moves = [{ dx: x0 - r.x - r.w, dy: 0 }, { dx: x1 - r.x, dy: 0 }, { dx: 0, dy: y0 - r.y - r.h }, { dx: 0, dy: y1 - r.y }]
  return moves.reduce((a, b) => Math.abs(b.dx + b.dy) < Math.abs(a.dx + a.dy) ? b : a)
}

// parseLayout validates a Layout from GET /api/layout: finite positions, string ids, each id in at most one group of ≥ 2.
const parseLayout = raw => {
  const pos = new Map(), groups = new Map()
  try {
    if (raw?.pos && typeof raw.pos === 'object')
      for (const [id, p] of Object.entries(raw.pos))
        if (Array.isArray(p) && p.length === 2 && p.every(Number.isFinite)) pos.set(id, { x: p[0], y: p[1] })
    for (const list of Array.isArray(raw?.groups) ? raw.groups : []) {
      const ids = Array.isArray(list) ? [...new Set(list.filter(id => typeof id === 'string' && !groups.has(id)))].sort() : []
      if (ids.length > 1) for (const id of ids) groups.set(id, ids[0])
    }
  } catch {}
  return { pos, groups }
}

export function createCanvas(viewport, world, map, lines) {
  const ctx = map.getContext('2d'), ectx = lines.getContext('2d')
  const view = { x: 0, y: 0, k: 1 }
  // wins maps each window element to its world rectangle; drag and drawEdges read it, never the layout.
  const wins = new Map()
  const pointers = new Map()
  let drag = null, frame = 0, top = 1, colors = {}, dpr = 1
  // Connection state manager: edges join two slot keys ("<id>:<side>[:slot]"); pending is the edge under the pointer.
  // status is idle, connecting (new edge from a free anchor) or detaching (existing edge picked up at one end).
  const byId = new Map()
  // slotCounts holds the number of anchors drawn per window side; edges are the source of truth.
  const slotCounts = new Map()
  let edges = loadEdges(), pending = null, status = 'idle', lineStyle = 'solid', onEdges = () => {}, hovered = null
  // Group table: window id → group id (smallest member id). Single source of truth for which windows move together.
  // Invariant: every group has ≥ 2 members and its members form one border-connected set.
  const layout = parseLayout(null), groups = layout.groups
  let onLayout = () => {}
  // closed holds hidden window ids; a closed window is no snap target, has no group and draws no edges.
  const closed = new Set()
  let lastTap = { id: null, t: 0 }

  const rectOf = id => wins.get(byId.get(id))
  const members = id => {
    const gid = groups.get(id)
    return gid ? [...groups.keys()].filter(x => groups.get(x) === gid && byId.has(x)) : [id]
  }
  const place = (id, x, y) => {
    const el = byId.get(id), r = wins.get(el)
    r.x = x
    r.y = y
    el.style.left = `${x}px`
    el.style.top = `${y}px`
  }

  // regroup splits the given ids into border-connected components; it never merges ids from different groups.
  const regroup = ids => {
    const left = new Set(ids.filter(id => byId.has(id)))
    for (const id of left) groups.delete(id)
    while (left.size) {
      const [first] = left, comp = [first], queue = [first]
      left.delete(first)
      while (queue.length) {
        const r = rectOf(queue.pop())
        for (const id of left) if (touching(r, rectOf(id))) { left.delete(id); comp.push(id); queue.push(id) }
      }
      if (comp.length > 1) { const gid = comp.sort()[0]; for (const id of comp) groups.set(id, gid) }
    }
  }

  // emitLayout hands the whole state (all positions, all groups) to the app, which stores it via PUT /api/layout.
  const emitLayout = () => {
    const pos = {}, byGroup = new Map()
    for (const [id, el] of byId) { const r = wins.get(el); pos[id] = [r.x, r.y] }
    for (const [id, gid] of groups) if (byId.has(id)) byGroup.set(gid, [...(byGroup.get(gid) ?? []), id])
    onLayout({ pos, groups: [...byGroup.values()] })
  }

  // startDrag moves the whole group; Alt or a double tap on the head detaches one window (solo).
  // Old group mates are no snap targets in solo mode, so a detach is never undone by the contact it starts from.
  const startDrag = (win, e) => {
    e.preventDefault()
    getSelection()?.removeAllRanges()
    viewport.setPointerCapture(e.pointerId)
    const id = win.dataset.id, now = performance.now()
    const solo = e.altKey || (lastTap.id === id && now - lastTap.t < DOUBLE_TAP_MS)
    lastTap = { id, t: now }
    regroup(members(id))
    const mates = members(id), ids = solo ? [id] : mates, skip = new Set(mates)
    drag = {
      id: e.pointerId, x0: e.clientX, y0: e.clientY, solo, ids, mates, hits: new Set(),
      start: new Map(ids.map(x => [x, { ...rectOf(x) }])),
      fixed: [...byId.keys()].filter(x => !skip.has(x) && !closed.has(x)),
    }
    for (const x of ids) byId.get(x).style.zIndex = ++top
  }

  // moveDrag applies one offset to every moved window, so the group shifts as one unit.
  const moveDrag = e => {
    const dx = (e.clientX - drag.x0) / view.k, dy = (e.clientY - drag.y0) / view.k
    const moved = [...drag.start].map(([id, r]) => ({ id, w: r.w, h: r.h, x: r.x + dx, y: r.y + dy }))
    const snap = snapOffset(moved, drag.fixed.map(id => ({ id, ...rectOf(id) })), SNAP_PX / view.k)
    for (const m of moved) place(m.id, m.x + snap.dx, m.y + snap.dy)
    drag.hits = snap.hits
    update()
  }

  // detach takes one window out of its group, pushes it clear of the rest and splits the rest into connected parts.
  const detach = id => {
    const rest = members(id).filter(x => x !== id)
    if (rest.length) {
      const r = rectOf(id), push = separation(r, rest.map(rectOf), DETACH_GAP_PX / view.k)
      place(id, r.x + push.dx, r.y + push.dy)
    }
    groups.delete(id)
    regroup(rest)
  }

  // sideMates are the group mates that touch the window on the anchor's side; only there the unlink button makes sense.
  const sideMates = key => {
    const p = parseKey(key), r = p && rectOf(p.id)
    if (!r) return []
    return members(p.id).filter(x => x !== p.id).map(x => rectOf(x)).filter(m => ({
      top: overlap(r.x, r.x + r.w, m.x, m.x + m.w) > 0 && meets(m.y + m.h, r.y),
      bottom: overlap(r.x, r.x + r.w, m.x, m.x + m.w) > 0 && meets(r.y + r.h, m.y),
      left: overlap(r.y, r.y + r.h, m.y, m.y + m.h) > 0 && meets(m.x + m.w, r.x),
      right: overlap(r.y, r.y + r.h, m.y, m.y + m.h) > 0 && meets(r.x + r.w, m.x),
    }[p.side]))
  }

  // unlink is one shared "−" button, shown at a tapped anchor where two grouped windows meet.
  const unlink = document.createElement('button')
  unlink.type = 'button'
  unlink.className = 'unlink'
  unlink.textContent = '−'
  unlink.setAttribute('aria-label', 'Fenster trennen')
  unlink.hidden = true
  world.append(unlink)
  let unlinkFor = null
  const showUnlink = key => {
    const p = anchorAt(key)
    unlinkFor = parseKey(key).id
    unlink.style.left = `${p.x}px`
    unlink.style.top = `${p.y}px`
    unlink.style.zIndex = ++top
    unlink.hidden = false
  }
  const hideUnlink = () => { unlink.hidden = true; unlinkFor = null }

  // endDrag is the only commit point for positions and groups; pointercancel restores the start state.
  const endDrag = e => {
    const { start, solo, ids, mates } = drag
    let { hits } = drag
    drag = null
    if (e.type === 'pointercancel') {
      for (const [id, r] of start) place(id, r.x, r.y)
      return update()
    }
    if (solo && mates.length > 1) {
      detach(ids[0])
      // The push may break contact with a snap target; only targets still touching join.
      hits = new Set([...hits].filter(x => touching(rectOf(ids[0]), rectOf(x))))
    }
    if (hits.size) {
      const joined = [...new Set([...members(ids[0]), ...[...hits].flatMap(members)])].sort()
      for (const id of joined) groups.set(id, joined[0])
    }
    emitLayout()
    update()
  }

  const toWorld = (cx, cy) => ({ x: (cx - view.x) / view.k, y: (cy - view.y) / view.k })

  const readColors = () => {
    const css = getComputedStyle(document.documentElement)
    const v = name => css.getPropertyValue(name).trim()
    colors = { dot: v('--dot'), edge: v('--edge') }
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
    const parsed = parseKey(key), r = parsed && !closed.has(parsed.id) && wins.get(byId.get(parsed.id))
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
    ectx.beginPath()
    ectx.moveTo(p.x, p.y)
    ectx.bezierCurveTo(p.x + p.nx * c, p.y + p.ny * c, q.x + q.nx * c, q.y + q.ny * c, q.x, q.y)
    ectx.stroke()
  }

  const drawEdges = () => {
    ectx.strokeStyle = colors.edge
    ectx.lineWidth = 2 / view.k
    ectx.lineCap = 'round'
    for (const e of edges) {
      const p = anchorAt(e.a), q = anchorAt(e.b)
      if (!p || !q) continue
      ectx.setLineDash(DASH[e.style].map(d => d / view.k))
      curve(p, q)
    }
    if (pending) {
      const p = anchorAt(pending.from)
      ectx.globalAlpha = 0.6
      ectx.setLineDash(DASH[pending.style].map(d => d / view.k))
      if (p) curve(p, hovered ? anchorAt(anchorKey(hovered)) : { ...pending.to, nx: 0, ny: 0 })
      ectx.globalAlpha = 1
    }
    ectx.setLineDash([])
  }

  // emitEdges persists, marks linked anchors and reports { status, count, result } to the app.
  const emitEdges = result => {
    syncSlots()
    saveEdges(edges)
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
      pending = { id: e.pointerId, from: key, anchor: key, x0: e.clientX, y0: e.clientY, style: lineStyle, to }
      status = 'connecting'
    } else {
      const [old] = edges.splice(i, 1)
      pending = { id: e.pointerId, from: old.a === key ? old.b : old.a, origin: key, anchor: key, old, x0: e.clientX, y0: e.clientY, style: old.style, to }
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
    // A tap on an anchor between two grouped windows opens the unlink button; a picked-up edge goes back unchanged.
    if (e.type === 'pointerup' && Math.hypot(e.clientX - pending.x0, e.clientY - pending.y0) < TAP_PX && sideMates(pending.anchor).length) {
      if (pending.old) edges.push(pending.old)
      const key = pending.anchor
      setHovered(null)
      viewport.classList.remove('is-linking')
      pending = null
      status = 'idle'
      emitEdges('kept')
      return showUnlink(key)
    }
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
    for (const [c, el] of [[ctx, map], [ectx, lines]]) {
      c.setTransform(1, 0, 0, 1, 0, 0)
      c.clearRect(0, 0, el.width, el.height)
      c.setTransform(view.k * dpr, 0, 0, view.k * dpr, view.x * dpr, view.y * dpr)
    }
    drawGrid()
    drawEdges()
  }
  const update = () => { frame ||= requestAnimationFrame(applyView) }

  const onResize = () => {
    dpr = devicePixelRatio || 1
    for (const el of [map, lines]) {
      el.width = innerWidth * dpr
      el.height = innerHeight * dpr
    }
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
    const bar = document.querySelector('.bar').getBoundingClientRect()
    return { x: 0, y: bar.bottom, w: innerWidth, h: innerHeight - bar.bottom }
  }

  const pair = () => {
    const [a, b] = pointers.values()
    return { d: Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY), x: (a.clientX + b.clientX) / 2, y: (a.clientY + b.clientY) / 2 }
  }

  // Central event delegation: every pointer event lands on the viewport and is routed by target.
  const onPointerDown = e => {
    if (e.target === unlink) {
      e.preventDefault()
      detach(unlinkFor)
      hideUnlink()
      emitLayout()
      return update()
    }
    if (!unlink.hidden) hideUnlink()
    const anchor = e.target.closest('.anchor')
    if (anchor && !pending) return startEdge(anchor, e)
    const win = e.target.closest('.win')
    if (win) win.style.zIndex = ++top
    if (win && e.target.closest('.win-head') && !drag) return startDrag(win, e)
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
    if (drag && drag.id === e.pointerId) return moveDrag(e)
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
    if (drag && drag.id === e.pointerId) return endDrag(e)
    pointers.delete(e.pointerId)
    if (!pointers.size) viewport.classList.remove('is-panning')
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
  window.addEventListener('resize', onResize)
  matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => { readColors(); update() })
  readColors()
  onResize()

  return {
    // add places a window in world coordinates, a stored position wins over the default; its size is read once here.
    add(el, x0, y0) {
      const { x, y } = layout.pos.get(el.dataset.id) ?? { x: x0, y: y0 }
      el.style.left = `${x}px`
      el.style.top = `${y}px`
      wins.set(el, { x, y, w: el.offsetWidth, h: el.offsetHeight })
      byId.set(el.dataset.id, el)
      syncSlots()
      update()
    },

    // setLayout applies a stored Layout; call it before add, so windows start at their stored positions.
    setLayout(raw) {
      const next = parseLayout(raw)
      layout.pos.clear()
      groups.clear()
      for (const [id, p] of next.pos) layout.pos.set(id, p)
      for (const [id, gid] of next.groups) groups.set(id, gid)
      for (const [id, p] of layout.pos) if (byId.has(id)) place(id, p.x, p.y)
      update()
    },
    // setClosed hides or shows one window; closing leaves its group first, so the group table never holds hidden windows.
    setClosed(el, close) {
      const id = el.dataset.id
      if (close === closed.has(id)) return
      if (close) {
        const rest = members(id).filter(x => x !== id)
        groups.delete(id)
        regroup(rest)
        closed.add(id)
        if (unlinkFor === id) hideUnlink()
        emitLayout()
      } else closed.delete(id)
      el.hidden = close
      update()
    },

    // onLayout registers the listener that receives the full layout after each drop.
    onLayout(fn) { onLayout = fn },

    // onEdges registers the status listener and reports the stored edges once.
    onEdges(fn) { onEdges = fn; emitEdges('loaded') },
    setLineStyle(style) { if (style in DASH) lineStyle = style },
    clearEdges() { edges = []; emitEdges('released') },


    zoomBy(f) { const a = area(); zoomAt(f, a.x + a.w / 2, a.y + a.h / 2) },

    // fit shows all windows inside the free area.
    fit() {
      const a = area(), pad = 24, rs = [...byId].filter(([id]) => !closed.has(id)).map(([, el]) => wins.get(el))
      if (!rs.length) return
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
