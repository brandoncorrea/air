import { airspaceAnswer, classBShelf, problem, restrictedArea } from './answers.ts'
import {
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

test('tapping an airspace shows its name, class, floor and ceiling, as air gives them', async ({
  app,
}) => {
  await app.open(airspaceAnswer(classBShelf()))

  await app.tapMapCenter()

  await expect(app.airspaceDetails).toHaveText(
    ['Example Class B shelf Class B Floor 4000 ft MSL Ceiling 10000 ft MSL'],
    { useInnerText: true },
  )
})

test('tapping an airspace with no class shows its airspace type', async ({ app }) => {
  await app.open(airspaceAnswer(restrictedArea()))

  await app.tapMapCenter()

  await expect(app.airspaceDetails).toHaveText(
    ['R-0001 Example Range restricted area Floor 500 ft AGL Ceiling 12000 ft MSL'],
    { useInnerText: true },
  )
})

test('tapping where airspaces overlap shows each of them, in the answer’s order', async ({
  app,
}) => {
  await app.open(airspaceAnswer(restrictedArea(), classBShelf()))

  await app.tapMapCenter()

  await expect(app.airspaceDetails.getByRole('heading')).toHaveText([
    'R-0001 Example Range',
    'Example Class B shelf',
  ])
})

test('tapping where there is no airspace puts the details away', async ({ app }) => {
  await app.open(airspaceAnswer(classBShelf()))
  await app.tapMapCenter()

  await app.tapMapCorner()

  await expect(app.detailsPanel).toHaveCount(0)
})

test('closing the details puts them away', async ({ app, page }) => {
  await app.open(airspaceAnswer(classBShelf()))
  await app.tapMapCenter()

  await page.getByRole('button', { name: 'Close' }).tap()

  await expect(app.detailsPanel).toHaveCount(0)
})
