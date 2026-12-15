import { expect, test } from 'vitest'

import { mapStyle, type MapLook } from './mapStyle.ts'

test('the map is drawn in the look it is given', () => {
  const look: MapLook = {
    water: '#000001',
    land: '#000002',
    stateLines: '#000003',
    airspace: '#000004',
    airspaceFillOpacity: 0.5,
    airspaceLineWidth: 3,
  }
  const baseMap = { land: 'land.json', lakes: 'lakes.json', states: 'states.json' }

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
