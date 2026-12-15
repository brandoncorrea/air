// A Playwright reporter that prints what diagnosing a failed browser test takes into the
// run's own log, where the merge check keeps it: each failed test's error context, and its
// pictures as base64 between marker lines, to cut out and decode with `base64 -d`.
// Nothing is uploaded (decisions/air-9ru.md, D1). What it prints is bounded.
import { readFileSync } from 'node:fs'
import type { Reporter, TestCase, TestResult } from '@playwright/test/reporter'

const perTestLimit = 256 * 1024
const runLimit = 1024 * 1024
const errorContextLimit = 64 * 1024

type Failure = { title: string; sections: string[] }

export default class FailureReport implements Reporter {
  private readonly failures: Failure[] = []
  private printed = 0

  onTestEnd(
    test: Pick<TestCase, 'titlePath'>,
    { status, attachments }: Pick<TestResult, 'status' | 'attachments'>,
  ): void {
    if (status !== 'failed' && status !== 'timedOut') {
      return
    }
    const sections: string[] = []
    let used = 0
    for (const attachment of attachments) {
      const content = attachment.body ?? (attachment.path ? readFileSync(attachment.path) : undefined)
      if (!content) {
        continue
      }
      const room = Math.min(perTestLimit - used, runLimit - this.printed)
      const section = attachment.contentType.startsWith('image/')
        ? pictureSection(attachment.name, attachment.contentType, content, room, perTestLimit - used === room)
        : textSection(attachment.name, content, room)
      sections.push(section)
      used += section.length
      this.printed += section.length
    }
    this.failures.push({ title: test.titlePath().filter(Boolean).join(' › '), sections })
  }

  onEnd(): void {
    for (const { title, sections } of this.failures) {
      process.stdout.write(`\n===== Failed: ${title} =====\n${sections.join('')}`)
    }
  }
}

function pictureSection(name: string, type: string, content: Buffer, room: number, testIsLimit: boolean): string {
  const encoded = content.toString('base64')
  if (encoded.length > room) {
    const limit = testIsLimit ? 'per-test limit' : 'limit for the run'

    return `omitted ${name} (${type}, ${content.length} bytes): past the ${limit}\n`
  }

  return `-----BEGIN ${name} (${type}, ${content.length} bytes)-----\n${encoded}\n-----END ${name}-----\n`
}

function textSection(name: string, content: Buffer, room: number): string {
  const limit = Math.max(0, Math.min(errorContextLimit, room))
  const shown = content.subarray(0, limit).toString()
  if (content.length <= limit) {
    return shown
  }

  return `${shown}\n${name} cut at ${limit} bytes of ${content.length}\n`
}
