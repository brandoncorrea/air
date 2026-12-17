import type { Locator } from '@playwright/test'

import { airspaceAnswer, classBShelf, problem } from './answers.ts'
import { boxOf, drawLimit, expect, isInSight, test, type App } from './app.ts'

const screens: [string, (app: App) => Promise<void>][] = [
  ['the map', (app) => app.open(airspaceAnswer(classBShelf()))],
  [
    'an airspace’s details',
    async (app) => {
      await app.open(airspaceAnswer(classBShelf()))
      await app.tapMapCenter()
      await expect(app.airspaceDetails).toHaveCount(1, { timeout: drawLimit })
    },
  ],
  ['airspace unknown', (app) => app.open(problem(503, 'Source stale', 'FAA NASR'))],
]

// docs/standards/ui.md: a screen renders below both, and never covers either.
for (const [screen, open] of screens) {
  test(
    `on ${screen}, the sample-data warning and air-api's status stay in sight above the map`,
    async ({ app, page }) => {
      await open(app)

      await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight))

      for (const notice of [app.sampleDataWarning, app.apiStatus]) {
        // Playwright answers at the page's next frame.
        await expect(notice).toBeInViewport({ ratio: 1, timeout: drawLimit })
        expect(await isInSight(notice)).toBe(true)
        const [above, map] = [await boxOf(notice), await boxOf(app.map)]
        expect(above.y + above.height).toBeLessThanOrEqual(map.y)
      }
    },
  )
}

test('the hint to tap airspace sits under the app’s name, lined up with it, in smaller type', async ({
  app,
  page,
}) => {
  await app.open(airspaceAnswer(classBShelf()))
  const name = page.getByRole('heading', { name: 'Air', exact: true })
  const hint = page.getByText('Tap airspace for its floor and ceiling.')

  const [nameBox, hintBox] = [await boxOf(name), await boxOf(hint)]
  expect(hintBox.y).toBeCloseTo(nameBox.y + nameBox.height, 0)
  const [nameType, hintType] = [await typeOf(name), await typeOf(hint)]
  expect(hintType.size).toBeLessThan(nameType.size)
  expect(hintType.inset).toEqual(nameType.inset)
})

// Its type's size, and how far its text sits from its box's left and bottom edges.
function typeOf(element: Locator) {
  return element.evaluate((text) => {
    const { fontSize, paddingLeft, paddingBottom } = getComputedStyle(text)
    return { size: parseFloat(fontSize), inset: [paddingLeft, paddingBottom] }
  })
}
