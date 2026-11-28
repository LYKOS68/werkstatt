// Data access to the Go REST API. Errors arrive as {"error": "..."} and are thrown as Error.
// 204 has no body, so it resolves to null instead of failing on res.json().
const json = async (url, init) => {
  const res = await fetch(url, init)
  if (res.status === 204) return null
  const body = await res.json().catch(() => ({ error: `invalid JSON from ${url}` }))
  if (!res.ok) throw new Error(body.error || `${url}: ${res.status}`)
  return body
}

const send = (method, url, rec) =>
  json(url, { method, headers: { 'Content-Type': 'application/json' }, body: rec && JSON.stringify(rec) })

export const getAll = () => json('/api/words')
export const getVowels = () => json('/api/vowels')
export const getVowel = id => json(`/api/vowels/${encodeURIComponent(id)}`)
export const getWords = id => json(`/api/vowels/${encodeURIComponent(id)}/words`)

export const getAgentToken = () => json('/api/agent-token').then(b => b.token)
export const getHealth = () => json('/api/health')

// Layout is the whole canvas state ({pos, groups}); PUT replaces it and answers with the stored, sorted form.
export const getLayout = () => json('/api/layout')
export const putLayout = layout => send('PUT', '/api/layout', layout)

// crud gives list/get/create/update/remove for one table; update replaces the whole record.
const crud = base => ({
  list: () => json(base),
  get: id => json(`${base}/${id}`),
  create: rec => send('POST', base, rec),
  update: (id, rec) => send('PUT', `${base}/${id}`, rec),
  remove: id => send('DELETE', `${base}/${id}`),
})

export const inventory = crud('/api/inventory')
export const lyrics = crud('/api/lyrics')
export const tasks = crud('/api/tasks')

// connectAgent opens the chat socket to the dev agent (main.go agent, port 8001) and reconnects every 2 s.
// onMessage gets each JSON message, onState 'open', 'closed' or 'notoken'; send returns false while disconnected.
// The token is fetched on every attempt, so a bridge started after the page still connects.
export const connectAgent = ({ onMessage, onState }) => {
  let ws = null
  const open = async () => {
    const token = await getAgentToken().catch(() => '')
    if (!token) { onState('notoken'); return setTimeout(open, 2000) }
    ws = new WebSocket(`ws://${location.hostname}:8001/agent?token=${encodeURIComponent(token)}`)
    ws.onopen = () => onState('open')
    ws.onmessage = e => { try { onMessage(JSON.parse(e.data)) } catch {} }
    ws.onclose = () => { onState('closed'); setTimeout(open, 2000) }
  }
  open()
  return { send: msg => ws?.readyState === WebSocket.OPEN && (ws.send(JSON.stringify(msg)), true) }
}
