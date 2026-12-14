import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [react()],
  // Vitest empties stylesheets unless told not to.
  test: { css: true },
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
