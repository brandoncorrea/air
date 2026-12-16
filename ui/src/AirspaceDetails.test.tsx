// @vitest-environment jsdom
import { act } from 'react'
import { createRoot } from 'react-dom/client'
import { expect, onTestFinished, test, vi } from 'vitest'

import { AirspaceDetails } from './AirspaceDetails.tsx'
import type { AirspaceFeature, VerticalLimit } from './airspaceAnswer.ts'

test('each airspace shows its name, its class or type, and its floor to its ceiling', async () => {
  const shown = await show(classCSurfaceArea(), stadiumTFR())

  expect(shown).toEqual([
    ['Example Class C surface area', 'Class C', 'Surface to 5,800 ft MSL'],
    ['Example stadium TFR', 'TFR', 'Surface to 3,000 ft AGL'],
  ])
})

test('an airspace with a class and a type shows both', async () => {
  const moa = stadiumTFR()
  moa.properties = { ...moa.properties, name: 'Example MOA', class: 'E', airspaceType: 'MOA' }

  expect(await show(moa)).toEqual([[expect.any(String), 'Class E, MOA', expect.any(String)]])
})

// In D colour means an airspace's kind (air-ylh.4), so the panel's line takes no kind's.
test('the details are set off from the map by a line in their text colour', async () => {
  const details = await render(stadiumTFR())

  const { borderTopStyle, borderTopWidth, borderTopColor, color } = getComputedStyle(details)
  expect([borderTopStyle, borderTopWidth, borderTopColor]).toEqual(['solid', '2px', color])
})

// Converted to nothing and rounded never (docs/standards/ui.md).
const floors: [string, VerticalLimit, string][] = [
  ['a whole number with its thousands separated', limit(3700, 'MSL'), '3,700 ft MSL'],
  ['zero at the surface as the surface', limit(0, 'SFC'), 'Surface'],
  ['zero above ground level as the surface', limit(0, 'AGL'), 'Surface'],
  ['another height above ground level as it is', limit(500, 'AGL'), '500 ft AGL'],
  ['sea level as it is, for it isn’t the surface', limit(0, 'MSL'), '0 ft MSL'],
  ['a number it would round as it is', limit(3700.125, 'MSL'), '3700.125 ft MSL'],
]

test.each(floors)('a floor reads %s', async (_, floor, reads) => {
  const tfr = stadiumTFR()
  tfr.properties.floor = floor

  expect(await show(tfr)).toEqual([
    [expect.any(String), expect.any(String), `${reads} to 3,000 ft AGL`],
  ])
})

function limit(value: number, reference: string): VerticalLimit {
  return { value, unit: 'ft', reference }
}

// The lines shown for each airspace, in order.
async function show(...airspace: AirspaceFeature[]): Promise<string[][]> {
  const details = await render(...airspace)

  return [...details.querySelectorAll('li')].map((item) =>
    [...item.children].map((line) => line.textContent),
  )
}

// The details of the airspace, in the document, so their stylesheet applies.
async function render(...airspace: AirspaceFeature[]): Promise<HTMLElement> {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true)
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  await act(async () => root.render(<AirspaceDetails airspace={airspace} onClose={() => {}} />))
  onTestFinished(async () => {
    await act(async () => root.unmount())
    container.remove()
    vi.unstubAllGlobals()
  })

  return container.querySelector('section')!
}

function classCSurfaceArea(): AirspaceFeature {
  return {
    type: 'Feature',
    geometry: { type: 'Polygon', coordinates: [[[0, 0], [1, 0], [1, 1], [0, 0]]] },
    properties: {
      name: 'Example Class C surface area',
      class: 'C',
      floor: { value: 0, unit: 'ft', reference: 'SFC' },
      ceiling: { value: 5800, unit: 'ft', reference: 'MSL' },
    },
  }
}

function stadiumTFR(): AirspaceFeature {
  return {
    type: 'Feature',
    geometry: { type: 'Polygon', coordinates: [[[0, 0], [1, 0], [1, 1], [0, 0]]] },
    properties: {
      name: 'Example stadium TFR',
      airspaceType: 'TFR',
      floor: { value: 0, unit: 'ft', reference: 'SFC' },
      ceiling: { value: 3000, unit: 'ft', reference: 'AGL' },
    },
  }
}
