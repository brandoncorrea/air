import { boxOf, isCovered } from './app.ts'
import { expect, test, variants } from './preview.ts'

test.use({ baseURL: process.env.PREVIEW_URL })

test('on a wide screen, every variant shows, side by side and as wide as the others', async ({ preview }) => {
  await preview.open()

  expect(await preview.variantsShown()).toEqual(variants)
  const [first, ...rest] = await Promise.all(
    variants.map((letter) => boxOf(preview.variant(letter).section)),
  )
  let left = first!
  for (const right of rest) {
    expect(right.y).toBe(left.y)
    expect(right.x).toBeGreaterThanOrEqual(left.x + left.width)
    // Maps of different sizes are no fair comparison.
    expect(right.width).toBeCloseTo(first!.width, 0)
    left = right
  }
})

// A blank strip of a map would read as clear of airspace.
test('on a wide screen, each variant draws the sample answer across the whole of its map', async ({
  preview,
}) => {
  await preview.open()

  for (const letter of variants) {
    const { sampleMap } = preview.variant(letter)
    expect(await isCovered(sampleMap, sampleMap.locator('canvas'))).toBe(true)
  }
})
