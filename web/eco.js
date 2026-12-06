// Ökosystem area: Workspaces, ticket-based project planning & visualization,
// Agent/Skill/Plugin catalog, and live Tool & Data monitoring.
import {
  getEco, saveEco, getMonitor,
  getProjects, getProject, createProject, updateProject,
} from './api.js'
import { createCanvas } from './canvas.js'
import { createBotController } from './bots.js'

const $ = s => document.querySelector(s)
const num = n => (Number(n) || 0).toLocaleString('de-DE')
const usd = v => `${(Number(v) || 0).toFixed(4).replace('.', ',')} $`
const uid = prefix => `${prefix}-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 6)}`

const esc = s => String(s ?? '')
  .replace(/&/g, '&amp;')
  .replace(/</g, '&lt;')
  .replace(/>/g, '&gt;')
  .replace(/"/g, '&quot;')

const SUBS = ['plan', 'bots', 'canvas', 'catalog', 'monitor']
const KIND_LABEL = { agent: 'AGENT', skill: 'SKILL', plugin: 'PLUGIN' }
const STATUS_NEXT = { offen: 'aktiv', aktiv: 'erledigt', erledigt: 'offen' }

export function initEco({ onEdges = () => {} } = {}) {
  const panel = $('#eco-panel')
  const viewport = $('#eco-viewport')
  const world = $('#eco-world')
  const map = $('#eco-map')
  const saveBtn = $('#eco-save')
  const stateOut = $('#eco-state')
  const ecoTabs = $('#eco-tabs')

  const state = {
    sub: 'plan',
    eco: { workspaces: [], cards: [], bots: [] },
    projects: [],
    selectedWs: 'all', // 'all' | 'none' | workspace.id
    selectedProjId: null,
    selectedProject: null,
    catalogKind: 'all',
    catalogStatus: 'all',
    catalogQuery: '',
    monitor: null,
    monitorLoading: false,
    dirty: false,
    loaded: false,
  }

  let canvas = null
  const setDirty = flag => {
    state.dirty = flag
    saveBtn.disabled = !flag
    stateOut.textContent = flag ? 'Ungespeichert' : 'Gesichert'
    stateOut.dataset.dirty = flag ? '1' : '0'
  }

  const persistEco = async () => {
    saveBtn.disabled = true
    stateOut.textContent = 'Speichert …'
    try {
      state.eco = await saveEco(state.eco)
      setDirty(false)
    } catch (err) {
      saveBtn.disabled = false
      stateOut.textContent = `Fehler: ${err.message}`
    }
  }

  // Canvas for Ökosystem (cards + project nodes)
  const onNodeMove = async (el, rect) => {
    if (el.dataset.nodeType === 'project') {
      const pid = el.dataset.projectId
      const p = state.projects.find(x => x.id === pid)
      if (p) {
        p.x = Math.round(rect.x)
        p.y = Math.round(rect.y)
        try { await updateProject(pid, { x: p.x, y: p.y }) } catch {}
      }
      return
    }
    const card = state.eco.cards.find(c => c.id === el.dataset.id)
    if (card) {
      card.x = Math.round(rect.x)
      card.y = Math.round(rect.y)
      setDirty(true)
    }
  }

  canvas = createCanvas(viewport, world, map, {
    store: 'lykos-eco-edges',
    onMove: onNodeMove,
  })
  canvas.onEdges(onEdges)

  const botCtrl = createBotController({
    getState: () => state,
    onBotsChanged: () => render(),
  })

  // Modal dialog for creating/editing Workspaces, Projects, and Catalog entries
  const dlg = document.createElement('dialog')
  dlg.className = 'eco-dialog'
  document.body.append(dlg)

  const openDialog = (title, fields, onSubmit) => {
    dlg.innerHTML = `
      <form method="dialog" class="eco-dlg-form">
        <header class="eco-dlg-head"><span>${esc(title)}</span><button type="button" class="eco-dlg-x">×</button></header>
        <div class="eco-dlg-body">
          ${fields.map(f => {
            if (f.type === 'select') {
              return `<label>${esc(f.label)}<select name="${esc(f.name)}">${f.options.map(o =>
                `<option value="${esc(o.value)}"${o.value === (f.value ?? '') ? ' selected' : ''}>${esc(o.label)}</option>`
              ).join('')}</select></label>`
            }
            if (f.type === 'textarea') {
              return `<label>${esc(f.label)}<textarea name="${esc(f.name)}" rows="3" placeholder="${esc(f.placeholder || '')}">${esc(f.value ?? '')}</textarea></label>`
            }
            return `<label>${esc(f.label)}<input name="${esc(f.name)}" type="${esc(f.type || 'text')}" value="${esc(f.value ?? '')}" placeholder="${esc(f.placeholder || '')}" ${f.required ? 'required' : ''}></label>`
          }).join('')}
        </div>
        <footer class="eco-dlg-foot">
          <button type="button" class="eco-btn-ghost eco-dlg-cancel">Abbrechen</button>
          <button type="submit" class="eco-btn-primary">Speichern</button>
        </footer>
      </form>`
    dlg.querySelector('.eco-dlg-x').onclick = () => dlg.close()
    dlg.querySelector('.eco-dlg-cancel').onclick = () => dlg.close()
    dlg.querySelector('form').onsubmit = async e => {
      e.preventDefault()
      const fd = new FormData(e.target)
      const data = Object.fromEntries(fd.entries())
      await onSubmit(data)
      dlg.close()
    }
    dlg.showModal()
  }

  const wsName = id => state.eco.workspaces.find(w => w.id === id)?.name || 'Ohne Workspace'

  const filteredProjects = () => {
    if (state.selectedWs === 'all') return state.projects
    if (state.selectedWs === 'none') return state.projects.filter(p => !p.workspace_id)
    return state.projects.filter(p => p.workspace_id === state.selectedWs)
  }

  // Build canvas nodes from catalog cards + projects
  const renderCanvas = () => {
    canvas.clear()
    const cardTpl = $('#card-tpl')
    const projTpl = $('#proj-node-tpl')

    state.eco.cards.forEach((c, idx) => {
      const el = cardTpl.content.firstElementChild.cloneNode(true)
      el.dataset.id = c.id
      el.dataset.kind = c.kind
      el.querySelector('.dot').dataset.kind = c.kind
      el.querySelector('.card-kind').textContent = KIND_LABEL[c.kind] || c.kind.toUpperCase()
      const badge = el.querySelector('.card-badge')
      badge.textContent = c.status || 'aktiv'
      badge.dataset.status = c.status || 'aktiv'

      const titleIn = el.querySelector('.card-title')
      const statusIn = el.querySelector('.card-status')
      const provIn = el.querySelector('.card-provider')
      const textIn = el.querySelector('.card-text')
      const srcIn = el.querySelector('.card-source')

      titleIn.value = c.title || ''
      statusIn.value = c.status || 'aktiv'
      provIn.value = c.provider || ''
      textIn.value = c.text || ''
      srcIn.value = c.source || ''

      titleIn.oninput = () => { c.title = titleIn.value; setDirty(true) }
      statusIn.onchange = () => {
        c.status = statusIn.value
        badge.textContent = c.status
        badge.dataset.status = c.status
        setDirty(true)
      }
      provIn.oninput = () => { c.provider = provIn.value; setDirty(true) }
      textIn.oninput = () => { c.text = textIn.value; setDirty(true) }
      srcIn.oninput = () => { c.source = srcIn.value; setDirty(true) }

      el.querySelector('.card-del').onclick = () => {
        state.eco.cards = state.eco.cards.filter(x => x.id !== c.id)
        canvas.remove(el)
        setDirty(true)
      }

      world.append(el)
      const x = Number.isFinite(c.x) && (c.x !== 0 || c.y !== 0) ? c.x : (idx % 4) * 320
      const y = Number.isFinite(c.y) && (c.x !== 0 || c.y !== 0) ? c.y : Math.floor(idx / 4) * 340
      canvas.add(el, x, y)
    })

    const projs = filteredProjects()
    projs.forEach((p, idx) => {
      const el = projTpl.content.firstElementChild.cloneNode(true)
      el.dataset.id = `proj-${p.id}`
      el.dataset.nodeType = 'project'
      el.dataset.projectId = p.id
      el.querySelector('.proj-node-count').textContent = `${p.tickets}/${p.min_tickets}`
      el.querySelector('.proj-node-title').textContent = p.title
      el.querySelector('.proj-node-ws').textContent = wsName(p.workspace_id)
      el.querySelector('.proj-node-goal').textContent = p.goal || 'Kein Projektziel hinterlegt.'
      const pct = Math.min(100, Math.round((p.tickets / Math.max(1, p.min_tickets)) * 100))
      el.querySelector('.proj-node-fill').style.width = `${pct}%`
      el.querySelector('.proj-node-meta').textContent =
        `Geplant: ${p.planned_done || 0}/${p.planned || 0} erledigt · ${num(p.context_tokens)} Kontext-Tokens · ${usd(p.cost_usd)}`
      el.querySelector('.proj-open-plan').onclick = () => {
        selectProject(p.id)
        setSub('plan')
      }
      el.querySelector('.proj-open-chat').onclick = () => {
        window.dispatchEvent(new CustomEvent('lykos:open-chat-project', { detail: { projectId: p.id } }))
      }
      world.append(el)
      const x = p.x || (idx % 3) * 340
      const y = p.y || (Math.floor(idx / 3) * 320 + 380)
      canvas.add(el, x, y)
    })

    canvas.refresh()
  }

  // Actions
  const promptNewWorkspace = () => openDialog('Neuer Workspace', [
    { name: 'name', label: 'Workspace-Name', placeholder: 'z. B. OFFGRIDYT / LYKOS-OS', required: true },
    { name: 'goal', label: 'Leitziel', type: 'textarea', placeholder: 'Was bündelt dieser Workspace (~100 Projekte)?' },
    { name: 'rules', label: 'Regeln / Invarianten', type: 'textarea', placeholder: 'z. B. Budget, Qualitätsregeln, 30 Tickets pro Projekt' },
  ], async data => {
    const ws = {
      id: uid('ws'),
      name: data.name.trim(),
      goal: (data.goal || '').trim(),
      rules: (data.rules || '').trim(),
      max_projects: 100,
      created: new Date().toISOString(),
    }
    state.eco.workspaces.push(ws)
    state.selectedWs = ws.id
    await persistEco()
    setSub('bots')
    botCtrl.openConfigurator('assistenz')
  })

  const promptEditWorkspace = ws => openDialog(`Workspace bearbeiten: ${ws.name}`, [
    { name: 'name', label: 'Workspace-Name', value: ws.name, required: true },
    { name: 'goal', label: 'Leitziel', type: 'textarea', value: ws.goal || '' },
    { name: 'rules', label: 'Regeln / Invarianten', type: 'textarea', value: ws.rules || '' },
  ], async data => {
    ws.name = data.name.trim()
    ws.goal = (data.goal || '').trim()
    ws.rules = (data.rules || '').trim()
    await persistEco()
    render()
  })

  const promptNewProject = () => openDialog('Neues Projekt (Ticket-basiert)', [
    {
      name: 'workspace_id',
      label: 'Workspace',
      type: 'select',
      value: state.selectedWs !== 'all' && state.selectedWs !== 'none' ? state.selectedWs : '',
      options: [
        { value: '', label: 'Ohne Workspace' },
        ...state.eco.workspaces.map(w => ({ value: w.id, label: w.name })),
      ],
    },
    { name: 'title', label: 'Projektname', placeholder: 'Großer Zielbereich', required: true },
    { name: 'goal', label: 'Projektziel', type: 'textarea', placeholder: 'Woran erkennst du nach 30 Tickets, dass es fertig ist?' },
    { name: 'min_tickets', label: 'Ziel-Tickets', type: 'number', value: '30' },
  ], async data => {
    const created = await createProject({
      title: data.title.trim(),
      goal: (data.goal || '').trim(),
      workspace_id: data.workspace_id || '',
      min_tickets: Number(data.min_tickets) || 30,
    })
    await refreshProjects(created.id)
    window.dispatchEvent(new CustomEvent('lykos:projects-changed', { detail: { id: created.id } }))
    setSub('plan')
  })

  const addCatalogCard = kind => {
    const pt = canvas.center()
    const card = {
      id: uid(kind),
      kind,
      title: `Neuer ${KIND_LABEL[kind] || kind}`,
      text: '',
      status: 'aktiv',
      provider: '',
      source: '',
      workspace_id: state.selectedWs !== 'all' && state.selectedWs !== 'none' ? state.selectedWs : '',
      x: Math.round(pt.x - 145),
      y: Math.round(pt.y - 140),
    }
    state.eco.cards.push(card)
    setDirty(true)
    if (state.sub === 'canvas') {
      renderCanvas()
      const el = world.querySelector(`.card[data-id="${card.id}"]`)
      if (el) canvas.focus(el)
    } else {
      render()
    }
  }

  const refreshProjects = async selectId => {
    state.projects = await getProjects().catch(() => [])
    const target = selectId || state.selectedProjId || state.projects[0]?.id || null
    if (target && state.projects.some(p => p.id === target)) {
      await selectProject(target, false)
    } else {
      state.selectedProjId = null
      state.selectedProject = null
    }
    render()
  }

  const selectProject = async (id, doRender = true) => {
    state.selectedProjId = id
    try {
      state.selectedProject = await getProject(id)
    } catch {
      state.selectedProject = null
    }
    if (doRender) render()
  }

  const saveSelectedProject = async patch => {
    if (!state.selectedProject) return
    const updated = await updateProject(state.selectedProject.id, patch)
    state.selectedProject = updated
    state.projects = await getProjects().catch(() => state.projects)
    window.dispatchEvent(new CustomEvent('lykos:projects-changed', { detail: { id: updated.id } }))
    render()
  }

  const loadMonitor = async () => {
    if (state.monitorLoading) return
    state.monitorLoading = true
    if (state.sub === 'monitor') render()
    try {
      state.monitor = await getMonitor()
    } catch (err) {
      state.monitor = { error: err.message }
    } finally {
      state.monitorLoading = false
      if (state.sub === 'monitor') render()
    }
  }

  // Renderers for Plan / Catalog / Monitor
  const renderPlan = () => {
    const projs = filteredProjects()
    const p = state.selectedProject
    const toolChoices = [
      'Auto (Big Pickle)',
      'opencode',
      'agy (Antigravity)',
      'claude',
      ...state.eco.cards.filter(c => c.title).map(c => `${KIND_LABEL[c.kind]}: ${c.title}`),
    ]

    const wsHtml = `
      <aside class="eco-sidebar">
        <div class="eco-sec-head">
          <h2>WORKSPACES</h2>
          <button type="button" class="eco-mini-btn" data-act="new-ws">+ Neu</button>
        </div>
        <div class="eco-ws-list">
          <button type="button" class="eco-ws-item${state.selectedWs === 'all' ? ' is-active' : ''}" data-ws="all">
            <span>Alle Workspaces</span><small>${state.projects.length} Projekte</small>
          </button>
          <button type="button" class="eco-ws-item${state.selectedWs === 'none' ? ' is-active' : ''}" data-ws="none">
            <span>Ohne Workspace</span><small>${state.projects.filter(x => !x.workspace_id).length}</small>
          </button>
          ${state.eco.workspaces.map(ws => {
            const cnt = state.projects.filter(x => x.workspace_id === ws.id).length
            return `
              <div class="eco-ws-row${state.selectedWs === ws.id ? ' is-active' : ''}">
                <button type="button" class="eco-ws-item" data-ws="${esc(ws.id)}">
                  <span>${esc(ws.name)}</span>
                  <small>${cnt}/${ws.max_projects || 100} Projekte</small>
                </button>
                <button type="button" class="eco-icon-btn" data-edit-ws="${esc(ws.id)}" title="Workspace bearbeiten">✎</button>
              </div>`
          }).join('')}
        </div>
        ${state.selectedWs !== 'all' && state.selectedWs !== 'none' ? (() => {
          const ws = state.eco.workspaces.find(w => w.id === state.selectedWs)
          return ws ? `
            <div class="eco-ws-info">
              <h3>${esc(ws.name)}</h3>
              <p>${esc(ws.goal || 'Kein Leitziel definiert.')}</p>
              ${ws.rules ? `<p class="eco-muted">Regeln: ${esc(ws.rules)}</p>` : ''}
            </div>` : ''
        })() : ''}
      </aside>`

    const projListHtml = `
      <div class="eco-proj-strip">
        <div class="eco-sec-head">
          <h2>PROJEKTE (${projs.length})</h2>
          <div class="eco-row-gap">
            <button type="button" class="eco-mini-btn" data-act="open-canvas">Auf Canvas visualisieren</button>
            <button type="button" class="eco-mini-btn eco-btn-accent" data-act="new-proj">+ Projekt</button>
          </div>
        </div>
        ${projs.length ? `
          <div class="eco-proj-cards">
            ${projs.map(item => {
              const pct = Math.min(100, Math.round((item.tickets / Math.max(1, item.min_tickets)) * 100))
              const active = p && p.id === item.id
              return `
                <article class="eco-proj-card${active ? ' is-active' : ''}" data-pick-proj="${esc(item.id)}">
                  <div class="eco-proj-top">
                    <strong>${esc(item.title)}</strong>
                    <span class="eco-badge">${item.tickets}/${item.min_tickets} Tickets</span>
                  </div>
                  <p class="eco-muted">${esc(wsName(item.workspace_id))} · Geplant: ${item.planned_done}/${item.planned} · ${usd(item.cost_usd)}</p>
                  <div class="proj-node-bar"><span class="proj-node-fill" style="width:${pct}%"></span></div>
                </article>`
            }).join('')}
          </div>` : '<p class="eco-empty">Noch keine Projekte in diesem Workspace. Lege über „+ Projekt“ ein ticketbasiertes Projekt an.</p>'}
      </div>`

    const detailHtml = p ? `
      <div class="eco-proj-detail">
        <form id="eco-proj-meta" class="eco-meta-grid">
          <label>Projektname
            <input name="title" value="${esc(p.title)}" required>
          </label>
          <label>Workspace
            <select name="workspace_id">
              <option value="">Ohne Workspace</option>
              ${state.eco.workspaces.map(w => `<option value="${esc(w.id)}"${w.id === p.workspace_id ? ' selected' : ''}>${esc(w.name)}</option>`).join('')}
            </select>
          </label>
          <label>Ziel-Tickets
            <input name="min_tickets" type="number" min="1" value="${p.min_tickets}">
          </label>
          <label class="eco-span-full">Projektziel (Abnahmekriterium)
            <input name="goal" value="${esc(p.goal)}" placeholder="Woran erkennst du, dass das Projekt fertig ist?">
          </label>
          <div class="eco-meta-actions eco-span-full">
            <button type="submit" class="eco-btn-primary">Projekt speichern</button>
            <button type="button" class="eco-btn-ghost" data-act="chat-proj">In KI-Zentrale öffnen</button>
          </div>
        </form>

        <div class="eco-tickets-split">
          <section class="eco-box">
            <div class="eco-sec-head">
              <h3>TICKET-PLANUNG (${p.planned_tickets.length})</h3>
              <small class="eco-muted">offen: ${p.planned_tickets.filter(t => t.status === 'offen').length} · aktiv: ${p.planned_tickets.filter(t => t.status === 'aktiv').length} · erledigt: ${p.planned_tickets.filter(t => t.status === 'erledigt').length}</small>
            </div>
            <form id="eco-add-ticket" class="eco-ticket-form">
              <input name="title" placeholder="Neues Ticket: Titel / Aufgabe …" required>
              <input name="goal" placeholder="Ziel / Ergebnis">
              <input name="spec" placeholder="Vorgabe / WIE">
              <select name="tool" aria-label="Tool">
                ${toolChoices.map(t => `<option value="${esc(t)}">${esc(t)}</option>`).join('')}
              </select>
              <button type="submit" class="eco-btn-accent">+ Ticket planen</button>
            </form>
            <div class="eco-ticket-list">
              ${p.planned_tickets.length ? p.planned_tickets.map((pt, i) => `
                <article class="eco-ticket-row" data-pt-status="${esc(pt.status)}">
                  <div class="eco-ticket-head">
                    <button type="button" class="eco-status-pill" data-cycle-pt="${i}" title="Status wechseln">${esc(pt.status)}</button>
                    <strong>#${i + 1} ${esc(pt.title)}</strong>
                    <span class="eco-muted">${esc(pt.tool || '')}</span>
                    <button type="button" class="eco-mini-btn" data-run-pt="${i}" title="Ticket in KI-Zentrale laden">→ Chat</button>
                    <button type="button" class="eco-icon-btn" data-del-pt="${i}" title="Ticket entfernen">×</button>
                  </div>
                  ${(pt.goal || pt.spec) ? `<p class="eco-muted">${pt.goal ? `Ziel: ${esc(pt.goal)}` : ''}${pt.goal && pt.spec ? ' · ' : ''}${pt.spec ? `Vorgabe: ${esc(pt.spec)}` : ''}</p>` : ''}
                </article>
              `).join('') : '<p class="eco-empty">Noch keine Tickets geplant. Plane oben konkrete Schritte oder starte direkt im Chat.</p>'}
            </div>
          </section>

          <section class="eco-box">
            <div class="eco-sec-head">
              <h3>AUSGEFÜHRTE CHAT-TICKETS (${p.tickets.length}/${p.min_tickets})</h3>
              <small class="eco-muted">Echte Läufe aus der KI-Zentrale</small>
            </div>
            <div class="eco-ticket-list">
              ${p.tickets.length ? [...p.tickets].reverse().map(t => `
                <article class="eco-ticket-row">
                  <div class="eco-ticket-head">
                    <span class="eco-badge">#${t.nr} ${esc(t.provider)}${t.model ? `/${esc(t.model.split('/').pop())}` : ''}</span>
                    <span class="eco-muted">${esc(t.mode)} · ${(t.ms / 1000).toFixed(1)}s</span>
                    <span class="eco-muted">${num(t.context_tokens)} → ${num(t.output_tokens)} Tok · ${usd(t.cost_usd)}</span>
                  </div>
                  <p>${esc(t.input)}</p>
                  ${t.changed?.length ? `<p class="eco-muted">Dateien: ${esc(t.changed.join(', '))}</p>` : ''}
                  ${t.error ? `<p class="eco-err">Fehler: ${esc(t.error)}</p>` : ''}
                </article>
              `).join('') : '<p class="eco-empty">Noch keine Chat-Tickets in diesem Projekt ausgeführt.</p>'}
            </div>
          </section>
        </div>
      </div>` : ''

    panel.innerHTML = `<div class="eco-layout">${wsHtml}<main class="eco-main">${projListHtml}${detailHtml}</main></div>`

    // Wire events
    panel.querySelector('[data-act="new-ws"]')?.addEventListener('click', promptNewWorkspace)
    panel.querySelector('[data-act="new-proj"]')?.addEventListener('click', promptNewProject)
    panel.querySelector('[data-act="open-canvas"]')?.addEventListener('click', () => setSub('canvas'))
    panel.querySelectorAll('[data-ws]').forEach(b => {
      b.onclick = () => { state.selectedWs = b.dataset.ws; render() }
    })
    panel.querySelectorAll('[data-edit-ws]').forEach(b => {
      b.onclick = () => {
        const ws = state.eco.workspaces.find(w => w.id === b.dataset.editWs)
        if (ws) promptEditWorkspace(ws)
      }
    })
    panel.querySelectorAll('[data-pick-proj]').forEach(el => {
      el.onclick = () => selectProject(el.dataset.pickProj)
    })

    const metaForm = panel.querySelector('#eco-proj-meta')
    if (metaForm && p) {
      metaForm.onsubmit = async e => {
        e.preventDefault()
        const fd = new FormData(metaForm)
        await saveSelectedProject({
          title: fd.get('title').trim(),
          goal: fd.get('goal').trim(),
          workspace_id: fd.get('workspace_id'),
          min_tickets: Number(fd.get('min_tickets')) || 30,
        })
      }
      panel.querySelector('[data-act="chat-proj"]').onclick = () => {
        window.dispatchEvent(new CustomEvent('lykos:open-chat-project', { detail: { projectId: p.id } }))
      }
    }

    const addTicketForm = panel.querySelector('#eco-add-ticket')
    if (addTicketForm && p) {
      addTicketForm.onsubmit = async e => {
        e.preventDefault()
        const fd = new FormData(addTicketForm)
        const next = [...p.planned_tickets, {
          id: uid('pt'),
          nr: p.planned_tickets.length + 1,
          title: fd.get('title').trim(),
          goal: fd.get('goal').trim(),
          spec: fd.get('spec').trim(),
          tool: fd.get('tool'),
          status: 'offen',
        }]
        await saveSelectedProject({ planned_tickets: next })
      }
    }

    panel.querySelectorAll('[data-cycle-pt]').forEach(b => {
      b.onclick = async () => {
        const idx = Number(b.dataset.cyclePt)
        const next = p.planned_tickets.map((pt, i) => i === idx ? { ...pt, status: STATUS_NEXT[pt.status] || 'offen' } : pt)
        await saveSelectedProject({ planned_tickets: next })
      }
    })

    panel.querySelectorAll('[data-del-pt]').forEach(b => {
      b.onclick = async () => {
        const idx = Number(b.dataset.delPt)
        const next = p.planned_tickets.filter((_, i) => i !== idx)
        await saveSelectedProject({ planned_tickets: next })
      }
    })

    panel.querySelectorAll('[data-run-pt]').forEach(b => {
      b.onclick = () => {
        const pt = p.planned_tickets[Number(b.dataset.runPt)]
        if (!pt) return
        const parts = [`Ticket #${pt.nr}: ${pt.title}`]
        if (pt.goal) parts.push(`Ziel: ${pt.goal}`)
        if (pt.spec) parts.push(`Vorgabe: ${pt.spec}`)
        if (pt.tool) parts.push(`Tool: ${pt.tool}`)
        window.dispatchEvent(new CustomEvent('lykos:open-chat-project', {
          detail: { projectId: p.id, prompt: parts.join(' | ') },
        }))
      }
    })
  }

  const renderCatalog = () => {
    const q = state.catalogQuery.trim().toLowerCase()
    const items = state.eco.cards.filter(c => {
      if (state.catalogKind !== 'all' && c.kind !== state.catalogKind) return false
      const st = c.status || 'aktiv'
      if (state.catalogStatus !== 'all' && st !== state.catalogStatus) return false
      if (q && !`${c.title} ${c.text} ${c.provider} ${c.source} ${c.tags}`.toLowerCase().includes(q)) return false
      return true
    })

    panel.innerHTML = `
      <div class="eco-catalog">
        <div class="eco-cat-bar">
          <div class="seg" role="group" aria-label="Katalogtyp">
            ${[['all', 'Alle'], ['agent', 'Agenten'], ['skill', 'Skills'], ['plugin', 'Plugins']].map(([k, lbl]) =>
              `<button type="button" data-ckind="${k}" aria-pressed="${state.catalogKind === k}">${lbl}</button>`
            ).join('')}
          </div>
          <div class="seg" role="group" aria-label="Status">
            ${[['all', 'Alle Status'], ['aktiv', 'Aktiv'], ['geplant', 'Geplant'], ['pausiert', 'Pausiert']].map(([s, lbl]) =>
              `<button type="button" data-cstatus="${s}" aria-pressed="${state.catalogStatus === s}">${lbl}</button>`
            ).join('')}
          </div>
          <input id="eco-cat-search" type="search" value="${esc(state.catalogQuery)}" placeholder="Katalog filtern (Name, Provider, Prompt, Pfad) …">
          <button type="button" class="eco-mini-btn" data-cat-add="agent">+ Agent</button>
          <button type="button" class="eco-mini-btn" data-cat-add="skill">+ Skill</button>
          <button type="button" class="eco-mini-btn" data-cat-add="plugin">+ Plugin</button>
        </div>

        ${items.length ? `
          <div class="eco-cat-grid">
            ${items.map(c => `
              <article class="eco-cat-card" data-kind="${esc(c.kind)}" data-cid="${esc(c.id)}">
                <header class="eco-cat-head">
                  <i class="dot" data-kind="${esc(c.kind)}"></i>
                  <span>${KIND_LABEL[c.kind] || esc(c.kind)}</span>
                  <select class="cat-status" aria-label="Status">
                    ${['aktiv', 'geplant', 'pausiert'].map(s => `<option value="${s}"${(c.status || 'aktiv') === s ? ' selected' : ''}>${s}</option>`).join('')}
                  </select>
                  <button type="button" class="eco-icon-btn cat-del" title="Löschen">×</button>
                </header>
                <input class="cat-title" value="${esc(c.title)}" placeholder="Name">
                <div class="eco-cat-pair">
                  <input class="cat-provider" value="${esc(c.provider || '')}" placeholder="Provider / CLI">
                  <input class="cat-tags" value="${esc(c.tags || '')}" placeholder="Tags">
                </div>
                <textarea class="cat-text" rows="3" placeholder="Prompt, Aufgabe, Skill-Beschreibung …">${esc(c.text || '')}</textarea>
                <input class="cat-source" value="${esc(c.source || '')}" placeholder="Pfad, Befehl oder Quelle">
                <footer class="eco-cat-foot">
                  <button type="button" class="eco-mini-btn cat-canvas">Auf Canvas</button>
                  <button type="button" class="eco-mini-btn cat-chat">In Chat laden</button>
                </footer>
              </article>
            `).join('')}
          </div>` : '<p class="eco-empty">Keine Einträge im Katalog. Lege über „+ Agent“, „+ Skill“ oder „+ Plugin“ Bausteine an und sichere sie.</p>'}
      </div>`

    panel.querySelectorAll('[data-ckind]').forEach(b => {
      b.onclick = () => { state.catalogKind = b.dataset.ckind; render() }
    })
    panel.querySelectorAll('[data-cstatus]').forEach(b => {
      b.onclick = () => { state.catalogStatus = b.dataset.cstatus; render() }
    })
    panel.querySelector('#eco-cat-search').oninput = e => {
      state.catalogQuery = e.target.value
      render()
      const inp = panel.querySelector('#eco-cat-search')
      inp?.focus()
      inp?.setSelectionRange(inp.value.length, inp.value.length)
    }
    panel.querySelectorAll('[data-cat-add]').forEach(b => {
      b.onclick = () => { addCatalogCard(b.dataset.catAdd); render() }
    })
    panel.querySelectorAll('.eco-cat-card').forEach(el => {
      const c = state.eco.cards.find(x => x.id === el.dataset.cid)
      if (!c) return
      el.querySelector('.cat-status').onchange = e => { c.status = e.target.value; setDirty(true) }
      el.querySelector('.cat-title').oninput = e => { c.title = e.target.value; setDirty(true) }
      el.querySelector('.cat-provider').oninput = e => { c.provider = e.target.value; setDirty(true) }
      el.querySelector('.cat-tags').oninput = e => { c.tags = e.target.value; setDirty(true) }
      el.querySelector('.cat-text').oninput = e => { c.text = e.target.value; setDirty(true) }
      el.querySelector('.cat-source').oninput = e => { c.source = e.target.value; setDirty(true) }
      el.querySelector('.cat-del').onclick = () => {
        state.eco.cards = state.eco.cards.filter(x => x.id !== c.id)
        setDirty(true)
        render()
      }
      el.querySelector('.cat-canvas').onclick = () => {
        setSub('canvas')
        const node = world.querySelector(`.card[data-id="${c.id}"]`)
        if (node) canvas.focus(node)
      }
      el.querySelector('.cat-chat').onclick = () => {
        const prompt = c.text ? `[${KIND_LABEL[c.kind]}: ${c.title}] ${c.text}` : `[${KIND_LABEL[c.kind]}: ${c.title}]`
        window.dispatchEvent(new CustomEvent('lykos:open-chat-project', { detail: { prompt } }))
      }
    })
  }

  const renderMonitor = () => {
    const m = state.monitor
    if (!m && !state.monitorLoading) loadMonitor()
    if (!m || state.monitorLoading) {
      panel.innerHTML = `<div class="eco-monitor"><p class="eco-empty">Prüfe lokale Tools, Projekte, Tokens und Projektdaten …</p></div>`
      return
    }
    if (m.error) {
      panel.innerHTML = `<div class="eco-monitor"><p class="eco-err">Monitoring-Fehler: ${esc(m.error)}</p><button type="button" class="eco-btn-primary" id="eco-mon-refresh">Erneut prüfen</button></div>`
      panel.querySelector('#eco-mon-refresh').onclick = loadMonitor
      return
    }

    const t = m.telemetry
    const d = m.data
    const c = m.catalog
    panel.innerHTML = `
      <div class="eco-monitor">
        <div class="eco-sec-head">
          <div>
            <h2>LIVE-MONITORING · TOOLS & DATEN</h2>
            <small class="eco-muted">Stand: ${new Date(m.checked_at).toLocaleTimeString('de-DE')} · Server-Laufzeit: ${num(m.server.uptime_sec)}s · ${esc(m.server.go_version)} (${esc(m.server.os)}/${esc(m.server.arch)}) · KI-Zentrale: ${m.server.chat_busy ? 'arbeitet' : 'bereit'}</small>
          </div>
          <button type="button" class="eco-btn-primary" id="eco-mon-refresh">Jetzt prüfen</button>
        </div>

        <section class="eco-mon-grid">
          <div class="eco-kpi"><span>Workspaces</span><strong>${num(t.workspaces)}</strong></div>
          <div class="eco-kpi"><span>Projekte (≥30 Tickets)</span><strong>${num(t.projects)} (${num(t.projects_ready)})</strong></div>
          <div class="eco-kpi"><span>Gelaufene Tickets</span><strong>${num(t.tickets_total)}</strong></div>
          <div class="eco-kpi"><span>Geplante Tickets</span><strong>${num(t.planned_done)}/${num(t.planned_total)}</strong><small>offen ${t.planned_open} · aktiv ${t.planned_active}</small></div>
          <div class="eco-kpi"><span>Kontext-Tokens</span><strong>${num(t.context_tokens)}</strong></div>
          <div class="eco-kpi"><span>Ausgabe-Tokens</span><strong>${num(t.output_tokens)}</strong></div>
          <div class="eco-kpi"><span>Gesamtkosten</span><strong>${usd(t.cost_usd)}</strong><small>Ø ${(t.avg_ms / 1000).toFixed(1)}s / Ticket</small></div>
          <div class="eco-kpi"><span>Katalog</span><strong>${num(c.agents + c.skills + c.plugins)}</strong><small>${c.agents}A · ${c.skills}S · ${c.plugins}P</small></div>
        </section>

        <div class="eco-mon-cols">
          <section class="eco-box">
            <h3>TOOLS & CLIs</h3>
            <div class="eco-tool-list">
              ${m.tools.map(tool => `
                <div class="eco-tool-row">
                  <span class="eco-dot-state ${tool.available ? 'is-ok' : 'is-bad'}"></span>
                  <div>
                    <strong>${esc(tool.name)}</strong>
                    <small class="eco-muted">${tool.available ? esc(tool.version || 'verfügbar') : 'nicht gefunden'}</small>
                    ${tool.detail ? `<small class="eco-muted"> · ${esc(tool.detail)}</small>` : ''}
                    ${tool.path ? `<div class="eco-path">${esc(tool.path)}</div>` : ''}
                  </div>
                </div>
              `).join('')}
            </div>
          </section>

          <section class="eco-box">
            <h3>DATENBESTAND (DOCS & PCK)</h3>
            <div class="eco-data-list">
              <div><span>Reimarchiv (Einsilber gesamt)</span><strong>${num(d.rhyme_words)} Wörter</strong></div>
              <div><span>Vokal-Listen</span><strong>${d.rhyme_vowels.map(v => `${esc(v.vowel)}:${num(v.count)}`).join(' · ')}</strong></div>
              <div><span>Wortklassen-Datei</span><strong>${d.has_word_classes ? 'vorhanden' : 'fehlt'}</strong></div>
              <div><span>Lyrics-Texte (docs/lyrics)</span><strong>${num(d.lyrics_files)} Dateien</strong></div>
              <div><span>Markdown-Dokus (docs/)</span><strong>${num(d.docs_files)} Dateien</strong></div>
              <div><span>PCK-Dateien (pck/)</span><strong>${num(d.pck_files)} Dateien</strong></div>
              <div><span>Projekt-Dateien (docs/projekte)</span><strong>${num(d.project_files)} JSONs</strong></div>
              <div><span>Ökosystem-Datei</span><strong>${d.has_ecosystem ? 'vorhanden' : 'noch nicht gesichert'}</strong></div>
            </div>
          </section>
        </div>

        <div class="eco-mon-cols">
          <section class="eco-box">
            <h3>VERBRAUCH NACH ANBIETER</h3>
            ${t.by_provider?.length ? `
              <table class="eco-table">
                <thead><tr><th>Anbieter</th><th>Tickets</th><th>Kontext</th><th>Ausgabe</th><th>Ø Zeit</th><th>Kosten</th></tr></thead>
                <tbody>
                  ${t.by_provider.map(r => `<tr><td>${esc(r.provider)}</td><td>${num(r.tickets)}</td><td>${num(r.context_tokens)}</td><td>${num(r.output_tokens)}</td><td>${(r.avg_ms / 1000).toFixed(1)}s</td><td>${usd(r.cost_usd)}</td></tr>`).join('')}
                </tbody>
              </table>` : '<p class="eco-empty">Noch keine Ticket-Messungen vorhanden.</p>'}
          </section>

          <section class="eco-box">
            <h3>VERBRAUCH NACH MODELL</h3>
            ${t.by_model?.length ? `
              <table class="eco-table">
                <thead><tr><th>Modell</th><th>Anbieter</th><th>Tickets</th><th>Kontext</th><th>Ausgabe</th><th>Kosten</th></tr></thead>
                <tbody>
                  ${t.by_model.map(r => `<tr><td>${esc(r.model.split('/').pop())}</td><td>${esc(r.provider)}</td><td>${num(r.tickets)}</td><td>${num(r.context_tokens)}</td><td>${num(r.output_tokens)}</td><td>${usd(r.cost_usd)}</td></tr>`).join('')}
                </tbody>
              </table>` : '<p class="eco-empty">Noch keine Modell-Messungen vorhanden.</p>'}
          </section>
        </div>
      </div>`

    panel.querySelector('#eco-mon-refresh').onclick = loadMonitor
  }

  const render = () => {
    document.body.dataset.ecoSub = state.sub
    for (const b of ecoTabs.children) {
      b.setAttribute('aria-pressed', String(b.dataset.ecoTab === state.sub))
    }
    if (state.sub === 'canvas') {
      renderCanvas()
    } else if (state.sub === 'bots') {
      botCtrl.render(panel)
    } else if (state.sub === 'catalog') {
      renderCatalog()
    } else if (state.sub === 'monitor') {
      renderMonitor()
    } else {
      renderPlan()
    }
  }

  const setSub = sub => {
    if (!SUBS.includes(sub)) return
    state.sub = sub
    render()
    if (sub === 'canvas') canvas.fit()
    if (sub === 'monitor' && !state.monitor) loadMonitor()
  }

  // Toolbar wiring
  ecoTabs.addEventListener('click', e => {
    const b = e.target.closest('button[data-eco-tab]')
    if (b) setSub(b.dataset.ecoTab)
  })
  $('#eco-add-ws').addEventListener('click', promptNewWorkspace)
  $('#eco-add-proj').addEventListener('click', promptNewProject)
  $('#eco-bar').addEventListener('click', e => {
    const add = e.target.closest('button[data-add]')?.dataset.add
    if (add) addCatalogCard(add)
  })
  saveBtn.addEventListener('click', persistEco)

  window.addEventListener('lykos:projects-changed', e => {
    refreshProjects(e.detail?.id)
    if (state.sub === 'monitor') loadMonitor()
  })

  const loadAll = async () => {
    const [ecoData, projData] = await Promise.all([
      getEco().catch(() => ({ workspaces: [], cards: [] })),
      getProjects().catch(() => []),
    ])
    state.eco = {
      workspaces: ecoData.workspaces || [],
      cards: ecoData.cards || [],
      bots: ecoData.bots || [],
    }
    state.projects = projData || []
    state.loaded = true
    setDirty(false)
    if (state.projects.length && !state.selectedProjId) {
      await selectProject(state.projects[0].id, false)
    }
    render()
  }

  return {
    canvas,
    async onShow() {
      if (!state.loaded) {
        await loadAll()
      } else {
        await refreshProjects(state.selectedProjId)
      }
      if (state.sub === 'canvas') canvas.refresh()
    },
  }
}
