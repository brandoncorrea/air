import { execFileSync } from 'node:child_process'
import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'

// Stryker's instrumentation, or the `// @ts-nocheck` it adds when it types nothing.
const instrumented = /\bstry(?:NS|Cov)_|__stryker__|^\/\/ @ts-nocheck$/m

// The files in dir that a Stryker run cut short left behind, apart from those in mutation/,
// which is where its own code lives. Only files git could commit are looked at, so what
// .gitignore leaves out, like node_modules and dist, is not.
export function strykerLeftovers(dir: string): string[] {
  const files = execFileSync(
    'git',
    ['ls-files', '--cached', '--others', '--exclude-standard', '-z', '--', '.'],
    { cwd: dir, encoding: 'utf8' },
  )
    .split('\0')
    .filter((file) => !file.startsWith('mutation/') && existsSync(join(dir, file)))

  return files.filter(
    (file) => /(?:^|\/)stryker-setup-/.test(file) || leftOver(join(dir, file)),
  )
}

function leftOver(file: string): boolean {
  return /\.[cm]?[jt]sx?$/.test(file) && instrumented.test(readFileSync(file).toString())
}
