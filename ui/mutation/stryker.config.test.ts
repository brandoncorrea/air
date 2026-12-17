import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { expect, test } from 'vitest'

// Stryker gives a mutant 1.5 times its tests' net time in the dry run, plus timeoutMS. The dry
// run has one runner and the mutants several, so on a busy machine a quick dry run sets a time
// limit that mutants that aren't hung miss. A test hung outside mutated code still fails in
// about two minutes.
test('no mutant’s time limit is under two minutes', () => {
  const { timeoutMS } = JSON.parse(readFileSync(join(import.meta.dirname, 'stryker.config.json'), 'utf8'))

  expect(timeoutMS).toBe(120_000)
})
