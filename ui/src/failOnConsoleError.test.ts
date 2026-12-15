import { expect, test } from 'vitest'

test('a test that logs an error fails, with what it logged', () => {
  expect(() => console.error('An update to %s was not wrapped in act(...)', 'ApiStatus')).toThrow(
    'console.error: An update to ApiStatus was not wrapped in act(...)',
  )
})
