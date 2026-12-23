import { duplicateIngredients, localDate, refillDays } from './family-calculations'
import { readFamily } from './family-store'
import type { FamilyMedicine, FamilyMember } from './family-store'
import type { PeriodCost, PrescriptionEstimate, Reply, Request } from './protocol'

export function setupFamily(send: (message: Request) => void, amount: (paise?: number) => string) {
  const panel = document.querySelector<HTMLDetailsElement>('#family-panel')!
  const form = document.querySelector<HTMLFormElement>('#family-add')!
  const name = document.querySelector<HTMLInputElement>('#family-name')!
  const add = form.querySelector<HTMLButtonElement>('button')!
  const exportButton = document.querySelector<HTMLButtonElement>('#family-export')!
  const deleteButton = document.querySelector<HTMLButtonElement>('#family-delete')!
  const list = document.getElementById('family-members')!
  const total = document.getElementById('family-costs')!
  const sources = document.getElementById('family-sources')!
  const status = document.getElementById('family-status')!
  const memberTemplate = document.querySelector<HTMLTemplateElement>('#family-member-template')!
  const medicineTemplate = document.querySelector<HTMLTemplateElement>('#family-medicine-template')!
  let members: FamilyMember[] = []
  let revision = 0
  let busy = false
  let ready = false
  let catalogueFailed = false
  let latestEstimate: PrescriptionEstimate | undefined

  function updateEstimate() {
    const id = ++revision
    latestEstimate = undefined
    const items = members.flatMap(member => member.medicines.map(({ brand, tablets_per_day }) => ({ brand, tablets_per_day })))
    if (ready && items.length) send({ type: 'family', id, items })
  }

  async function refresh(update?: Parameters<typeof readFamily>[0]) {
    if (busy) return
    busy = true
    status.textContent = ''
    try {
      members = await readFamily(update)
      add.disabled = false
      exportButton.disabled = deleteButton.disabled = members.length === 0
      updateEstimate()
      renderMembers()
    } catch {
      status.textContent = 'Could not access the family list in this browser.'
    } finally {
      busy = false
    }
  }

  function changeMember(id: string, update: (member: FamilyMember) => FamilyMember) {
    void refresh(current => current.map(member => member.id === id ? update(member) : member))
  }

  function renderMedicine(member: FamilyMember, medicine?: FamilyMedicine) {
    const entry = medicineTemplate.content.firstElementChild!.cloneNode(true) as HTMLFormElement
    const field = (key: string) => entry.querySelector<HTMLInputElement>(`[data-field="${key}"]`)!
    const brand = field('brand')
    const rate = field('rate')
    const start = field('start')
    const pack = field('pack')
    brand.value = medicine?.brand ?? ''
    rate.value = medicine?.tablets_per_day ?? ''
    start.value = medicine?.started ?? localDate()
    start.max = localDate()
    pack.value = medicine?.tabletsInPack?.toString() ?? ''
    if (medicine) entry.dataset.medicine = medicine.id
    entry.addEventListener('submit', event => {
      event.preventDefault()
      const trimmed = brand.value.trim()
      const daily = rate.value.trim()
      const packSize = pack.value ? pack.valueAsNumber : undefined
      if (!trimmed || !(Number(daily) > 0) || (packSize !== undefined && !Number.isSafeInteger(packSize))) {
        status.textContent = 'Enter a brand, a positive daily tablet count, and a whole pack size if known.'
        return
      }
      const value: FamilyMedicine = {
        id: medicine?.id ?? crypto.randomUUID(), brand: trimmed, tablets_per_day: daily,
        started: start.value, tabletsInPack: packSize,
      }
      changeMember(member.id, record => ({ ...record, medicines: medicine
        ? record.medicines.map(item => item.id === value.id ? value : item)
        : [...record.medicines, value] }))
    })
    const remove = entry.querySelector<HTMLButtonElement>('[data-remove-medicine]')!
    if (!medicine) remove.textContent = 'Cancel'
    remove.addEventListener('click', () => {
      if (!medicine) entry.remove()
      else changeMember(member.id, record => ({ ...record, medicines: record.medicines.filter(item => item.id !== medicine.id) }))
    })
    return entry
  }

  function renderMembers() {
    list.replaceChildren()
    for (const member of members) {
      const entry = memberTemplate.content.firstElementChild!.cloneNode(true) as HTMLElement
      entry.querySelector('h2')!.textContent = member.name
      const medicineList = entry.querySelector('[data-medicines]')!
      for (const medicine of member.medicines) medicineList.append(renderMedicine(member, medicine))
      entry.querySelector('[data-add-medicine]')!.addEventListener('click', () => {
        const draft = renderMedicine(member)
        medicineList.append(draft)
        draft.querySelector('input')!.focus()
      })
      entry.querySelector('[data-remove-member]')!.addEventListener('click', () => {
        void refresh(current => current.filter(record => record.id !== member.id))
      })
      list.append(entry)
    }
    present()
  }

  function costText(brand: number, generic: number, compared: number, count: number) {
    if (!compared) return 'Monthly costs unavailable.'
    return `Monthly brand ${amount(brand)} · generic ${amount(generic)} (${compared} of ${count} medicines compared)`
  }

  function sourceText(source: PrescriptionEstimate['sources']['brands']) {
    return `${source.publisher || source.source_url || 'Source unavailable'} · Retrieved ${source.download_date || 'date unavailable'}`
  }

  function present() {
    const estimate = latestEstimate
    total.hidden = members.length === 0
    total.textContent = estimate
      ? 'Family total · ' + costText(estimate.monthly.brand_paise, estimate.monthly.generic_paise, estimate.estimated_rows, estimate.rows.length)
      : 'Family total · Monthly costs unavailable.'
    sources.textContent = estimate?.estimated_rows
      ? sourceText(estimate.sources.brands) + ' | ' + sourceText(estimate.sources.janaushadhi) : ''
    const today = localDate()
    let offset = 0
    for (const [index, member] of members.entries()) {
      const section = list.children[index]
      const paired = member.medicines.map((medicine, position) => {
        const row = estimate?.rows[offset + position]
        const entry = section.querySelector(`[data-medicine="${medicine.id}"]`)!
        const days = refillDays(medicine.tabletsInPack ?? row?.tablets_in_pack, medicine.tablets_per_day, medicine.started, today)
        entry.querySelector('[data-refill]')!.textContent = days === undefined
          ? 'Refill estimate unavailable. Check the start date and tablet count.'
          : days === 0 ? 'Runs out today or has already run out.' : `Runs out in ${days} ${days === 1 ? 'day' : 'days'}.`
        entry.querySelector('[data-estimate]')!.textContent = row?.status ?? ''
        return { brand: medicine.brand, ingredients: row?.ingredients, cost: row?.costs?.monthly }
      })
      offset += paired.length
      const costs = paired.map(({ cost }) => cost).filter((cost): cost is PeriodCost => cost !== undefined)
      section.querySelector('[data-monthly]')!.textContent = costText(
        costs.reduce((sum, cost) => sum + cost.brand_paise, 0),
        costs.reduce((sum, cost) => sum + cost.generic_paise, 0), costs.length, paired.length,
      )
      const warnings = section.querySelector<HTMLElement>('[data-warnings]')!
      warnings.replaceChildren()
      for (const { first, second, ingredient } of duplicateIngredients(paired)) {
        const line = document.createElement('li')
        line.textContent = `${first} and ${second}. Both contain ${ingredient}. Check with your doctor.`
        warnings.append(line)
      }
      warnings.hidden = warnings.childElementCount === 0
    }
    if (catalogueFailed) status.textContent ||= 'Catalogue unavailable. Saved records and manual pack counts are still available.'
  }

  panel.addEventListener('toggle', () => { if (panel.open) void refresh() })
  document.addEventListener('visibilitychange', () => {
    if (!document.hidden && panel.open) present()
  })
  form.addEventListener('submit', event => {
    event.preventDefault()
    const value = name.value.trim()
    if (!value) return
    void refresh(current => [...current, { id: crypto.randomUUID(), name: value, medicines: [] }])
    name.value = ''
  })
  deleteButton.addEventListener('click', () => {
    if (window.confirm('Delete every family member and medicine from this browser?')) void refresh(() => [])
  })
  exportButton.addEventListener('click', async () => {
    try {
      const records = await readFamily()
      const blob = new Blob([JSON.stringify({ version: 1, members: records }, null, 2)], { type: 'application/json' })
      const link = document.createElement('a')
      link.href = URL.createObjectURL(blob)
      link.download = 'genericmatch-family.json'
      link.click()
      window.setTimeout(() => URL.revokeObjectURL(link.href), 1000)
    } catch {
      status.textContent = 'Could not export the family list.'
    }
  })

  return {
    ready() { ready = true; updateEstimate() },
    fail() { catalogueFailed = true; ready = false; updateEstimate(); present() },
    receive(reply: Extract<Reply, { type: 'family' | 'error' }>) {
      if (reply.id !== revision) return
      if (reply.type === 'error') {
        status.textContent = 'Could not calculate family catalogue costs.'
      } else {
        latestEstimate = reply.estimate
        present()
      }
    },
  }
}
