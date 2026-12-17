import { readFile } from 'node:fs/promises'
import { basename, join } from 'node:path'
import { expect, type Locator, type Page } from '@playwright/test'

import type { Answer } from './answers.ts'
import { drawLimit, test as base } from './app.ts'

export { expect }

export const variants = ['a'] as const
export const baseMapFiles = ['land', 'lakes', 'states']
type Letter = (typeof variants)[number]

// The pinned copy of the MapLibre build the page loads from cdnjs.
const mapLibre = join(import.meta.dirname, '..', 'node_modules', 'maplibre-gl-umd')

// Each test gets the bake-off page, with MapLibre served from node_modules in place of
// cdnjs, so that no test reaches the network.
export const test = base.extend<{ preview: Preview }>({
  preview: async ({ page }, use) => {
    const { version } = JSON.parse(await readFile(join(mapLibre, 'package.json'), 'utf8'))
    await page.route(`https://cdnjs.cloudflare.com/ajax/libs/maplibre-gl/${version}/*`, (route) =>
      route.fulfill({
        path: join(mapLibre, 'dist', basename(new URL(route.request().url()).pathname)),
        headers: { 'access-control-allow-origin': '*' },
      }),
    )

    await use(new Preview(page))
  },
})

export class Preview {
  private readonly page: Page
  readonly sampleDataWarning: Locator

  constructor(page: Page) {
    this.page = page
    this.sampleDataWarning = page.getByText('Sample data, not for navigation')
  }

  variant(letter: Letter): Variant {
    return new Variant(this.page, letter)
  }

  // Opens the page at the #name, on the given answer in place of its sample, once every
  // map in sight has drawn.
  async open(hash = '', answer?: Answer) {
    if (answer) {
      await this.page.route('**/airspace.json', (route) =>
        route.fulfill({ status: answer.status, json: answer.body }),
      )
    }
    // Going to a #name on the page already open only scrolls it, so leave it first.
    await this.page.goto('about:blank')
    await this.page.goto(`./${hash}`)
    await this.untilDrawn()
  }

  async openWithoutMapLibre() {
    await this.page.route('https://cdnjs.cloudflare.com/**/maplibre-gl.js', (route) =>
      route.abort(),
    )
    await this.open()
  }

  // Serves each of the base map's files with no outline in it.
  async emptyBaseMap() {
    for (const outlines of baseMapFiles) {
      await this.emptyBaseMapFile(outlines)
    }
  }

  // Serves the named file of the base map's outlines with no outline in it.
  async emptyBaseMapFile(outlines: string) {
    await this.page.route(`**/${outlines}.json`, (route) =>
      route.fulfill({ json: { type: 'FeatureCollection', features: [] } }),
    )
  }

  async variantsShown(): Promise<Letter[]> {
    const shown = await Promise.all(
      variants.map((letter) => this.variant(letter).section.isVisible()),
    )

    return variants.filter((_, index) => shown[index])
  }

  private async untilDrawn() {
    const maps = this.page.getByRole('region', { name: /^Map of / })
    // The page makes its maps only once it has fetched the sample answer.
    await expect(maps.first()).toBeVisible({ timeout: drawLimit })
    for (const map of await maps.all()) {
      await expect(map).toHaveAttribute('aria-busy', 'false', { timeout: drawLimit })
    }
  }
}

export class Variant {
  readonly section: Locator
  readonly link: Locator
  readonly sampleMap: Locator
  readonly unvouchedMap: Locator
  // What covers the map of the answer air can't vouch for.
  readonly unknown: Locator

  constructor(page: Page, letter: Letter) {
    this.section = page.locator(`#variant-${letter}`)
    this.link = page.getByRole('link', { name: letter.toUpperCase(), exact: true })
    this.sampleMap = this.section.getByRole('region', { name: 'Map of the sample answer' })
    this.unvouchedMap = this.section.getByRole('region', {
      name: 'Map of an answer air can’t vouch for',
    })
    this.unknown = this.unvouchedMap.getByRole('alert')
  }
}
