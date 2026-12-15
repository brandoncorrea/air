import { defineConfig, devices } from '@playwright/test'

// The same software WebGL everywhere, GPU or none, so a map draws alike on every machine.
// The page is rasterized on the CPU: through SwiftShader, an edge could draw a shade apart
// from one load to the next, and tests compare two loads (decisions/air-sgi.md, D1).
const launchOptions = {
  args: ['--use-angle=swiftshader', '--enable-unsafe-swiftshader', '--disable-gpu-rasterization'],
}

export default defineConfig({
  testDir: 'e2e',
  globalSetup: './e2e/serve.ts',
  forbidOnly: true,
  // On GitHub, what a failed test needs goes into the run's log, which is all the merge check
  // keeps (decisions/air-9ru.md, D1).
  reporter: process.env.CI ? [['dot'], ['./failure-report.ts']] : 'dot',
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
