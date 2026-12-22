import type { LayerGroup, Map as LeafletMap } from 'leaflet'
import { directionsURL, nearestKendras, validPoint } from './kendra-distance'
import type { Kendra, NearbyKendra, Point } from './kendra-distance'

export function setupLocator() {
  const location = document.querySelector<HTMLButtonElement>('#locate-device')!
  const form = document.querySelector<HTMLFormElement>('#locator-form')!
  const pin = document.querySelector<HTMLInputElement>('#locator-pin')!
  const status = document.getElementById('locator-status')!
  const results = document.getElementById('locator-results')!
  const list = document.getElementById('kendra-list')!
  const mapElement = document.getElementById('kendra-map')!

  let revision = 0
  let data: Promise<{ kendras: Kendra[]; pincodes: Record<string, Point> }> | undefined
  let map: LeafletMap | undefined
  let markers: LayerGroup | undefined
  const locatorPanel = mapElement.closest('details')
  locatorPanel?.addEventListener('toggle', () => {
    if (locatorPanel.open && map) map.invalidateSize()
  })

  async function loadJSON<T>(file: string): Promise<T> {
    const response = await fetch(new URL(import.meta.env.BASE_URL + file, document.baseURI), {
      mode: 'same-origin', redirect: 'error',
    })
    if (!response.ok) throw new Error('The local Kendra locator files could not be loaded.')
    return response.json()
  }

  function loadData() {
    data ??= Promise.all([loadJSON<Kendra[]>('kendras.json'), loadJSON<Record<string, Point>>('pincodes.json')])
      .then(([kendras, pincodes]) => {
        if (!Array.isArray(kendras) || !pincodes || typeof pincodes !== 'object' || Array.isArray(pincodes)) {
          throw new Error('The local Kendra locator files are invalid.')
        }
        return { kendras, pincodes }
      })
      .catch(error => {
        data = undefined
        throw error
      })
    return data
  }

  function showList(nearby: NearbyKendra[], approximateOrigin: boolean) {
    list.replaceChildren()
    for (const { kendra, point, distance } of nearby) {
      const item = document.createElement('li')
      const name = document.createElement('strong')
      name.textContent = kendra.name
      const address = document.createElement('p')
      address.textContent = [kendra.address, kendra.state, kendra.pincode].filter(Boolean).join(', ')
      const meta = document.createElement('p')
      const approximate = kendra.coordinate_source === 'pincode_centroid'
      meta.textContent = (approximateOrigin || approximate ? 'Approx. ' : '') +
        distance.toFixed(1) + ' km' + (approximate ? ' · Pincode centre' : '')
      const directions = document.createElement('a')
      directions.textContent = 'Directions'
      directions.href = directionsURL({ kendra, point, distance })
      directions.target = '_blank'
      directions.rel = 'noopener noreferrer'
      item.append(name, address, meta, directions)
      list.append(item)
    }
  }

  async function showMap(id: number, origin: Point, nearby: NearbyKendra[]) {
    const [leaflet] = await Promise.all([import('leaflet'), import('leaflet/dist/leaflet.css')])
    if (id !== revision) return
    if (!map || !markers) {
      map = leaflet.map(mapElement, { scrollWheelZoom: false })
      markers = leaflet.layerGroup().addTo(map)
      leaflet.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
        maxZoom: 19,
        attribution: '&copy; <a rel="noreferrer" href="https://www.openstreetmap.org/copyright">OpenStreetMap contributors</a>'
      }).addTo(map)
    }
    markers.clearLayers()
    const centre = leaflet.latLng(origin[0], origin[1])
    leaflet.circleMarker(centre, { radius: 6, color: '#1454a3' }).addTo(markers)
    const bounds = leaflet.latLngBounds([centre])
    for (const { kendra, point } of nearby) {
      const position = leaflet.latLng(point[0], point[1])
      bounds.extend(position)
      const label = document.createElement('span')
      label.textContent = kendra.name + (kendra.coordinate_source === 'pincode_centroid' ? ' (approximate)' : '')
      leaflet.circleMarker(position, { radius: 7, color: '#08675b', fillOpacity: 0.8 })
        .bindTooltip(label).addTo(markers)
    }
    mapElement.hidden = false
    map.invalidateSize()
    map.fitBounds(bounds, { padding: [24, 24], maxZoom: 15 })
  }

  async function find(id: number, origin: Point | string) {
    if (id !== revision) return
    results.hidden = true
    status.textContent = 'Looking for nearby Kendras…'
    try {
      const { kendras, pincodes } = await loadData()
      if (id !== revision) return
      const point = typeof origin === 'string' ? pincodes[origin] : origin
      if (!Array.isArray(point) || !validPoint(point)) {
        status.textContent = 'No coordinates available for that pincode.'
        return
      }
      const nearby = nearestKendras(kendras, point)
      if (!nearby.length) {
        status.textContent = 'No Kendras in this catalogue have coordinates.'
        return
      }
      showList(nearby, typeof origin === 'string')
      status.textContent = typeof origin === 'string' ? 'Distances start at the pincode centre.' : ''
      results.hidden = false
      try {
        await showMap(id, point, nearby)
      } catch {
        if (id === revision) {
          mapElement.hidden = true
          status.textContent += (status.textContent ? ' ' : '') + 'The map could not be loaded.'
        }
      }
    } catch (error) {
      if (id === revision) status.textContent = error instanceof Error ? error.message : 'Could not load nearby Kendras.'
    }
  }

  location.addEventListener('click', () => {
    const id = ++revision
    results.hidden = true
    if (!navigator.geolocation) {
      status.textContent = 'Location is unavailable. Enter a pincode.'
      pin.focus()
      return
    }
    status.textContent = 'Waiting for location permission…'
    navigator.geolocation.getCurrentPosition(
      ({ coords }) => void find(id, [coords.latitude, coords.longitude]),
      () => {
        if (id !== revision) return
        status.textContent = 'Location is unavailable. Enter a pincode.'
        pin.focus()
      },
      { timeout: 10000, maximumAge: 60000 }
    )
  })

  form.addEventListener('submit', event => {
    event.preventDefault()
    const value = pin.value.trim()
    if (!/^[1-9][0-9]{5}$/.test(value)) {
      status.textContent = 'Enter a valid six-digit pincode.'
      return
    }
    void find(++revision, value)
  })
}
