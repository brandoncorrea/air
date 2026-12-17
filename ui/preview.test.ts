import { mkdtemp, readdir, readFile, rm } from 'node:fs/promises'
import { homedir, tmpdir } from 'node:os'
import { join } from 'node:path'
import { build } from 'vite'
import { afterAll, beforeAll, expect, test } from 'vitest'

// The rules of a bake-off page, from docs/standards/ui.md, checked on what it builds.

const root = import.meta.dirname
const maxFileBytes = 100 * 1024
let site: string

// A vite build, which took up to 11 s on a busy Mac, past vitest's 10 s for a hook (air-b6v).
beforeAll(async () => {
  site = await mkdtemp(join(tmpdir(), 'air-bake-off-'))
  await build({
    configFile: join(root, 'vite.preview.config.ts'),
    logLevel: 'silent',
    build: { outDir: site, emptyOutDir: true },
  })
}, 60_000)

afterAll(() => rm(site, { recursive: true, force: true }))

test('the page is a whole document', async () => {
  expect(await page()).toMatch(/^<!DOCTYPE html>\n<html[\s\S]*<\/html>\n$/)
})

test('the page’s title is followed by what it is, in 2 to 4 sentences under 600 characters', async () => {
  const description = (await page()).match(
    /<\/title>\s*<meta name="claude:search" content="([^"]*)" \/>/,
  )?.[1]
  const sentences = description?.split(/(?<=\.)\s+/) ?? []

  expect(description?.length).toBeLessThan(600)
  expect(sentences.length).toBeGreaterThanOrEqual(2)
  expect(sentences.length).toBeLessThanOrEqual(4)
})

test('beside the page are only the data files it loads', async () => {
  const names = (await builtFiles()).map(({ name }) => name)

  expect(names.filter((name) => name !== 'index.html' && !name.endsWith('.json'))).toEqual([])
})

test('each of the page’s files is 100 KB or less', async () => {
  const files = await builtFiles()

  expect(files.filter(({ text }) => Buffer.byteLength(text) > maxFileBytes)).toEqual([])
})

test('the page draws with the app’s own mapStyle, in a script left unminified', async () => {
  expect(await page()).toContain('function mapStyle(look, baseMap, features)')
})

// Vite's polyfill fetches what a preload link names, which a reader must clear first.
test('the page’s script holds no module-preload polyfill', async () => {
  expect(await page()).not.toContain('modulepreload')
})

test('the page holds no path on the machine that built it', async () => {
  const files = await builtFiles()

  const machinePaths = [root, homedir()]
  expect(files.filter(({ text }) => machinePaths.some((path) => text.includes(path)))).toEqual([])
})

test('the page opens no dialog or window, which its sandboxed frame blocks', async () => {
  expect(await page()).not.toMatch(/\b(alert|confirm|prompt)\(|window\.open\b/)
})

function page(): Promise<string> {
  return readFile(join(site, 'index.html'), 'utf8')
}

async function builtFiles(): Promise<{ name: string; text: string }[]> {
  const names = await readdir(site, { recursive: true })

  return Promise.all(
    names.map(async (name) => ({ name, text: await readFile(join(site, name), 'utf8') })),
  )
}
