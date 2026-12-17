import { execFileSync } from 'node:child_process'
import { expect, test } from 'vitest'
import { browsersOf } from './browsers.ts'

test('a project runs in its device type, unless it names a browser', () => {
  const browsers = browsersOf([
    { use: { defaultBrowserType: 'webkit' } },
    { use: { defaultBrowserType: 'webkit', browserName: 'firefox' } },
    { use: {} },
    {},
  ])

  expect(browsers).toEqual(['chromium', 'firefox', 'webkit'])
})

// node loads Playwright to print this, which took up to 31 s on a busy Mac (air-b6v). vitest's
// timer can't interrupt a synchronous spawn: the limit only fails a test that ended late.
test('the install names the browsers playwright.config.ts runs in', () => {
  const printed = execFileSync('node', ['browsers.ts'], { cwd: import.meta.dirname, encoding: 'utf8' })

  expect(printed).toBe('chromium\n')
}, 60_000)
