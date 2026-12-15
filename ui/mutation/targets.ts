// What vitest runs, by its default include pattern.
const testFile = /^src\/.*\.(?:test|spec)\.[cm]?[jt]sx?$/
const sourceFile = /^src\/.*(?<!\.d)\.tsx?$/
const hunkHeader = /^@@ -\d+(?:,(\d+))? \+(\d+)(?:,(\d+))? @@/

// What Stryker mutates for a unified diff with no context lines and the prefixes a/ and b/
// (git diff -U0 --relative): the lines a change adds or edits in a source file, or 'all' of
// src when a test under it changes, however it changes: a change that only weakens a test,
// or deletes it, touches no line of the source, and a test may cover any of it.
export function mutateTargets(diff: string): string[] | 'all' {
  const ranges: string[] = []
  // The paths before and after, from the `---` and `+++` lines of the file's header. A
  // file added or deleted has `/dev/null` for one, which names no file under src.
  // Stryker disable next-line StringLiteral: a header sets it before any hunk reads it.
  let before = ''
  // Stryker disable next-line StringLiteral: as above.
  let after = ''
  // The lines of the hunk still to read, by its counts, so that none can be taken for a header.
  let unread = 0

  for (const line of diff.split('\n')) {
    if (unread > 0) {
      if (!line.startsWith('\\')) unread--
      continue
    }
    if (line.startsWith('--- ')) before = pathIn(line)
    if (line.startsWith('+++ ')) after = pathIn(line)

    const hunk = hunkHeader.exec(line)
    if (!hunk) continue

    if (testFile.test(before) || testFile.test(after)) return 'all'

    const added = Number(hunk[3] ?? 1)
    unread = Number(hunk[1] ?? 1) + added
    if (added > 0 && sourceFile.test(after)) {
      const start = Number(hunk[2])
      ranges.push(`${after}:${start}-${start + added - 1}`)
    }
  }

  return ranges
}

// The path in a `--- a/<path>` or `+++ b/<path>` line. Git ends one with a tab when the name
// has a space. A name git quotes, with a tab or a quote in it, and one with a comma, which
// Stryker's --mutate would split in two, can't be passed on: failing is safer than a file
// that goes unmutated.
function pathIn(header: string): string {
  if (header.startsWith('--- "') || header.startsWith('+++ "') || header.includes(',')) {
    throw new Error(`can’t pass on a path git quotes or with a comma: ${header}`)
  }

  return header.slice('--- a/'.length).split('\t')[0]!
}
