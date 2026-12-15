import type {
  ColorSpecification,
  DataDrivenPropertyValueSpecification,
  StyleSpecification,
} from 'maplibre-gl'

import type { AirspaceFeature } from './airspaceAnswer.ts'
import { initialView } from './initialView.ts'

// What the map is drawn in: the base map's colours and the airspace's.
export interface MapLook {
  water: ColorSpecification
  land: ColorSpecification
  stateLines: ColorSpecification
  // One colour for every airspace, or an expression choosing one from its properties.
  airspace: DataDrivenPropertyValueSpecification<ColorSpecification>
  airspaceFillOpacity: number
  airspaceLineWidth: number
}

// The addresses of the base map's outlines, each a GeoJSON file of the page's own.
export interface BaseMap {
  land: string
  lakes: string
  states: string
}

export const appLook: MapLook = {
  water: '#b5d0e6',
  land: '#f3f1e9',
  stateLines: '#8c8c8c',
  airspace: '#1d4ed8',
  airspaceFillOpacity: 0.2,
  airspaceLineWidth: 2,
}

export const airspaceLayer = 'airspace'

// A base map of outlines from the page's own files, with no tile server. The airspace
// layers are added only for airspace air has vouched for.
export function mapStyle(
  look: MapLook,
  baseMap: BaseMap,
  features?: AirspaceFeature[],
): StyleSpecification {
  const baseMapStyle: StyleSpecification = {
    version: 8,
    ...initialView,
    sources: {
      land: { type: 'geojson', data: baseMap.land },
      lakes: { type: 'geojson', data: baseMap.lakes },
      states: { type: 'geojson', data: baseMap.states },
    },
    layers: [
      { id: 'water', type: 'background', paint: { 'background-color': look.water } },
      { id: 'land', type: 'fill', source: 'land', paint: { 'fill-color': look.land } },
      { id: 'lakes', type: 'fill', source: 'lakes', paint: { 'fill-color': look.water } },
      { id: 'states', type: 'line', source: 'states', paint: { 'line-color': look.stateLines } },
    ],
  }
  if (!features) {
    return baseMapStyle
  }

  return {
    ...baseMapStyle,
    sources: {
      ...baseMapStyle.sources,
      // Each feature's id is its index in the answer.
      airspace: {
        type: 'geojson',
        data: { type: 'FeatureCollection', features },
        generateId: true,
      },
    },
    layers: [
      ...baseMapStyle.layers,
      {
        id: airspaceLayer,
        type: 'fill',
        source: 'airspace',
        paint: { 'fill-color': look.airspace, 'fill-opacity': look.airspaceFillOpacity },
      },
      {
        id: 'airspace-outline',
        type: 'line',
        source: 'airspace',
        paint: { 'line-color': look.airspace, 'line-width': look.airspaceLineWidth },
      },
    ],
  }
}
