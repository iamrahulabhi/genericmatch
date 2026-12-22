interface Source {
  publisher: string
  source_url?: string
  last_updated?: string | null
  download_date?: string | null
}

declare const __SOURCE_CREDITS__: Record<string, Source>

const labels = [
  ['janaushadhi', 'Jan Aushadhi product catalogue'],
  ['brands', 'A–Z Medicine Dataset of India'],
  ['kendras', 'Jan Aushadhi Kendra directory'],
  ['pincodes', 'All India Pincode Directory'],
  ['nppa', 'NPPA ceiling price order'],
]

export function showSourceCredits() {
  const list = document.getElementById('source-credits')!
  for (const [key, label] of labels) {
    const source = __SOURCE_CREDITS__[key]
    if (!source) continue
    const item = document.createElement('li')
    const name = document.createElement(source.source_url ? 'a' : 'strong')
    if (source.source_url) {
      name.setAttribute('href', source.source_url)
      name.setAttribute('rel', 'noreferrer')
    }
    name.textContent = source.source_url ? label : source.publisher
    const details = document.createElement('span')
    details.textContent = (source.source_url ? source.publisher + ' · ' : '') +
      'Last updated: ' + (source.last_updated ?? 'not recorded') +
      (source.download_date ? ' · Retrieved ' + source.download_date : '')
    item.append(name, details)
    list.append(item)
  }
}
