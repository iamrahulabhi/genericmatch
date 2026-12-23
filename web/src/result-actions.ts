import type { PharmacistMedicine, PrescriptionEstimate } from './protocol'

type MedicineRow = { brand: string; pharmacist?: PharmacistMedicine }
const appURL = 'https://iamrahulabhi.github.io/genericmatch/'

export function showPharmacist(rows: MedicineRow[]) {
  const dialog = document.querySelector<HTMLDialogElement>('#pharmacist-view')!
  const list = document.getElementById('pharmacist-medicines')!
  list.replaceChildren()
  for (const { brand, pharmacist } of rows) {
    const item = document.createElement('li')
    const heading = document.createElement('h3')
    heading.textContent = pharmacist?.name ?? brand
    item.append(heading)
    const lines = pharmacist ? [
      'Brand checked: ' + brand,
      'Strength: ' + pharmacist.ingredients.map(({ name, strength, unit }) => `${name} ${strength} ${unit}`).join(' + '),
      'Form: ' + pharmacist.form + (pharmacist.release.toLowerCase() === 'plain' ? '' : ' · ' + pharmacist.release),
      'Jan Aushadhi drug code: ' + pharmacist.drug_code,
    ] : ['No exact generic, ask your pharmacist.']
    for (const line of lines) {
      const paragraph = document.createElement('p')
      paragraph.textContent = line
      item.append(paragraph)
    }
    list.append(item)
  }
  const matched = rows.filter(row => row.pharmacist).length
  document.getElementById('pharmacist-coverage')!.textContent =
    `${matched} of ${rows.length} medicines have an exact catalogue match.`
  dialog.showModal()
}

function cardFile(paise: number, demo: boolean): Promise<File | undefined> {
  if (!Number.isSafeInteger(paise)) return Promise.resolve(undefined)
  const currency = new Intl.NumberFormat('en-IN', { style: 'currency', currency: 'INR' })
  const canvas = document.createElement('canvas')
  canvas.width = 960
  canvas.height = 520
  const context = canvas.getContext('2d')
  if (!context) return Promise.resolve(undefined)
  context.fillStyle = '#eef5f1'
  context.fillRect(0, 0, 960, 520)
  context.fillStyle = '#08675b'
  context.fillRect(0, 0, 18, 520)
  context.fillStyle = '#133835'
  context.font = '600 36px system-ui'
  context.fillText('GenericMatch', 64, 89)
  context.font = '32px system-ui'
  context.fillText('Estimated monthly savings', 64, 202)
  context.font = '700 92px system-ui'
  context.fillText(currency.format(paise / 100), 64, 313, 832)
  context.font = '27px system-ui'
  context.fillText(demo ? 'Fictional demo estimate · 30 days' : 'Catalogue estimate · 30 days', 64, 389)
  context.fillText(appURL, 64, 459, 832)
  return new Promise(resolve => {
    canvas.toBlob(blob => resolve(blob ? new File([blob], 'genericmatch-savings.png', { type: 'image/png' }) : undefined), 'image/png')
  })
}

function downloadCard(file: File) {
  const url = URL.createObjectURL(file)
  const link = document.createElement('a')
  link.href = url
  link.download = file.name
  link.click()
  window.setTimeout(() => URL.revokeObjectURL(url), 1000)
}

export function setupPrescriptionActions(amount: (paise?: number) => string) {
  const pharmacist = document.querySelector<HTMLButtonElement>('#show-prescription-pharmacist')!
  const print = document.querySelector<HTMLButtonElement>('#print-savings')!
  const share = document.querySelector<HTMLButtonElement>('#share-savings')!
  const status = document.getElementById('share-status')!
  const printReport = document.getElementById('savings-print')!
  const demo = import.meta.env.VITE_CATALOGUE_MODE === 'demo'
  let estimate: PrescriptionEstimate | undefined
  let image: File | undefined
  let revision = 0
  pharmacist.addEventListener('click', () => { if (estimate) showPharmacist(estimate.rows) })
  print.addEventListener('click', () => window.print())
  share.addEventListener('click', async () => {
    const file = image
    if (!file) return
    const data = { files: [file], title: 'GenericMatch savings', url: appURL }
    try {
      if (navigator.share && navigator.canShare?.(data)) {
        await navigator.share(data)
        return
      }
    } catch (error) {
      if (error instanceof DOMException && error.name === 'AbortError') return
    }
    downloadCard(file)
    status.textContent = 'Savings image downloaded.'
  })

  return (next?: PrescriptionEstimate) => {
    const id = ++revision
    estimate = next
    image = undefined
    status.textContent = ''
    pharmacist.hidden = !next?.exact_matches
    print.disabled = printReport.hidden = !next?.estimated_rows
    share.disabled = true
    if (!next?.estimated_rows) return
    const put = (key: string, value: string) => { document.getElementById(key)!.textContent = value }
    put('print-date', new Date().toLocaleDateString('en-IN', { dateStyle: 'long' }) + (demo ? ' · Fictional demo estimate' : ''))
    put('print-savings-amount', amount(next.monthly.savings_paise))
    put('print-brand', amount(next.monthly.brand_paise))
    put('print-generic', amount(next.monthly.generic_paise))
    put('print-coverage', `${next.estimated_rows} of ${next.rows.length} medicines included in this 30-day estimate.`)
    put('print-sources', [next.sources.brands, next.sources.janaushadhi].map(source =>
      `${source.publisher || source.source_url || 'Source unavailable'} (retrieved ${source.download_date || 'date unavailable'})`).join(' · '))
    void cardFile(next.monthly.savings_paise, demo).then(file => {
      if (id !== revision) return
      image = file
      share.disabled = !image
      if (!image) status.textContent = 'Savings image unavailable in this browser.'
    }, () => {
      if (id === revision) status.textContent = 'Savings image unavailable in this browser.'
    })
  }
}
