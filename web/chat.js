// KI-Zentrale: sends one instruction to the chosen CLI via POST /api/chat and shows the answer.
// Mode "Beraten" only reads, mode "Ändern" lets the CLI edit project files and lists what changed.
const $ = s => document.querySelector(s)
const log = $('#chat-log'), form = $('#chat-form'), input = $('#chat-input'), pick = $('#chat-provider'), send = $('#chat-send'), modeBox = $('#chat-mode')
const NAMES = { opencode: 'OpenCode', agy: 'Antigravity', claude: 'Claude' }

// say appends one message; kind is "me", "ai", "sys", "err" or "files". textContent keeps AI output from becoming HTML.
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

const ask = async message => {
  const { provider, model } = choice()
  const m = mode()
  const label = provider === 'auto' ? 'Auto → Big Pickle' : NAMES[provider]
  say('me', m === 'write' ? '> du [ändern]: ' : '> du: ', message)
  const wait = say('sys', '', `${label} ${m === 'write' ? 'arbeitet an den Dateien' : 'denkt nach'} …`)
  send.disabled = true
  try {
    const res = await fetch('/api/chat', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ provider, model, message, mode: m }) })
    const data = await res.json()
    wait.remove()
    if (!res.ok) return say('err', '! ', data.error ?? `Fehler ${res.status}`)
    const head = `< ${NAMES[data.provider]}${data.model ? ` · ${data.model.split('/').pop()}` : ''} · ${(data.ms / 1000).toFixed(1)} s: `
    say(data.error ? 'err' : 'ai', head, data.reply || data.error || '(keine Antwort)')
    if (data.mode === 'write') {
      say('files', '# geänderte Dateien: ', data.changed?.length ? '\n' + data.changed.join('\n') : 'keine')
    }
  } catch (err) {
    wait.remove()
    say('err', '! ', `Server nicht erreichbar: ${err.message}`)
  } finally {
    send.disabled = false
  }
}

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
