declare global {
  interface Window {
    Go: new () => {
      importObject: WebAssembly.Imports
      run(instance: WebAssembly.Instance): Promise<void>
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
  const response = await fetch(base + 'genericmatch.wasm')
  if (!response.ok) throw new Error('Go binary failed to load')
  const { instance } = await WebAssembly.instantiate(await response.arrayBuffer(), runtime.importObject)
  await runtime.run(instance)
}

runExample().catch(() => {
  document.getElementById('result')!.textContent =
    'Could not load the engine. Run the Build WASM task and reload this page.'
})
export {}
