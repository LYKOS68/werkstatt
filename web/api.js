// Data access to the Go REST API. Errors arrive as {"error": "..."} and are thrown as Error.
const json = async (url, init) => {
  const res = await fetch(url, init)
  const body = await res.json().catch(() => ({ error: `invalid JSON from ${url}` }))
  if (!res.ok) throw new Error(body.error || `${url}: ${res.status}`)
  return body
}

const send = (url, method, data) => json(url, {
  method,
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify(data),
})

export const getAll = () => json('/api/words')
export const getEco = () => json('/api/eco')
export const saveEco = eco => send('/api/eco', 'PUT', eco)
export const getMonitor = () => json('/api/eco/monitor')
export const getProjects = () => json('/api/projects')
export const getProject = id => json(`/api/projects/${id}`)
export const createProject = data => send('/api/projects', 'POST', data)
export const updateProject = (id, data) => send(`/api/projects/${id}`, 'PUT', data)

// Bot endpoints
export const createBot = data => send('/api/eco/bots', 'POST', data)
export const getBot = id => json(`/api/eco/bots/${id}`)
export const updateBot = (id, data) => send(`/api/eco/bots/${id}`, 'PUT', data)
export const runBotAction = (id, action, input = '') => send(`/api/eco/bots/${id}/action`, 'POST', { action, input })
export const checkBotPolicy = (id, payload) => send(`/api/eco/bots/${id}/policy-check`, 'POST', payload)
export const checkBotObservations = id => send(`/api/eco/bots/${id}/observations/check`, 'POST', {})
export const sendBotChat = (id, payload) => send(`/api/eco/bots/${id}/chat`, 'POST', payload)
