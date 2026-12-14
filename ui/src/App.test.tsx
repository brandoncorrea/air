import { renderToStaticMarkup } from 'react-dom/server'
import { expect, test } from 'vitest'

import { App } from './App.tsx'

test('the app is headed by its name', () => {
  expect(renderToStaticMarkup(<App />)).toContain('<h1>Air</h1>')
})
