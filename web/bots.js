// Bot Onboarding, Configurator, Computer, Bot-Profil, Wissen, Erweitert (Aktionsregeln & Beobachtungen) & SSE Chat.
import {
  createBot, updateBot, runBotAction, checkBotPolicy, checkBotObservations, sendBotChat,
} from './api.js'

const esc = s => String(s ?? '')
  .replace(/&/g, '&amp;')
  .replace(/</g, '&lt;')
  .replace(/>/g, '&gt;')
  .replace(/"/g, '&quot;')

const uid = p => `${p}-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 6)}`

export const PERSONAS = {
  leer: {
    label: 'Leer',
    desc: 'Blanko-Teamkollege ohne Vorbelegung. Ideal für eigene Regeln und feste Aufgaben.',
    instructions: '',
  },
  assistenz: {
    label: 'Persönliche Assistenz',
    desc: 'Hilft bei Tagesplanung, Ticket-Struktur, Erinnerungen und kurzen Prüfungen im zugewiesenen Ordner.',
    instructions: 'Antworte kurz und präzise auf Deutsch. Prüfe zuerst deine zugewiesenen Wissensquellen und halte dich an alle Aktionsregeln.',
  },
  coder: {
    label: 'Werkstatt-Entwickler',
    desc: 'Unterstützt bei Go- und Web-Modulen innerhalb des freigegebenen Projektordners.',
    instructions: 'Arbeite ausschließlich im zugewiesenen Ordner. Lies nur benötigte Zeilen und melde jede geänderte Datei.',
  },
  monitor: {
    label: 'Beobachtungs-Agent',
    desc: 'Überwacht Webseiten, Ergebnisse, Termine und meldet Treffer über „Sag mir Bescheid, wenn...“.',
    instructions: 'Überwache definierte Ziele ressourcenschonend und protokolliere jede Abweichung unter Beobachtungen.',
  },
}

export const CLOUD_ICONS = [
  { id: 'cloud', glyph: '☁', label: 'Cloud' },
  { id: 'cloud-bolt', glyph: '⛈', label: 'Cloud-Blitz' },
  { id: 'cloud-eye', glyph: '☁👁', label: 'Cloud-Auge' },
  { id: 'cloud-sun', glyph: '⛅', label: 'Cloud-Fokus' },
  { id: 'wolf', glyph: '🐺', label: 'LYKOS' },
  { id: 'custom', glyph: '✦', label: 'Eigenes' },
]

export const iconGlyph = (bot) => {
  if (bot?.icon === 'custom' && bot?.custom_icon) return bot.custom_icon
  return CLOUD_ICONS.find(i => i.id === bot?.icon)?.glyph || '☁'
}

const TRIGGERS = [
  ['send_message', 'Nachrichten senden'],
  ['edit_file', 'Datei bearbeiten'],
  ['run_command', 'Terminal-Befehl ausführen'],
  ['web_request', 'Web-Anfrage senden'],
  ['spend_tokens', 'Tokens / Kosten verbrauchen'],
]

const ACTIONS = [
  ['ask_before', 'Vorher fragen'],
  ['allow', 'Erlauben'],
  ['block', 'Blockieren'],
]

const AUTONOMIES = [
  ['ask_before', 'Vor dem Handeln fragen', 'Jede Aktion und Nachricht wartet auf deine Bestätigung.'],
  ['ask_risky', 'Bei riskanten Aktionen fragen', 'Lesen und Antworten laufen frei; Dateien, Befehle und Kosten fragen nach.'],
  ['autonomous', 'Eigenständig handeln', 'Handelt direkt im Rahmen deiner Aktionsregeln und Ordner-Freigaben.'],
]

export function createBotController({ getState, onBotsChanged }) {
  let activeBotId = null
  let section = 'computer' // computer | profil | wissen | erweitert | gedaechtnis | routinen | apps | bibliothek
  let extTab = 'rules' // rules | observations | plugins | logs
  let sse = null
  let sseBotId = null
  let pendingPolicyMsg = null

  const closeSSE = () => {
    if (sse) { sse.close(); sse = null; sseBotId = null }
  }

  const ensureSSE = (botId, onEvent) => {
    if (!botId || sseBotId === botId) return
    closeSSE()
    sseBotId = botId
    sse = new EventSource(`/api/eco/bots/${encodeURIComponent(botId)}/stream`)
    sse.addEventListener('state', e => {
      try { onEvent('state', JSON.parse(e.data)) } catch {}
    })
    sse.addEventListener('message', e => {
      try { onEvent('message', JSON.parse(e.data)) } catch {}
    })
  }

  const getWorkspaceBots = () => {
    const { eco, selectedWs } = getState()
    const list = eco.bots || []
    if (selectedWs === 'all') return list
    if (selectedWs === 'none') return list.filter(b => !b.workspace_id)
    return list.filter(b => b.workspace_id === selectedWs)
  }

  const findBot = id => (getState().eco.bots || []).find(b => b.id === id)

  const syncBotInState = updated => {
    const { eco } = getState()
    const idx = eco.bots.findIndex(b => b.id === updated.id)
    if (idx >= 0) eco.bots[idx] = updated
    else eco.bots.push(updated)
    onBotsChanged(updated)
  }

  // Bot Configurator Modal ("Neuer Bot": Persona Tabs + Name & Cloud-Symbole)
  const dlg = document.createElement('dialog')
  dlg.className = 'eco-dialog eco-bot-dlg'
  document.body.append(dlg)

  const openConfigurator = (presetPersona = 'assistenz') => {
    const { eco, selectedWs } = getState()
    let curPersona = presetPersona in PERSONAS ? presetPersona : 'leer'
    let curIcon = 'cloud'
    const defaultWs = selectedWs !== 'all' && selectedWs !== 'none' ? selectedWs : (eco.workspaces[0]?.id || '')

    const renderDlg = () => {
      const p = PERSONAS[curPersona]
      dlg.innerHTML = `
        <form method="dialog" class="eco-dlg-form">
          <header class="eco-dlg-head">
            <span>Neuer Bot · KI-Kollege konfigurieren</span>
            <button type="button" class="eco-dlg-x">×</button>
          </header>
          <div class="eco-dlg-body">
            <div class="bot-cfg-block">
              <span class="eco-muted">1. Persona wählen</span>
              <div class="seg bot-persona-tabs">
                ${Object.entries(PERSONAS).map(([k, v]) =>
                  `<button type="button" data-persona="${k}" aria-pressed="${k === curPersona}">${esc(v.label)}</button>`
                ).join('')}
              </div>
              <p class="eco-muted bot-persona-desc">${esc(p.desc)}</p>
              <label>Anweisungen (Verhaltensregeln)
                <textarea name="instructions" rows="3" placeholder="Verhaltensregeln für den KI-Kollegen …">${esc(p.instructions)}</textarea>
              </label>
            </div>
            <div class="bot-cfg-block">
              <span class="eco-muted">2. Name und Symbol</span>
              <label>Bot-Name
                <input name="name" placeholder="z. B. Lykos-Assistenz" required>
              </label>
              <div class="bot-icon-bar" role="group" aria-label="Symbol wählen">
                ${CLOUD_ICONS.map(ic =>
                  `<button type="button" class="bot-icon-opt" data-icon="${ic.id}" aria-pressed="${ic.id === curIcon}"><span>${ic.glyph}</span><small>${esc(ic.label)}</small></button>`
                ).join('')}
              </div>
              <label class="bot-custom-icon-wrap${curIcon === 'custom' ? '' : ' is-hidden'}">Eigenes Symbol (Zeichen / Emoji)
                <input name="custom_icon" maxlength="6" placeholder="z. B. 🤖 oder ◈">
              </label>
            </div>
            <div class="bot-cfg-pair">
              <label>Workspace
                <select name="workspace_id">
                  <option value="">Ohne Workspace</option>
                  ${eco.workspaces.map(w => `<option value="${esc(w.id)}"${w.id === defaultWs ? ' selected' : ''}>${esc(w.name)}</option>`).join('')}
                </select>
              </label>
              <label>Zugewiesener Ordner (Kontext)
                <input name="folder" value="docs" placeholder="z. B. docs oder web">
              </label>
            </div>
          </div>
          <footer class="eco-dlg-foot">
            <button type="button" class="eco-btn-ghost eco-dlg-cancel">Abbrechen</button>
            <button type="submit" class="eco-btn-primary">Bot aktivieren</button>
          </footer>
        </form>`

      dlg.querySelector('.eco-dlg-x').onclick = () => dlg.close()
      dlg.querySelector('.eco-dlg-cancel').onclick = () => dlg.close()
      dlg.querySelectorAll('[data-persona]').forEach(b => {
        b.onclick = () => {
          curPersona = b.dataset.persona
          const ta = dlg.querySelector('textarea[name="instructions"]')
          const curName = dlg.querySelector('input[name="name"]').value
          renderDlg()
          if (curName) dlg.querySelector('input[name="name"]').value = curName
          if (!ta) return
        }
      })
      dlg.querySelectorAll('[data-icon]').forEach(b => {
        b.onclick = () => {
          curIcon = b.dataset.icon
          dlg.querySelectorAll('[data-icon]').forEach(x => x.setAttribute('aria-pressed', String(x === b)))
          dlg.querySelector('.bot-custom-icon-wrap').classList.toggle('is-hidden', curIcon !== 'custom')
        }
      })
      dlg.querySelector('form').onsubmit = async e => {
        e.preventDefault()
        const fd = new FormData(e.target)
        const payload = {
          name: fd.get('name').trim(),
          workspace_id: fd.get('workspace_id'),
          persona: curPersona,
          description: PERSONAS[curPersona].desc,
          instructions: fd.get('instructions').trim(),
          icon: curIcon,
          custom_icon: (fd.get('custom_icon') || '').trim(),
          folder: (fd.get('folder') || '').trim(),
          autonomy: 'ask_before',
          permissions: { read: true, write: false, terminal: false },
          computer: { state: 'schlafend', active_tab: 'bildschirm', history: [] },
          capabilities: { computer: true, voice: false, knowledge: true, email: false },
          schedule: { notifications: true, allow_calls: false },
        }
        const created = await createBot(payload)
        activeBotId = created.id
        syncBotInState(created)
        dlg.close()
      }
    }
    renderDlg()
    dlg.showModal()
  }

  const openImportDialog = () => {
    const { eco, selectedWs } = getState()
    const defaultWs = selectedWs !== 'all' && selectedWs !== 'none' ? selectedWs : (eco.workspaces[0]?.id || '')
    dlg.innerHTML = `
      <form method="dialog" class="eco-dlg-form">
        <header class="eco-dlg-head"><span>Bot-Setup importieren</span><button type="button" class="eco-dlg-x">×</button></header>
        <div class="eco-dlg-body">
          <label>JSON-Setup einfügen
            <textarea name="json" rows="6" placeholder='{"name":"Mein Bot","persona":"assistenz","instructions":"..."}' required></textarea>
          </label>
        </div>
        <footer class="eco-dlg-foot">
          <button type="button" class="eco-btn-ghost eco-dlg-cancel">Abbrechen</button>
          <button type="submit" class="eco-btn-primary">Importieren</button>
        </footer>
      </form>`
    dlg.querySelector('.eco-dlg-x').onclick = () => dlg.close()
    dlg.querySelector('.eco-dlg-cancel').onclick = () => dlg.close()
    dlg.querySelector('form').onsubmit = async e => {
      e.preventDefault()
      const raw = JSON.parse(new FormData(e.target).get('json'))
      delete raw.id
      raw.workspace_id = raw.workspace_id || defaultWs
      const created = await createBot(raw)
      activeBotId = created.id
      syncBotInState(created)
      dlg.close()
    }
    dlg.showModal()
  }

  const renderEmptyState = container => {
    closeSSE()
    container.innerHTML = `
      <div class="bot-empty">
        <div class="bot-empty-cloud">☁👁</div>
        <h2>Noch keine Bots in diesem Workspace vorhanden</h2>
        <p class="eco-muted">Aktiviere jetzt deinen ersten KI-Teamkollegen, importiere ein bestehendes Setup oder starte direkt mit einer Vorlage.</p>
        <div class="bot-empty-actions">
          <button type="button" class="eco-btn-primary" data-bot-new="assistenz">+ Neuen Bot konfigurieren</button>
          <button type="button" class="eco-btn-ghost" data-bot-tpl="assistenz">Vorlage: Persönliche Assistenz</button>
          <button type="button" class="eco-btn-ghost" data-bot-tpl="monitor">Vorlage: Beobachtungs-Agent</button>
          <button type="button" class="eco-btn-ghost" data-bot-import>Setup importieren</button>
        </div>
      </div>`
    container.querySelector('[data-bot-new]').onclick = () => openConfigurator('assistenz')
    container.querySelector('[data-bot-import]').onclick = openImportDialog
    container.querySelectorAll('[data-bot-tpl]').forEach(b => {
      b.onclick = () => openConfigurator(b.dataset.botTpl)
    })
  }

  const speakIfEnabled = (bot, text) => {
    if (!bot?.capabilities?.voice || !('speechSynthesis' in window) || !text) return
    try {
      window.speechSynthesis.cancel()
      const u = new SpeechSynthesisUtterance(text)
      u.lang = 'de-DE'
      window.speechSynthesis.speak(u)
    } catch {}
  }

  const renderBotView = (container, bot) => {
    ensureSSE(bot.id, (ev, data) => {
      if (ev === 'state' && data?.id === bot.id) {
        syncBotInState(data)
      } else if (ev === 'message' && data?.text) {
        if (data.role === 'bot') speakIfEnabled(bot, data.text)
      }
    })

    const wsBots = getWorkspaceBots()
    const comp = bot.computer || { state: 'schlafend', active_tab: 'bildschirm', history: [] }

    const topNav = `
      <header class="bot-topbar">
        <div class="bot-ident">
          <span class="bot-glyph">${esc(iconGlyph(bot))}</span>
          <div>
            <strong>${esc(bot.name)}</strong>
            <small class="eco-muted">Status: <b class="bot-state-tag">${esc(comp.state)}</b> · Autonomie: ${esc(AUTONOMIES.find(a => a[0] === bot.autonomy)?.[1] || bot.autonomy)}</small>
          </div>
        </div>
        <nav class="seg bot-subnav" aria-label="Bot-Bereiche">
          ${[
            ['computer', 'Computer'],
            ['profil', 'Bot-Profil'],
            ['wissen', 'Wissen'],
            ['erweitert', 'Erweitert'],
            ['gedaechtnis', 'Gedächtnis'],
            ['routinen', 'Routinen'],
            ['apps', 'Apps'],
            ['bibliothek', 'Bibliothek'],
          ].map(([id, lbl]) => `<button type="button" data-bsec="${id}" aria-pressed="${section === id}">${lbl}</button>`).join('')}
        </nav>
        <div class="eco-row-gap">
          <select id="bot-switcher" aria-label="Bot wechseln">
            ${wsBots.map(x => `<option value="${esc(x.id)}"${x.id === bot.id ? ' selected' : ''}>${esc(iconGlyph(x))} ${esc(x.name)}</option>`).join('')}
          </select>
          <button type="button" class="eco-mini-btn" id="bot-add-btn">+ Bot</button>
        </div>
      </header>`

    let bodyHtml = ''
    if (section === 'computer') {
      bodyHtml = `
        <section class="eco-box bot-computer">
          <div class="eco-sec-head">
            <div class="seg" role="tablist" aria-label="Computer-Reiter">
              ${[['bildschirm', 'Bildschirm'], ['terminal', 'Terminal'], ['dateien', 'Dateien'], ['verwalten', 'Verwalten']].map(([t, l]) =>
                `<button type="button" data-ctab="${t}" aria-pressed="${comp.active_tab === t}">${l}</button>`
              ).join('')}
            </div>
            <span class="eco-muted">Ordner: ${esc(bot.folder || 'werkstatt/')}</span>
          </div>
          <div id="bot-comp-stage" class="bot-comp-stage">
            ${comp.active_tab === 'bildschirm' ? (comp.state === 'schlafend' ? `
              <div class="bot-sleep">
                <div class="bot-empty-cloud">☁💤</div>
                <h3>Computer im Ruhezustand</h3>
                <p class="eco-muted">Wecke deinen KI-Kollegen auf oder wechsle in den aktiven Desktop-Modus.</p>
                <div class="eco-row-gap">
                  <button type="button" class="eco-btn-primary" data-cact="wake">Aufwecken</button>
                  <button type="button" class="eco-btn-ghost" data-cact="desktop">Zu Desktop wechseln</button>
                </div>
              </div>` : `
              <div class="bot-desktop">
                <div class="eco-sec-head">
                  <strong>Aktiver Desktop (${esc(comp.state)})</strong>
                  <button type="button" class="eco-mini-btn" data-cact="sleep">Ruhezustand</button>
                </div>
                <p class="eco-muted">Kontext-Grenze: Ordner <code>${esc(bot.folder || 'docs')}</code> · ${bot.knowledge.length} Wissensquellen · ${bot.action_rules.length} Aktionsregeln aktiv.</p>
                <div class="bot-desktop-grid">
                  <div class="eco-kpi"><span>Freigaben</span><strong>${bot.permissions.read ? 'R' : '-'}${bot.permissions.write ? 'W' : '-'}${bot.permissions.terminal ? 'T' : '-'}</strong></div>
                  <div class="eco-kpi"><span>Beobachtungen</span><strong>${bot.observations.filter(o => o.active).length} aktiv</strong></div>
                  <div class="eco-kpi"><span>Verlauf</span><strong>${bot.messages.length} Nachr.</strong></div>
                </div>
              </div>`) : ''}
            ${comp.active_tab === 'terminal' ? `
              <div class="bot-terminal">
                <pre class="bot-term-out">${esc((comp.history || []).join('\n') || 'Diagnose-Terminal bereit (Eingabe: help, pwd, ls, date, status, go-version)')}</pre>
                <form id="bot-term-form" class="eco-row-gap">
                  <input name="cmd" placeholder="Befehl eingeben (z. B. help, ls, status) …" style="flex:1">
                  <button type="submit" class="eco-btn-primary">Ausführen</button>
                </form>
              </div>` : ''}
            ${comp.active_tab === 'dateien' ? `
              <div class="bot-files">
                <div class="eco-sec-head">
                  <strong>Zugewiesener Ordner: ${esc(bot.folder || 'docs')}</strong>
                  <button type="button" class="eco-mini-btn" id="bot-files-load">Dateien laden</button>
                </div>
                <div id="bot-files-list" class="eco-muted">Klicke auf „Dateien laden“, um ausschließlich den freigegebenen Ordner einzusehen.</div>
              </div>` : ''}
            ${comp.active_tab === 'verwalten' ? `
              <div class="bot-manage">
                <p class="eco-muted">Steuere den Systemzustand dieses Bot-Computers und spare Rechenzeit im Ruhezustand.</p>
                <div class="eco-row-gap">
                  <button type="button" class="eco-btn-primary" data-cact="wake">Aufwecken</button>
                  <button type="button" class="eco-btn-ghost" data-cact="desktop">Zu Desktop wechseln</button>
                  <button type="button" class="eco-btn-ghost" data-cact="sleep">Ruhezustand</button>
                </div>
              </div>` : ''}
          </div>
        </section>`
    } else if (section === 'profil') {
      bodyHtml = `
        <form id="bot-profile-form" class="bot-profile-grid">
          <section class="eco-box">
            <h3>PROFIL & ORDNER-ZUWEISUNG</h3>
            <div class="eco-dlg-body" style="padding:8px 0">
              <label>Bot-Name<input name="name" value="${esc(bot.name)}" required></label>
              <label>Symbol
                <select name="icon">
                  ${CLOUD_ICONS.map(ic => `<option value="${ic.id}"${bot.icon === ic.id ? ' selected' : ''}>${ic.glyph} ${esc(ic.label)}</option>`).join('')}
                </select>
              </label>
              <label>Eigenes Symbol (falls „Eigenes“)<input name="custom_icon" value="${esc(bot.custom_icon || '')}" maxlength="6"></label>
              <label>Anweisungen<textarea name="instructions" rows="3">${esc(bot.instructions || '')}</textarea></label>
              <label>Zugewiesener Ordner (Kontext-Begrenzung)<input name="folder" value="${esc(bot.folder || '')}" placeholder="z. B. docs oder web"></label>
              <div class="bot-checks">
                <label><input type="checkbox" name="perm_read"${bot.permissions.read ? ' checked' : ''}> Lesen</label>
                <label><input type="checkbox" name="perm_write"${bot.permissions.write ? ' checked' : ''}> Schreiben</label>
                <label><input type="checkbox" name="perm_terminal"${bot.permissions.terminal ? ' checked' : ''}> Terminal</label>
              </div>
            </div>
          </section>

          <section class="eco-box">
            <h3>GEHIRN (3-STUFEN-AUTONOMIE)</h3>
            <div class="bot-autonomy-list">
              ${AUTONOMIES.map(([val, title, desc]) => `
                <label class="bot-radio-card">
                  <input type="radio" name="autonomy" value="${val}"${bot.autonomy === val ? ' checked' : ''}>
                  <div><strong>${esc(title)}</strong><p class="eco-muted">${esc(desc)}</p></div>
                </label>`).join('')}
            </div>

            <h3 style="margin-top:12px">FÄHIGKEITEN</h3>
            <div class="bot-checks">
              <label><input type="checkbox" name="cap_computer"${bot.capabilities.computer ? ' checked' : ''}> Zugriff auf Computer</label>
              <label><input type="checkbox" name="cap_voice"${bot.capabilities.voice ? ' checked' : ''}> Automatische Vorlesestimme</label>
              <label><input type="checkbox" name="cap_knowledge"${bot.capabilities.knowledge ? ' checked' : ''}> Wissensdatenbanken</label>
              <label><input type="checkbox" name="cap_email"${bot.capabilities.email ? ' checked' : ''}> Eigene E-Mail-Adresse</label>
            </div>
            <label style="margin-top:6px;display:flex;flex-direction:column;gap:3px">E-Mail-Adresse
              <input name="email_address" value="${esc(bot.capabilities.email_address || '')}" placeholder="bot@offgridyt.local">
            </label>

            <h3 style="margin-top:12px">ZEITPLAN</h3>
            <div class="bot-checks">
              <label><input type="checkbox" name="sched_notif"${bot.schedule.notifications ? ' checked' : ''}> Benachrichtigungen</label>
              <label><input type="checkbox" name="sched_calls"${bot.schedule.allow_calls ? ' checked' : ''}> Anruferlaubnisse</label>
            </div>
            <label style="margin-top:6px;display:flex;flex-direction:column;gap:3px">Ruhezeiten
              <input name="quiet_hours" value="${esc(bot.schedule.quiet_hours || '')}" placeholder="z. B. 22:00–07:00">
            </label>
          </section>

          <div class="eco-span-full">
            <button type="submit" class="eco-btn-primary">Bot-Profil & Berechtigungen speichern</button>
          </div>
        </form>`
    } else if (section === 'wissen') {
      bodyHtml = `
        <section class="eco-box">
          <div class="eco-sec-head">
            <h3>WISSEN · EXTERNE DOKUMENTE & KONTEXT-BASIS</h3>
            <small class="eco-muted">Zugewiesener Ordner: ${esc(bot.folder || 'nicht festgelegt')}</small>
          </div>
          <form id="bot-know-form" class="eco-ticket-form">
            <input name="title" placeholder="Titel des Dokuments / Wissensquelle …" required>
            <select name="type">
              <option value="datei">Datei</option>
              <option value="ordner">Ordner</option>
              <option value="url">URL</option>
              <option value="notiz">Notiz</option>
            </select>
            <input name="target" placeholder="Pfad oder URL (z. B. docs/projekt-umbau.md)">
            <input name="snippet" placeholder="Kernaussage / kompakter Auszug für den Kontext">
            <button type="submit" class="eco-btn-accent">+ Quelle einbinden</button>
          </form>
          <div class="eco-ticket-list">
            ${bot.knowledge.length ? bot.knowledge.map((k, i) => `
              <article class="eco-ticket-row">
                <div class="eco-ticket-head">
                  <span class="eco-badge">${esc(k.type)}</span>
                  <strong>${esc(k.title)}</strong>
                  <span class="eco-muted">${esc(k.target || '')}</span>
                  <button type="button" class="eco-icon-btn" data-del-know="${i}">×</button>
                </div>
                ${k.snippet ? `<p class="eco-muted">${esc(k.snippet)}</p>` : ''}
              </article>
            `).join('') : '<p class="eco-empty">Noch keine externen Wissensdokumente eingebunden.</p>'}
          </div>
        </section>`
    } else if (section === 'erweitert' || section === 'routinen' || section === 'apps' || section === 'gedaechtnis' || section === 'bibliothek') {
      const effectiveTab = section === 'routinen' ? 'observations'
        : section === 'apps' ? 'plugins'
        : section === 'gedaechtnis' ? 'logs'
        : section === 'bibliothek' ? 'share'
        : extTab
      bodyHtml = `
        <section class="eco-box">
          <div class="eco-sec-head">
            <div class="seg">
              ${[
                ['rules', 'Aktionsregeln'],
                ['observations', 'Beobachtungen'],
                ['plugins', 'Plugins & Chat-Apps'],
                ['logs', 'Aktivität & Replays'],
                ['share', 'Teilen / Reset'],
              ].map(([k, l]) => `<button type="button" data-etab="${k}" aria-pressed="${effectiveTab === k}">${l}</button>`).join('')}
            </div>
          </div>

          ${effectiveTab === 'rules' ? `
            <form id="bot-rule-form" class="eco-ticket-form">
              <select name="trigger">${TRIGGERS.map(([v, l]) => `<option value="${v}">${esc(l)}</option>`).join('')}</select>
              <select name="action">${ACTIONS.map(([v, l]) => `<option value="${v}">${esc(l)}</option>`).join('')}</select>
              <input name="allowed_domains" placeholder="Erlaubte Domains (kommagetrennt, z. B. localhost, github.com)">
              <input name="max_cost_usd" type="number" step="0.001" placeholder="Finanzielles Limit in USD (z. B. 0.05)">
              <input name="note" placeholder="Begründung / Regel-Notiz">
              <button type="submit" class="eco-btn-accent">+ Aktionsregel hinzufügen</button>
            </form>
            <div class="eco-row-gap" style="margin-bottom:8px">
              <button type="button" class="eco-mini-btn" id="bot-policy-test">Policy-Engine testen</button>
              <output id="bot-policy-out" class="eco-muted"></output>
            </div>
            <div class="eco-ticket-list">
              ${bot.action_rules.length ? bot.action_rules.map((r, i) => `
                <article class="eco-ticket-row">
                  <div class="eco-ticket-head">
                    <span class="eco-badge">${esc(TRIGGERS.find(t => t[0] === r.trigger)?.[1] || r.trigger)}</span>
                    <span class="eco-badge">${esc(ACTIONS.find(a => a[0] === r.action)?.[1] || r.action)}</span>
                    <span class="eco-muted">${r.allowed_domains ? `Domains: ${esc(r.allowed_domains)}` : ''}${r.max_cost_usd ? ` · Max: $${r.max_cost_usd}` : ''}</span>
                    <button type="button" class="eco-icon-btn" data-del-rule="${i}">×</button>
                  </div>
                  ${r.note ? `<p class="eco-muted">${esc(r.note)}</p>` : ''}
                </article>`).join('') : '<p class="eco-empty">Noch keine Aktionsregeln definiert. Es greift die 3-Stufen-Autonomie unter „Gehirn“.</p>'}
            </div>` : ''}

          ${effectiveTab === 'observations' ? `
            <div class="eco-sec-head">
              <span class="eco-muted">Event-getriebene Überwachung (Scheduler prüft alle 30s)</span>
              <button type="button" class="eco-mini-btn" id="bot-obs-check">Jetzt prüfen</button>
            </div>
            <form id="bot-obs-form" class="eco-ticket-form">
              <input name="command" placeholder="Sag mir Bescheid, wenn … (z. B. http://localhost:8000 erreichbar ist)" required>
              <select name="target_type">
                <option value="web">Webseite</option>
                <option value="antwort">Antwort</option>
                <option value="ergebnis">Ergebnis</option>
                <option value="zeit">Uhrzeit</option>
              </select>
              <input name="target" placeholder="Ziel (URL oder HH:MM)">
              <button type="submit" class="eco-btn-accent">+ Überwachungsauftrag</button>
            </form>
            ${bot.observations.filter(o => o.active).length === 0 ? `
              <div class="bot-sleep">
                <div class="bot-empty-cloud">☁👁</div>
                <h3>Keine Überwachungsaufträge aktiv</h3>
                <p class="eco-muted">Erteile im Chat oder oben einfach den Befehl <strong>„Sag mir Bescheid, wenn...“</strong>, woraufhin Webseiten, Antworten, Ergebnisse oder Uhrzeiten kontinuierlich überwacht werden.</p>
              </div>` : ''}
            <div class="eco-ticket-list">
              ${bot.observations.map((o, i) => `
                <article class="eco-ticket-row">
                  <div class="eco-ticket-head">
                    <span class="eco-badge">${esc(o.target_type)}</span>
                    <strong>${esc(o.command)}</strong>
                    <span class="eco-muted">${esc(o.last_status || 'wartend')}${o.triggered ? ' · AUSGELÖST' : ''}</span>
                    <button type="button" class="eco-icon-btn" data-del-obs="${i}">×</button>
                  </div>
                </article>`).join('')}
            </div>` : ''}

          ${effectiveTab === 'plugins' ? `
            <form id="bot-apps-form" class="eco-dlg-body" style="padding:4px 0">
              <label>Aktive Plugins (kommagetrennt, aus Katalog)<input name="plugins" value="${esc(bot.plugins.join(', '))}" placeholder="z. B. Go-Experte, Reimarchiv"></label>
              <div class="bot-cfg-pair">
                <label>Slack Webhook / Kanal<input name="slack_target" value="${esc(bot.chat_apps?.slack?.target || '')}" placeholder="#offgridyt"><small><input type="checkbox" name="slack_on"${bot.chat_apps?.slack?.enabled ? ' checked' : ''}> Slack aktiv</small></label>
                <label>Telegram Chat-ID<input name="tg_target" value="${esc(bot.chat_apps?.telegram?.target || '')}" placeholder="@kanal / ID"><small><input type="checkbox" name="tg_on"${bot.chat_apps?.telegram?.enabled ? ' checked' : ''}> Telegram aktiv</small></label>
              </div>
              <button type="submit" class="eco-btn-primary">Plugins & Chat-Apps speichern</button>
            </form>` : ''}

          ${effectiveTab === 'logs' ? `
            <div class="eco-ticket-list">
              ${bot.events.length ? [...bot.events].reverse().map(ev => `
                <article class="eco-ticket-row">
                  <div class="eco-ticket-head">
                    <span class="eco-badge">${esc(ev.kind)}</span>
                    <strong>${esc(ev.summary)}</strong>
                    <span class="eco-muted">${new Date(ev.time).toLocaleTimeString('de-DE')}</span>
                  </div>
                  ${ev.detail ? `<p class="eco-muted">${esc(ev.detail)}</p>` : ''}
                </article>`).join('') : '<p class="eco-empty">Noch keine Ereignisse protokolliert.</p>'}
            </div>` : ''}

          ${effectiveTab === 'share' ? `
            <div class="eco-row-gap">
              <button type="button" class="eco-btn-primary" id="bot-toggle-pub">${bot.published ? 'Veröffentlicht (deaktivieren)' : 'Bot veröffentlichen'}</button>
              <button type="button" class="eco-btn-ghost" id="bot-export-json">Setup als JSON kopieren</button>
              <button type="button" class="eco-btn-ghost" id="bot-reset-btn">Bot zurücksetzen</button>
            </div>
            <output id="bot-share-out" class="eco-muted" style="margin-top:8px;display:block"></output>` : ''}
        </section>`
    }

    const chatHtml = `
      <section class="eco-box bot-chat-box">
        <div class="eco-sec-head">
          <h3>TEAMKOLLEGE CHAT (SSE & HISTORIE)</h3>
          <div class="eco-row-gap">
            <button type="button" class="eco-mini-btn" id="bot-media-voice" title="Vorlesen testen">🔊 Vorlesen</button>
            <button type="button" class="eco-mini-btn" id="bot-media-stop" title="Sprache stoppen">⏹ Stopp</button>
          </div>
        </div>
        <div class="bot-chat-log" id="bot-chat-log">
          ${bot.messages.length ? bot.messages.map(m => `
            <p class="msg ${m.role === 'user' ? 'me' : 'ai'}">
              <b>${m.role === 'user' ? '> du: ' : `< ${esc(bot.name)}: `}</b>${esc(m.text)}
              ${m.context_tokens ? `<span class="eco-muted"> (${m.context_tokens} Tok)</span>` : ''}
            </p>`).join('') : '<p class="eco-muted">Starte ein Gespräch oder nutze einen Schnellstart-Vorschlag.</p>'}
        </div>
        ${pendingPolicyMsg ? `
          <div class="bot-policy-gate">
            <span>Freigabe nötig: „${esc(pendingPolicyMsg)}“</span>
            <button type="button" class="eco-btn-primary" id="bot-approve-send">Jetzt freigeben & senden</button>
            <button type="button" class="eco-btn-ghost" id="bot-cancel-send">Abbrechen</button>
          </div>` : ''}
        <div class="bot-quick">
          ${[
            'Sag mir Bescheid, wenn http://localhost:8000 erreichbar ist',
            'Fasse deinen zugewiesenen Ordner kurz zusammen',
            'Welchen Status und welche Regeln hast du aktiv?',
          ].map(q => `<button type="button" class="eco-mini-btn" data-bquick="${esc(q)}">${esc(q)}</button>`).join('')}
        </div>
        <form id="bot-chat-form" class="eco-row-gap">
          <input name="message" placeholder="Nachricht oder „Sag mir Bescheid, wenn...“ an ${esc(bot.name)} …" style="flex:1" required>
          <button type="submit" class="eco-btn-primary">Senden</button>
        </form>
      </section>`

    container.innerHTML = `<div class="bot-shell">${topNav}${bodyHtml}${chatHtml}</div>`

    // Wire events
    container.querySelector('#bot-switcher').onchange = e => { activeBotId = e.target.value; render(container) }
    container.querySelector('#bot-add-btn').onclick = () => openConfigurator('assistenz')
    container.querySelectorAll('[data-bsec]').forEach(b => {
      b.onclick = () => { section = b.dataset.bsec; render(container) }
    })
    container.querySelectorAll('[data-ctab]').forEach(b => {
      b.onclick = async () => {
        const next = { ...bot, computer: { ...comp, active_tab: b.dataset.ctab } }
        syncBotInState(await updateBot(bot.id, next))
      }
    })
    container.querySelectorAll('[data-cact]').forEach(b => {
      b.onclick = async () => {
        const res = await runBotAction(bot.id, b.dataset.cact)
        if (res.bot) syncBotInState(res.bot)
      }
    })
    container.querySelector('#bot-term-form')?.addEventListener('submit', async e => {
      e.preventDefault()
      const cmd = new FormData(e.target).get('cmd')
      const res = await runBotAction(bot.id, 'terminal', cmd)
      if (res.bot) syncBotInState(res.bot)
    })
    container.querySelector('#bot-files-load')?.addEventListener('click', async () => {
      const res = await runBotAction(bot.id, 'files')
      const box = container.querySelector('#bot-files-list')
      if (box) box.textContent = res.files?.length ? res.files.join(' · ') : (res.error || 'Ordner ist leer')
    })

    container.querySelector('#bot-profile-form')?.addEventListener('submit', async e => {
      e.preventDefault()
      const fd = new FormData(e.target)
      const next = {
        ...bot,
        name: fd.get('name').trim(),
        icon: fd.get('icon'),
        custom_icon: fd.get('custom_icon').trim(),
        instructions: fd.get('instructions').trim(),
        folder: fd.get('folder').trim(),
        permissions: {
          read: fd.get('perm_read') === 'on',
          write: fd.get('perm_write') === 'on',
          terminal: fd.get('perm_terminal') === 'on',
        },
        autonomy: fd.get('autonomy'),
        capabilities: {
          computer: fd.get('cap_computer') === 'on',
          voice: fd.get('cap_voice') === 'on',
          knowledge: fd.get('cap_knowledge') === 'on',
          email: fd.get('cap_email') === 'on',
          email_address: fd.get('email_address').trim(),
        },
        schedule: {
          notifications: fd.get('sched_notif') === 'on',
          allow_calls: fd.get('sched_calls') === 'on',
          quiet_hours: fd.get('quiet_hours').trim(),
        },
      }
      syncBotInState(await updateBot(bot.id, next))
    })

    container.querySelector('#bot-know-form')?.addEventListener('submit', async e => {
      e.preventDefault()
      const fd = new FormData(e.target)
      const next = {
        ...bot,
        knowledge: [...bot.knowledge, {
          id: uid('kn'),
          title: fd.get('title').trim(),
          type: fd.get('type'),
          target: fd.get('target').trim(),
          snippet: fd.get('snippet').trim(),
        }],
      }
      syncBotInState(await updateBot(bot.id, next))
    })
    container.querySelectorAll('[data-del-know]').forEach(b => {
      b.onclick = async () => {
        const idx = Number(b.dataset.delKnow)
        syncBotInState(await updateBot(bot.id, { ...bot, knowledge: bot.knowledge.filter((_, i) => i !== idx) }))
      }
    })

    container.querySelectorAll('[data-etab]').forEach(b => {
      b.onclick = () => { section = 'erweitert'; extTab = b.dataset.etab; render(container) }
    })
    container.querySelector('#bot-rule-form')?.addEventListener('submit', async e => {
      e.preventDefault()
      const fd = new FormData(e.target)
      const rule = {
        id: uid('rule'),
        trigger: fd.get('trigger'),
        action: fd.get('action'),
        allowed_domains: fd.get('allowed_domains').trim(),
        max_cost_usd: Number(fd.get('max_cost_usd')) || 0,
        note: fd.get('note').trim(),
      }
      syncBotInState(await updateBot(bot.id, { ...bot, action_rules: [...bot.action_rules, rule] }))
    })
    container.querySelectorAll('[data-del-rule]').forEach(b => {
      b.onclick = async () => {
        const idx = Number(b.dataset.delRule)
        syncBotInState(await updateBot(bot.id, { ...bot, action_rules: bot.action_rules.filter((_, i) => i !== idx) }))
      }
    })
    container.querySelector('#bot-policy-test')?.addEventListener('click', async () => {
      const res = await checkBotPolicy(bot.id, { trigger: 'send_message', target: 'https://localhost:8000', cost_usd: 0.01 })
      const out = container.querySelector('#bot-policy-out')
      if (out) out.textContent = `${res.decision.toUpperCase()}: ${res.reason}`
    })

    container.querySelector('#bot-obs-form')?.addEventListener('submit', async e => {
      e.preventDefault()
      const fd = new FormData(e.target)
      const obs = {
        id: uid('obs'),
        command: fd.get('command').trim(),
        target_type: fd.get('target_type'),
        target: fd.get('target').trim(),
        interval_sec: 60,
        active: true,
        last_status: 'aktiviert',
      }
      syncBotInState(await updateBot(bot.id, { ...bot, observations: [...bot.observations, obs] }))
    })
    container.querySelector('#bot-obs-check')?.addEventListener('click', async () => {
      const res = await checkBotObservations(bot.id)
      if (res.bot) syncBotInState(res.bot)
    })
    container.querySelectorAll('[data-del-obs]').forEach(b => {
      b.onclick = async () => {
        const idx = Number(b.dataset.delObs)
        syncBotInState(await updateBot(bot.id, { ...bot, observations: bot.observations.filter((_, i) => i !== idx) }))
      }
    })

    container.querySelector('#bot-apps-form')?.addEventListener('submit', async e => {
      e.preventDefault()
      const fd = new FormData(e.target)
      const plugins = String(fd.get('plugins') || '').split(',').map(s => s.trim()).filter(Boolean)
      syncBotInState(await updateBot(bot.id, {
        ...bot,
        plugins,
        chat_apps: {
          slack: { enabled: fd.get('slack_on') === 'on', target: fd.get('slack_target').trim() },
          telegram: { enabled: fd.get('tg_on') === 'on', target: fd.get('tg_target').trim() },
        },
      }))
    })

    container.querySelector('#bot-toggle-pub')?.addEventListener('click', async () => {
      syncBotInState(await updateBot(bot.id, { ...bot, published: !bot.published }))
    })
    container.querySelector('#bot-export-json')?.addEventListener('click', async () => {
      await navigator.clipboard?.writeText(JSON.stringify(bot, null, 2)).catch(() => {})
      const out = container.querySelector('#bot-share-out')
      if (out) out.textContent = 'Bot-Setup in Zwischenablage kopiert.'
    })
    container.querySelector('#bot-reset-btn')?.addEventListener('click', async () => {
      const res = await runBotAction(bot.id, 'reset')
      if (res.bot) syncBotInState(res.bot)
    })

    // Bottom Chat + Quickstart + Media
    const submitChat = async (message, approve = false) => {
      const res = await sendBotChat(bot.id, { message, approve })
      if (res.policy?.decision === 'ask_before') {
        pendingPolicyMsg = res.pending_message || message
        if (res.bot) syncBotInState(res.bot)
        return
      }
      pendingPolicyMsg = null
      if (res.bot) syncBotInState(res.bot)
    }
    container.querySelector('#bot-chat-form')?.addEventListener('submit', async e => {
      e.preventDefault()
      const inp = e.target.querySelector('input[name="message"]')
      const msg = inp.value.trim()
      if (!msg) return
      inp.value = ''
      await submitChat(msg, false)
    })
    container.querySelectorAll('[data-bquick]').forEach(b => {
      b.onclick = () => submitChat(b.dataset.bquick, false)
    })
    container.querySelector('#bot-approve-send')?.addEventListener('click', () => {
      if (pendingPolicyMsg) submitChat(pendingPolicyMsg, true)
    })
    container.querySelector('#bot-cancel-send')?.addEventListener('click', () => {
      pendingPolicyMsg = null
      render(container)
    })
    container.querySelector('#bot-media-voice')?.addEventListener('click', () => {
      const last = [...bot.messages].reverse().find(m => m.role === 'bot')
      if (last) speakIfEnabled({ capabilities: { voice: true } }, last.text)
    })
    container.querySelector('#bot-media-stop')?.addEventListener('click', () => window.speechSynthesis?.cancel())
    const logEl = container.querySelector('#bot-chat-log')
    if (logEl) logEl.scrollTop = logEl.scrollHeight
  }

  const render = container => {
    const bots = getWorkspaceBots()
    if (!bots.length) return renderEmptyState(container)
    const bot = findBot(activeBotId) && bots.some(b => b.id === activeBotId) ? findBot(activeBotId) : bots[0]
    activeBotId = bot.id
    renderBotView(container, bot)
  }

  return { render, openConfigurator }
}
