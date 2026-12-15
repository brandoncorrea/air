import { format } from 'node:util'
import { beforeEach, vi } from 'vitest'

// React reports an update outside act(...) only by console.error, which no test would see.
beforeEach(() => {
  vi.spyOn(console, 'error').mockImplementation((...message) => {
    throw new Error(`console.error: ${format(...message)}`)
  })
})
