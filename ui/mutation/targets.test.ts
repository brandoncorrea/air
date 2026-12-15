import { expect, test } from 'vitest'

import { mutateTargets } from './targets.ts'

// A hunk header, and the removed and added lines it counts.
function hunkOf(header: string): string {
  const [, removed = '1', added = '1'] = /^@@ -\d+(?:,(\d+))? \+\d+(?:,(\d+))? @@$/.exec(header)!

  return `${header}\n${'-line\n'.repeat(Number(removed))}${'+line\n'.repeat(Number(added))}`
}

const diffOf = (file: string, header: string) =>
  `diff --git a/${file} b/${file}\n--- a/${file}\n+++ b/${file}\n${hunkOf(header)}`

const deletionOf = (file: string) =>
  `diff --git a/${file} b/${file}\ndeleted file mode 100644\n--- a/${file}\n+++ /dev/null\n@@ -1,3 +0,0 @@\n-a\n-b\n-c\n`

test('the lines a change adds or edits in a source file are what gets mutated', () => {
  const diff = diffOf('src/answer.ts', '@@ -3,0 +4,2 @@') + diffOf('src/answer.ts', '@@ -9 +10 @@')

  expect(mutateTargets(diff)).toEqual(['src/answer.ts:4-5', 'src/answer.ts:10-10'])
})

test('a TSX source file is mutated like a TS one', () => {
  expect(mutateTargets(diffOf('src/Screen.tsx', '@@ -1 +1,3 @@'))).toEqual(['src/Screen.tsx:1-3'])
})

test('a change of ten lines or more is a range of them all', () => {
  expect(mutateTargets(diffOf('src/answer.ts', '@@ -3 +4,12 @@'))).toEqual(['src/answer.ts:4-15'])
})

test('a hunk of ten lines or more, from a line past nine, is read to its end', () => {
  const diff = diffOf('src/answer.ts', '@@ -12,11 +14,12 @@') + diffOf('src/other.ts', '@@ -3 +4 @@')

  expect(mutateTargets(diff)).toEqual(['src/answer.ts:14-25', 'src/other.ts:4-4'])
})

test('a file named like a hunk header is not one', () => {
  const diff = diffOf('src/x @@ -1 +9 @@.ts', '@@ -2 +2 @@')

  expect(mutateTargets(diff)).toEqual(['src/x @@ -1 +9 @@.ts:2-2'])
})

test('a nested source file is mutated', () => {
  expect(mutateTargets(diffOf('src/deep/inner.ts', '@@ -1 +1 @@'))).toEqual([
    'src/deep/inner.ts:1-1',
  ])
})

test('text in a changed line that looks like a hunk header is not one', () => {
  const diff = diffOf('src/answer.ts', '@@ -1 +1 @@').replace('+line', '+// @@ -1 +90 @@')

  expect(mutateTargets(diff)).toEqual(['src/answer.ts:1-1'])
})

test('an added line that looks like a file header is not one', () => {
  // The added line `++ b/src/other.ts` reads, with its `+`, as the header `+++ b/src/other.ts`.
  const diff =
    diffOf('src/answer.ts', '@@ -1 +1 @@').replace('+line', '+++ b/src/other.ts') +
    hunkOf('@@ -7 +7 @@')

  expect(mutateTargets(diff)).toEqual(['src/answer.ts:1-1', 'src/answer.ts:7-7'])
})

test('a removed line that looks like a file header is not one', () => {
  // The removed line `-- a/src/other.ts` reads, with its `-`, as the header `--- a/src/other.ts`.
  const diff =
    diffOf('src/answer.ts', '@@ -1,2 +1 @@').replace('-line', '--- a/src/other.ts') +
    hunkOf('@@ -7 +7 @@')

  expect(mutateTargets(diff)).toEqual(['src/answer.ts:1-1', 'src/answer.ts:7-7'])
})

test('a hunk’s no-newline note is not a changed line', () => {
  // The note comes between the removed line and the added one, which looks like a header.
  const diff =
    diffOf('src/answer.ts', '@@ -1 +1 @@').replace(
      /-line\n\+line\n/,
      '-line\n\\ No newline at end of file\n+++ b/src/other.ts\n',
    ) + hunkOf('@@ -7 +7 @@')

  expect(mutateTargets(diff)).toEqual(['src/answer.ts:1-1', 'src/answer.ts:7-7'])
})

test('lines a change only deletes leave nothing to mutate', () => {
  expect(mutateTargets(diffOf('src/answer.ts', '@@ -4,2 +3,0 @@'))).toEqual([])
})

test('a source file the change deletes is not mutated', () => {
  expect(mutateTargets(deletionOf('src/answer.ts'))).toEqual([])
})

// A change that only weakens a test touches no line of src, and a test may cover any of it.
test.each([
  ['changed', diffOf('src/Screen.test.tsx', '@@ -5 +5 @@')],
  ['added', diffOf('src/answer.test.ts', '@@ -0,0 +1,3 @@')],
  ['deleted', deletionOf('src/answer.test.ts')],
  [
    'moved away',
    deletionOf('src/answer.test.ts') + diffOf('e2e/answer.test.ts', '@@ -0,0 +1 @@'),
  ],
])('a test %s has all of src mutated, in place of any lines', (_, diff) => {
  expect(mutateTargets(diff + diffOf('src/other.ts', '@@ -1 +1 @@'))).toBe('all')
})

test.each(['src/café.ts', 'src/my answer.ts'])('a source file named %s is mutated', (name) => {
  // Git ends the path of a name with a space in the header with a tab.
  const diff = diffOf(name, '@@ -1 +1 @@').replaceAll(`${name}\n`, `${name}\t\n`)

  expect(mutateTargets(diff)).toEqual([`${name}:1-1`])
})

test('a path git quotes is an error, not a file that is skipped', () => {
  const diff = diffOf('src/a.ts', '@@ -1 +1 @@').replace('+++ b/src/a.ts', '+++ "b/src/tab\\there.ts"')

  expect(() => mutateTargets(diff)).toThrow('+++ "b/src/tab\\there.ts"')
})

test('a path with a comma is an error, as Stryker would split it into two', () => {
  expect(() => mutateTargets(diffOf('src/a,b.ts', '@@ -1 +1 @@'))).toThrow('src/a,b.ts')
})

test('a quoted path before the change is an error too', () => {
  const diff = diffOf('src/a.ts', '@@ -1 +1 @@').replace('--- a/src/a.ts', '--- "a/src/tab\\there.ts"')

  expect(() => mutateTargets(diff)).toThrow('--- "a/src/tab')
})

test.each(['src/answer.spec.ts', 'src/Screen.spec.tsx', 'src/answer.test.mts', 'src/answer.spec.cjs'])(
  'a change to %s, which vitest runs as a test, has all of src mutated',
  (file) => {
    expect(mutateTargets(diffOf(file, '@@ -5 +5 @@'))).toBe('all')
  },
)

test.each([
  'src/App.css',
  'src/vite-env.d.ts',
  'src/answer.ts.md',
  'src/answer.test.ts.snap',
  'src/basemap/land.json',
  'e2e/src/answer.ts',
  'e2e/src/answer.test.ts',
  'e2e/map.spec.ts',
  'vite.config.ts',
  'mutation/targets.ts',
])('%s is not mutated', (file) => {
  expect(mutateTargets(diffOf(file, '@@ -1 +1 @@'))).toEqual([])
})
