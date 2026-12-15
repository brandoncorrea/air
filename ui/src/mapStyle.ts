import type { StyleSpecification } from 'maplibre-gl'

import type { AirspaceFeature } from './airspaceAnswer.ts'
import lakes from './basemap/lakes.json?url'
import land from './basemap/land.json?url'
import states from './basemap/states.json?url'
import { initialView } from './initialView.ts'

const water = '#b5d0e6'
const airspace = '#1d4ed8'

export const airspaceLayer = 'airspace'

// The base map is Natural Earth's outlines, served as the app's own files, with no
// tile server. The airspace layers are added only for airspace air has vouched for.
export function mapStyle(features?: AirspaceFeature[]): StyleSpecification {
  const baseMap: StyleSpecification = {
    version: 8,
    ...initialView,
    sources: {
      land: { type: 'geojson', data: land },
      lakes: { type: 'geojson', data: lakes },
      states: { type: 'geojson', data: states },
    },
    layers: [
      { id: 'water', type: 'background', paint: { 'background-color': water } },
      { id: 'land', type: 'fill', source: 'land', paint: { 'fill-color': '#f3f1e9' } },
      { id: 'lakes', type: 'fill', source: 'lakes', paint: { 'fill-color': water } },
      { id: 'states', type: 'line', source: 'states', paint: { 'line-color': '#8c8c8c' } },
    ],
  }
  if (!features) {
    return baseMap
  }

  return {
    ...baseMap,
    sources: {
      ...baseMap.sources,
      // Each feature's id is its index in the answer.
      airspace: {
        type: 'geojson',
        data: { type: 'FeatureCollection', features },
        generateId: true,
      },
    },
    layers: [
      ...baseMap.layers,
      {
        id: airspaceLayer,
        type: 'fill',
        source: 'airspace',
        paint: { 'fill-color': airspace, 'fill-opacity': 0.2 },
      },
      {
        id: 'airspace-outline',
        type: 'line',
        source: 'airspace',
        paint: { 'line-color': airspace, 'line-width': 2 },
      },
    ],
  }
}
