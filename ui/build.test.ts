import { createHash } from 'node:crypto'
import { mkdtemp, readdir, readFile, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { build, resolveConfig } from 'vite'
import { afterAll, beforeAll, expect, test, vi } from 'vitest'

import { policyNginxSends } from './csp.ts'

const root = import.meta.dirname
let site: string

// A vite build, which took past vitest's 10 s for a hook on a busy Mac (air-b6v).
beforeAll(async () => {
  site = await mkdtemp(join(tmpdir(), 'air-ui-'))
  // Vitest sets NODE_ENV=test, which Vite would bundle React's development code for.
  vi.stubEnv('NODE_ENV', 'production')
  try {
    await build({ root, logLevel: 'silent', build: { outDir: site, emptyOutDir: true } })
  } finally {
    vi.unstubAllEnvs()
  }
}, 60_000)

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

test('the built site carries React production code, not development code', async () => {
  const files = await readdir(site, { recursive: true })
  const scripts = files.filter((file) => file.endsWith('.js'))

  const code = await Promise.all(scripts.map((script) => readFile(join(site, script), 'utf8')))

  // Only React's development build holds this warning's text.
  expect(code.some((script) => script.includes('Each child in a list should have a unique'))).toBe(
    false,
  )
})

test('the built site has no robots.txt to keep a crawler from reading the noindex', async () => {
  expect(await readdir(site)).not.toContain('robots.txt')
})

test('the CSP nginx sends allows only what the built page loads', async () => {
  const air = (await resolveConfig({ root, mode: 'production' }, 'build')).env.VITE_AIR_API
  const page = await readFile(join(site, 'index.html'), 'utf8')
  const inlineStyles = [...page.matchAll(/<style>([\s\S]*?)<\/style>/g)].map(([, css]) => css!)

  expect(await policyNginxSends()).toBe(
    [
      "default-src 'none'",
      "script-src 'self'",
      `style-src ${["'self'", ...inlineStyles.map(sourceHash)].join(' ')}`,
      `connect-src 'self' ${new URL(air).origin}`,
      "base-uri 'none'",
      "form-action 'none'",
      "frame-ancestors 'none'",
    ].join('; '),
  )
})

// CSP3 hash-source: the base64 SHA-256 of the element's text, whitespace and all.
function sourceHash(text: string): string {
  return `'sha256-${createHash('sha256').update(text).digest('base64')}'`
}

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
