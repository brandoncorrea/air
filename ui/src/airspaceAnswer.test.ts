import { afterEach, expect, test, vi } from 'vitest'

import sample from '../public/fixtures/airspace.json?raw'
import { askForAirspace, readAirspaceAnswer } from './airspaceAnswer.ts'

afterEach(() => vi.unstubAllGlobals())

test('a request that fails is unknown, as air could not be reached', async () => {
  vi.stubGlobal('fetch', () => Promise.reject(new TypeError('Failed to fetch')))

  expect(await askForAirspace('/airspace')).toEqual({
    kind: 'unknown',
    reason: 'air could not be reached',
  })
})

test('the answer to the request is read as air gave it', async () => {
  const fetchAir = vi.fn<typeof fetch>(async () => new Response(sample))
  vi.stubGlobal('fetch', fetchAir)

  const answer = await askForAirspace('/airspace')

  expect(fetchAir).toHaveBeenCalledWith('/airspace')
  expect(answer.kind).toBe('airspace')
})

test.each<[string, unknown, { reason: string; source?: string }]>([
  [
    'names no source',
    { title: 'Store unreadable' },
    { reason: 'Store unreadable' },
  ],
  [
    'has no title',
    { source: 'FAA NASR' },
    { reason: 'air could not vouch for this answer', source: 'FAA NASR' },
  ],
  [
    'has a title and source that are not text',
    { title: 42, source: { name: 'FAA NASR' } },
    { reason: 'air could not vouch for this answer' },
  ],
  [
    'is not JSON',
    '<html>502 Bad Gateway</html>',
    { reason: 'air could not vouch for this answer' },
  ],
])('an error answer that %s is unknown, saying only what it can', async (_, body, unknown) => {
  const response = new Response(typeof body === 'string' ? body : JSON.stringify(body), {
    status: 503,
  })

  expect(await readAirspaceAnswer(response)).toEqual({ kind: 'unknown', ...unknown })
})

test('the sample answer the app ships with reads as airspace', async () => {
  const answer = await readAirspaceAnswer(new Response(sample))

  expect(answer.kind).toBe('airspace')
})

test('a collection of airspace reads as that airspace, exactly as air gives it', async () => {
  const features = [restrictedArea(), classCSurfaceArea()]

  const answer = await readAirspaceAnswer(Response.json({ type: 'FeatureCollection', features }))

  expect(answer).toEqual({ kind: 'airspace', features })
})

test('an airspace reaching the antimeridian and the pole reads as airspace', async () => {
  const arctic = {
    ...classCSurfaceArea(),
    geometry: ring([[179, 89], [180, 89], [180, 90], [179, 89]]),
  }
  const features = [arctic]

  const answer = await readAirspaceAnswer(Response.json({ type: 'FeatureCollection', features }))

  expect(answer).toEqual({ kind: 'airspace', features })
})

// GeoJSON before RFC 7946 could name another order for a position's coordinates.
const latitudeFirst = { type: 'name', properties: { name: 'urn:ogc:def:crs:EPSG::4326' } }

test.each<[string, unknown]>([
  ['is not JSON', '<html>Sample page</html>'],
  ['is one airspace, not a collection', restrictedArea()],
  ['has no list of features', { type: 'FeatureCollection', features: restrictedArea() }],
  ['has features but is not a FeatureCollection', { features: [restrictedArea()] }],
  [
    'names a coordinate reference system',
    { type: 'FeatureCollection', crs: latitudeFirst, features: [restrictedArea()] },
  ],
])('an answer that %s is unknown, as one that could not be read', async (_, body) => {
  const response = new Response(typeof body === 'string' ? body : JSON.stringify(body))

  expect(await readAirspaceAnswer(response)).toEqual(couldNotBeRead)
})

type Feature = ReturnType<typeof restrictedArea>
const ring = (positions: unknown[]) => ({ type: 'Polygon', coordinates: [positions] })

test.each<[string, (feature: Feature) => unknown]>([
  ['is not a feature', (area) => ({ ...area, type: 'Polygon' })],
  ['has no geometry', (area) => ({ ...area, geometry: null })],
  ['names a coordinate reference system', (area) => ({ ...area, crs: latitudeFirst })],
  [
    'has geometry that names a coordinate reference system',
    (area) => ({ ...area, geometry: { ...area.geometry, crs: latitudeFirst } }),
  ],
  ['is a point', (area) => ({ ...area, geometry: { type: 'Point', coordinates: [-80, 41] } })],
  [
    'is a line string holding the coordinates of a multipolygon',
    (area) => ({ ...area, geometry: { ...area.geometry, type: 'LineString' } }),
  ],
  [
    'is a polygon with no ring',
    (area) => ({ ...area, geometry: { type: 'Polygon', coordinates: [] } }),
  ],
  ['is a multipolygon with no polygon', (area) => withCoordinates(area, [])],
  [
    'has a ring of three positions',
    (area) => ({ ...area, geometry: ring([[0, 0], [1, 0], [0, 0]]) }),
  ],
  [
    'has a ring whose last longitude is not its first',
    (area) => ({ ...area, geometry: ring([[0, 0], [1, 0], [1, 1], [1, 0]]) }),
  ],
  [
    'has a ring whose last latitude is not its first',
    (area) => ({ ...area, geometry: ring([[0, 0], [1, 0], [1, 1], [0, 1]]) }),
  ],
  [
    'has a ring written as text',
    (area) => withCoordinates(area, [['-80 41, -79 41, -78 42, -80 41']]),
  ],
  [
    'has a bad ring after a good one',
    (area) => ({
      ...area,
      geometry: {
        type: 'Polygon',
        coordinates: [[[0, 0], [1, 0], [1, 1], [0, 0]], [[0, 0], [1, 0], [0, 0]]],
      },
    }),
  ],
  [
    'has an edge west across more than 180° of longitude',
    (area) => ({
      ...area,
      geometry: ring([[170, 1], [-170, 1], [-170, 3], [-50, 3], [60, 3], [170, 3], [170, 1]]),
    }),
  ],
  [
    'has an edge east across more than 180° of longitude',
    (area) => ({
      ...area,
      geometry: ring([[-170, 1], [170, 1], [170, 3], [50, 3], [-60, 3], [-170, 3], [-170, 1]]),
    }),
  ],
  [
    'has an edge spanning 180° of longitude',
    (area) => ({ ...area, geometry: ring([[-90, 0], [90, 0], [90, 1], [-90, 0]]) }),
  ],
  [
    'has a position that is not a list',
    (area) => {
      const position = { 0: 0, 1: 0, length: 2 }
      return { ...area, geometry: ring([position, [1, 0], [1, 1], position]) }
    },
  ],
  [
    'has a position with a third coordinate',
    (area) => ({ ...area, geometry: ring([[0, 0, 500], [1, 0], [1, 1], [0, 0, 500]]) }),
  ],
  [
    'has a longitude past 180°',
    (area) => ({ ...area, geometry: ring([[180.1, 0], [1, 0], [1, 1], [180.1, 0]]) }),
  ],
  [
    'has a longitude past -180°',
    (area) => ({ ...area, geometry: ring([[-180.1, 0], [1, 0], [1, 1], [-180.1, 0]]) }),
  ],
  [
    'has a latitude past 90°',
    (area) => ({ ...area, geometry: ring([[0, 90.1], [1, 0], [1, 1], [0, 90.1]]) }),
  ],
  [
    'has a latitude past -90°',
    (area) => ({ ...area, geometry: ring([[0, -90.1], [1, 0], [1, 1], [0, -90.1]]) }),
  ],
  [
    'has a coordinate that is not a number',
    (area) => ({ ...area, geometry: ring([[0, '0'], [1, 0], [1, 1], [0, '0']]) }),
  ],
  ['has no properties', (area) => ({ ...area, properties: null })],
  ['has no name', (area) => withProperties(area, { name: undefined })],
  ['has an empty name', (area) => withProperties(area, { name: '' })],
  [
    'has neither class nor airspace type',
    (area) => withProperties(area, { airspaceType: undefined }),
  ],
  ['has a class that is not text', (area) => withProperties(area, { class: 4 })],
  ['has an airspace type that is not text', (area) => withProperties(area, { airspaceType: 4 })],
  ['has no ceiling', (area) => withProperties(area, { ceiling: undefined })],
  [
    'has a floor whose value is not a number',
    (area) => withProperties(area, { floor: { ...area.properties.floor, value: '500' } }),
  ],
  [
    'has a floor with no unit',
    (area) => withProperties(area, { floor: { ...area.properties.floor, unit: undefined } }),
  ],
  [
    'has a floor with no reference',
    (area) => withProperties(area, { floor: { ...area.properties.floor, reference: undefined } }),
  ],
])(
  'an answer with an airspace that %s is unknown, as one that could not be read',
  async (_, change) => {
    const features = [classCSurfaceArea(), change(restrictedArea())]

    const answer = await readAirspaceAnswer(Response.json({ type: 'FeatureCollection', features }))

    expect(answer).toEqual(couldNotBeRead)
  },
)

const couldNotBeRead = { kind: 'unknown', reason: 'air’s answer could not be read' }

// A restricted area in two parts, one with a hole.
function restrictedArea() {
  return {
    type: 'Feature' as const,
    id: 'example-restricted-area',
    geometry: {
      type: 'MultiPolygon' as const,
      coordinates: [
        [
          [[-80, 41], [-79, 41], [-79, 42], [-80, 42], [-80, 41]],
          [[-79.6, 41.4], [-79.6, 41.6], [-79.4, 41.6], [-79.4, 41.4], [-79.6, 41.4]],
        ],
        [[[-78, 41], [-77, 41], [-77, 42], [-78, 41]]],
      ] satisfies [number, number][][][],
    },
    properties: {
      name: 'R-0001 Example Range',
      airspaceType: 'restricted area',
      floor: { value: 500, unit: 'ft', reference: 'AGL' },
      ceiling: { value: 180, unit: 'FL', reference: 'STD' },
    },
  }
}

function classCSurfaceArea() {
  return {
    type: 'Feature' as const,
    geometry: {
      type: 'Polygon' as const,
      coordinates: [[[-81, 40], [-80.5, 40], [-80.5, 40.5], [-81, 40]]] satisfies [
        number,
        number,
      ][][],
    },
    properties: {
      name: 'Example Class C',
      class: 'C',
      floor: { value: 1200, unit: 'ft', reference: 'MSL' },
      ceiling: { value: 4000, unit: 'ft', reference: 'MSL' },
    },
  }
}

function withCoordinates(area: Feature, coordinates: unknown) {
  return { ...area, geometry: { ...area.geometry, coordinates } }
}

function withProperties(area: Feature, properties: Record<string, unknown>) {
  return { ...area, properties: { ...area.properties, ...properties } }
}
