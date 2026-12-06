// KI-Zentrale: sends one instruction to the chosen CLI via POST /api/chat and shows the answer.
// Mode "Beraten" only reads, mode "Ändern" lets the CLI edit project files and lists what changed.
const $ = s => document.querySelector(s)
const chat = $('#chat'), log = $('#chat-log'), form = $('#chat-form'), input = $('#chat-input'), pick = $('#chat-provider'), send = $('#chat-send'), stop = $('#chat-stop'), modeBox = $('#chat-mode')
const toggle = $('#chat-toggle')
const NAMES = { opencode: 'OpenCode', agy: 'Antigravity', claude: 'Claude' }

// Panel is global (outside #home) so it can open on any view; state is remembered.
// Collapsed it docks centered at the bottom as a slim bar, expanded it shows the chat.
const setOpen = open => {
  chat.classList.toggle('is-collapsed', !open)
  toggle.setAttribute('aria-pressed', String(open))
  toggle.textContent = open ? '−' : '+'
  try { localStorage.setItem('lykos.chat.open', open ? '1' : '0') } catch {}
  if (open) input.focus()
}
toggle.addEventListener('click', () => setOpen(chat.classList.contains('is-collapsed')))
try { if (localStorage.getItem('lykos.chat.open') === '1') setOpen(true) } catch {}

// say appends one message; kind is "me", "ai", "sys", "err", "files" or "meter". textContent keeps AI output from becoming HTML.
const say = (kind, head, text) => {
  const p = document.createElement('p')
  p.className = `msg ${kind}`
  if (head) p.append(Object.assign(document.createElement('b'), { textContent: head }))
  p.append(text)
  log.append(p)
  log.scrollTop = log.scrollHeight
  return p
}

// choice turns the select value into { provider, model }: "auto", "agy", "claude" or "<provider>:<model>".
const choice = () => {
  const [provider, model = ''] = pick.value.split(/:(.*)/)
  return { provider, model }
}

// mode is "write" while the switch shows Ändern; the button text and send label follow it.
const mode = () => modeBox.querySelector('[aria-pressed="true"]').dataset.mode
modeBox.addEventListener('click', e => {
  const b = e.target.closest('button[data-mode]')
  if (!b) return
  modeBox.querySelectorAll('button').forEach(x => x.setAttribute('aria-pressed', String(x === b)))
  const write = b.dataset.mode === 'write'
  send.textContent = write ? 'Ausführen' : 'Senden'
  form.classList.toggle('is-write', write)
  say('sys', '', write
    ? 'Modus ÄNDERN: Die KI darf Projektdateien direkt bearbeiten. Danach steht hier, welche Dateien sich geändert haben.'
    : 'Modus BERATEN: Die KI liest nur und ändert nichts.')
})

// Projects: one project = one chat session with at least 30 tickets; every message is the next ticket.
const projectPick = $('#chat-project'), count = $('#chat-count')
const num = n => n.toLocaleString('de-DE')

// showTicket prints one ticket: the input, the answer, changed files and a measuring line.
const showTicket = (t, min) => {
  say('me', t.mode === 'write' ? '> du [ändern]: ' : '> du: ', t.input)
  const head = `< ${NAMES[t.provider]}${t.model ? ` · ${t.model.split('/').pop()}` : ''}: `
  say(t.error ? 'err' : 'ai', head, t.reply || t.error || '(keine Antwort)')
  if (t.mode === 'write') say('files', '# geänderte Dateien: ', t.changed?.length ? '\n' + t.changed.join('\n') : 'keine')
  const nr = t.nr ? `Ticket ${t.nr}/${min} · ` : ''
  const cost = t.cost_usd ? `${t.cost_usd.toFixed(4).replace('.', ',')} $` : 'kostenlos'
  say('meter', '', `# ${nr}Kontext ${num(t.context_tokens)} Tokens · Ausgabe ${num(t.output_tokens)} Tokens · ${cost} · ${(t.ms / 1000).toFixed(1)} s`)
}

const setCount = (n, min) => { count.textContent = projectPick.value ? `Ticket ${n}/${min}` : '' }

// loadProject shows the whole history of the chosen project, so the chat continues where it stopped.
const loadProject = async () => {
  log.replaceChildren()
  try { localStorage.setItem('lykos.chat.project', projectPick.value) } catch {}
  if (!projectPick.value) {
    setCount(0, 30)
    return say('sys', '', 'Ohne Projekt: Jede Nachricht ist ein neuer Lauf, die KI erinnert sich an nichts, nichts wird gespeichert.')
  }
  const res = await fetch(`/api/projects/${projectPick.value}`)
  if (!res.ok) return say('err', '! ', 'Projekt nicht ladbar')
  const p = await res.json()
  say('sys', '', `Projekt „${p.title}“${p.goal ? ` · Ziel: ${p.goal}` : ''} · Mindestens ${p.min_tickets} Tickets. Die KIs setzen ihre Sitzung in diesem Projekt fort.`)
  p.tickets.forEach(t => showTicket(t, p.min_tickets))
  setCount(p.tickets.length, p.min_tickets)
}

const option = p => new Option(`${p.title} · ${p.tickets}/${p.min_tickets}`, p.id)
const loadProjects = async select => {
  const list = await fetch('/api/projects').then(r => r.ok ? r.json() : []).catch(() => [])
  projectPick.replaceChildren(projectPick.options[0], ...list.map(option))
  let saved = select
  try { saved ??= localStorage.getItem('lykos.chat.project') } catch {}
  if (saved && list.some(p => p.id === saved)) projectPick.value = saved
  await loadProject()
}
projectPick.addEventListener('change', loadProject)

window.addEventListener('lykos:projects-changed', e => {
  if (e.detail?.fromChat) return
  loadProjects(e.detail?.id || projectPick.value)
})

window.addEventListener('lykos:open-chat-project', async e => {
  const { projectId, prompt: text } = e.detail || {}
  if (projectId) await loadProjects(projectId)
  setOpen(true)
  if (text) {
    input.value = text
    input.focus()
  }
})

$('#chat-new').addEventListener('click', async () => {
  const title = prompt('Projektname (großer Zielbereich):')?.trim()
  if (!title) return
  const goal = prompt('Projektziel (woran erkennst du nach 30 Tickets, dass es fertig ist?):')?.trim() ?? ''
  const res = await fetch('/api/projects', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ title, goal }) })
  const data = await res.json()
  if (!res.ok) return say('err', '! ', data.error ?? `Fehler ${res.status}`)
  await loadProjects(data.id)
  window.dispatchEvent(new CustomEvent('lykos:projects-changed', { detail: { id: data.id, fromChat: true } }))
})

let running = null
const ask = async message => {
  const { provider, model } = choice()
  const m = mode()
  const project = projectPick.value
  const label = provider === 'auto' ? 'Auto → Big Pickle' : NAMES[provider]
  const wait = say('sys', '', `${label} ${m === 'write' ? 'arbeitet an den Dateien' : 'denkt nach'} …`)
  running = new AbortController()
  send.disabled = true
  stop.disabled = false
  try {
    const res = await fetch('/api/chat', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ provider, model, message, mode: m, project }), signal: running.signal })
    const data = await res.json()
    wait.remove()
    if (!res.ok) return say('err', '! ', data.error ?? `Fehler ${res.status}`)
    showTicket(data.ticket, data.min_tickets)
    if (project) {
      setCount(data.ticket.nr, data.min_tickets)
      projectPick.selectedOptions[0].textContent = projectPick.selectedOptions[0].textContent.replace(/\d+\/(\d+)$/, `${data.ticket.nr}/$1`)
    }
    window.dispatchEvent(new CustomEvent('lykos:projects-changed', { detail: { id: project, fromChat: true } }))
  } catch (err) {
    wait.remove()
    if (err.name === 'AbortError') return say('sys', '', 'Abgebrochen.')
    say('err', '! ', `Server nicht erreichbar: ${err.message}`)
  } finally {
    running = null
    send.disabled = false
    stop.disabled = true
  }
}
stop.addEventListener('click', () => running?.abort())

form.addEventListener('submit', e => {
  e.preventDefault()
  const message = input.value.trim()
  if (!message || send.disabled) return
  input.value = ''
  ask(message)
})
// Enter sends, Shift+Enter makes a new line.
input.addEventListener('keydown', e => {
  if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); form.requestSubmit() }
})

// Model lists per CLI: opencode/… and Antigravity are free, hermes/… use Nous credit, Claude costs tokens.
fetch('/api/chat/models').then(r => r.ok ? r.json() : {}).then(({ opencode = [], agy = [], claude = [] }) => {
  const opt = (provider, m) => new Option(m.split('/').pop(), `${provider}:${m}`)
  $('#chat-opencode').append(...opencode.filter(m => m.startsWith('opencode/')).map(m => opt('opencode', m)))
  $('#chat-hermes').append(...opencode.filter(m => m.startsWith('hermes/')).map(m => opt('opencode', m)))
  $('#chat-agy').append(...agy.map(m => opt('agy', m)))
  $('#chat-claude').append(...claude.map(m => opt('claude', m)))
}).catch(() => {})
loadProjects()
