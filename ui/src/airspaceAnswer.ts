// Air's answer to a search for airspace. Its shape is provisional until air-ja0.1 rules
// on the API contract.

type Position = [longitude: number, latitude: number]
type LinearRing = Position[]

export type AirspaceGeometry =
  | { type: 'Polygon'; coordinates: LinearRing[] }
  | { type: 'MultiPolygon'; coordinates: LinearRing[][] }

export interface VerticalLimit {
  value: number
  unit: string
  reference: string
}

export interface AirspaceFeature {
  type: 'Feature'
  id?: string | number
  geometry: AirspaceGeometry
  properties: {
    name: string
    class?: string
    airspaceType?: string
    floor: VerticalLimit
    ceiling: VerticalLimit
  }
}

export type AirspaceAnswer =
  | { kind: 'airspace'; features: AirspaceFeature[] }
  | { kind: 'unknown'; reason: string; source?: string; features?: undefined }

const couldNotBeRead: AirspaceAnswer = { kind: 'unknown', reason: 'air’s answer could not be read' }

// A request that fails is unknown, like an answer air can't vouch for.
export async function askForAirspace(url: string): Promise<AirspaceAnswer> {
  let response: Response
  try {
    response = await fetch(url)
  } catch {
    return { kind: 'unknown', reason: 'air could not be reached' }
  }

  return readAirspaceAnswer(response)
}

// Takes air's answer only if the map can draw and describe every airspace in it: one
// left out would read as clear.
export async function readAirspaceAnswer(response: Response): Promise<AirspaceAnswer> {
  const body: unknown = await response.json().catch(() => undefined)
  if (!response.ok) {
    return unknownFrom(body)
  }
  if (!isAirspaceCollection(body)) {
    return couldNotBeRead
  }

  return { kind: 'airspace', features: body.features }
}

// What an RFC 9457 problem tells a person: its title, and the source air names in it.
function unknownFrom(problem: unknown): AirspaceAnswer {
  const { title, source } = isObject(problem) ? problem : {}

  return {
    kind: 'unknown',
    reason: typeof title === 'string' ? title : 'air could not vouch for this answer',
    source: typeof source === 'string' ? source : undefined,
  }
}

function isAirspaceCollection(body: unknown): body is { features: AirspaceFeature[] } {
  return (
    isObject(body) &&
    namesNoCRS(body) &&
    body.type === 'FeatureCollection' &&
    Array.isArray(body.features) &&
    body.features.every(isAirspaceFeature)
  )
}

function isAirspaceFeature(value: unknown): value is AirspaceFeature {
  return (
    isObject(value) &&
    namesNoCRS(value) &&
    value.type === 'Feature' &&
    isAirspaceGeometry(value.geometry) &&
    isAirspaceProperties(value.properties)
  )
}

function isAirspaceGeometry(geometry: unknown): geometry is AirspaceGeometry {
  if (!isObject(geometry) || !namesNoCRS(geometry)) {
    return false
  }
  if (geometry.type === 'Polygon') {
    return isPolygon(geometry.coordinates)
  }

  return geometry.type === 'MultiPolygon' && isListOf(geometry.coordinates, isPolygon)
}

function isPolygon(rings: unknown): rings is LinearRing[] {
  return isListOf(rings, isLinearRing)
}

// RFC 7946 §3.1.6: four or more positions, the last the same as the first.
function isLinearRing(positions: unknown): positions is LinearRing {
  return (
    Array.isArray(positions) &&
    positions.length >= 4 &&
    positions.every(isPosition) &&
    isClosed(positions) &&
    hasNoAmbiguousEdge(positions)
  )
}

function isClosed(ring: Position[]): boolean {
  const [firstLongitude, firstLatitude] = ring[0]!
  const [lastLongitude, lastLatitude] = ring.at(-1)!

  return firstLongitude === lastLongitude && firstLatitude === lastLatitude
}

// docs/standards/airspace-data.md: an edge spanning 180° of longitude or more could run
// either way round the world, and the map would draw it the other way.
function hasNoAmbiguousEdge(ring: LinearRing): boolean {
  return ring.slice(1).every((position, index) => Math.abs(position[0] - ring[index]![0]) < 180)
}

// RFC 7946 §3.1.1: longitude and latitude, in degrees. A third coordinate has no place in
// an airspace's geometry, whose vertical limits say how high it reaches.
function isPosition(value: unknown): value is Position {
  return (
    Array.isArray(value) && value.length === 2 && isWithin(value[0], 180) && isWithin(value[1], 90)
  )
}

function isWithin(degrees: unknown, maxDegrees: number): boolean {
  return typeof degrees === 'number' && Math.abs(degrees) <= maxDegrees
}

function isAirspaceProperties(value: unknown): value is AirspaceFeature['properties'] {
  if (!isObject(value)) {
    return false
  }
  const kinds = [value.class, value.airspaceType].filter((kind) => kind !== undefined)

  return (
    isText(value.name) &&
    kinds.length > 0 &&
    kinds.every(isText) &&
    isVerticalLimit(value.floor) &&
    isVerticalLimit(value.ceiling)
  )
}

function isVerticalLimit(value: unknown): value is VerticalLimit {
  return (
    isObject(value) &&
    typeof value.value === 'number' &&
    isText(value.unit) &&
    isText(value.reference)
  )
}

// A list with at least one item, every one of them T.
function isListOf<T>(value: unknown, isItem: (item: unknown) => item is T): value is T[] {
  return Array.isArray(value) && value.length > 0 && value.every(isItem)
}

// docs/standards/airspace-data.md: RFC 7946 removed `crs`, and a sender that names one may
// hold its positions in another order or unit.
function namesNoCRS(value: Record<string, unknown>): boolean {
  return !('crs' in value)
}

function isText(value: unknown): value is string {
  return typeof value === 'string' && value !== ''
}

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}
