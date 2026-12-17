import { defineConfig, mergeConfig } from 'vitest/config'

import viteConfig from '../vite.config.ts'

// Stryker's tests: src's alone, the only ones that import it (targets.ts counts no other as
// cover); the rest build and spawn, which slows a run on a busy machine. Only Stryker's time
// limit ends a run: one of vitest's, reached on a busy machine, would count as a kill.
export default mergeConfig(
  viteConfig,
  defineConfig({
    test: { include: ['src/**/*.{test,spec}.?(c|m)[jt]s?(x)'], testTimeout: 0, hookTimeout: 0 },
  }),
)
