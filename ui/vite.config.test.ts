import { createServer as createHTTPServer, type Server } from 'node:http'
import type { AddressInfo } from 'node:net'
import { createServer, resolveConfig } from 'vite'
import { expect, onTestFinished, test, vi } from 'vitest'

const root = import.meta.dirname
// Starting a dev server and calling through it took up to 6 s on a busy Mac, past vitest's 5 s
// (air-b6v).
const devServerLimit = 60_000

test('a call under /api/ reaches the air named by AIR_URL, without that prefix', async () => {
  const air = createHTTPServer((request, response) => response.end(`air got ${request.url}`))
  stubAirURL(await listen(air))
  const ui = await startDevServer()

  const response = await fetch(`${ui}/api/airspaces?bbox=1,2,3,4`)

  expect(await response.text()).toBe('air got /airspaces?bbox=1,2,3,4')
}, devServerLimit)

test('a forwarded call names air as its host, not the UI', async () => {
  const air = createHTTPServer((request, response) => response.end(request.headers.host))
  const airURL = await listen(air)
  stubAirURL(airURL)
  const ui = await startDevServer()

  const response = await fetch(`${ui}/api/airspaces`)

  expect(await response.text()).toBe(new URL(airURL).host)
}, devServerLimit)

test('a path that only starts like /api stays with the UI', async () => {
  const air = createHTTPServer((_request, response) => response.end('air'))
  stubAirURL(await listen(air))
  const ui = await startDevServer()

  const response = await fetch(`${ui}/apiary`)

  expect(await response.text()).not.toBe('air')
}, devServerLimit)

test('without AIR_URL, calls go to air on this machine', async () => {
  stubAirURL('')

  const config = await resolveConfig({ root }, 'serve')

  expect(config.server.proxy?.['^/api/']).toMatchObject({ target: 'http://localhost:8080' })
})

test('the app on the dev server calls air under /api', async () => {
  const config = await resolveConfig({ root }, 'serve')

  expect(config.env.VITE_AIR_API).toBe('/api')
})

function stubAirURL(url: string) {
  vi.stubEnv('AIR_URL', url)
  onTestFinished(() => {
    vi.unstubAllEnvs()
  })
}

async function listen(server: Server): Promise<string> {
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
  onTestFinished(() => {
    server.close()
  })

  return `http://127.0.0.1:${portOf(server.address())}`
}

async function startDevServer(): Promise<string> {
  const server = await createServer({ root, logLevel: 'silent', server: { port: 0 } })
  onTestFinished(() => server.close())
  await server.listen()

  return `http://localhost:${portOf(server.httpServer?.address())}`
}

function portOf(address: AddressInfo | string | null | undefined): number {
  if (!address || typeof address === 'string') {
    throw new Error('the server is not listening on a port')
  }

  return address.port
}
