import { expect, test } from 'vitest'

import type { AirspaceFeature } from './airspaceAnswer.ts'
import { appLook, mapStyle, type MapLook } from './mapStyle.ts'

test('the map is drawn in the look it is given', () => {
  const look: MapLook = {
    water: '#000001',
    land: '#000002',
    stateLines: '#000003',
    airspace: '#000004',
    airspaceFillOpacity: 0.5,
    airspaceLineWidth: 3,
  }
  const { layers } = mapStyle(look, baseMap, [])

  expect(Object.fromEntries(layers.map((layer) => [layer.id, layer.paint]))).toEqual({
    water: { 'background-color': '#000001' },
    land: { 'fill-color': '#000002' },
    lakes: { 'fill-color': '#000001' },
    states: { 'line-color': '#000003' },
    airspace: { 'fill-color': '#000004', 'fill-opacity': 0.5 },
    'airspace-outline': { 'line-color': '#000004', 'line-width': 3 },
  })
})

const baseMap = { land: 'land.json', lakes: 'lakes.json', states: 'states.json' }

test('the app’s map opens on its view, with a base map and airspace in the app’s colours', () => {
  const features = [classBShelf()]

  expect(mapStyle(appLook, baseMap, features)).toEqual({
    version: 8,
    center: [-80.6, 41.8],
    zoom: 8,
    sources: {
      land: { type: 'geojson', data: 'land.json' },
      lakes: { type: 'geojson', data: 'lakes.json' },
      states: { type: 'geojson', data: 'states.json' },
      airspace: {
        type: 'geojson',
        data: { type: 'FeatureCollection', features },
        generateId: true,
      },
    },
    layers: [
      { id: 'water', type: 'background', paint: { 'background-color': '#b5d0e6' } },
      { id: 'land', type: 'fill', source: 'land', paint: { 'fill-color': '#f3f1e9' } },
      { id: 'lakes', type: 'fill', source: 'lakes', paint: { 'fill-color': '#b5d0e6' } },
      { id: 'states', type: 'line', source: 'states', paint: { 'line-color': '#8c8c8c' } },
      {
        id: 'airspace',
        type: 'fill',
        source: 'airspace',
        paint: { 'fill-color': '#1d4ed8', 'fill-opacity': 0.2 },
      },
      {
        id: 'airspace-outline',
        type: 'line',
        source: 'airspace',
        paint: { 'line-color': '#1d4ed8', 'line-width': 2 },
      },
    ],
  })
})

test('airspace is left out of the map when there is none to vouch for', () => {
  const { sources, layers } = mapStyle(appLook, baseMap)

  expect(Object.keys(sources)).toEqual(['land', 'lakes', 'states'])
  expect(layers.map((layer) => layer.id)).toEqual(['water', 'land', 'lakes', 'states'])
})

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
