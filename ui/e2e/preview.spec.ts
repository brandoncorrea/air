import { airspaceAnswer, classBShelf, restrictedArea } from './answers.ts'
import { boxOf, isCovered, isInSight, pixelsAtCenter, pixelsInside } from './app.ts'
import { baseMapFiles, expect, test, variants } from './preview.ts'

test.use({ baseURL: process.env.PREVIEW_URL })

test('with no #name, the first variant shows alone, and a variant’s link shows it in its place', async ({
  preview,
}) => {
  await preview.open()
  expect(await preview.variantsShown()).toEqual(['a'])

  const { link, sampleMap } = preview.variant('b')
  await link.tap()

  await expect.poll(() => preview.variantsShown()).toEqual(['b'])
  // A blank strip of a map would read as clear of airspace.
  await expect.poll(() => isCovered(sampleMap, sampleMap.locator('canvas'))).toBe(true)
})

test('a variant’s #name opens the page on it alone', async ({ preview }) => {
  await preview.open('#variant-c')

  expect(await preview.variantsShown()).toEqual(['c'])
})

test('a map is busy until it has drawn', async ({ preview, page }) => {
  let release = () => {}
  const held = new Promise<void>((resolve) => {
    release = resolve
  })
  await page.route('**/land.json', async (route) => {
    await held
    await route.fallback()
  })
  const { sampleMap } = preview.variant('a')

  await page.goto('./')
  await expect(sampleMap).toHaveAttribute('aria-busy', 'true')
  release()

  await expect(sampleMap).toHaveAttribute('aria-busy', 'false')
})

for (const outlines of baseMapFiles) {
  test(`the page draws the ${outlines} in its own file`, async ({ preview }) => {
    const { sampleMap } = preview.variant('a')
    await preview.open('', airspaceAnswer())
    const withEveryOutline = await pixelsInside(sampleMap)

    await preview.emptyBaseMapFile(outlines)
    await preview.open('', airspaceAnswer())

    expect(await pixelsInside(sampleMap)).not.toEqual(withEveryOutline)
  })
}

test('each variant draws the sample answer in a look of its own', async ({ preview }) => {
  const drawn = new Set<string>()
  for (const letter of variants) {
    await preview.open(`#variant-${letter}`)
    drawn.add((await pixelsInside(preview.variant(letter).sampleMap)).toString('base64'))
  }

  expect(drawn.size).toBe(variants.length)
})

for (const letter of variants) {
  const name = `#variant-${letter}`

  test(`variant ${letter.toUpperCase()} draws airspace with a class and airspace without one`, async ({
    preview,
  }) => {
    const { sampleMap } = preview.variant(letter)
    await preview.open(name, airspaceAnswer())
    const withoutAirspace = await pixelsAtCenter(sampleMap)

    for (const airspace of [classBShelf(), restrictedArea()]) {
      await preview.open(name, airspaceAnswer(airspace))

      expect(await pixelsAtCenter(sampleMap)).not.toEqual(withoutAirspace)
    }
  })

  test(`variant ${letter.toUpperCase()} covers the whole map air can’t vouch for, naming the source`, async ({
    preview,
  }) => {
    const { unvouchedMap, unknown } = preview.variant(letter)

    await preview.open(name)

    await expect(unknown).toHaveText('Airspace unknown Source stale Source: FAA NASR', {
      useInnerText: true,
    })
    expect(await isCovered(unvouchedMap, unknown)).toBe(true)
    // Nothing of the base map shows through: the map looks the same without it.
    const shown = await pixelsInside(unvouchedMap)
    await preview.emptyBaseMap()
    await preview.open(name)
    expect(await pixelsInside(unvouchedMap)).toEqual(shown)
  })
}

for (const letter of ['b', 'c'] as const) {
  test(`variant ${letter.toUpperCase()} draws airspace with a class in another colour from other airspace`, async ({
    preview,
  }) => {
    const name = `#variant-${letter}`
    const { sampleMap } = preview.variant(letter)
    await preview.open(name, airspaceAnswer(classBShelf()))
    const withClass = await pixelsAtCenter(sampleMap)

    await preview.open(name, airspaceAnswer(restrictedArea()))

    expect(await pixelsAtCenter(sampleMap)).not.toEqual(withClass)
  })
}

test('the sample-data warning shows once, in sight above whichever variant shows', async ({
  preview,
  page,
}) => {
  await preview.open()
  await expect(preview.sampleDataWarning).toHaveCount(1)

  for (const letter of variants) {
    const { link, section } = preview.variant(letter)
    await link.tap()
    await expect(section).toBeVisible()
    await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight))

    await expect(preview.sampleDataWarning).toBeInViewport({ ratio: 1 })
    expect(await isInSight(preview.sampleDataWarning)).toBe(true)
    const [warning, shown] = [await boxOf(preview.sampleDataWarning), await boxOf(section)]
    expect(warning.y + warning.height).toBeLessThanOrEqual(shown.y)
  }
})

test('without MapLibre, every map says airspace is unknown, naming the source it can', async ({
  preview,
}) => {
  const { sampleMap, unvouchedMap } = preview.variant('a')

  await preview.openWithoutMapLibre()

  const cantDraw = sampleMap.getByRole('alert')
  await expect(cantDraw).toHaveText('Airspace unknown The map can’t be drawn in this browser', {
    useInnerText: true,
  })
  expect(await isCovered(sampleMap, cantDraw)).toBe(true)
  await expect(unvouchedMap.getByRole('alert')).toHaveText(
    'Airspace unknown Source stale Source: FAA NASR',
    { useInnerText: true },
  )
})
