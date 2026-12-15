import { mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'

import type { TestResult } from '@playwright/test/reporter'

import FailureReport from './failure-report.ts'


type Attachment = TestResult['attachments'][number]

let dir: string
let log: string

beforeEach(() => {
  dir = mkdtempSync(join(tmpdir(), 'failure-report-'))
  log = ''
  vi.spyOn(process.stdout, 'write').mockImplementation((text) => {
    log += text
    return true
  })
})

afterEach(() => {
  vi.restoreAllMocks()
  rmSync(dir, { recursive: true, force: true })
})

function run(tests: { title: string; status: TestResult['status']; attachments: Attachment[] }[]): string {
  const report = new FailureReport()
  for (const { title, status, attachments } of tests) {
    report.onTestEnd({ titlePath: () => ['', 'phone', 'map.spec.ts', title] }, { status, attachments })
  }
  report.onEnd()

  return log
}

function errorContext(text: string): Attachment {
  const path = join(dir, 'error-context.md')
  writeFileSync(path, text)

  return { name: 'error-context', contentType: 'text/markdown', path }
}

const picture = (name: string, bytes: string): Attachment => ({
  name,
  contentType: 'image/png',
  body: Buffer.from(bytes),
})

test('a run whose tests all pass prints nothing', () => {
  const output = run([{ title: 'draws', status: 'passed', attachments: [picture('a', 'x')] }])

  expect(output).toBe('')
})

test('a failed test prints its error context and its pictures, base64 between markers', () => {
  const output = run([
    {
      title: 'draws',
      status: 'failed' as const,
      attachments: [errorContext('# Page snapshot\n'), picture('pixels at center', 'abc')],
    },
  ])

  expect(output).toContain('phone › map.spec.ts › draws')
  expect(output).toContain('# Page snapshot\n')
  expect(output).toMatch(
    /-----BEGIN pixels at center \(image\/png, 3 bytes\)-----\nYWJj\n-----END pixels at center-----/,
  )
})

test('a timed-out test is reported as a failed one is', () => {
  const output = run([{ title: 'draws', status: 'timedOut', attachments: [errorContext('hung')] }])

  expect(output).toContain('hung')
})

test('a skipped or interrupted test prints nothing', () => {
  const output = run([
    { title: 'a', status: 'skipped', attachments: [errorContext('x')] },
    { title: 'b', status: 'interrupted', attachments: [errorContext('y')] },
  ])

  expect(output).toBe('')
})

test('a picture that would take a test past its share is named and left out, with its size', () => {
  const big = 'x'.repeat(200 * 1024)
  const output = run([
    {
      title: 'draws',
      status: 'failed' as const,
      attachments: [picture('small', 'abc'), picture('big', big), picture('after', 'def')],
    },
  ])

  expect(output).toContain('-----BEGIN small')
  expect(output).toContain(`omitted big (image/png, ${big.length} bytes): past the per-test limit`)
  expect(output).toContain('-----BEGIN after')
})

test('error context longer than a test may print is cut, and says so', () => {
  const output = run([
    { title: 'draws', status: 'failed', attachments: [errorContext('y'.repeat(100 * 1024))] },
  ])

  expect(output).toContain(`${'y'.repeat(65536)}\nerror-context cut at 65536 bytes of 102400\n`)
  expect(output).not.toContain('y'.repeat(65537))
})

test('past the limit for the whole run, a failed test names its pictures and prints none', () => {
  const half = 'x'.repeat(100 * 1024)
  const tests = Array.from({ length: 12 }, (_, index) => ({
    title: `t${index}`,
    status: 'failed' as const,
    attachments: [picture('shot', half)],
  }))

  const output = run(tests)

  expect(output.match(/-----BEGIN shot/g)).toHaveLength(7)
  expect(output).toContain(`omitted shot (image/png, ${half.length} bytes): past the limit for the run`)
})

test('error contexts too many to print whole stop at the limit for the run', () => {
  const tests = Array.from({ length: 19 }, (_, index) => ({
    title: `t${index}`,
    status: 'failed' as const,
    attachments: [errorContext('q'.repeat(64 * 1024))],
  }))

  const output = run(tests)

  expect(output.match(/q/g)).toHaveLength(1024 * 1024)
  expect(output).toContain('error-context cut at 0 bytes of 65536')
})

test('error context a test prints is held to its limit, whole contexts and pictures alike', () => {
  const output = run([
    {
      title: 'draws',
      status: 'failed',
      attachments: Array.from({ length: 5 }, () => errorContext('q'.repeat(64 * 1024))),
    },
  ])

  expect(output.match(/q/g)).toHaveLength(256 * 1024)
})

test('a picture that just fits its test is printed, and one byte more is not', () => {
  const output = run([
    { title: 'a', status: 'failed', attachments: [{ ...picture('fits', ''), body: Buffer.alloc(196608) }] },
    { title: 'b', status: 'failed', attachments: [{ ...picture('over', ''), body: Buffer.alloc(196609) }] },
  ])

  expect(output).toContain('-----BEGIN fits')
  expect(output).toContain('omitted over')
})

test('an attachment with neither a body nor a file is left out', () => {
  const output = run([
    {
      title: 'draws',
      status: 'failed',
      attachments: [{ name: 'trace', contentType: 'application/zip' }, errorContext('ctx')],
    },
  ])

  expect(output).toBe('\n===== Failed: phone › map.spec.ts › draws =====\nctx')
})

test('a test prints its title, its pictures and its context in the order attached', () => {
  const output = run([
    { title: 'draws', status: 'failed', attachments: [picture('a', 'abc'), errorContext('ctx')] },
  ])

  expect(output).toBe(
    '\n===== Failed: phone › map.spec.ts › draws =====\n' +
      '-----BEGIN a (image/png, 3 bytes)-----\nYWJj\n-----END a-----\nctx',
  )
})

test('error context that is exactly its limit is printed whole, with no cut noted', () => {
  const output = run([
    { title: 'draws', status: 'failed', attachments: [errorContext('q'.repeat(64 * 1024))] },
  ])

  expect(output).not.toContain('cut at')
})
