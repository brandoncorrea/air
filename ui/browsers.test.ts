import { spawn } from 'node:child_process'
import { once } from 'node:events'
import { text } from 'node:stream/consumers'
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
// timer can't interrupt a synchronous spawn, so this one is asynchronous, and signal kills it.
// Not execFile: when signal aborts, it ignores killSignal and sends SIGTERM.
test('the install names the browsers playwright.config.ts runs in', async ({ signal }) => {
  const child = spawn('node', ['browsers.ts'], {
    cwd: import.meta.dirname,
    signal,
    killSignal: 'SIGKILL',
    stdio: ['ignore', 'pipe', 'inherit'],
  })
  const [stdout, [status]] = await Promise.all([text(child.stdout), once(child, 'close')])

  expect({ status, stdout }).toEqual({ status: 0, stdout: 'chromium\n' })
}, 60_000)
