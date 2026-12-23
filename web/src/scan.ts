import { ocrQueries } from './ocr-candidates'
import type { Reply, Request } from './protocol'

export function setupScan(send: (message: Request) => void, confirm: (name: string) => void) {
  const toggle = document.querySelector<HTMLButtonElement>('#scan-toggle')!
  const panel = document.getElementById('scan-panel')!
  const inputs = Array.from(panel.querySelectorAll<HTMLInputElement>('input[type=file]'))
  const status = document.getElementById('scan-status')!
  const chips = document.getElementById('scan-candidates')!
  let revision = 0
  let ready = false

  toggle.addEventListener('click', () => {
    panel.hidden = !panel.hidden
    toggle.setAttribute('aria-expanded', String(!panel.hidden))
    if (panel.hidden) {
      revision++
      chips.replaceChildren()
      status.textContent = ''
    }
  })

  async function scan(file: File) {
    const id = ++revision
    chips.replaceChildren()
    if (file.size > 15 * 1024 * 1024 || !/^image\/(jpeg|png|webp)$/.test(file.type)) {
      status.textContent = 'Choose a JPEG, PNG or WebP image up to 15 MB.'
      return
    }
    for (const input of inputs) input.disabled = true
    status.textContent = 'Loading local text recognition…'
    try {
      const { createWorker, OEM, PSM } = await import('tesseract.js')
      const assets = new URL(import.meta.env.BASE_URL + 'ocr/', document.baseURI)
      const worker = await createWorker('eng', OEM.LSTM_ONLY, {
        workerPath: new URL('worker.min.js', assets).href,
        corePath: assets.href,
        langPath: assets.href,
        workerBlobURL: false,
        cacheMethod: 'none',
        logger: ({ status: step }) => {
          if (id === revision && step === 'recognizing text') status.textContent = 'Reading the image…'
        },
      })
      try {
        if (id !== revision) return
        await worker.setParameters({ tessedit_pageseg_mode: PSM.SPARSE_TEXT })
        const { data } = await worker.recognize(file)
        if (id !== revision) return
        const queries = ocrQueries(data.text)
        if (!queries.length) {
          status.textContent = 'No readable brand text. Try a sharper photo or type the name.'
          return
        }
        status.textContent = 'Looking for possible catalogue brands…'
        send({ type: 'scan-search', id, queries })
      } finally {
        await worker.terminate()
      }
    } catch {
      if (id === revision) status.textContent = 'Could not read that image. Try another photo or type the name.'
    } finally {
      for (const input of inputs) input.disabled = !ready
    }
  }

  for (const input of inputs) {
    input.addEventListener('change', () => {
      const file = input.files?.[0]
      input.value = ''
      if (file && ready) void scan(file)
    })
  }

  return {
    ready() {
      ready = true
      toggle.disabled = false
      for (const input of inputs) input.disabled = false
    },
    fail(message: string) {
      ready = false
      revision++
      toggle.disabled = true
      for (const input of inputs) input.disabled = true
      chips.replaceChildren()
      status.textContent = message
    },
    receive(data: Extract<Reply, { type: 'scan-search' | 'error' }>) {
      if (data.id !== revision || panel.hidden) return
      if (data.type === 'error') {
        status.textContent = 'Could not search the local catalogue. Try typing the brand name.'
        return
      }
      status.textContent = data.hits.length
        ? 'Check the strip and choose the matching brand and strength.'
        : 'No catalogue suggestions. Try another photo or type the brand name.'
      for (const hit of data.hits) {
        const button = document.createElement('button')
        button.type = 'button'
        button.textContent = hit.name
        button.addEventListener('click', () => {
          toggle.click()
          confirm(hit.name)
        })
        chips.append(button)
      }
    },
  }
}
