import type { StyleSpecification } from 'maplibre-gl'
import { expect, test } from 'vitest'

import type { AirspaceFeature } from './airspaceAnswer.ts'
import { appLook, mapStyle, type AirspacePaint, type MapLook } from './mapStyle.ts'

test('the map is drawn in the look it is given, each airspace in its kind’s paint', () => {
  const look: MapLook = {
    water: '#000001',
    land: '#000002',
    stateLines: '#000003',
    airspace: {
      restriction: { colour: '#000010', fillOpacity: 0.1 },
      'class B': { colour: '#000011', fillOpacity: 0.11 },
      'class C': { colour: '#000012', fillOpacity: 0.12 },
      'class D': { colour: '#000013', fillOpacity: 0.13 },
      'class E': { colour: '#000014', fillOpacity: 0.14 },
      'special use': { colour: '#000015', fillOpacity: 0.15 },
      other: { colour: '#000016', fillOpacity: 0.16 },
    },
    airspaceLineWidth: 3,
  }
  const style = mapStyle(look, baseMap, [stadiumTFR(), classBShelf()])

  expect(Object.fromEntries(style.layers.map((layer) => [layer.id, layer.paint]))).toEqual({
    water: { 'background-color': '#000001' },
    land: { 'fill-color': '#000002' },
    lakes: { 'fill-color': '#000001' },
    states: { 'line-color': '#000003' },
    airspace: { 'fill-color': ['get', 'colour'], 'fill-opacity': ['get', 'fillOpacity'] },
    'airspace-outline': { 'line-color': ['get', 'colour'], 'line-width': 3 },
  })
  expect(drawnPaint(style)).toEqual([
    { colour: '#000010', fillOpacity: 0.1 },
    { colour: '#000011', fillOpacity: 0.11 },
  ])
})

const baseMap = { land: 'land.json', lakes: 'lakes.json', states: 'states.json' }

test('the app’s map opens on its view, on D’s base map, with airspace drawn by kind', () => {
  const shelf = classBShelf()

  expect(mapStyle(appLook, baseMap, [shelf])).toEqual({
    version: 8,
    center: [-80.6, 41.8],
    zoom: 8,
    sources: {
      land: { type: 'geojson', data: 'land.json' },
      lakes: { type: 'geojson', data: 'lakes.json' },
      states: { type: 'geojson', data: 'states.json' },
      airspace: {
        type: 'geojson',
        data: {
          type: 'FeatureCollection',
          features: [
            { ...shelf, properties: { ...shelf.properties, colour: '#1e3a8a', fillOpacity: 0.2 } },
          ],
        },
        generateId: true,
      },
    },
    layers: [
      { id: 'water', type: 'background', paint: { 'background-color': '#cfe0ef' } },
      { id: 'land', type: 'fill', source: 'land', paint: { 'fill-color': '#fafaf7' } },
      { id: 'lakes', type: 'fill', source: 'lakes', paint: { 'fill-color': '#cfe0ef' } },
      { id: 'states', type: 'line', source: 'states', paint: { 'line-color': '#9a9486' } },
      {
        id: 'airspace',
        type: 'fill',
        source: 'airspace',
        paint: { 'fill-color': ['get', 'colour'], 'fill-opacity': ['get', 'fillOpacity'] },
      },
      {
        id: 'airspace-outline',
        type: 'line',
        source: 'airspace',
        paint: { 'line-color': ['get', 'colour'], 'line-width': 2.5 },
      },
    ],
  })
})

// D, as the owner approved it (air-ylh.4): red only ever means a restriction.
const appPaints: [string, Kinds, AirspacePaint][] = [
  ['a restriction in red, filled more', { airspaceType: 'TFR' }, paint('#d62828', 0.3)],
  ['a Class B in dark blue', { class: 'B' }, paint('#1e3a8a', 0.2)],
  ['a Class C in purple', { class: 'C' }, paint('#7e22ce', 0.2)],
  ['a Class D in light blue', { class: 'D' }, paint('#3b82f6', 0.2)],
  ['a Class E in teal', { class: 'E' }, paint('#0e7490', 0.2)],
  ['special use airspace in yellow', { airspaceType: 'MOA' }, paint('#d4a106', 0.2)],
  ['any other airspace in grey', { class: 'G' }, paint('#6b7280', 0.2)],
]

test.each(appPaints)('the app draws %s', (_, kinds, expected) => {
  const style = mapStyle(appLook, baseMap, [airspaceOf(kinds)])

  expect(drawnPaint(style)).toEqual([expected])
})

// DECISIONS.md, R23: clients judge which airspace matters to a flight, so the map judges none.
test('an airspace is drawn alike whatever its floor and ceiling', () => {
  const atTheSurface = stadiumTFR()
  const aloft: AirspaceFeature = {
    ...atTheSurface,
    properties: {
      ...atTheSurface.properties,
      floor: { value: 18000, unit: 'ft', reference: 'MSL' },
      ceiling: { value: 600, unit: 'FL', reference: 'STD' },
    },
  }

  const style = mapStyle(appLook, baseMap, [atTheSurface, aloft])

  const [drawnAtTheSurface, drawnAloft] = drawnPaint(style)
  expect(drawnAloft).toEqual(drawnAtTheSurface)
})

// An answer's airspace keeps any property air gives it, so one may share a paint's name.
test('an airspace is drawn in its kind’s paint, whatever paint its properties name', () => {
  const classE = airspaceOf({ class: 'E' })
  const properties = { ...classE.properties, colour: '#d62828', fillOpacity: 0 }

  const style = mapStyle(appLook, baseMap, [{ ...classE, properties }])

  expect(drawnPaint(style)).toEqual([paint('#0e7490', 0.2)])
})

test('airspace is left out of the map when there is none to vouch for', () => {
  const { sources, layers } = mapStyle(appLook, baseMap)

  expect(Object.keys(sources)).toEqual(['land', 'lakes', 'states'])
  expect(layers.map((layer) => layer.id)).toEqual(['water', 'land', 'lakes', 'states'])
})

type Kinds = Pick<AirspaceFeature['properties'], 'class' | 'airspaceType'>

function paint(colour: string, fillOpacity: number): AirspacePaint {
  return { colour, fillOpacity }
}

// The paint each airspace in the style's airspace source is drawn in, in its order.
function drawnPaint(style: StyleSpecification): AirspacePaint[] {
  const source = style.sources.airspace
  const data = source?.type === 'geojson' ? source.data : undefined
  if (typeof data !== 'object' || data.type !== 'FeatureCollection') {
    throw new Error('the style has no airspace to draw')
  }

  return data.features.map(({ properties }) => ({
    colour: properties?.colour,
    fillOpacity: properties?.fillOpacity,
  }))
}

// The shelf, of another kind.
function airspaceOf(kinds: Kinds): AirspaceFeature {
  const { class: _, ...properties } = classBShelf().properties

  return { ...classBShelf(), properties: { ...properties, ...kinds } }
}

function classBShelf(): AirspaceFeature {
  return {
    type: 'Feature',
    geometry: { type: 'Polygon', coordinates: [[[0, 0], [1, 0], [1, 1], [0, 0]]] },
    properties: {
      name: 'Example Class B shelf',
      class: 'B',
      floor: { value: 4000, unit: 'ft', reference: 'MSL' },
      ceiling: { value: 10000, unit: 'ft', reference: 'MSL' },
    },
  }
}

function stadiumTFR(): AirspaceFeature {
  return {
    type: 'Feature',
    geometry: { type: 'Polygon', coordinates: [[[0, 0], [1, 0], [1, 1], [0, 0]]] },
    properties: {
      name: 'Example stadium TFR',
      airspaceType: 'TFR',
      floor: { value: 0, unit: 'ft', reference: 'SFC' },
      ceiling: { value: 3000, unit: 'ft', reference: 'AGL' },
    },
  }
}
