import react from '@vitejs/plugin-react'
import { configDefaults, defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [react()],
  // MapLibre alone is past Vite's default of 500 kB, so warn only past what the map needs.
  build: { chunkSizeWarningLimit: 1400 },
  test: {
    // Vitest empties stylesheets unless told not to.
    css: true,
    setupFiles: ['src/failOnConsoleError.ts'],
    // Playwright runs these.
    exclude: [...configDefaults.exclude, 'e2e/**'],
  },
  server: {
    // Same-origin in dev, so air need not allow localhost across origins.
    proxy: {
      '^/api/': {
        target: process.env.AIR_URL || 'http://localhost:8080',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api/, ''),
      },
    },
  },
})
