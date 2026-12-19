declare global {
  interface Window {
    Go: new () => {
      importObject: WebAssembly.Imports
      run(instance: WebAssembly.Instance): Promise<void>
    }
    genericmatch: {
      load(indexJSON: string): string
      match(brandName: string): string
      search(query: string, limit: number): string
    }
  }
}

async function loadRuntime(base: string) {
  const script = document.createElement('script')
  script.src = base + 'wasm_exec.js'
  await new Promise<void>((resolve, reject) => {
    script.onload = () => resolve()
    script.onerror = () => reject(new Error('Go runtime failed to load'))
    document.head.append(script)
  })
}

async function fetchCompressed(url: string, contentType: string, error: string) {
  const response = await fetch(url)
  if (!response.ok || !response.body) throw new Error(error)
  const body = response.body.pipeThrough(new DecompressionStream('gzip'))
  return new Response(body, { headers: { 'Content-Type': contentType } })
}

async function startEngine(base: string) {
  const [, module] = await Promise.all([
    loadRuntime(base),
    WebAssembly.compileStreaming(fetchCompressed(base + 'engine.wasm.gz', 'application/wasm', 'Go binary failed to load'))
  ])
  const runtime = new window.Go()
  const instance = await WebAssembly.instantiate(module, runtime.importObject)
  void runtime.run(instance).catch(showError)
}

async function runExample() {
  const base = import.meta.env.BASE_URL
  const [, catalogue] = await Promise.all([
    startEngine(base),
    fetchCompressed(base + 'index.json.gz', 'application/json', 'Build the catalogue index and WASM, then reload.')
      .then(response => response.text())
  ])
  const loaded = JSON.parse(window.genericmatch.load(catalogue))
  if (loaded.error) throw new Error(loaded.error)
  const result = JSON.parse(window.genericmatch.match('Augmentin 625'))
  if (result.error) throw new Error(result.error)
  console.log('GenericMatch Augmentin 625', result)
  document.getElementById('result')!.textContent = result.matched
    ? `Augmentin 625 · catalogue code ${result.drug_code}`
    : result.reason
}

function showError(error: unknown) {
  document.getElementById('result')!.textContent = error instanceof Error ? error.message : 'Could not load GenericMatch.'
}

runExample().catch(showError)
export {}
