import type { PrescriptionEstimate, PriceSource, Reply, Request } from './protocol'

import { setupPrescriptionActions } from './result-actions'

type EditableRow = { brand: string; daily: HTMLInputElement; status: HTMLElement }

export function setupPrescription(send: (message: Request) => void, amount: (paise?: number) => string) {
  const text = document.querySelector<HTMLTextAreaElement>('#prescription-input')!
  const rowList = document.getElementById('prescription-rows')!
  const status = document.getElementById('prescription-status')!
  const summary = document.getElementById('prescription-summary')!
  const setActions = setupPrescriptionActions(amount)
  let rows: EditableRow[] = []
  let ready = false
  let failed = false
  let revision = 0
  let timer: number | undefined

  function queueEstimate() {
    const id = ++revision
    window.clearTimeout(timer)
    summary.hidden = true
    setActions()
    for (const row of rows) row.status.textContent = ''
    if (failed) return
    if (!rows.length) {
      status.textContent = ''
      return
    }
    status.textContent = ready ? 'Checking the catalogue…' : 'Loading the local catalogue…'
    if (ready) {
      timer = window.setTimeout(() => send({
        type: 'prescription',
        id,
        items: rows.map(row => ({ brand: row.brand, tablets_per_day: row.daily.value })),
      }), 150)
    }
  }

  function updateRows() {
    const saved = new Map<string, string[]>()
    for (const row of rows) {
      const values = saved.get(row.brand) ?? []
      values.push(row.daily.value)
      saved.set(row.brand, values)
    }
    rowList.replaceChildren()
    rows = text.value.split(/[,\r\n]+/).map(name => name.trim()).filter(Boolean).map((brand, index) => {
      const panel = document.createElement('div')
      panel.className = 'prescription-row'
      const heading = document.createElement('strong')
      heading.textContent = brand
      const label = document.createElement('label')
      label.textContent = 'Tablets per day (optional)'
      const input = document.createElement('input')
      input.id = 'tablets-' + index
      input.type = 'text'
      input.inputMode = 'decimal'
      input.autocomplete = 'off'
      input.value = saved.get(brand)?.shift() ?? ''
      input.setAttribute('aria-label', 'Tablets per day for ' + brand)
      label.htmlFor = input.id
      input.addEventListener('input', queueEstimate)
      const rowStatus = document.createElement('p')
      rowStatus.className = 'status'
      panel.append(heading, label, input, rowStatus)
      rowList.append(panel)
      return { brand, daily: input, status: rowStatus }
    })
    queueEstimate()
  }

  function put(id: string, value: string) {
    document.getElementById(id)!.textContent = value
  }

  function sourceLabel(source: PriceSource) {
    const publisher = source.publisher || source.source_url || 'Source unavailable'
    return publisher + ', retrieval date ' + (source.download_date || 'unavailable')
  }

  function present(estimate: PrescriptionEstimate) {
    for (const [index, row] of estimate.rows.entries()) {
      const dailyCost = row.costs
        ? ' · Per tablet: ' + amount(row.costs.unit.brand_paise) + ' brand, ' + amount(row.costs.unit.generic_paise) + ' generic'
        : ''
      rows[index].status.textContent = row.status + dailyCost
    }
    const hasCosts = estimate.estimated_rows > 0
    put('monthly-savings', amount(hasCosts ? estimate.monthly.savings_paise : undefined))
    put('yearly-savings', amount(hasCosts ? estimate.yearly.savings_paise : undefined))
    put('monthly-costs', hasCosts ? 'Brand ' + amount(estimate.monthly.brand_paise) + ' · Generic ' + amount(estimate.monthly.generic_paise) : '')
    put('yearly-costs', hasCosts ? 'Brand ' + amount(estimate.yearly.brand_paise) + ' · Generic ' + amount(estimate.yearly.generic_paise) : '')
    put('exact-count', estimate.exact_matches + ' of ' + estimate.rows.length)
    put('estimate-coverage', estimate.estimated_rows + ' of ' + estimate.rows.length + ' rows included in costs. Estimates use 30 days per month and 365 days per year.')
    put('estimate-sources', hasCosts ? sourceLabel(estimate.sources.brands) + ' · ' + sourceLabel(estimate.sources.janaushadhi) : '')
    status.textContent = ''
    summary.hidden = false
    setActions(estimate)
  }

  text.addEventListener('input', updateRows)

  return {
    ready() {
      ready = true
      queueEstimate()
    },
    fail(message: string) {
      failed = true
      status.textContent = message
    },
    receive(data: Extract<Reply, { type: 'prescription' | 'error' }>) {
      if (data.id !== revision) return
      if (data.type === 'prescription') present(data.estimate)
      else status.textContent = data.message
    },
  }
}
