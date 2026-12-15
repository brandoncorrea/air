// @vitest-environment jsdom
import { act } from 'react'
import { createRoot } from 'react-dom/client'
import { beforeEach, expect, onTestFinished, test, vi } from 'vitest'

import { ApiStatus } from './ApiStatus.tsx'

const api = 'https://air-api.example.com'
const commit = '4348e53701be90189deb3513e655b2d126aa6c5c'

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true)
  // Registered first, so it runs after each helper's unmount, which act needs this set for.
  onTestFinished(() => void vi.unstubAllGlobals())
  vi.stubEnv('VITE_AIR_API', api)
  vi.useFakeTimers()
  return () => {
    vi.useRealTimers()
    vi.unstubAllEnvs()
  }
})

test('the app shows air-api up, with the version air-api says it is', async () => {
  stubAir(goodAnswers())

  const screen = await openStatus()

  expect(screen.status()).toBe(`air-api up, version ${commit}`)
})

test('a build without air-api’s address says so, and calls nothing', async () => {
  vi.stubEnv('VITE_AIR_API', '')
  const fetch = stubAir(goodAnswers())

  const screen = await openStatus()

  expect(screen.status()).toBe('air-api not configured')
  expect(fetch).not.toHaveBeenCalled()
})

test('only an air-api that is up gets the colour of one', async () => {
  stubAir(goodAnswers())
  const up = (await openStatus()).colour()
  stubAir({})
  const unreachable = (await openStatus()).colour()
  stubAir({ ...goodAnswers(), [`${api}/health`]: never })
  const checking = (await openStatus()).colour()
  vi.stubEnv('VITE_AIR_API', '')
  const unconfigured = (await openStatus()).colour()

  expect(up).toBe('rgb(20, 108, 46)')
  expect(unreachable).toBe('rgb(176, 0, 32)')
  expect([checking, unconfigured]).toEqual(['rgb(217, 217, 217)', 'rgb(217, 217, 217)'])
})

test.each(['/health', '/version'])(
  'a call to %s that fails shows air-api unreachable',
  async (path) => {
    const { [`${api}${path}`]: _, ...answers } = goodAnswers()
    stubAir(answers)

    const screen = await openStatus()

    expect(screen.status()).toBe('air-api unreachable')
  },
)

test.each<[string, string, Answer]>([
  ['an error status', '/health', () => Response.json({ status: 'up' }, { status: 503 })],
  ['a health other than up', '/health', () => Response.json({ status: 'down' })],
  ['no commit', '/version', () => Response.json({})],
  ['an empty commit', '/version', () => Response.json({ commit: '' })],
  ['a commit that is not text', '/version', () => Response.json({ commit: 42 })],
])('an answer of %s from %s shows air-api unreachable', async (_, path, answer) => {
  stubAir({ ...goodAnswers(), [`${api}${path}`]: answer })

  const screen = await openStatus()

  expect(screen.status()).toBe('air-api unreachable')
})

test('a call that gets no answer in 5 s shows air-api unreachable', async () => {
  stubAir({ ...goodAnswers(), [`${api}/health`]: never })
  const screen = await openStatus()

  await elapse(4999)
  expect(screen.status()).toBe('air-api: checking…')
  await elapse(1)

  expect(screen.status()).toBe('air-api unreachable')
})

test('an answer whose body stops coming for 5 s shows air-api unreachable', async () => {
  stubAir({ ...goodAnswers(), [`${api}/version`]: stalled })
  const screen = await openStatus()

  await elapse(5000)

  expect(screen.status()).toBe('air-api unreachable')
})

test('air-api that stops answering shows as unreachable at the next check, 30 s on', async () => {
  const answers = goodAnswers()
  stubAir(answers)
  const screen = await openStatus()

  delete answers[`${api}/health`]
  await elapse(30_000)

  expect(screen.status()).toBe('air-api unreachable')
})

test('air-api that starts answering shows as up at the next check, 30 s on', async () => {
  const answers: Record<string, Answer> = {}
  stubAir(answers)
  const screen = await openStatus()

  Object.assign(answers, goodAnswers())
  await elapse(30_000)

  expect(screen.status()).toBe(`air-api up, version ${commit}`)
})

test.each<[string, Answer]>([
  ['between checks', () => Response.json({ status: 'up' })],
  ['during a check', never],
])('a screen closed %s stops calling air-api', async (_, health) => {
  const fetch = stubAir({ ...goodAnswers(), [`${api}/health`]: health })
  const screen = await openStatus()

  await screen.close()
  fetch.mockClear()
  await elapse(60_000)

  expect(fetch).not.toHaveBeenCalled()
})

test('every call asks air-api itself, not the browser’s cache', async () => {
  const fetch = stubAir(goodAnswers())

  await openStatus()

  expect(fetch.mock.calls.map(([, init]) => init?.cache)).toEqual(['no-store', 'no-store'])
})

type Answer = (signal?: AbortSignal | null) => Response | Promise<Response>

// Like fetch, it gives up only when the caller's signal says to.
function never(signal?: AbortSignal | null): Promise<Response> {
  return new Promise((_, reject) => signal?.addEventListener('abort', () => reject(signal.reason)))
}

const stalled: Answer = (signal) =>
  new Response(
    new ReadableStream({
      start: (body) => signal?.addEventListener('abort', () => body.error(signal.reason)),
    }),
  )

function goodAnswers(): Record<string, Answer> {
  return {
    [`${api}/health`]: () => Response.json({ status: 'up' }),
    [`${api}/version`]: () => Response.json({ commit }),
  }
}

function stubAir(answers: Record<string, Answer>) {
  const fetch = vi.fn<(url: string, init?: RequestInit) => Promise<Response>>(async (url, init) => {
    const answer = answers[url]
    if (!answer) {
      throw new TypeError(`nothing answers ${url}`)
    }

    return answer(init?.signal)
  })
  vi.stubGlobal('fetch', fetch)

  return fetch
}

async function openStatus() {
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  await act(async () => root.render(<ApiStatus />))
  await elapse(0)
  const close = () => act(async () => root.unmount())
  onTestFinished(async () => {
    await close()
    container.remove()
  })
  const status = () => container.querySelector('[role="status"]')
  const colour = () => getComputedStyle(status()!).backgroundColor

  return { status: () => status()?.textContent, colour, close }
}

async function elapse(ms: number) {
  await act(() => vi.advanceTimersByTimeAsync(ms))
}
