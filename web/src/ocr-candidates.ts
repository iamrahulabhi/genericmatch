import type { Hit } from './protocol.ts'

const packagingWords = new Set([
  'batch', 'capsule', 'capsules', 'composition', 'dose', 'exp', 'expiry', 'film',
  'keep', 'manufactured', 'mfg', 'mrp', 'store', 'strip', 'tablet', 'tablets',
])

export function ocrQueries(text: string): string[] {
  const withStrength = new Set<string>()
  const words = new Set<string>()
  for (const line of text.toLowerCase().slice(0, 2500).split(/\r?\n/)) {
    const tokens = line.match(/[a-z][a-z-]+|\d+(?:\.\d+)?/g) ?? []
    for (const [index, word] of tokens.entries()) {
      if (word.length < 3 || !/^[a-z]/.test(word) || packagingWords.has(word)) continue
      words.add(word)
      const next = tokens[index + 1]
      if (next && /^\d/.test(next)) withStrength.add(word + ' ' + next)
    }
  }
  return [...withStrength, ...words].slice(0, 12)
}

export function rankOCRHits(queries: string[], search: (query: string) => Hit[]): Hit[] {
  const best = new Map<string, { hit: Hit; query: string }>()
  const order = (a: { hit: Hit; query: string }, b: { hit: Hit; query: string }) =>
    a.hit.distance - b.hit.distance || b.query.length - a.query.length ||
    a.hit.name.length - b.hit.name.length || a.hit.name.localeCompare(b.hit.name)
  for (const query of queries) {
    for (const hit of search(query)) {
      const key = hit.name.toLowerCase()
      const existing = best.get(key)
      const candidate = { hit, query }
      if (!existing || order(candidate, existing) < 0) best.set(key, candidate)
    }
  }
  return [...best.values()].sort(order).slice(0, 5).map(({ hit }) => hit)
}
