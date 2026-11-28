// Data access to the Go REST API. Errors arrive as {"error": "..."} and are thrown as Error.
const json = async url => {
  const res = await fetch(url)
  const body = await res.json().catch(() => ({ error: `invalid JSON from ${url}` }))
  if (!res.ok) throw new Error(body.error || `${url}: ${res.status}`)
  return body
}

export const getAll = () => json('/api/words')
export const getVowels = () => json('/api/vowels')
export const getVowel = id => json(`/api/vowels/${encodeURIComponent(id)}`)
export const getWords = id => json(`/api/vowels/${encodeURIComponent(id)}/words`)

// connectAgent opens the chat socket to the dev agent (main.go agent, port 8001) and reconnects every 2 s.
// onMessage gets each JSON message, onState 'open' or 'closed'; send returns false while disconnected.
export const connectAgent = ({ onMessage, onState }) => {
  let ws = null
  const open = () => {
    ws = new WebSocket(`ws://${location.hostname}:8001/agent`)
    ws.onopen = () => onState('open')
    ws.onmessage = e => { try { onMessage(JSON.parse(e.data)) } catch {} }
    ws.onclose = () => { onState('closed'); setTimeout(open, 2000) }
  }
  open()
  return { send: msg => ws?.readyState === WebSocket.OPEN && (ws.send(JSON.stringify(msg)), true) }
}
