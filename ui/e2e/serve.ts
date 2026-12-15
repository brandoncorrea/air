import { mkdtemp, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { build, preview } from 'vite'

import { policyNginxSends } from '../csp.ts'

// Builds the page and serves it under the CSP nginx sends, so that whatever the policy
// blocks fails a test here rather than in production. The tests find it at UI_URL.
export default async function serveTheBuiltPage() {
  const root = join(import.meta.dirname, '..')
  const site = await mkdtemp(join(tmpdir(), 'air-ui-e2e-'))
  await build({ root, logLevel: 'silent', build: { outDir: site, emptyOutDir: true } })
  const server = await preview({
    root,
    logLevel: 'silent',
    build: { outDir: site },
    preview: {
      host: '127.0.0.1',
      port: 0,
      headers: { 'Content-Security-Policy': await policyNginxSends() },
    },
  })
  const [url] = server.resolvedUrls?.local ?? []
  if (!url) {
    throw new Error('the built page is not being served')
  }
  process.env.UI_URL = url

  return async () => {
    await server.close()
    await rm(site, { recursive: true, force: true })
  }
}
