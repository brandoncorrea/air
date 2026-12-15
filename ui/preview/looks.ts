import type { ExpressionSpecification } from 'maplibre-gl'

import { appLook, type MapLook } from '../src/mapStyle.ts'

// Airspace with a class in one colour, and any other, like a restricted area, in another.
function byKind(withClass: string, other: string): ExpressionSpecification {
  return ['case', ['has', 'class'], withClass, other]
}

// Each variant's look, by its #name. The unknown cover's look is in preview.css.
export const looks: Record<string, MapLook> = {
  'variant-a': appLook,
  'variant-b': {
    water: '#cfe0ef',
    land: '#fafaf7',
    stateLines: '#9a9486',
    airspace: byKind('#1f4fbf', '#b0127a'),
    airspaceFillOpacity: 0.15,
    airspaceLineWidth: 2.5,
  },
  'variant-c': {
    water: '#0d1b2a',
    land: '#1f2933',
    stateLines: '#52606d',
    airspace: byKind('#4dabf7', '#ff922b'),
    airspaceFillOpacity: 0.25,
    airspaceLineWidth: 2,
  },
}
