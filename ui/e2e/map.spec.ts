import { airspaceAnswer, classBShelf, problem, restrictedArea } from './answers.ts'
import {
  colourAt,
  drawLimit,
  expect,
  isCovered,
  pixelsAtCenter,
  pixelsAtCorner,
  pixelsInside,
  pixelsOf,
  test,
  type App,
} from './app.ts'

test('the map draws an airspace where it lies, and nothing elsewhere', async ({ app }) => {
  await app.open(airspaceAnswer())
  const withoutAirspace = {
    center: await pixelsAtCenter(app.map),
    corner: await pixelsAtCorner(app.map),
  }

  await app.open(airspaceAnswer(classBShelf()))

  expect(await pixelsAtCenter(app.map)).not.toEqual(withoutAirspace.center)
  expect(await pixelsAtCorner(app.map)).toEqual(withoutAirspace.corner)
})

// Variant D, as the owner approved it (air-ylh.4), at places on the sample the app ships with.
const land = rgb('#fafaf7')
const classC = rgb('#7e22ce')
const sampleColours: { where: string; at: [number, number]; colour: number[] }[] = [
  { where: 'land', at: [-80.95, 41.8], colour: land },
  { where: 'Lake Erie', at: [-80.6, 42.3], colour: rgb('#cfe0ef') },
  { where: 'the stadium TFR', at: [-80.35, 41.75], colour: blend(rgb('#d62828'), 0.3, land) },
  { where: 'the restricted area', at: [-80.3, 42.05], colour: blend(rgb('#d62828'), 0.3, land) },
  { where: 'the Class C, round its surface', at: [-80.6, 41.68], colour: blend(classC, 0.2, land) },
  {
    where: 'the Class C surface area, over the Class C',
    at: [-80.6, 41.8],
    colour: blend(classC, 0.2, blend(classC, 0.2, land)),
  },
  { where: 'the Class D', at: [-80.15, 41.55], colour: blend(rgb('#3b82f6'), 0.2, land) },
  { where: 'the MOA', at: [-80.9, 41.55], colour: blend(rgb('#d4a106'), 0.2, land) },
]

test('the sample the app ships with is drawn in D’s colours', async ({ app }) => {
  await app.open()

  for (const { where, at, colour } of sampleColours) {
    const drawn = await colourAt(app.map, at)

    // A shade apart, as the map rounds a blended colour.
    const apart = Math.max(...drawn.map((value, index) => Math.abs(value - colour[index]!)))
    const message = `${where}: drew ${drawn.join(', ')}, not ${colour.map(Math.round).join(', ')}`
    expect.soft(apart, message).toBeLessThanOrEqual(2)
  }
})

// A fill of the colour at the opacity, over the colour under it.
function blend(colour: number[], opacity: number, under: number[]): number[] {
  return colour.map((value, index) => opacity * value + (1 - opacity) * under[index]!)
}

function rgb(colour: string): number[] {
  return [1, 3, 5].map((at) => parseInt(colour.slice(at, at + 2), 16))
}

const baseMapFiles = ['land', 'lakes', 'states']

for (const outlines of baseMapFiles) {
  test(`the base map draws the ${outlines} in its own file`, async ({ app }) => {
    await app.open(airspaceAnswer())
    const withEveryOutline = await pixelsOf(app.map)

    await app.emptyBaseMapFile(outlines)
    await app.open(airspaceAnswer())

    expect(await pixelsOf(app.map)).not.toEqual(withEveryOutline)
  })
}

const answersAirCannotVouchFor = [
  { what: 'a stale source', status: 503, title: 'Source stale' },
  { what: 'a search outside a source’s coverage', status: 400, title: 'Outside coverage' },
]

for (const { what, status, title } of answersAirCannotVouchFor) {
  test(`air's answer of ${what} covers the map with airspace unknown, naming the source`, async ({
    app,
  }) => {
    const answer = problem(status, title, 'FAA NASR')

    await app.open(answer)

    await expect(app.unknown).toHaveText(`Airspace unknown ${title} Source: FAA NASR`, {
      useInnerText: true,
    })
    expect(await isCovered(app.map, app.unknown)).toBe(true)
    expect(await showsNoBaseMap(app, () => app.open(answer))).toBe(true)
  })
}

test('air out of reach covers the map with airspace unknown', async ({ app }) => {
  await app.openWithAirOutOfReach()

  await expect(app.unknown).toHaveText('Airspace unknown air could not be reached', {
    useInnerText: true,
  })
  expect(await isCovered(app.map, app.unknown)).toBe(true)
  expect(await showsNoBaseMap(app, () => app.openWithAirOutOfReach())).toBe(true)
})

// Whether nothing of the base map shows through what lies over it: the map looks the same
// opened again with every outline gone. isCovered can't tell, as a cover one can see
// through still lies over the map.
async function showsNoBaseMap(app: App, open: () => Promise<void>): Promise<boolean> {
  const shown = await pixelsInside(app.map)
  await Promise.all(baseMapFiles.map((outlines) => app.emptyBaseMapFile(outlines)))

  await open()

  return (await pixelsInside(app.map)).equals(shown)
}

test('tapping an airspace shows its name, class, and floor to ceiling', async ({
  app,
}) => {
  await app.open(airspaceAnswer(classBShelf()))

  await app.tapMapCenter()

  await expect(app.airspaceDetails).toHaveText(
    ['Example Class B shelf Class B 4,000 ft MSL to 10,000 ft MSL'],
    { useInnerText: true, timeout: drawLimit },
  )
})

test('tapping an airspace with no class shows its airspace type', async ({ app }) => {
  await app.open(airspaceAnswer(restrictedArea()))

  await app.tapMapCenter()

  await expect(app.airspaceDetails).toHaveText(
    ['R-0001 Example Range restricted area 500 ft AGL to 12,000 ft MSL'],
    { useInnerText: true, timeout: drawLimit },
  )
})

test('tapping where airspaces overlap shows each of them, in the answer’s order', async ({
  app,
}) => {
  await app.open(airspaceAnswer(restrictedArea(), classBShelf()))

  await app.tapMapCenter()

  await expect(app.airspaceDetails.getByRole('heading')).toHaveText(
    ['R-0001 Example Range', 'Example Class B shelf'],
    { timeout: drawLimit },
  )
})

test('tapping where there is no airspace puts the details away', async ({ app }) => {
  await app.open(airspaceAnswer(classBShelf()))
  await app.tapMapCenter()

  await app.tapMapCorner()

  await expect(app.detailsPanel).toHaveCount(0, { timeout: drawLimit })
})

test('closing the details puts them away', async ({ app, page }) => {
  await app.open(airspaceAnswer(classBShelf()))
  await app.tapMapCenter()

  await page.getByRole('button', { name: 'Close' }).tap()

  await expect(app.detailsPanel).toHaveCount(0)
})
