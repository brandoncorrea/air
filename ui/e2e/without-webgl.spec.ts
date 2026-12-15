import { airspaceAnswer, classBShelf, problem } from './answers.ts'
import { expect, isCovered, test } from './app.ts'

test.use({ launchOptions: { args: ['--disable-webgl'] } })

test('a browser that can’t draw the map says airspace is unknown', async ({ app }) => {
  await app.open(airspaceAnswer(classBShelf()))

  await expect(app.unknown).toHaveText('Airspace unknown The map can’t be drawn in this browser', {
    useInnerText: true,
  })
  expect(await isCovered(app.map, app.unknown)).toBe(true)
})

test('a browser that can’t draw the map still names the source of an unknown answer', async ({
  app,
}) => {
  await app.open(problem(503, 'Source stale', 'FAA NASR'))

  await expect(app.unknown).toHaveText('Airspace unknown Source stale Source: FAA NASR', {
    useInnerText: true,
  })
  expect(await isCovered(app.map, app.unknown)).toBe(true)
})
