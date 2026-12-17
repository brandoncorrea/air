import { execFileSync, spawnSync } from 'node:child_process'
import { chmodSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { afterAll, beforeEach, describe, expect, test } from 'vitest'

const mutate = join(import.meta.dirname, 'mutate.ts')
const allOfSrc = 'src/**/*.ts,src/**/*.tsx,!src/**/*.test.ts,!src/**/*.test.tsx,!src/**/*.spec.ts,!src/**/*.spec.tsx,!src/**/*.d.ts'
// Each test and its setup run git, and the tests run mutate.ts in node, which runs git and the
// stand-in: up to 37 s on a busy Mac (air-b6v). vitest's timer can't interrupt a synchronous
// spawn: the limit only fails a test or hook that ended late.
const spawnLimit = 60_000

// A stand-in for Stryker that records its arguments, then does what STUB_* in its
// environment says: leave a file changed, leave a setup file, write a report, exit.
const stryker = `#!/bin/sh
echo "stub ran"
echo "$*" > node_modules/stryker.args
[ -n "$STUB_CHANGE" ] && echo "// mutant" >> "$STUB_CHANGE"
[ -n "$STUB_SETUP" ] && : > stryker-setup-12.js
report=$STUB_REPORT
[ -z "$report" ] && report='{"files":{}}'
printf '%s' "$report" > node_modules/.stryker-report.json
[ "$STUB_STATUS" = signal ] && kill -9 $$
exit "\${STUB_STATUS:-0}"
`

const scratch = mkdtempSync(join(tmpdir(), 'air-mutate-'))
afterAll(() => rmSync(scratch, { recursive: true, force: true }))

let root: string
let repo: string
let base: string
let runs = 0

// A repository standing in for ui/, with a commit to compare with.
beforeEach(() => {
  root = join(scratch, `repo${runs++}`)
  repo = join(root, 'ui')
  mkdirSync(repo, { recursive: true })
  git('init', '--quiet', '--initial-branch=main')
  write('.gitignore', 'node_modules/\n')
  mkdirSync(join(repo, 'node_modules'))
  write('src/answer.ts', 'one\ntwo\nthree\n')
  write('src/answer.test.ts', 'a\nb\n')
  write('vite.config.ts', 'config\n')
  write('mutation/node_modules/.bin/stryker', stryker)
  chmodSync(join(repo, 'mutation/node_modules/.bin/stryker'), 0o755)
  base = commit('base')
}, spawnLimit)

function git(...args: string[]): string {
  return execFileSync(
    'git',
    ['-c', 'user.name=t', '-c', 'user.email=t@example.com', '-c', 'commit.gpgsign=false', ...args],
    { cwd: root, encoding: 'utf8' },
  )
}

function write(path: string, text: string) {
  mkdirSync(dirname(join(repo, path)), { recursive: true })
  writeFileSync(join(repo, path), text)
}

function commit(message: string): string {
  git('add', '--all')
  git('commit', '--quiet', '--message', message)

  return git('rev-parse', 'HEAD').trim()
}

function run(args: string[], env: Record<string, string> = {}, gitConfig = '') {
  const config = join(scratch, 'gitconfig')
  writeFileSync(config, gitConfig)
  const { status, stdout, stderr } = spawnSync('node', [mutate, ...args], {
    cwd: repo,
    encoding: 'utf8',
    env: { ...process.env, GIT_CONFIG_GLOBAL: config, GIT_CONFIG_SYSTEM: '/dev/null', ...env },
  })

  return { status, output: stdout + stderr }
}

const strykerArgs = () =>
  existsSync(join(repo, 'node_modules/stryker.args'))
    ? readFileSync(join(repo, 'node_modules/stryker.args'), 'utf8').trim()
    : undefined

test('it names its usage when given no base', () => {
  expect(run([])).toMatchObject({ status: 1, output: expect.stringContaining('usage') })
}, spawnLimit)

test('it mutates the lines changed since the base, and passes Stryker’s success on', () => {
  write('src/answer.ts', 'ONE\ntwo\nTHREE\n')
  // Outside ui/, which no mutant of src's tests covers.
  writeFileSync(join(root, 'README.md'), 'changed\n')
  commit('edit')

  const { status, output } = run([base])

  expect(status).toBe(0)
  expect(output).toContain('stub ran')
  expect(output).toContain('stryker --mutate src/answer.ts:1-1,src/answer.ts:3-3')
  expect(strykerArgs()).toBe(
    'run mutation/stryker.config.json --mutate src/answer.ts:1-1,src/answer.ts:3-3',
  )
}, spawnLimit)

test.each([
  ['changed', () => write('src/answer.test.ts', 'a\nB\n')],
  ['deleted', () => rmSync(join(repo, 'src/answer.test.ts'))],
  ['moved away', () => git('mv', 'ui/src/answer.test.ts', 'ui/moved.test.ts')],
])('a test %s has all of src mutated', (_, change) => {
  change()
  commit('change a test')

  expect(run([base]).status).toBe(0)
  expect(strykerArgs()).toBe(`run mutation/stryker.config.json --mutate ${allOfSrc}`)
}, spawnLimit)

test.each(['café.ts', 'my answer.ts'])('a new source file named %s is mutated', (name) => {
  write(`src/${name}`, 'one\ntwo\n')
  commit('add')

  expect(run([base]).status).toBe(0)
  expect(strykerArgs()).toBe(`run mutation/stryker.config.json --mutate src/${name}:1-2`)
}, spawnLimit)

test('a source file git quotes the name of fails the run, rather than going unmutated', () => {
  write('src/tab\there.ts', 'one\n')
  commit('add')

  const { status, output } = run([base])

  expect(status).toBe(1)
  expect(output).toContain('can’t pass on a path git quotes')
  expect(strykerArgs()).toBeUndefined()
}, spawnLimit)

test('a source file with a comma in its name fails the run beside any other change', () => {
  write('src/a,b.ts', 'one\n')
  write('src/answer.ts', 'one\ntwo\nTHREE\n')
  commit('add')

  const { status, output } = run([base])

  expect(status).toBe(1)
  expect(output).toContain('src/a,b.ts')
  expect(strykerArgs()).toBeUndefined()
}, spawnLimit)

test('a deleted spec has all of src mutated', () => {
  write('src/answer.spec.ts', 'a\n')
  const withSpec = commit('add a spec')
  rmSync(join(repo, 'src/answer.spec.ts'))
  commit('delete it')

  expect(run([withSpec]).status).toBe(0)
  expect(strykerArgs()).toBe(`run mutation/stryker.config.json --mutate ${allOfSrc}`)
}, spawnLimit)

test('--all mutates all of src', () => {
  expect(run(['--all']).status).toBe(0)
  expect(strykerArgs()).toBe(`run mutation/stryker.config.json --mutate ${allOfSrc}`)
}, spawnLimit)

test('nothing changed in src since the base is nothing to mutate, and runs no Stryker', () => {
  write('vite.config.ts', 'other\n')
  commit('edit config')

  const { status, output } = run([base])

  expect(status).toBe(0)
  expect(output).toContain('so nothing to mutate')
  expect(strykerArgs()).toBeUndefined()
}, spawnLimit)

test.each([
  ['a changed source file', () => write('src/answer.ts', 'changed\n')],
  ['a changed file outside src', () => write('vite.config.ts', '// @ts-nocheck\nconfig\n')],
  ['an untracked setup file', () => write('stryker-setup-1.js', '')],
])('it refuses to start with %s, and says how to restore', (_, change) => {
  change()

  const { status, output } = run(['--all'], {}, '[status]\n\tshowUntrackedFiles = no\n')

  expect(status).toBe(1)
  expect(output).toContain('uncommitted changes')
  expect(output).toContain('git checkout -- .')
  expect(strykerArgs()).toBeUndefined()
}, spawnLimit)

test.each([
  ['src', 'src/answer.ts'],
  ['a file outside src', 'vite.config.ts'],
])('it fails when Stryker leaves %s changed', (_, file) => {
  const { status, output } = run(['--all'], { STUB_CHANGE: file })

  expect(status).toBe(1)
  expect(output).toContain('left ui/ changed')
}, spawnLimit)

test('it removes the setup files Stryker leaves, and succeeds', () => {
  expect(run(['--all'], { STUB_SETUP: '1' }).status).toBe(0)
  expect(existsSync(join(repo, 'stryker-setup-12.js'))).toBe(false)
}, spawnLimit)

test.each([
  ['its exit status', { STUB_STATUS: '3' }, 3],
  ['a signal that kills it', { STUB_STATUS: 'signal' }, 1],
])('it fails with %s', (_, env, status) => {
  expect(run(['--all'], env).status).toBe(status)
}, spawnLimit)

test.each(['Timeout', 'RuntimeError', 'CompileError'])('a %s mutant fails the run', (status) => {
  const report = { files: { 'src/answer.ts': { mutants: [mutant(status), mutant('Killed')] } } }

  const { status: exit, output } = run(['--all'], { STUB_REPORT: JSON.stringify(report) })

  expect(exit).toBe(1)
  expect(output).toContain(`src/answer.ts:7 StringLiteral: ${status}`)
}, spawnLimit)

// vitest's messages when it fails a test or hook for running out of time.
test.each([
  ['test', 'Test timed out in 5000ms.\nIf this is a long-running test, pass a timeout value as the last argument or configure it globally with "testTimeout".'],
  ['hook', 'Hook timed out in 10000ms.\nIf this is a long-running hook, pass a timeout value as the last argument or configure it globally with "hookTimeout".'],
])('a mutant killed only by a %s running out of time fails the run', (_, reason) => {
  const report = { files: { 'src/answer.ts': { mutants: [mutant('Killed', reason), mutant('Killed')] } } }

  const { status, output } = run(['--all'], { STUB_REPORT: JSON.stringify(report) })

  expect(status).toBe(1)
  expect(output).toContain('src/answer.ts:7 StringLiteral: Killed by a vitest timeout')
}, spawnLimit)

test('mutants with a verdict pass', () => {
  const killedByAnAssertion = mutant('Killed', "expected 'Test timed out in 5000ms' to be 'answered'")
  const report = { files: { 'src/answer.ts': { mutants: [killedByAnAssertion, mutant('Killed'), mutant('Survived')] } } }

  expect(run(['--all'], { STUB_REPORT: JSON.stringify(report) }).status).toBe(0)
}, spawnLimit)

describe('with git configured to diff otherwise', () => {
  const hostile =
    '[diff]\n\tnoprefix = true\n\tmnemonicPrefix = true\n\texternal = true\n[color]\n\tdiff = always\n'

  test('the lines changed are still found', () => {
    write('src/answer.ts', 'one\nTWO\nthree\n')
    commit('edit')

    expect(run([base], {}, hostile).status).toBe(0)
    expect(strykerArgs()).toBe('run mutation/stryker.config.json --mutate src/answer.ts:2-2')
  }, spawnLimit)

  test('a deleted test is still found', () => {
    rmSync(join(repo, 'src/answer.test.ts'))
    commit('delete a test')

    expect(run([base], {}, hostile).status).toBe(0)
    expect(strykerArgs()).toBe(`run mutation/stryker.config.json --mutate ${allOfSrc}`)
  }, spawnLimit)
})

test('a run that wrote no report fails, whatever an earlier one left', () => {
  write('node_modules/.stryker-report.json', '{"files":{}}')
  write('mutation/node_modules/.bin/stryker', '#!/bin/sh\nexit 0\n')

  expect(run(['--all']).status).toBe(1)
}, spawnLimit)

function mutant(status: string, statusReason?: string) {
  return { status, statusReason, mutatorName: 'StringLiteral', location: { start: { line: 7 } } }
}
