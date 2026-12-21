export type Point = readonly [number, number]

export interface Kendra {
  name: string
  address: string
  pincode: string
  state: string
  latitude: number | null
  longitude: number | null
  coordinate_source: 'kendra_listing' | 'pincode_centroid' | null
}

export interface NearbyKendra {
  kendra: Kendra
  point: Point
  distance: number
}

export function validPoint(point: readonly unknown[]): point is Point {
  return point.length === 2 && typeof point[0] === 'number' && typeof point[1] === 'number' &&
    Number.isFinite(point[0]) && Number.isFinite(point[1]) &&
    Math.abs(point[0]) <= 90 && Math.abs(point[1]) <= 180
}

function distanceKm(a: Point, b: Point) {
  const rad = Math.PI / 180
  const haversine = Math.sin((b[0] - a[0]) * rad / 2) ** 2 +
    Math.cos(a[0] * rad) * Math.cos(b[0] * rad) * Math.sin((b[1] - a[1]) * rad / 2) ** 2
  return 2 * 6371 * Math.asin(Math.min(1, Math.sqrt(haversine)))
}

export function nearestKendras(kendras: Kendra[], origin: Point): NearbyKendra[] {
  const nearby: NearbyKendra[] = []
  for (const kendra of kendras) {
    const point = [kendra.latitude, kendra.longitude]
    if (validPoint(point)) nearby.push({ kendra, point, distance: distanceKm(origin, point) })
  }
  return nearby.sort((a, b) => a.distance - b.distance || a.kendra.name.localeCompare(b.kendra.name)).slice(0, 5)
}

export function directionsURL({ kendra, point }: NearbyKendra) {
  const destination = kendra.coordinate_source === 'kendra_listing'
    ? point.join(',')
    : [kendra.address, kendra.state, kendra.pincode, 'India'].filter(Boolean).join(', ')
  return 'https://www.google.com/maps/dir/?' + new URLSearchParams({ api: '1', destination })
}
