import { readdirSync, readFileSync, statSync } from 'node:fs'
import { basename, dirname, join } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { gunzipSync } from 'node:zlib'

// Only the tile host serves a runtime resource. The others are outbound
// links, catalogue provenance, licence text or XML namespace identifiers.
const allowedDomains = new Set([
  'iamrahulabhi.github.io', // Public app link printed on the share card.
  'tile.openstreetmap.org',
  'www.openstreetmap.org',
  'www.google.com',
  'janaushadhi.gov.in',
  'data.gov.in',
  'www.kaggle.com',
  'nppa.gov.in',
  'www.meity.gov.in',
  'github.com', // Go WASM runtime licence.
  'leafletjs.com', // Leaflet attribution.
  'www.w3.org', // SVG namespace.
])

const wasmHeader = Buffer.from([0, 97, 115, 109, 1, 0, 0, 0])
// Go 1.27 embeds this literal in a GODEBUG diagnostic in runtime/proc.go.
const goRuntimeDiagnosticURL = 'https://go.dev/doc/godebug#go-1'

export function unexpectedDomains(contents) {
  const text = contents
    .replace(/\\u00(2f|3a)|\\x(2f|3a)/gi, (_, unicode, hex) =>
      String.fromCharCode(Number.parseInt(unicode ?? hex, 16)))
    .replace(/\\\//g, '/')
    .replace(/&#(?:0*47|x0*2f);|&sol;/gi, '/')
    .replace(/&#(?:0*58|x0*3a);|&colon;/gi, ':')
  const domains = new Set()
  const urls = /(?:\b(?:https?|wss?|ftp):\/\/|(?<![\w/:])\/\/(?=[a-z0-9-]+\.[a-z0-9-]|\[))([^\s/?#"'<>\\)]+)/gi
  for (const [, authority] of text.matchAll(urls)) {
    try {
      const hostname = new URL('https://' + authority.replace(/[;,]+$/, '')).hostname
        .toLowerCase().replace(/\.$/, '')
      if (!allowedDomains.has(hostname)) domains.add(hostname)
    } catch {
      // Source code and binary files can contain // followed by non-URL syntax.
    }
  }
  return [...domains].sort()
}

export function auditDirectory(root) {
  const problems = []
  function visit(directory) {
    for (const entry of readdirSync(directory, { withFileTypes: true })) {
      const path = join(directory, entry.name)
      if (entry.isDirectory()) {
        visit(path)
      } else if (entry.isFile()) {
        const bytes = readFileSync(path)
        const data = basename(path).endsWith('.gz') ? gunzipSync(bytes) : bytes
        let contents = data.toString('utf8')
        if (basename(dirname(path)) === 'ocr' && /^(?:core|tesseract)-license\.txt$/.test(entry.name)) {
          contents = contents.replace(/http:\/\/www\.apache\.org\/licenses\/(?:LICENSE-2\.0)?(?=\s|$)/g, '')
        }
        const audited = /\.wasm(?:\.gz)?$/.test(path) && data.subarray(0, wasmHeader.length).equals(wasmHeader)
          ? contents.replaceAll(goRuntimeDiagnosticURL, '')
          : contents
        for (const host of unexpectedDomains(audited)) {
          problems.push(`${path}: ${host}`)
        }
      } else {
        throw new Error(`Unexpected build entry: ${path}`)
      }
    }
  }
  visit(root)
  return problems
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const root = process.argv[2] ?? fileURLToPath(new URL('../dist', import.meta.url))
  if (!statSync(join(root, 'index.html')).isFile()) throw new Error('Build output is missing index.html')
  const problems = auditDirectory(root)
  if (problems.length) {
    console.error('Unexpected external domains in build output:\n' + problems.join('\n'))
    process.exitCode = 1
  } else {
    console.log('Build domain audit passed.')
  }
}
