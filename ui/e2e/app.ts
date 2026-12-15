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

// Each test gets the app, with nothing sent off this machine, and fails on any error
// the page reports. A load the CSP refuses is one: the page logs it, and MapLibre logs
// one its worker makes.
export const test = base.extend<{ app: App }>({
  app: async ({ page, baseURL }, use) => {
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

    await use(new App(page))

    expect(await Promise.all(errors)).toEqual([])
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
    const map = await this.mapBox()
    await this.page.touchscreen.tap(map.x + map.width / 2, map.y + map.height / 2)
  }

  async tapMapCorner() {
    const map = await this.mapBox()
    await this.page.touchscreen.tap(map.x + 8, map.y + 8)
  }

  async mapCenter(): Promise<Buffer> {
    const map = await this.mapBox()

    return this.pixelsAround(map.x + map.width / 2, map.y + map.height / 2)
  }

  async mapCorner(): Promise<Buffer> {
    const map = await this.mapBox()

    return this.pixelsAround(map.x + 8, map.y + 8)
  }

  // The map's pixels but for its edge, where a device pixel can blend it with what lies
  // over it.
  async mapInside(): Promise<Buffer> {
    const { x, y, width, height } = await this.mapBox()

    return this.page.screenshot({
      clip: { x: x + 1, y: y + 1, width: width - 2, height: height - 2 },
    })
  }

  // Whether the cover lies over the whole area, its corners included, so none of it shows.
  async isCovered(area: Locator, cover: Locator): Promise<boolean> {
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
  async isInSight(element: Locator): Promise<boolean> {
    return this.isCovered(element, element)
  }

  private mapBox() {
    return boxOf(this.map)
  }

  private pixelsAround(x: number, y: number): Promise<Buffer> {
    return this.page.screenshot({ clip: { x: x - 4, y: y - 4, width: 8, height: 8 } })
  }
}

export async function boxOf(element: Locator) {
  const box = await element.boundingBox()
  if (!box) {
    throw new Error('an element the test measures is not on the screen')
  }

  return box
}
