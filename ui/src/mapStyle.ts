import type { ColorSpecification, StyleSpecification } from 'maplibre-gl'

import type { AirspaceFeature } from './airspaceAnswer.ts'
import { airspaceKind, type AirspaceKind } from './airspaceKind.ts'
import { initialView } from './initialView.ts'

// What the map is drawn in: the base map's colours and the airspace's.
export interface MapLook {
  water: ColorSpecification
  land: ColorSpecification
  stateLines: ColorSpecification
  // Each airspace is drawn by its kind alone, never by its floor or ceiling (DECISIONS.md, R23).
  airspace: Record<AirspaceKind, AirspacePaint>
  airspaceLineWidth: number
}

// An airspace's fill and outline are its colour; its fill lets the map show through.
export interface AirspacePaint {
  colour: ColorSpecification
  fillOpacity: number
}

// The addresses of the base map's outlines, each a GeoJSON file of the page's own.
export interface BaseMap {
  land: string
  lakes: string
  states: string
}

// Variant D of the map style bake-off, as the owner approved it (air-ylh.4): red only ever
// means a restriction.
export const appLook: MapLook = {
  water: '#cfe0ef',
  land: '#fafaf7',
  stateLines: '#9a9486',
  airspace: {
    restriction: { colour: '#d62828', fillOpacity: 0.3 },
    'class B': { colour: '#1e3a8a', fillOpacity: 0.2 },
    'class C': { colour: '#7e22ce', fillOpacity: 0.2 },
    'class D': { colour: '#3b82f6', fillOpacity: 0.2 },
    'class E': { colour: '#0e7490', fillOpacity: 0.2 },
    'special use': { colour: '#d4a106', fillOpacity: 0.2 },
    other: { colour: '#6b7280', fillOpacity: 0.2 },
  },
  airspaceLineWidth: 2.5,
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
        data: {
          type: 'FeatureCollection',
          features: features.map((feature) => painted(feature, look)),
        },
        generateId: true,
      },
    },
    layers: [
      ...baseMapStyle.layers,
      {
        id: airspaceLayer,
        type: 'fill',
        source: 'airspace',
        paint: { 'fill-color': ['get', 'colour'], 'fill-opacity': ['get', 'fillOpacity'] },
      },
      {
        id: 'airspace-outline',
        type: 'line',
        source: 'airspace',
        paint: { 'line-color': ['get', 'colour'], 'line-width': look.airspaceLineWidth },
      },
    ],
  }
}

// The airspace with its kind's paint among its properties, for the layers to draw it in.
function painted(feature: AirspaceFeature, look: MapLook): AirspaceFeature {
  const paint = look.airspace[airspaceKind(feature.properties)]

  return { ...feature, properties: { ...feature.properties, ...paint } }
}
