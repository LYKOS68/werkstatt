// KI-Zentrale: sends one instruction to the chosen CLI via POST /api/chat and shows the answer.
const $ = s => document.querySelector(s)
const log = $('#chat-log'), form = $('#chat-form'), input = $('#chat-input'), pick = $('#chat-provider'), send = $('#chat-send')
const NAMES = { opencode: 'OpenCode', agy: 'Antigravity', claude: 'Claude' }

// say appends one message; kind is "me", "ai", "sys" or "err". textContent keeps AI output from becoming HTML.
const say = (kind, head, text) => {
  const p = document.createElement('p')
  p.className = `msg ${kind}`
  if (head) p.append(Object.assign(document.createElement('b'), { textContent: head }))
  p.append(text)
  log.append(p)
  log.scrollTop = log.scrollHeight
  return p
}

// choice turns the select value into { provider, model }; OpenCode models carry the prefix "opencode:".
const choice = () => {
  const v = pick.value
  return v.startsWith('opencode:') ? { provider: 'opencode', model: v.slice(9) } : { provider: v, model: '' }
}

const ask = async message => {
  const { provider, model } = choice()
  const label = provider === 'auto' ? 'Auto → OpenCode' : NAMES[provider]
  say('me', '> du: ', message)
  const wait = say('sys', '', `${label} denkt nach …`)
  send.disabled = true
  try {
    const res = await fetch('/api/chat', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ provider, model, message }) })
    const data = await res.json()
    wait.remove()
    if (!res.ok) return say('err', '! ', data.error ?? `Fehler ${res.status}`)
    const head = `< ${NAMES[data.provider]}${data.model ? ` · ${data.model.split('/')[1]}` : ''} · ${(data.ms / 1000).toFixed(1)} s: `
    say(data.error ? 'err' : 'ai', head, data.reply || data.error || '(keine Antwort)')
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

// The OpenCode model list comes from `opencode models`; without it, Auto still works.
fetch('/api/chat/models').then(r => r.ok ? r.json() : { opencode: [] }).then(({ opencode }) => {
  $('#chat-opencode').append(...opencode.map(m => new Option(m.split('/')[1], `opencode:${m}`)))
}).catch(() => {})
