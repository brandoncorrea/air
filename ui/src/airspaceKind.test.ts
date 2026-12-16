import { expect, test } from 'vitest'

import type { AirspaceFeature } from './airspaceAnswer.ts'
import { airspaceKind, type AirspaceKind } from './airspaceKind.ts'

type Kinds = Pick<AirspaceFeature['properties'], 'class' | 'airspaceType'>

const kinds: [string, Kinds, AirspaceKind][] = [
  ['a prohibited area is a restriction', { airspaceType: 'prohibited area' }, 'restriction'],
  ['a restricted area is a restriction', { airspaceType: 'restricted area' }, 'restriction'],
  ['a TFR is a restriction', { airspaceType: 'TFR' }, 'restriction'],
  [
    'an airspace type matches whatever its case',
    { airspaceType: 'Restricted Area' },
    'restriction',
  ],
  ['a TFR with a class is a restriction still', { class: 'D', airspaceType: 'TFR' }, 'restriction'],
  ['a Class B is class B', { class: 'B' }, 'class B'],
  ['a Class C is class C', { class: 'C' }, 'class C'],
  ['a Class D is class D', { class: 'D' }, 'class D'],
  ['a Class E is class E', { class: 'E' }, 'class E'],
  ['a MOA is special use', { airspaceType: 'MOA' }, 'special use'],
  ['an alert area is special use', { airspaceType: 'alert area' }, 'special use'],
  ['a warning area is special use', { airspaceType: 'warning area' }, 'special use'],
  ['a MOA with a class is of its class', { class: 'E', airspaceType: 'MOA' }, 'class E'],
  ['a Class A is another kind', { class: 'A' }, 'other'],
  ['a Class G is another kind', { class: 'G' }, 'other'],
  [
    'an airspace type no kind names is another kind',
    { airspaceType: 'parachute jump area' },
    'other',
  ],
  ['an airspace with neither class nor type is another kind', {}, 'other'],
  [
    'an airspace type named like an object’s member is another kind',
    { airspaceType: 'constructor' },
    'other',
  ],
  ['a class named like an object’s member is another kind', { class: 'toString' }, 'other'],
]

test.each(kinds)('%s', (_, properties, kind) => {
  expect(airspaceKind(properties)).toBe(kind)
})
