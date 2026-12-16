import type { AirspaceFeature } from './airspaceAnswer.ts'

// The kinds the map colours airspace by, as drone maps do (DECISIONS.md, R23).
export type AirspaceKind =
  | 'restriction'
  | 'class B'
  | 'class C'
  | 'class D'
  | 'class E'
  | 'special use'
  | 'other'

// By airspace type in lower case, as air's contract doesn't yet say how it writes them
// (air-ja0.1). Maps, not objects: a type named like an object's own member finds nothing.
const kindsOfType = new Map<string | undefined, AirspaceKind>([
  ['prohibited area', 'restriction'],
  ['restricted area', 'restriction'],
  ['tfr', 'restriction'],
  ['moa', 'special use'],
  ['alert area', 'special use'],
  ['warning area', 'special use'],
])

const kindsOfClass = new Map<string | undefined, AirspaceKind>([
  ['B', 'class B'],
  ['C', 'class C'],
  ['D', 'class D'],
  ['E', 'class E'],
])

// A restriction first, whatever its class, then its class, then special use. Any other
// airspace is of the kind 'other', which is drawn too: no airspace is left off the map.
export function airspaceKind({
  class: airspaceClass,
  airspaceType,
}: Pick<AirspaceFeature['properties'], 'class' | 'airspaceType'>): AirspaceKind {
  const kindOfType = kindsOfType.get(airspaceType?.toLowerCase())
  if (kindOfType === 'restriction') {
    return kindOfType
  }

  return kindsOfClass.get(airspaceClass) ?? kindOfType ?? 'other'
}
