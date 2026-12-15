import { airspaceAnswer, classBShelf, problem } from './answers.ts'
import { boxOf, expect, isInSight, test, type App } from './app.ts'

const screens: [string, (app: App) => Promise<void>][] = [
  ['the map', (app) => app.open(airspaceAnswer(classBShelf()))],
  [
    'an airspace’s details',
    async (app) => {
      await app.open(airspaceAnswer(classBShelf()))
      await app.tapMapCenter()
      await expect(app.airspaceDetails).toHaveCount(1)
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
        await expect(notice).toBeInViewport({ ratio: 1 })
        expect(await isInSight(notice)).toBe(true)
        const [above, map] = [await boxOf(notice), await boxOf(app.map)]
        expect(above.y + above.height).toBeLessThanOrEqual(map.y)
      }
    },
  )
}
