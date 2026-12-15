import type { PlaywrightTestConfig } from '@playwright/test'
import config from './playwright.config.ts'

type Project = NonNullable<PlaywrightTestConfig['projects']>[number]

// The browsers the projects run in, as Playwright picks one: browserName, else the device's
// type, else chromium.
export function browsersOf(projects: Project[]): string[] {
  const names = projects.map(({ use }) => use?.browserName ?? use?.defaultBrowserType ?? 'chromium')

  return [...new Set(names)].sort()
}

// CI installs these: `playwright install --with-deps $(node browsers.ts)`.
if (import.meta.main) {
  console.log(browsersOf(config.projects ?? []).join(' '))
}
