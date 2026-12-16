// @vitest-environment jsdom
import { act } from 'react'
import { createRoot } from 'react-dom/client'
import { expect, onTestFinished, test, vi } from 'vitest'

import { App } from './App.tsx'

test('the app is headed by its name', async () => {
  const screen = await open()

  expect(screen.querySelector('h1')?.textContent).toBe('Air')
})

test('under its name, the app says what tapping airspace shows', async () => {
  const screen = await open()

  expect(screen.querySelector('h1 + p')?.textContent).toBe('Tap airspace for its floor and ceiling.')
})

test('the app asks for the sample airspace it ships with', async () => {
  const fetch = vi.fn<typeof globalThis.fetch>(() => new Promise(() => {}))

  await open(fetch)

  expect(fetch).toHaveBeenCalledWith('/fixtures/airspace.json')
})

async function open(fetch: typeof globalThis.fetch = () => new Promise(() => {})) {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true)
  vi.stubGlobal('fetch', fetch)
  const container = document.createElement('div')
  const root = createRoot(container)
  await act(async () => root.render(<App />))
  onTestFinished(async () => {
    await act(async () => root.unmount())
    vi.unstubAllGlobals()
  })

  return container
}
