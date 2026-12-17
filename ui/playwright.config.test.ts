import { expect, test } from 'vitest'
import config from './playwright.config.ts'

test('the browser tests run in two browsers at a time', () => {
  expect(config.workers).toBe(2)
})

test('a browser test may take two minutes', () => {
  expect(config.timeout).toBe(120_000)
})
