import { mkdtemp, readdir, readFile, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { build } from 'vite'
import { afterAll, beforeAll, expect, test } from 'vitest'

const root = import.meta.dirname
let site: string

beforeAll(async () => {
  site = await mkdtemp(join(tmpdir(), 'air-ui-'))
  await build({ root, logLevel: 'silent', build: { outDir: site, emptyOutDir: true } })
})

afterAll(() => rm(site, { recursive: true, force: true }))

test('every built page tells search engines not to index it', async () => {
  const noindex = /<head>[\s\S]*<meta name="robots" content="noindex" \/>[\s\S]*<\/head>/

  expect(await builtPagesWithout(noindex)).toEqual([])
})

// First in the body: seen without scrolling, and outside #root, which React overwrites.
test('every built page opens with the sample-data warning', async () => {
  const warningFirst = /<body>\s*<p class="sample-data">Sample data, not for navigation<\/p>/

  expect(await builtPagesWithout(warningFirst)).toEqual([])
})

test('the built site calls air at https://air-api.bwawan.com', async () => {
  const files = await readdir(site, { recursive: true })
  const scripts = files.filter((file) => file.endsWith('.js'))

  const code = await Promise.all(scripts.map((script) => readFile(join(site, script), 'utf8')))

  // Every bwawan.com address, whole, so that a path or a trailing slash fails.
  expect(code.join().match(/https:\/\/[\w.-]*bwawan\.com[^"'`\s)]*/g)).toEqual([
    'https://air-api.bwawan.com',
  ])
})

test('the built site has no robots.txt to keep a crawler from reading the noindex', async () => {
  expect(await readdir(site)).not.toContain('robots.txt')
})

async function builtPagesWithout(required: RegExp): Promise<string[]> {
  const files = await readdir(site, { recursive: true })
  const pages = files.filter((file) => file.endsWith('.html'))
  expect(pages).toContain('index.html')

  const lacking = await Promise.all(
    pages.map(async (page) => (required.test(await uncommented(page)) ? [] : [page])),
  )

  return lacking.flat()
}

async function uncommented(page: string): Promise<string> {
  const html = await readFile(join(site, page), 'utf8')

  return html.replace(/<!--[\s\S]*?-->/g, '')
}
