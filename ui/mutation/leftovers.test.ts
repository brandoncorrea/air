import { execFileSync } from 'node:child_process'
import { chmodSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { afterEach, expect, test, vi } from 'vitest'

import { gitLimit, strykerLeftovers } from './leftovers.ts'

// Each test runs git two or three times: up to 5.9 s on a busy Mac, past vitest's 5 s (air-b6v).
// vitest's timer can't interrupt a synchronous spawn, so gitLimit ends each git.
const spawnLimit = 60_000
const made: string[] = []

afterEach(() => {
  vi.unstubAllEnvs()
  made.splice(0).forEach((dir) => rmSync(dir, { recursive: true, force: true }))
})

test('three hung gits end within a test’s limit', () => {
  // Node takes 0 as no limit.
  expect(gitLimit).toBeGreaterThan(0)
  expect(3 * gitLimit).toBeLessThan(spawnLimit)
})

// A git repository holding files, under a ui/ folder, with node_modules ignored.
function tree(files: Record<string, string>): string {
  const root = mkdtempSync(join(tmpdir(), 'air-leftovers-'))
  made.push(root)
  const ui = join(root, 'ui')
  for (const [path, text] of Object.entries({ '.gitignore': '/node_modules/\n/dist/\n', ...files })) {
    mkdirSync(dirname(join(ui, path)), { recursive: true })
    writeFileSync(join(ui, path), text)
  }
  git(root, 'init', '--quiet')

  return ui
}

function git(cwd: string, ...args: string[]) {
  execFileSync('git', args, { cwd, timeout: gitLimit, killSignal: 'SIGKILL' })
}

test.each([
  ['a setup file', 'stryker-setup-3.js', ''],
  ['a setup file in a folder', 'src/stryker-setup-3.js', ''],
  ['an instrumented file', 'src/a.ts', 'function stryNS_9fa48() {}\n'],
  ['a mutant’s coverage call', 'src/a.tsx', 'stryCov_9fa48("1")\n'],
  ['an instrumented module file', 'src/a.mjs', 'stryNS_\n'],
  ['a file with the type checks off', 'vite.config.ts', '// @ts-nocheck\nexport default {}\n'],
  ['one with them off below a comment', 'csp.ts', '// header\n// @ts-nocheck\nconst a = 1\n'],
  ['a file under a folder named mutation', 'src/mutation/a.ts', 'stryNS_\n'],
  ['a file under a folder named lib', 'src/lib/node_modules_a.ts', 'stryNS_\n'],
])('%s is a leftover', (_, path, text) => {
  expect(strykerLeftovers(tree({ [path]: text }), gitLimit)).toEqual([path])
}, spawnLimit)

test('ordinary code, other file types and what git ignores are not', () => {
  const ui = tree({
    'src/a.ts': 'export const a = 1 // @ts-nocheck\n// @ts-nocheck is how it is turned off\n',
    'src/a.ts.md': 'stryNS_\n',
    'src/page.html': '// @ts-nocheck\n',
    'mutation/mutate.ts': '// @ts-nocheck\nstryNS_\n',
    'mutation/stryker-setup-1.js': '',
    'node_modules/pkg/index.js': 'stryNS_\n',
    'dist/index.js': 'stryNS_\n',
  })

  expect(strykerLeftovers(ui, gitLimit)).toEqual([])
}, spawnLimit)

test('a tracked file that was deleted is not read', () => {
  const ui = tree({ 'src/a.ts': 'a\n' })
  git(ui, 'add', '--all')
  rmSync(join(ui, 'src/a.ts'))

  expect(strykerLeftovers(ui, gitLimit)).toEqual([])
}, spawnLimit)

test('a git that never exits is killed, and fails the search by name', () => {
  const ui = tree({ 'bin/git': '#!/bin/sh\nexec sleep 10\n' })
  chmodSync(join(ui, 'bin/git'), 0o755)
  vi.stubEnv('PATH', `${join(ui, 'bin')}:${process.env.PATH}`)

  expect(() => strykerLeftovers(ui, 500)).toThrow(
    expect.objectContaining({ message: 'spawnSync git ETIMEDOUT', signal: 'SIGKILL' }),
  )
}, spawnLimit)
