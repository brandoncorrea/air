import {
  test as base,
  expect,
  type ConsoleMessage,
  type Locator,
  type Page,
} from '@playwright/test'

import type { Answer } from './answers.ts'

export { expect }

const answerURL = '/fixtures/airspace.json'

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
    // Software WebGL takes seconds to draw the first frame, more on a busy machine.
    await expect(this.map).toHaveAttribute('aria-busy', 'false', { timeout: 20_000 })
  }

  // Serves the named file of the base map's outlines, which Vite names for its
  // content, with no outline in it.
  async emptyBaseMapFile(name: string) {
    await this.page.route(`/assets/${name}-*.json`, (route) =>
      route.fulfill({ json: { type: 'FeatureCollection', features: [] } }),
    )
  }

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

export async function boxOf(element: Locator) {
  const box = await element.boundingBox()
  if (!box) {
    throw new Error('an element the test measures is not on the screen')
  }

  return box
}
