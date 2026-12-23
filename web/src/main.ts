import './style.css'
import { showSourceCredits } from './source-credits'
import type { Hit, MatchResult, PriceSource, Reply, Request } from './protocol'
import { setupPrescription } from './prescription'
import { setupLocator } from './locator'
import { showPharmacist } from './result-actions'
import { setupFamily } from './family'
import { setupScan } from './scan'

const form = document.querySelector<HTMLFormElement>('#search-form')!
const input = document.querySelector<HTMLInputElement>('#brand-search')!
const status = document.getElementById('search-status')!
const suggestions = document.getElementById('suggestions')!
const resultCard = document.getElementById('result')!
const matched = document.getElementById('matched')!
const showSingle = document.querySelector<HTMLButtonElement>('#show-single-pharmacist')!
const currency = new Intl.NumberFormat('en-IN', { style: 'currency', currency: 'INR' })

let revision = 0
let timer: number | undefined
let ready = false
let failed = false

function put(id: string, value: string) {
  document.getElementById(id)!.textContent = value
}

function clearSuggestions() {
  suggestions.replaceChildren()
  suggestions.hidden = true
}

function showResult(result: MatchResult) {
  put('result-brand', result.brand)
  put('reason', result.reason)
  const ceiling = document.getElementById('ceiling-warning')!
  ceiling.hidden = !result.ceiling
  ceiling.textContent = result.ceiling
    ? `Priced above the government ceiling (catalogue comparison). NPPA ceiling: ${amount(result.ceiling.ceiling_price_paise)} per ${result.ceiling.unit}, excluding applicable GST. Order dated ${result.ceiling.source_date}. Check the latest order and applicable tax before relying on this comparison.`
    : ''
  matched.hidden = !result.matched
  const showBrandPrice = result.matched || result.ceiling !== undefined
  document.getElementById('result-prices')!.hidden = !showBrandPrice
  document.getElementById('generic-price-row')!.hidden = !result.matched
  document.getElementById('savings-row')!.hidden = !result.matched
  if (showBrandPrice) {
    showPrice('brand', result.brand_price_paise, result.brand_pack, result.brand_price_source)
  }
  if (result.matched) {
    put('composition', result.composition ?? '')
    put('generic', result.generic ?? '')
    put('drug-code', result.drug_code ?? '')
    showPrice('generic', result.generic_price_paise, result.generic_pack, result.generic_price_source)
    put('savings', amount(result.savings_per_brand_pack_paise))
  }
  resultCard.hidden = false
  showSingle.hidden = !result.pharmacist
  showSingle.onclick = result.pharmacist ? () => showPharmacist([result]) : null
}

function amount(paise?: number) {
  return paise === undefined || !Number.isSafeInteger(paise) ? 'Unavailable' : currency.format(paise / 100)
}

function showPrice(kind: 'brand' | 'generic', price?: number, pack?: string, source?: PriceSource) {
  put(kind + '-price', price === undefined || !pack ? amount(price) : amount(price) + ' · ' + pack)
  put(kind + '-source', price === undefined ? '' : [
    source?.publisher || source?.source_url || 'Source unavailable',
    source?.download_date ? 'Retrieved ' + source.download_date : 'Retrieval date unavailable'
  ].join(' · '))
}

let worker: Worker | undefined
function send(message: Request) {
  worker?.postMessage(message)
}

const prescription = setupPrescription(send, amount)
const family = setupFamily(send, amount)
const scan = setupScan(send, confirmBrand)

function confirmBrand(name: string) {
  revision++
  window.clearTimeout(timer)
  input.value = name
  input.focus()
  clearSuggestions()
  resultCard.hidden = true
  status.textContent = 'Checking the catalogue…'
  send({ type: 'match', id: revision, brand: name })
}

function showSuggestions(hits: Hit[]) {
  clearSuggestions()
  if (hits.length === 0) {
    status.textContent = ''
    showResult({ matched: false, brand: input.value.trim(), reason: 'No exact generic, ask your pharmacist' })
    return
  }
  for (const hit of hits) {
    const item = document.createElement('li')
    const button = document.createElement('button')
    button.type = 'button'
    button.textContent = hit.name
    button.addEventListener('click', () => confirmBrand(hit.name))
    item.append(button)
    suggestions.append(item)
  }
  suggestions.hidden = false
  status.textContent = 'Choose a brand to check for an exact match.'
}

function queueSearch() {
  const id = ++revision
  const query = input.value.trim()
  window.clearTimeout(timer)
  clearSuggestions()
  resultCard.hidden = true
  if (failed) return
  if (!ready) {
    status.textContent = 'Loading the local catalogue…'
    return
  }
  if (!query) {
    status.textContent = ''
    return
  }
  status.textContent = 'Searching…'
  timer = window.setTimeout(() => send({ type: 'search', id, query }), 120)
}

function receive({ data }: MessageEvent<Reply>) {
  if (data.type === 'family' || data.type === 'error' && data.scope === 'family') {
    family.receive(data)
    return
  }
  if (data.type === 'scan-search' || data.type === 'error' && data.scope === 'scan-search') {
    scan.receive(data)
    return
  }
  if (data.type === 'prescription' || data.type === 'error' && data.scope === 'prescription') {
    prescription.receive(data)
    return
  }
  if (data.type === 'ready') {
    ready = true
    queueSearch()
    prescription.ready()
    family.ready()
    scan.ready()
    return
  }
  if (data.id !== undefined && data.id !== revision) return
  if (data.type === 'search') {
    showSuggestions(data.hits)
  } else if (data.type === 'match') {
    status.textContent = ''
    showResult(data.result)
  } else {
    if (data.id === undefined) {
      failed = true
      prescription.fail(data.message)
      family.fail()
      scan.fail(data.message)
    }
    status.textContent = data.message
  }
}

showSourceCredits()
document.getElementById('close-pharmacist')!.addEventListener('click', () => {
  document.querySelector<HTMLDialogElement>('#pharmacist-view')!.close()
})
if (import.meta.env.VITE_CATALOGUE_MODE === 'demo') {
  document.getElementById('demo-notice')!.hidden = false
  input.placeholder = 'e.g. Example 20 Tablet'
} else {
  document.getElementById('locator-panel')!.hidden = false
  setupLocator()
}

input.addEventListener('input', queueSearch)
form.addEventListener('submit', event => {
  event.preventDefault()
  if (!suggestions.hidden) suggestions.querySelector('button')?.focus()
})
form.addEventListener('keydown', event => {
  const buttons = Array.from(suggestions.querySelectorAll('button'))
  if (event.key === 'Escape' && !suggestions.hidden) {
    event.preventDefault()
    clearSuggestions()
    status.textContent = ''
    input.focus()
  } else if (buttons.length && (event.key === 'ArrowDown' || event.key === 'ArrowUp')) {
    event.preventDefault()
    const current = buttons.findIndex(button => button === document.activeElement)
    const next = event.key === 'ArrowDown'
      ? Math.min(current + 1, buttons.length - 1)
      : current - 1
    if (next < 0) input.focus()
    else buttons[next].focus()
  }
})

try {
  worker = new Worker(new URL('./catalogue-worker.ts', import.meta.url), { type: 'module' })
  worker.onmessage = receive
  worker.onerror = () => {
    failed = true
    status.textContent = 'Could not start the local catalogue.'
    prescription.fail(status.textContent)
    family.fail()
    scan.fail(status.textContent)
  }
  send({ type: 'load', base: new URL(import.meta.env.BASE_URL, document.baseURI).href })
} catch {
  failed = true
  status.textContent = 'Could not start the local catalogue.'
  prescription.fail(status.textContent)
  family.fail()
  scan.fail(status.textContent)
}
