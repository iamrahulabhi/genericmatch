import assert from 'node:assert/strict'
import { test } from 'node:test'
import { duplicateIngredients, refillDays } from '../src/family-calculations.ts'

test('refill dates use calendar days and full daily quantities', () => {
  for (const [pack, rate, start, today, expected] of [
    [10, '1', '2026-12-20', '2026-12-23', 7],
    [15, '0.5', '2026-12-20', '2027-01-01', 18],
    [3, '.2', '2026-03-07', '2026-03-09', 13],
    [10, '3', '2026-12-20', '2026-12-22', 1],
    [10, '1', '2026-12-20', '2026-12-30', 0],
    [10, '1', '2026-12-20', '2027-01-01', 0],
    [10, '1', '2027-02-29', '2027-03-01', undefined],
    [10, '1', '2027-01-02', '2027-01-01', undefined],
    [10, '0', '2026-12-20', '2026-12-23', undefined],
    [10, '1e1', '2026-12-20', '2026-12-23', undefined],
    [undefined, '1', '2026-12-20', '2026-12-23', undefined],
  ]) {
    assert.equal(refillDays(pack, rate, start, today), expected, `${pack}, ${rate}, ${start}, ${today}`)
  }
})

test('warns for shared ingredients once per medicine pair and disregards unknown ingredients', () => {
  assert.deepEqual(duplicateIngredients([
    { brand: 'One', ingredients: ['paracetamol', 'caffeine'] },
    { brand: 'Two', ingredients: ['paracetamol', 'paracetamol'] },
    { brand: 'Three', ingredients: ['caffeine'] },
    { brand: 'Unverified' },
  ]), [
    { first: 'One', second: 'Two', ingredient: 'paracetamol' },
    { first: 'One', second: 'Three', ingredient: 'caffeine' },
  ])
  assert.deepEqual(duplicateIngredients([{ brand: 'One', ingredients: ['paracetamol'] }]), [])
})
