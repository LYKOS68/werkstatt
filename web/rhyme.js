// Rhyme logic, free of DOM code.
const isVowel = (w, i) => 'aeiouyäöü'.includes(w[i]) && !(w[i] === 'u' && w[i - 1] === 'q')

// rhymeKey returns the word from its last vowel group to the end: Nacht -> acht, Haus -> aus.
export const rhymeKey = word => {
  const w = word.toLowerCase()
  let i = w.length - 1
  while (i >= 0 && !isVowel(w, i)) i--
  while (i > 0 && isVowel(w, i - 1)) i--
  return i < 0 ? w : w.slice(i)
}

// families groups words by rhyme key, largest family first; duplicates (also Nacht/nacht) are dropped.
export const families = words => {
  const map = new Map(), seen = new Set()
  for (const w of words) {
    const low = w.toLowerCase()
    if (seen.has(low)) continue
    seen.add(low)
    const k = rhymeKey(w)
    map.has(k) ? map.get(k).push(w) : map.set(k, [w])
  }
  for (const ws of map.values()) ws.sort((a, b) => a.localeCompare(b, 'de'))
  return [...map].sort((a, b) => b[1].length - a[1].length || a[0].localeCompare(b[0], 'de'))
}

// match keeps families whose key starts with the query's key, exact rhyme first.
export const match = (groups, query) => {
  const key = query ? rhymeKey(query) : ''
  if (!key) return groups
  return groups.filter(([k]) => k.startsWith(key)).sort((a, b) => (b[0] === key) - (a[0] === key))
}
