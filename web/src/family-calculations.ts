const dayMS = 86_400_000

function calendarDay(date: string) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(date)) return undefined
  const time = Date.parse(date + 'T00:00:00Z')
  if (!Number.isFinite(time) || new Date(time).toISOString().slice(0, 10) !== date) return undefined
  return time / dayMS
}

export function localDate(now = new Date()) {
  return [now.getFullYear(), now.getMonth() + 1, now.getDate()]
    .map((part, index) => String(part).padStart(index ? 2 : 4, '0')).join('-')
}

export function refillDays(pack: number | undefined, rate: string, start: string, today: string) {
  if (!pack || !Number.isSafeInteger(pack) || pack < 0 || !/^\d{0,8}(?:\.\d{1,8})?$/.test(rate)) return undefined
  const [whole, fraction = ''] = rate.split('.')
  const daily = BigInt((whole + fraction) || '0')
  const firstDay = calendarDay(start)
  const currentDay = calendarDay(today)
  if (!daily || firstDay === undefined || currentDay === undefined || firstDay > currentDay) return undefined
  const packDays = Number(BigInt(pack) * 10n ** BigInt(fraction.length) / daily)
  if (!Number.isSafeInteger(packDays)) return undefined
  return Math.max(0, packDays - (currentDay - firstDay))
}

export function duplicateIngredients(medicines: { brand: string; ingredients?: string[] }[]) {
  const warnings: { first: string; second: string; ingredient: string }[] = []
  for (const [index, medicine] of medicines.entries()) {
    const ingredients = new Set(medicine.ingredients)
    for (const other of medicines.slice(index + 1)) {
      for (const ingredient of new Set(other.ingredients)) {
        if (ingredient && ingredients.has(ingredient)) {
          warnings.push({ first: medicine.brand, second: other.brand, ingredient })
        }
      }
    }
  }
  return warnings
}
