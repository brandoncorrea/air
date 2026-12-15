import { defineConfig, devices } from '@playwright/test'

export default defineConfig({
  testDir: 'e2e',
  globalSetup: './e2e/serve.ts',
  forbidOnly: true,
  fullyParallel: true,
  use: { baseURL: process.env.UI_URL },
  projects: [
    {
      name: 'phone',
      use: {
        ...devices['Pixel 7'],
        // The same software WebGL everywhere, GPU or none, so a map draws alike on every machine.
        launchOptions: { args: ['--use-angle=swiftshader', '--enable-unsafe-swiftshader'] },
      },
    },
  ],
})
