import { readFile } from 'node:fs/promises'
import { join } from 'node:path'

// The Content-Security-Policy that ui/nginx.conf sends with every answer.
export async function policyNginxSends(): Promise<string> {
  const nginxConf = await readFile(join(import.meta.dirname, 'nginx.conf'), 'utf8')
  const policy = nginxConf.match(/add_header Content-Security-Policy "([^"]*)" always;/)?.[1]
  if (!policy) {
    throw new Error('nginx.conf sends no Content-Security-Policy')
  }

  return policy
}
