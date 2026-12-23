import { spawn } from 'node:child_process'
import { randomUUID } from 'node:crypto'
import { once } from 'node:events'
import { mkdtemp, readdir, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { text as readAll } from 'node:stream/consumers'
import { chromium } from '@playwright/test'
import { resolveConfig } from 'vite'
import { afterAll, beforeAll, expect, onTestFinished, test } from 'vitest'

import { policyNginxSends } from './csp.ts'

// Builds and runs the UI's image, so it needs Docker, and `make image-check` runs it
// apart from `make check`.

const root = import.meta.dirname
// Named before docker makes them, so a call that hangs can't hide what it made, and for this run
// alone, so removing them touches no other run's.
const run = randomUUID()
const image = `air-ui-image-test:${run}`
const container = `air-ui-image-test-${run}`
// At a load of about 130, a build that only copies its context took 16 s, past vitest's 5 s. A
// minute allows for a busy Mac, where one test that runs node took 31 s (air-b6v).
const dockerLimit = 60_000
// Past dockerLimit, so a docker call that hangs is ended before vitest gives up on its test.
const dockerTestLimit = dockerLimit + 5_000
const imageBuildLimit = 600_000
let ui: string

beforeAll(async () => {
  // The label gives the image an ID of its own: one built from the same files could share its ID
  // with another image, which removing it would delete.
  const label = `air-ui-image-test=${run}`
  await dockerWithin(imageBuildLimit, 'build', '--quiet', '--label', label, '--tag', image, root)
  await docker('run', '--detach', '--name', container, '--publish', '127.0.0.1::8080', image)
  ui = `http://${await docker('port', container, '8080/tcp')}`
  await untilAnswering(ui)
}, imageBuildLimit + 3 * dockerLimit)

// --force passes over what was never made, or is already gone. The container goes first, since
// --force only untags an image that a container still uses.
afterAll(async () => {
  const containerHang = await remove('rm', '--force', container)
  const imageHang = await remove('rmi', '--force', image)
  const hang = containerHang ?? imageHang
  if (hang) throw hang
}, 6 * dockerLimit + 5_000)

test('the image serves the built page on 8080', async () => {
  const page = await get('/')

  expect(page.status).toBe(200)
  expect(await page.text()).toContain('Sample data, not for navigation')
})

// Under nginx's own headers, as App Platform serves it: its CSP, and nosniff on the worker.
test('the page draws the sample answer, with no error', async () => {
  const browser = await chromium.launch({
    args: ['--use-angle=swiftshader', '--enable-unsafe-swiftshader'],
  })
  onTestFinished(() => browser.close())
  const page = await browser.newPage()
  const errors: string[] = []
  page.on('pageerror', (error) => errors.push(error.message))
  page.on('console', (message) => {
    // air-api isn't called from here, and the browser logs each call that fails.
    if (message.type() === 'error' && !message.text().startsWith('Failed to load resource')) {
      errors.push(message.text())
    }
  })
  await page.route((url) => url.origin !== new URL(ui).origin, (route) => route.abort())

  await page.goto(ui)
  await page.locator('[aria-label="Airspace map"][aria-busy="false"]').waitFor()

  expect(await page.getByRole('alert').allInnerTexts()).toEqual([])
  expect(errors).toEqual([])
}, 60_000)

test('the build sees neither node_modules nor a test', async () => {
  const context = await filesTheBuildSees()

  expect(context.filter((path) => /^node_modules(\/|$)|\.test\./.test(path))).toEqual([])
}, dockerTestLimit)

test('the image builds the page to call air at its production address', async () => {
  const air = (await resolveConfig({ root, mode: 'production' }, 'build')).env.VITE_AIR_API
  const script = await get(await assetEndingIn('.js'))

  expect(await script.text()).toContain(air)
})

test.each(['/no-such-page', '/assets/no-such-asset.js', '/assets/', '/assets'])(
  '%s, which names no file, answers 404, not the page',
  async (path) => {
    const response = await get(path)

    expect(response.status).toBe(404)
    expect(await response.text()).not.toContain('Sample data')
  },
)

test.each<[string, number, () => Promise<Response>]>([
  ['the page', 200, () => get('/')],
  ['the page, revalidated', 304, async () => get('/', { 'if-none-match': await etagOf('/') })],
  ['an asset', 200, async () => get(await assetEndingIn('.js'))],
  ['a path that names no file', 404, () => get('/no-such-page')],
])('%s carries every security header', async (_, status, answer) => {
  const response = await answer()

  expect(response.status).toBe(status)
  expect(securityHeadersOf(response)).toEqual({
    'content-security-policy': await policyNginxSends(),
    'referrer-policy': 'no-referrer',
    'strict-transport-security': 'max-age=63072000; includeSubDomains',
    'x-content-type-options': 'nosniff',
    'x-robots-tag': 'noindex',
  })
})

test.each(['/', '/index.html'])('the page at %s is revalidated before each use', async (path) => {
  expect((await get(path)).headers.get('cache-control')).toBe('no-cache')
})

test('an asset is kept a year, as immutable', async () => {
  const asset = await get(await assetEndingIn('.js'))

  expect(asset.headers.get('cache-control')).toBe('max-age=31536000, immutable')
})

// A 404 kept a year would outlive the deploy that adds the asset.
test('a path under /assets/ that names no file is not kept', async () => {
  expect((await get('/assets/no-such-asset.js')).headers.get('cache-control')).toBeNull()
})

test.each(['.js', '.css', '.json'])(
  'a %s asset is sent compressed to a client that takes gzip',
  async (extension) => {
    const asset = await get(await assetEndingIn(extension), { 'accept-encoding': 'gzip' })

    expect(asset.headers.get('content-encoding')).toBe('gzip')
    expect(asset.headers.get('vary')).toBe('Accept-Encoding')
  },
)

test('nginx runs as a user other than root', async () => {
  const [, ...rows] = (await docker('top', container, '-o', 'pid,uid')).split('\n')
  const users = rows.map((row) => row.trim().split(/\s+/)[1])

  expect(users).not.toEqual([])
  expect(users).not.toContain('0')
}, dockerTestLimit)

test('nginx does not say which version it is', async () => {
  const missing = await get('/no-such-page')

  expect(missing.headers.get('server')).toBe('nginx')
  expect(await missing.text()).not.toMatch(/nginx\/\d/)
})

// What ui/.dockerignore lets into the build, copied out by a build that does nothing else.
async function filesTheBuildSees(): Promise<string[]> {
  const probe = await mkdtemp(join(tmpdir(), 'air-ui-context-'))
  onTestFinished(() => rm(probe, { recursive: true, force: true }))
  const dockerfile = join(probe, 'Dockerfile')
  const context = join(probe, 'context')
  await writeFile(dockerfile, 'FROM scratch\nCOPY . /\n')

  const output = `type=local,dest=${context}`
  await docker('build', '--quiet', '--file', dockerfile, '--output', output, root)

  return readdir(context, { recursive: true })
}

function securityHeadersOf(response: Response): Record<string, string | null> {
  const names = [
    'content-security-policy',
    'referrer-policy',
    'strict-transport-security',
    'x-content-type-options',
    'x-robots-tag',
  ]

  return Object.fromEntries(names.map((name) => [name, response.headers.get(name)]))
}

// An asset the page links, or one its scripts name, like the base map's files.
async function assetEndingIn(extension: string): Promise<string> {
  const page = await (await get('/')).text()
  const scripts = assetsNamedIn(page).filter((path) => path.endsWith('.js'))
  const code = await Promise.all(scripts.map(async (script) => (await get(script)).text()))
  const assets = [page, ...code].flatMap(assetsNamedIn)
  const asset = assets.find((path) => path.endsWith(extension))
  if (!asset) {
    throw new Error(`the page names no ${extension} asset`)
  }

  return asset
}

function assetsNamedIn(text: string): string[] {
  return [...text.matchAll(/["'`](\/assets\/[^"'`]+)["'`]/g)].map(([, path]) => path!)
}

async function etagOf(path: string): Promise<string> {
  const etag = (await get(path)).headers.get('etag')
  if (!etag) {
    throw new Error(`${path} has no ETag`)
  }

  return etag
}

function get(path: string, headers: Record<string, string> = {}): Promise<Response> {
  return fetch(`${ui}${path}`, { headers, redirect: 'manual' })
}

function docker(...args: string[]): Promise<string> {
  return dockerWithin(dockerLimit, ...args)
}

class DockerHang extends Error {}

// Kills a docker still running at its limit, in a process group of its own so that the plugin
// `docker build` runs ends with it.
async function dockerWithin(limit: number, ...args: string[]): Promise<string> {
  const child = spawn('docker', args, { detached: true, stdio: ['ignore', 'pipe', 'pipe'] })
  let hung = false
  const timer = setTimeout(() => {
    hung = true
    process.kill(-child.pid!, 'SIGKILL')
  }, limit)

  try {
    const [stdout, stderr, [status]] = await Promise.all([
      readAll(child.stdout),
      readAll(child.stderr),
      once(child, 'close'),
    ])
    if (hung) throw new DockerHang(`docker ${args.join(' ')} was still running after ${limit} ms`)
    if (status !== 0) throw new Error(`docker ${args.join(' ')} failed: ${stderr}`)

    return stdout.trim()
  } finally {
    clearTimeout(timer)
  }
}

// Repeats a removal that hung until docker says it's done, and returns the hang. One killed as it
// hung may be undone, or still going on inside docker, which refuses another until it ends.
async function remove(...removal: string[]): Promise<DockerHang | undefined> {
  const deadline = Date.now() + 2 * dockerLimit
  let hang: DockerHang | undefined
  for (;;) {
    try {
      await docker(...removal)
      return hang
    } catch (error) {
      if (error instanceof DockerHang) hang ??= error
      if (!hang) throw error
      if (Date.now() >= deadline) throw hang
      await new Promise((resolve) => setTimeout(resolve, 500))
    }
  }
}

// nginx takes a moment to listen once its container starts.
async function untilAnswering(url: string) {
  for (let attempt = 0; attempt < 50; attempt++) {
    try {
      await fetch(url)
      return
    } catch {
      await new Promise((resolve) => setTimeout(resolve, 100))
    }
  }
  throw new Error(`nothing answered at ${url} within 5 s`)
}
