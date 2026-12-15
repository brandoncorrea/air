import type { AirspaceFeature } from '../src/airspaceAnswer.ts'
import { initialView } from '../src/initialView.ts'

// Air's answers as the tests serve them in place of the fixture the app ships with.
export interface Answer {
  status: number
  body: unknown
}

export function airspaceAnswer(...features: AirspaceFeature[]): Answer {
  return { status: 200, body: { type: 'FeatureCollection', features } }
}

// A Class B shelf over the middle of the map as it opens.
export function classBShelf(): AirspaceFeature {
  return {
    type: 'Feature',
    id: 'example-class-b-shelf',
    geometry: { type: 'Polygon', coordinates: [squareAroundTheMiddle(0.2)] },
    properties: {
      name: 'Example Class B shelf',
      class: 'B',
      floor: { value: 4000, unit: 'ft', reference: 'MSL' },
      ceiling: { value: 10000, unit: 'ft', reference: 'MSL' },
    },
  }
}

// A restricted area over the middle of the map as it opens, larger than the shelf.
export function restrictedArea(): AirspaceFeature {
  return {
    type: 'Feature',
    id: 'example-restricted-area',
    geometry: { type: 'Polygon', coordinates: [squareAroundTheMiddle(0.3)] },
    properties: {
      name: 'R-0001 Example Range',
      airspaceType: 'restricted area',
      floor: { value: 500, unit: 'ft', reference: 'AGL' },
      ceiling: { value: 12000, unit: 'ft', reference: 'MSL' },
    },
  }
}

function squareAroundTheMiddle(halfWidthDegrees: number): [number, number][] {
  const [longitude, latitude] = initialView.center
  const [west, east] = [longitude - halfWidthDegrees, longitude + halfWidthDegrees]
  const [south, north] = [latitude - halfWidthDegrees, latitude + halfWidthDegrees]

  return [[west, south], [east, south], [east, north], [west, north], [west, south]]
}

// An RFC 9457 problem, as air answers when it can't vouch for an answer, naming the
// source it can't vouch for.
export function problem(status: number, title: string, source: string): Answer {
  return { status, body: { title, status, source } }
}
