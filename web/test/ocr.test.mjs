import assert from 'node:assert/strict'
import { test } from 'node:test'
import { ocrQueries, rankOCRHits } from '../src/ocr-candidates.ts'

test('extracts bounded word and dose queries without packaging labels', () => {
  assert.deepEqual(ocrQueries('NOVALUME500\nTABLETS 10\nBATCH 846'), ['novalume 500', 'novalume'])
  assert.deepEqual(ocrQueries('20\nMRP\nEXP'), [])
  assert.equal(ocrQueries(Array.from({ length: 20 }, (_, i) => 'samplea' + String.fromCharCode(97 + i)).join(' ')).length, 12)
})

test('ranks catalogue names, preferring longer exact queries and deduplicating hits', () => {
  const results = rankOCRHits(['example', 'example 20'], query => query.includes('20')
    ? [{ name: 'Example 20 Tablet', distance: 0 }]
    : [{ name: 'Example 40 Tablet', distance: 0 }, { name: 'example 20 tablet', distance: 0 }])
  assert.deepEqual(results.map(hit => hit.name), ['Example 20 Tablet', 'Example 40 Tablet'])
})
