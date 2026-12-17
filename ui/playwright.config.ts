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
  // On a Mac already busier than its cores, more browsers at once only draw each map more slowly:
  // run in turn, Playwright's default of five took a test up to 32 s and two up to 12 s, in about
  // the same time overall. GitHub's runner runs two (decisions/air-js5.md, D1).
  workers: 2,
  // A test opens the map up to three times, which took past Playwright's 30 s beside 16 busy loops.
  // With other projects' browser suites beside them too, six tests ran out of these two minutes
  // (decisions/air-js5.md, D3, D6).
  timeout: 120_000,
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
