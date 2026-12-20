import assert from 'node:assert/strict'
import { test } from 'node:test'
import { directionsURL, nearestKendras, validPoint } from '../src/kendra-distance.ts'

function kendra(name, latitude, longitude, coordinate_source = 'kendra_listing') {
  return { name, latitude, longitude, coordinate_source, address: 'Example Road', state: 'Delhi', pincode: '110001' }
}

test('ranks and limits to five geocoded Kendras', () => {
  const nearby = nearestKendras([
    kendra('Sixth', 28.6, 77.26), kendra('First', 28.6, 77.21),
    kendra('Fifth', 28.6, 77.25), kendra('Third', 28.6, 77.23),
    kendra('Missing', null, null), kendra('Fourth', 28.6, 77.24),
    kendra('Second', 28.6, 77.22), kendra('Bad coordinates', 95, 77.2),
  ], [28.6, 77.2])
  assert.deepEqual(nearby.map(row => row.kendra.name), ['First', 'Second', 'Third', 'Fourth', 'Fifth'])
  assert.ok(Math.abs(nearby[0].distance - 0.9763) < 0.001)
})

test('uses the address for directions when a pin is approximate', () => {
  for (const [source, expected] of [
    ['kendra_listing', '28.6,77.2'],
    ['pincode_centroid', 'Example Road, Delhi, 110001, India'],
  ]) {
    const nearby = nearestKendras([kendra('A', 28.6, 77.2, source)], [28.6, 77.2])[0]
    assert.equal(new URL(directionsURL(nearby)).searchParams.get('destination'), expected)
  }
})

test('validates coordinates before using them', () => {
  for (const [point, expected] of [
    [[28.6, 77.2], true], [[null, null], false], [[NaN, 77.2], false],
    [[28.6, 200], false], [[28.6], false],
  ]) assert.equal(validPoint(point), expected)
})
