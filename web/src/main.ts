declare global {
  interface Window {
    Go: new () => {
      importObject: WebAssembly.Imports
      run(instance: WebAssembly.Instance): Promise<void>
    }
    genericmatch: {
      load(indexJSON: string): string
      match(brandName: string): string
    }
  }
}

async function runExample() {
  const base = import.meta.env.BASE_URL
  const script = document.createElement('script')
  script.src = base + 'wasm_exec.js'
  await new Promise<void>((resolve, reject) => {
    script.onload = () => resolve()
    script.onerror = () => reject(new Error('Go runtime failed to load'))
    document.head.append(script)
  })
  const runtime = new window.Go()
  const response = await fetch(base + 'engine.wasm')
  if (!response.ok) throw new Error('Go binary failed to load')
  const { instance } = await WebAssembly.instantiate(await response.arrayBuffer(), runtime.importObject)
  void runtime.run(instance).catch(showError)
  const catalogue = await fetch(base + 'index.json')
  if (!catalogue.ok) throw new Error('Build the catalogue index and WASM, then reload.')
  const loaded = JSON.parse(window.genericmatch.load(await catalogue.text()))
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
