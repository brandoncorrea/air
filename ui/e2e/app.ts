import { inflateSync } from 'node:zlib'
import {
  test as base,
  expect,
  type ConsoleMessage,
  type Locator,
  type Page,
} from '@playwright/test'

import { initialView } from '../src/initialView.ts'
import type { Answer } from './answers.ts'

export { expect }

const answerURL = '/fixtures/airspace.json'

// How long a wait may take on what a page draws: a map made and drawn, a map redrawn after a tap,
// or the page's next frame. Software WebGL draws in seconds, but took up to 49 s beside 16 busy
// loops and other projects' browser suites, and twice ran past a minute with those at their
// heaviest (decisions/air-js5.md, D2, D4 to D6).
export const drawLimit = 60_000

export const test = base.extend<{ pageGuard: void; app: App }>({
  // Every test's page sends nothing off this machine, and the test fails on any error the
  // page reports. A load the CSP refuses is one: the page logs it, and MapLibre logs one
  // its worker makes.
  pageGuard: [
    async ({ page, baseURL }, use) => {
      const ui = new URL(baseURL!).origin
      await page.context().route((url) => url.origin !== ui, (route) => route.abort())
      const errors: Promise<string>[] = []
      page.on('pageerror', (error) => errors.push(Promise.resolve(error.message)))
      page.on('console', (message) => {
        // The browser's line for each answer that isn't a success, which tests serve and
        // air-api's calls get here. What the page makes of one, it shows or logs itself.
        const isUnsuccessfulLoad = message.text().startsWith('Failed to load resource')
        if (message.type() === 'error' && !isUnsuccessfulLoad) {
          errors.push(describe(message))
        }
      })

      await use()

      expect(await Promise.all(errors)).toEqual([])
    },
    { auto: true },
  ],
  app: async ({ page }, use) => {
    await use(new App(page))
  },
})

// What was logged, with an error's message rather than its class's minified name.
async function describe(message: ConsoleMessage): Promise<string> {
  const [logged] = message.args()
  if (!logged) {
    return message.text()
  }

  return logged.evaluate((value) => (value instanceof Error ? value.message : String(value)))
}

export class App {
  private readonly page: Page
  readonly map: Locator
  readonly unknown: Locator
  readonly sampleDataWarning: Locator
  readonly apiStatus: Locator
  readonly detailsPanel: Locator
  // One item per airspace whose details show.
  readonly airspaceDetails: Locator

  constructor(page: Page) {
    this.page = page
    this.map = page.getByRole('region', { name: 'Airspace map' })
    this.unknown = page.getByRole('alert')
    this.sampleDataWarning = page.getByText('Sample data, not for navigation')
    this.apiStatus = page.getByRole('status')
    this.detailsPanel = page.getByRole('region', { name: 'Airspace details' })
    this.airspaceDetails = this.detailsPanel.getByRole('listitem')
  }

  // Opens the app on the given answer, or on the fixture it ships with, once the map
  // has drawn it.
  async open(answer?: Answer) {
    if (answer) {
      await this.page.route(answerURL, (route) =>
        route.fulfill({ status: answer.status, json: answer.body }),
      )
    }
    await this.load()
  }

  async openWithAirOutOfReach() {
    await this.page.route(answerURL, (route) => route.abort())
    await this.load()
  }

  private async load() {
    await this.page.goto('/')
    await expect(this.map).toHaveAttribute('aria-busy', 'false', { timeout: drawLimit })
  }

  // Serves the named file of the base map's outlines, which Vite names for its
  // content, with no outline in it.
  async emptyBaseMapFile(name: string) {
    await this.page.route(`/assets/${name}-*.json`, (route) =>
      route.fulfill({ json: { type: 'FeatureCollection', features: [] } }),
    )
  }

  // MapLibre redraws the map on each tap, so a wait for what a tap shows takes drawLimit.
  async tapMapCenter() {
    const map = await boxOf(this.map)
    await this.page.touchscreen.tap(map.x + map.width / 2, map.y + map.height / 2)
  }

  async tapMapCorner() {
    const map = await boxOf(this.map)
    await this.page.touchscreen.tap(map.x + 8, map.y + 8)
  }
}

export async function pixelsAtCenter(element: Locator): Promise<Buffer> {
  const { x, y, width, height } = await boxOf(element)

  return pixelsAround('pixels at the center', element.page(), x + width / 2, y + height / 2)
}

export async function pixelsAtCorner(element: Locator): Promise<Buffer> {
  const { x, y } = await boxOf(element)

  return pixelsAround('pixels at the corner', element.page(), x + 8, y + 8)
}

// Its pixels but for its edge, where a device pixel can blend it with what lies over it.
export async function pixelsInside(element: Locator): Promise<Buffer> {
  const { x, y, width, height } = await boxOf(element)

  return attached(
    'pixels inside',
    element.page().screenshot({ clip: { x: x + 1, y: y + 1, width: width - 2, height: height - 2 } }),
  )
}

function pixelsAround(name: string, page: Page, x: number, y: number): Promise<Buffer> {
  return attached(name, page.screenshot({ clip: { x: x - 4, y: y - 4, width: 8, height: 8 } }))
}

// The whole of it, as a picture.
export async function pixelsOf(element: Locator): Promise<Buffer> {
  return attached('pixels of the element', element.screenshot())
}

// The colour drawn at a position on the map as it opens, as [red, green, blue].
export async function colourAt(map: Locator, position: [number, number]): Promise<number[]> {
  const { x, y } = pointOf(await boxOf(map), position)
  const pixel = map.page().screenshot({ clip: { x, y, width: 1, height: 1 } })

  return firstPixelOf(await attached(`pixel at ${position.join(', ')}`, pixel))
}

// Web Mercator, as MapLibre projects a position: the world 512 px wide at zoom 0, and the
// map's view centred in its box.
function pointOf(box: Box, position: [number, number]): { x: number; y: number } {
  const worldWidth = 512 * 2 ** initialView.zoom
  const across = (longitude: number) => ((longitude + 180) / 360) * worldWidth
  const down = (latitude: number) => {
    const mercator = Math.log(Math.tan(Math.PI / 4 + (latitude * Math.PI) / 360))
    return ((1 - mercator / Math.PI) / 2) * worldWidth
  }
  const [longitude, latitude] = position
  const [centreLongitude, centreLatitude] = initialView.center

  return {
    x: box.x + box.width / 2 + across(longitude) - across(centreLongitude),
    y: box.y + box.height / 2 + down(latitude) - down(centreLatitude),
  }
}

// A PNG's first pixel. Every PNG filter predicts zero for the first pixel of the first row,
// so the bytes after that row's filter type are the pixel's own.
function firstPixelOf(png: Buffer): number[] {
  const data: Buffer[] = []
  let header: Buffer | undefined
  for (let at = 8; at < png.length; at += 12 + png.readUInt32BE(at)) {
    const chunk = png.subarray(at + 8, at + 8 + png.readUInt32BE(at))
    const type = png.toString('ascii', at + 4, at + 8)
    if (type === 'IHDR') header = chunk
    if (type === 'IDAT') data.push(chunk)
  }
  const [bitDepth, colourType] = [header?.[8], header?.[9]]
  if (bitDepth !== 8 || (colourType !== 2 && colourType !== 6)) {
    throw new Error('a screenshot that isn’t 8-bit RGB or RGBA')
  }

  return [...inflateSync(Buffer.concat(data)).subarray(1, 4)]
}

// Attached so that a failed test keeps what its pixel checks compared: a failed toEqual
// prints only compressed bytes, and failure-report.ts prints what a test attached.
async function attached(name: string, taking: Promise<Buffer>): Promise<Buffer> {
  const picture = await taking
  await base.info().attach(name, { body: picture, contentType: 'image/png' })

  return picture
}

// Whether the cover lies over the whole area, its corners included, so none of it shows.
export async function isCovered(area: Locator, cover: Locator): Promise<boolean> {
  const { x, y, width, height } = await boxOf(area)
  const [left, top, right, bottom] = [x + 1, y + 1, x + width - 1, y + height - 1]
  const points = [
    [left, top],
    [right, top],
    [x + width / 2, y + height / 2],
    [left, bottom],
    [right, bottom],
  ] as const

  return cover.evaluate(
    (element, around) =>
      around.every(([atX, atY]) => element.contains(document.elementFromPoint(atX, atY))),
    points,
  )
}

// Whether nothing lies over any part of it.
export function isInSight(element: Locator): Promise<boolean> {
  return isCovered(element, element)
}

interface Box {
  x: number
  y: number
  width: number
  height: number
}

export async function boxOf(element: Locator): Promise<Box> {
  const box = await element.boundingBox()
  if (!box) {
    throw new Error('an element the test measures is not on the screen')
  }

  return box
}
