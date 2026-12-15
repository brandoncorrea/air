// @vitest-environment jsdom
import { act } from 'react'
import { beforeEach, expect, test, vi } from 'vitest'

// The app has its own tests, so a stand-in shows that main puts it on the page.
vi.mock('./App.tsx', () => ({ App: () => <h1>The app</h1> }))

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true)
  vi.resetModules()
  document.body.innerHTML = ''
  return () => vi.unstubAllGlobals()
})

test('the page shows the app in its root element', async () => {
  document.body.innerHTML = '<div id="root"></div>'

  await act(() => import('./main.tsx'))

  expect(document.getElementById('root')?.textContent).toBe('The app')
})

test('a page with no root element fails loudly', async () => {
  await expect(import('./main.tsx')).rejects.toThrow('index.html has no #root element')
})
