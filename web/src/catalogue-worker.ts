import type { Hit, MatchResult, PrescriptionEstimate, Reply, Request } from './protocol'
import { rankOCRHits } from './ocr-candidates'

type Engine = {
  load(indexJSON: string): string
  match(brandName: string): string
  search(query: string, limit: number): string
  prescription(itemsJSON: string): string
}

const worker = globalThis as unknown as {
  Go: new () => {
    importObject: WebAssembly.Imports
    run(instance: WebAssembly.Instance): Promise<void>
  }
  genericmatch?: Engine
  onmessage: ((event: MessageEvent<Request>) => void) | null
  postMessage(message: Reply): void
}

async function compressedAsset(base: string, file: string, contentType: string) {
  const response = await fetch(new URL(file, base), { mode: 'same-origin', redirect: 'error' })
  if (!response.ok || !response.body) throw new Error('Could not load the local catalogue assets.')
  // Vite serves .gz files with Content-Encoding: gzip, which Fetch decodes.
  // GitHub Pages serves them as gzip files, which we decode locally.
  const encoding = response.headers.get('Content-Encoding')
  const body = encoding?.trim().toLowerCase() === 'gzip'
    ? response.body
    : response.body.pipeThrough(new DecompressionStream('gzip'))
  return new Response(body, {
    headers: { 'Content-Type': contentType }
  })
}

function parse<T>(value: string): T {
  const decoded = JSON.parse(value)
  if (decoded.error) throw new Error(decoded.error)
  return decoded as T
}

async function load(base: string) {
  if (new URL(base).origin !== globalThis.location.origin) {
    throw new Error('The catalogue must be loaded from this site.')
  }
  const runtimeURL = new URL('wasm_exec.js', base).href
  const [, module, catalogue] = await Promise.all([
    import(/* @vite-ignore */ runtimeURL),
    WebAssembly.compileStreaming(compressedAsset(base, 'engine.wasm.gz', 'application/wasm')),
    compressedAsset(base, 'index.json.gz', 'application/json').then(response => response.text())
  ])
  const runtime = new worker.Go()
  const instance = await WebAssembly.instantiate(module, runtime.importObject)
  void runtime.run(instance).catch(error => reportError(error))
  const engine = worker.genericmatch
  if (!engine) throw new Error('Could not start the local catalogue engine.')
  parse(engine.load(catalogue))
  // Build the trigram index off the main thread before accepting searches.
  parse(engine.search('Augmentin 625', 1))
  worker.postMessage({ type: 'ready' })
}

function reportError(error: unknown, id?: number, scope?: 'prescription' | 'family' | 'scan-search') {
  worker.postMessage({
    type: 'error',
    id,
    scope,
    message: error instanceof Error ? error.message : 'Could not read the local catalogue.'
  })
}

worker.onmessage = ({ data }) => {
  if (data.type === 'load') {
    void load(data.base).catch(error => reportError(error))
    return
  }
  try {
    const engine = worker.genericmatch
    if (!engine) throw new Error('The local catalogue is still loading.')
    if (data.type === 'search') {
      const hits = parse<Hit[]>(engine.search(data.query, 5))
      worker.postMessage({ type: 'search', id: data.id, hits })
    } else if (data.type === 'scan-search') {
      const hits = rankOCRHits(data.queries, query => parse<Hit[]>(engine.search(query, 5)))
      worker.postMessage({ type: 'scan-search', id: data.id, hits })
    } else if (data.type === 'match') {
      const result = parse<MatchResult>(engine.match(data.brand))
      worker.postMessage({ type: 'match', id: data.id, result })
    } else {
      const estimate = parse<PrescriptionEstimate>(engine.prescription(JSON.stringify(data.items)))
      worker.postMessage({ type: data.type, id: data.id, estimate })
    }
  } catch (error) {
    const scope = data.type === 'prescription' || data.type === 'family' || data.type === 'scan-search' ? data.type : undefined
    reportError(error, data.id, scope)
  }
}
