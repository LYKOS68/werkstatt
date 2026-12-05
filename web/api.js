// Data access to the Go REST API. Errors arrive as {"error": "..."} and are thrown as Error.
const json = async url => {
  const res = await fetch(url)
  const body = await res.json().catch(() => ({ error: `invalid JSON from ${url}` }))
  if (!res.ok) throw new Error(body.error || `${url}: ${res.status}`)
  return body
}

export const getAll = () => json('/api/words')
