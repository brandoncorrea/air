import { defineConfig, mergeConfig } from 'vitest/config'

import viteConfig from '../vite.config.ts'

// Stryker's tests: the unit tests, without the image's, which need Docker.
export default mergeConfig(viteConfig, defineConfig({ test: { exclude: ['image.test.ts'] } }))
