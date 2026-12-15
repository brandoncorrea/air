import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { expect, test } from 'vitest'

const ui = join(import.meta.dirname, '..')

// Stryker's dry run runs every test file its vitest config selects, and image.test.ts
// needs Docker (`make image-check` runs it).
test('the tests Stryker runs leave out image.test.ts, and keep the rest', () => {
  const { vitest } = JSON.parse(readFileSync(join(import.meta.dirname, 'stryker.config.json'), 'utf8'))

  const listed = execFileSync('npx', ['vitest', 'list', '--filesOnly', '--config', vitest.configFile], {
    cwd: ui,
    encoding: 'utf8',
  })

  expect(listed).not.toContain('image.test.ts')
  expect(listed).toContain('src/App.test.tsx')
  expect(listed).not.toContain('e2e/')
})
