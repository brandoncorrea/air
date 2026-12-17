import { readFileSync } from 'node:fs'
import { join, relative } from 'node:path'
import { expect, test } from 'vitest'
import { createVitest } from 'vitest/node'

import config from './vitest.config.ts'

const ui = join(import.meta.dirname, '..')

// Stryker runs every test it selects for a static mutant, on several runners at once. Tests
// outside src import none of it, so can kill none of its mutants, and their builds and spawns
// slowed such a run past its time limit on a busy machine. Listing them took up to 4.2 s on a
// busy Mac, close to vitest's 5 s (air-b6v).
test('the tests Stryker runs are src’s alone', async () => {
  const { vitest } = JSON.parse(readFileSync(join(import.meta.dirname, 'stryker.config.json'), 'utf8'))

  const listed = await testFiles(vitest.configFile)

  expect(listed).toContain('src/App.test.tsx')
  expect(listed.filter((file) => !file.startsWith('src/'))).toEqual([])
}, 60_000)

// On a busy machine vitest would fail a slow test before Stryker's time limit ends the run,
// and Stryker would count a kill that no assertion made.
test('vitest puts no time limit on the tests and hooks Stryker runs', () => {
  expect(config.test).toMatchObject({ testTimeout: 0, hookTimeout: 0 })
})

// The test files a vitest config selects, as `vitest list --filesOnly` prints them.
async function testFiles(configFile: string): Promise<string[]> {
  const vitest = await createVitest('test', { root: ui, config: configFile, watch: false })
  try {
    return (await vitest.globTestSpecifications()).map(({ moduleId }) => relative(ui, moduleId))
  } finally {
    await vitest.close()
  }
}
