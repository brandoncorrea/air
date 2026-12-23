// Mutates ui/src with Stryker: `node mutation/mutate.ts <base>` the lines changed since the
// merge base with <base>, or all of src when a test changed; `node mutation/mutate.ts --all`
// all of src. Run from ui/.
import { execFileSync, spawnSync } from 'node:child_process'
import { globSync, readFileSync, rmSync } from 'node:fs'

import { gitLimit } from './leftovers.ts'
import { mutateTargets } from './targets.ts'

const allOfSrc = [
  'src/**/*.ts',
  'src/**/*.tsx',
  '!src/**/*.test.ts',
  '!src/**/*.test.tsx',
  '!src/**/*.spec.ts',
  '!src/**/*.spec.tsx',
  '!src/**/*.d.ts',
]
// Where mutation/stryker.config.json has Stryker write its JSON report.
const reportPath = 'node_modules/.stryker-report.json'
// Mutants Stryker reached no verdict on: no verdict is unknown, as in Go's run.
const noVerdict = ['Timeout', 'RuntimeError', 'CompileError']
// A kill by vitest failing a test or hook for its time, as a busy machine can, is no verdict.
const vitestTimeout = /^(?:Test|Hook) timed out in \d+ms/

function git(...args: string[]): string {
  return execFileSync('git', ['-c', 'core.quotePath=false', ...args], {
    encoding: 'utf8',
    timeout: gitLimit,
    killSignal: 'SIGKILL',
    // No rename detection: a file moved shows as a deletion and an addition.
    env: {
      ...process.env,
      GIT_CONFIG_COUNT: '1',
      GIT_CONFIG_KEY_0: 'diff.renames',
      GIT_CONFIG_VALUE_0: 'false',
    },
  })
}

// Stryker rewrites files in place, in src and elsewhere in ui/, and leaves its setup files
// there. A run cut short leaves them, so start only from a clean ui/, and end in one.
const changes = () => git('status', '--porcelain', '--untracked-files=all', '--', '.').trim()

function targets(base: string): string[] | 'all' {
  const diff = git(
    ...['diff', '-U0', '--no-color', '--no-ext-diff', '--src-prefix=a/', '--dst-prefix=b/'],
    ...['--relative', '--merge-base', base],
  )

  return mutateTargets(diff)
}

function withoutVerdict(): string[] {
  const report: { files: Record<string, { mutants: Mutant[] }> } = JSON.parse(
    readFileSync(reportPath, 'utf8'),
  )

  return Object.entries(report.files).flatMap(([file, { mutants }]) =>
    mutants.flatMap(({ status, statusReason, mutatorName, location }) => {
      const at = `${file}:${location.start.line} ${mutatorName}`
      if (noVerdict.includes(status)) return [`${at}: ${status}`]
      if (vitestTimeout.test(statusReason ?? '')) return [`${at}: ${status} by a vitest timeout`]

      return []
    }),
  )
}

interface Mutant {
  status: string
  statusReason?: string
  mutatorName: string
  location: { start: { line: number } }
}

function fail(message: string): never {
  console.error(message)
  process.exit(1)
}

const base = process.argv[2] ?? fail('usage: node mutation/mutate.ts <base>|--all')
if (changes()) {
  fail(
    `ui/ has uncommitted changes. If a run was cut short, they are its mutants: restore them with\n` +
      `git checkout -- . and remove its untracked stryker-setup-*.js. Otherwise commit them first.\n${changes()}`,
  )
}

const found = base === '--all' ? 'all' : targets(base)
if (found.length === 0) {
  console.log(`Nothing in src changed since the merge base with ${base}, so nothing to mutate.`)
  process.exit(0)
}
const mutate = found === 'all' ? allOfSrc : found

console.log(`stryker --mutate ${mutate.join(',')}`)
rmSync(reportPath, { force: true })
const run = spawnSync(
  'mutation/node_modules/.bin/stryker',
  ['run', 'mutation/stryker.config.json', '--mutate', mutate.join(',')],
  { stdio: 'inherit' },
)
// The vitest runner leaves its setup files in the working directory.
for (const leftover of globSync('stryker-setup-*.js')) rmSync(leftover)

if (changes()) {
  fail(`Stryker left ui/ changed; restore it with git checkout -- .:\n${changes()}`)
}
if (run.status !== 0) {
  process.exit(run.status ?? 1)
}
const unknown = withoutVerdict()
if (unknown.length > 0) {
  fail(`Stryker reached no verdict on these mutants, which fails the run:\n${unknown.join('\n')}`)
}
