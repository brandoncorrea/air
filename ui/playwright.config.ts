import { defineConfig, devices } from '@playwright/test'

// The same software WebGL everywhere, GPU or none, so a map draws alike on every machine.
const launchOptions = { args: ['--use-angle=swiftshader', '--enable-unsafe-swiftshader'] }

export default defineConfig({
  testDir: 'e2e',
  globalSetup: './e2e/serve.ts',
  forbidOnly: true,
  fullyParallel: true,
  use: { baseURL: process.env.UI_URL },
  projects: [
    {
      name: 'phone',
      testIgnore: '*.wide.spec.ts',
      use: { ...devices['Pixel 7'], launchOptions },
    },
    {
      name: 'wide',
      testMatch: '*.wide.spec.ts',
      use: { ...devices['Desktop Chrome'], launchOptions },
    },
  ],
})
