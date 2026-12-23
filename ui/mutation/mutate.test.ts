import { spawn } from 'node:child_process'
import { once } from 'node:events'
import { chmodSync, existsSync, mkdirSync, mkdtempSync, readFileSync, renameSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { text as readAll } from 'node:stream/consumers'
import { afterAll, afterEach, beforeEach, describe, expect, test } from 'vitest'

const mutate = join(import.meta.dirname, 'mutate.ts')
const allOfSrc = 'src/**/*.ts,src/**/*.tsx,!src/**/*.test.ts,!src/**/*.test.tsx,!src/**/*.spec.ts,!src/**/*.spec.tsx,!src/**/*.d.ts'
// Each test and its setup run git, and the tests run mutate.ts in node, which runs git and the
// stand-in: up to 37 s on a busy Mac (air-b6v).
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
const running = new Set<number>()

// A process that hangs outlives the test that vitest's timer ends, so end it and all it started.
afterEach(() => running.forEach((group) => process.kill(-group, 'SIGKILL')))

// A repository standing in for ui/, with a commit to compare with.
beforeEach(async () => {
  root = join(scratch, `repo${runs++}`)
  repo = join(root, 'ui')
  mkdirSync(repo, { recursive: true })
  await git('init', '--quiet', '--initial-branch=main')
  write('.gitignore', 'node_modules/\n')
  mkdirSync(join(repo, 'node_modules'))
  write('src/answer.ts', 'one\ntwo\nthree\n')
  write('src/answer.test.ts', 'a\nb\n')
  write('vite.config.ts', 'config\n')
  write('mutation/node_modules/.bin/stryker', stryker)
  chmodSync(join(repo, 'mutation/node_modules/.bin/stryker'), 0o755)
  base = await commit('base')
}, spawnLimit)

// Asynchronous, since vitest's timer can't interrupt a synchronous spawn, and in a process group
// of its own, so that ending it ends the processes it started.
async function spawned(file: string, args: string[], options: { cwd: string; env?: NodeJS.ProcessEnv }) {
  const child = spawn(file, args, { ...options, detached: true, stdio: ['ignore', 'pipe', 'pipe'] })
  if (child.pid) running.add(child.pid)
  const [stdout, stderr, [status]] = await Promise.all([
    readAll(child.stdout),
    readAll(child.stderr),
    once(child, 'close'),
  ])
  if (child.pid) running.delete(child.pid)

  return { status, stdout, stderr }
}

async function git(...args: string[]): Promise<string> {
  const { status, stdout, stderr } = await spawned(
    'git',
    ['-c', 'user.name=t', '-c', 'user.email=t@example.com', '-c', 'commit.gpgsign=false', ...args],
    { cwd: root },
  )
  if (status !== 0) throw new Error(`git ${args.join(' ')} failed: ${stderr}`)

  return stdout
}

function write(path: string, text: string) {
  mkdirSync(dirname(join(repo, path)), { recursive: true })
  writeFileSync(join(repo, path), text)
}

async function commit(message: string): Promise<string> {
  await git('add', '--all')
  await git('commit', '--quiet', '--message', message)

  return (await git('rev-parse', 'HEAD')).trim()
}

async function run(args: string[], env: Record<string, string> = {}, gitConfig = '') {
  const config = join(scratch, 'gitconfig')
  writeFileSync(config, gitConfig)
  const { status, stdout, stderr } = await spawned('node', [mutate, ...args], {
    cwd: repo,
    env: { ...process.env, GIT_CONFIG_GLOBAL: config, GIT_CONFIG_SYSTEM: '/dev/null', ...env },
  })

  return { status, output: stdout + stderr }
}

const strykerArgs = () =>
  existsSync(join(repo, 'node_modules/stryker.args'))
    ? readFileSync(join(repo, 'node_modules/stryker.args'), 'utf8').trim()
    : undefined

test('it names its usage when given no base', async () => {
  expect(await run([])).toMatchObject({ status: 1, output: expect.stringContaining('usage') })
}, spawnLimit)

// It waits out the real limit, which a caller of mutate.ts can't lower. With none, or one past
// spawnLimit, vitest's timer fails it.
test('a git that never exits is killed, and fails the run by name', async () => {
  // Ignores SIGTERM, and outlasts spawnLimit.
  write('bin/git', "#!/bin/sh\necho $$ > git.pid\ntrap '' TERM\nexec sleep 120\n")
  chmodSync(join(repo, 'bin/git'), 0o755)

  const { status, output } = await run([base], { PATH: `${join(repo, 'bin')}:${process.env.PATH}` })

  expect(status).toBe(1)
  expect(output).toContain('spawnSync git ETIMEDOUT')
  const hung = Number(readFileSync(join(repo, 'git.pid'), 'utf8'))
  expect(() => process.kill(hung, 0)).toThrow(expect.objectContaining({ code: 'ESRCH' }))
}, spawnLimit)

test('it mutates the lines changed since the base, and passes Stryker’s success on', async () => {
  write('src/answer.ts', 'ONE\ntwo\nTHREE\n')
  // Outside ui/, which no mutant of src's tests covers.
  writeFileSync(join(root, 'README.md'), 'changed\n')
  await commit('edit')

  const { status, output } = await run([base])

  expect(status).toBe(0)
  expect(output).toContain('stub ran')
  expect(output).toContain('stryker --mutate src/answer.ts:1-1,src/answer.ts:3-3')
  expect(strykerArgs()).toBe(
    'run mutation/stryker.config.json --mutate src/answer.ts:1-1,src/answer.ts:3-3',
  )
}, spawnLimit)

test('a branch behind its base mutates only its own changes', async () => {
  await git('switch', '--quiet', '--create', 'behind')
  write('src/own.ts', 'one\n')
  await commit('add')
  await git('switch', '--quiet', 'main')
  write('src/answer.ts', 'ONE\ntwo\nthree\n')
  await commit('edit on main alone')
  await git('switch', '--quiet', 'behind')

  expect((await run(['main'])).status).toBe(0)
  expect(strykerArgs()).toBe('run mutation/stryker.config.json --mutate src/own.ts:1-1')
}, spawnLimit)

test.each([
  ['changed', () => write('src/answer.test.ts', 'a\nB\n')],
  ['deleted', () => rmSync(join(repo, 'src/answer.test.ts'))],
  ['moved away', () => renameSync(join(repo, 'src/answer.test.ts'), join(repo, 'moved.test.ts'))],
])('a test %s has all of src mutated', async (_, change) => {
  change()
  await commit('change a test')

  expect((await run([base])).status).toBe(0)
  expect(strykerArgs()).toBe(`run mutation/stryker.config.json --mutate ${allOfSrc}`)
}, spawnLimit)

test.each(['café.ts', 'my answer.ts'])('a new source file named %s is mutated', async (name) => {
  write(`src/${name}`, 'one\ntwo\n')
  await commit('add')

  expect((await run([base])).status).toBe(0)
  expect(strykerArgs()).toBe(`run mutation/stryker.config.json --mutate src/${name}:1-2`)
}, spawnLimit)

test('a source file git quotes the name of fails the run, rather than going unmutated', async () => {
  write('src/tab\there.ts', 'one\n')
  await commit('add')

  const { status, output } = await run([base])

  expect(status).toBe(1)
  expect(output).toContain('can’t pass on a path git quotes')
  expect(strykerArgs()).toBeUndefined()
}, spawnLimit)

test('a source file with a comma in its name fails the run beside any other change', async () => {
  write('src/a,b.ts', 'one\n')
  write('src/answer.ts', 'one\ntwo\nTHREE\n')
  await commit('add')

  const { status, output } = await run([base])

  expect(status).toBe(1)
  expect(output).toContain('src/a,b.ts')
  expect(strykerArgs()).toBeUndefined()
}, spawnLimit)

test('a deleted spec has all of src mutated', async () => {
  write('src/answer.spec.ts', 'a\n')
  const withSpec = await commit('add a spec')
  rmSync(join(repo, 'src/answer.spec.ts'))
  await commit('delete it')

  expect((await run([withSpec])).status).toBe(0)
  expect(strykerArgs()).toBe(`run mutation/stryker.config.json --mutate ${allOfSrc}`)
}, spawnLimit)

test('--all mutates all of src', async () => {
  expect((await run(['--all'])).status).toBe(0)
  expect(strykerArgs()).toBe(`run mutation/stryker.config.json --mutate ${allOfSrc}`)
}, spawnLimit)

test('nothing changed in src since the base is nothing to mutate, and runs no Stryker', async () => {
  write('vite.config.ts', 'other\n')
  await commit('edit config')

  const { status, output } = await run([base])

  expect(status).toBe(0)
  expect(output).toContain('so nothing to mutate')
  expect(strykerArgs()).toBeUndefined()
}, spawnLimit)

test.each([
  ['a changed source file', () => write('src/answer.ts', 'changed\n')],
  ['a changed file outside src', () => write('vite.config.ts', '// @ts-nocheck\nconfig\n')],
  ['an untracked setup file', () => write('stryker-setup-1.js', '')],
])('it refuses to start with %s, and says how to restore', async (_, change) => {
  change()

  const { status, output } = await run(['--all'], {}, '[status]\n\tshowUntrackedFiles = no\n')

  expect(status).toBe(1)
  expect(output).toContain('uncommitted changes')
  expect(output).toContain('git checkout -- .')
  expect(strykerArgs()).toBeUndefined()
}, spawnLimit)

test.each([
  ['src', 'src/answer.ts'],
  ['a file outside src', 'vite.config.ts'],
])('it fails when Stryker leaves %s changed', async (_, file) => {
  const { status, output } = await run(['--all'], { STUB_CHANGE: file })

  expect(status).toBe(1)
  expect(output).toContain('left ui/ changed')
}, spawnLimit)

test('it removes the setup files Stryker leaves, and succeeds', async () => {
  expect((await run(['--all'], { STUB_SETUP: '1' })).status).toBe(0)
  expect(existsSync(join(repo, 'stryker-setup-12.js'))).toBe(false)
}, spawnLimit)

test.each([
  ['its exit status', { STUB_STATUS: '3' }, 3],
  ['a signal that kills it', { STUB_STATUS: 'signal' }, 1],
])('it fails with %s', async (_, env, status) => {
  expect((await run(['--all'], env)).status).toBe(status)
}, spawnLimit)

test.each(['Timeout', 'RuntimeError', 'CompileError'])('a %s mutant fails the run', async (status) => {
  const report = { files: { 'src/answer.ts': { mutants: [mutant(status), mutant('Killed')] } } }

  const { status: exit, output } = await run(['--all'], { STUB_REPORT: JSON.stringify(report) })

  expect(exit).toBe(1)
  expect(output).toContain(`src/answer.ts:7 StringLiteral: ${status}`)
}, spawnLimit)

// vitest's messages when it fails a test or hook for running out of time.
test.each([
  ['test', 'Test timed out in 5000ms.\nIf this is a long-running test, pass a timeout value as the last argument or configure it globally with "testTimeout".'],
  ['hook', 'Hook timed out in 10000ms.\nIf this is a long-running hook, pass a timeout value as the last argument or configure it globally with "hookTimeout".'],
])('a mutant killed only by a %s running out of time fails the run', async (_, reason) => {
  const report = { files: { 'src/answer.ts': { mutants: [mutant('Killed', reason), mutant('Killed')] } } }

  const { status, output } = await run(['--all'], { STUB_REPORT: JSON.stringify(report) })

  expect(status).toBe(1)
  expect(output).toContain('src/answer.ts:7 StringLiteral: Killed by a vitest timeout')
}, spawnLimit)

test('mutants with a verdict pass', async () => {
  const killedByAnAssertion = mutant('Killed', "expected 'Test timed out in 5000ms' to be 'answered'")
  const report = { files: { 'src/answer.ts': { mutants: [killedByAnAssertion, mutant('Killed'), mutant('Survived')] } } }

  expect((await run(['--all'], { STUB_REPORT: JSON.stringify(report) })).status).toBe(0)
}, spawnLimit)

describe('with git configured to diff otherwise', () => {
  const hostile =
    '[diff]\n\tnoprefix = true\n\tmnemonicPrefix = true\n\texternal = true\n[color]\n\tdiff = always\n'

  test('the lines changed are still found', async () => {
    write('src/answer.ts', 'one\nTWO\nthree\n')
    await commit('edit')

    expect((await run([base], {}, hostile)).status).toBe(0)
    expect(strykerArgs()).toBe('run mutation/stryker.config.json --mutate src/answer.ts:2-2')
  }, spawnLimit)

  test('a deleted test is still found', async () => {
    rmSync(join(repo, 'src/answer.test.ts'))
    await commit('delete a test')

    expect((await run([base], {}, hostile)).status).toBe(0)
    expect(strykerArgs()).toBe(`run mutation/stryker.config.json --mutate ${allOfSrc}`)
  }, spawnLimit)
})

test('a run that wrote no report fails, whatever an earlier one left', async () => {
  write('node_modules/.stryker-report.json', '{"files":{}}')
  write('mutation/node_modules/.bin/stryker', '#!/bin/sh\nexit 0\n')

  expect((await run(['--all'])).status).toBe(1)
}, spawnLimit)

function mutant(status: string, statusReason?: string) {
  return { status, statusReason, mutatorName: 'StringLiteral', location: { start: { line: 7 } } }
}
