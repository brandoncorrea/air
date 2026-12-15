import { mkdtemp, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { build, preview, type InlineConfig } from 'vite'

import { policyNginxSends } from '../csp.ts'

const root = join(import.meta.dirname, '..')

// The policy the bake-off rules in docs/standards/ui.md imply, narrowed to cdnjs, the one CDN
// the page uses (decisions/air-ylh.3.md, D7).
const bakeOffPolicy = [
  "default-src 'none'",
  "script-src 'unsafe-inline' https://cdnjs.cloudflare.com",
  "style-src 'unsafe-inline' https://cdnjs.cloudflare.com",
  "connect-src 'self'",
  'img-src data: blob:',
  'worker-src blob:',
].join('; ')

// Builds the app and the bake-off page, and serves each under the policy it is served
// with once deployed or published, so that whatever a policy blocks fails a test here.
// The tests find the app at UI_URL and the bake-off page at PREVIEW_URL.
export default async function serveTheBuiltPages() {
  const app = await serveBuilt({ root }, await policyNginxSends())
  // Under a path, as a published page is, so that an address that isn't relative fails.
  const bakeOff = await serveBuilt(
    { configFile: join(root, 'vite.preview.config.ts') },
    bakeOffPolicy,
    '/bake-off/',
  )
  process.env.UI_URL = app.url
  process.env.PREVIEW_URL = bakeOff.url

  return async () => {
    await Promise.all([app.close(), bakeOff.close()])
  }
}

async function serveBuilt(config: InlineConfig, policy: string, path = '/') {
  const site = await mkdtemp(join(tmpdir(), 'air-ui-e2e-'))
  await build({ ...config, logLevel: 'silent', build: { outDir: site, emptyOutDir: true } })
  const server = await preview({
    ...config,
    base: path,
    logLevel: 'silent',
    build: { outDir: site },
    preview: { host: '127.0.0.1', port: 0, headers: { 'Content-Security-Policy': policy } },
  })
  const [url] = server.resolvedUrls?.local ?? []
  if (!url) {
    throw new Error('a built page is not being served')
  }

  return {
    url,
    close: async () => {
      await server.close()
      await rm(site, { recursive: true, force: true })
    },
  }
}
