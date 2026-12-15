import { join } from 'node:path'
import { defineConfig, type Plugin } from 'vite'

// The bake-off page, built into preview/dist as docs/standards/ui.md says a bake-off is:
// one page holding its own script and styles, beside the data files it loads.
export default defineConfig({
  root: join(import.meta.dirname, 'preview'),
  // Every address relative, as the page is served under a path no one knows in advance.
  base: './',
  plugins: [inlineScriptAndStyles()],
  build: {
    // Read whole before it is published.
    minify: false,
    modulePreload: false,
    assetsDir: '',
    // Data files stay files of their own, never data: URIs.
    assetsInlineLimit: 0,
    rolldownOptions: { output: { assetFileNames: '[name][extname]' } },
  },
})

// Puts the page's own script and styles inside it: a bake-off page loads no script or
// style of its own from a file.
function inlineScriptAndStyles(): Plugin {
  return {
    name: 'inline-script-and-styles',
    enforce: 'post',
    generateBundle(_, bundle) {
      const page = bundle['index.html']
      if (page?.type !== 'asset') {
        throw new Error('the bake-off page has no index.html')
      }
      const inlined = (name: string) => {
        const file = bundle[name]
        delete bundle[name]
        return file?.type === 'chunk' ? file.code : String(file?.source)
      }

      page.source = String(page.source)
        .replace(
          /<script type="module" crossorigin src="\.\/([^"]+)"><\/script>/,
          (_tag, name: string) => `<script type="module">\n${inlined(name)}</script>`,
        )
        .replace(
          /<link rel="stylesheet" crossorigin href="\.\/([^"]+)">/,
          (_tag, name: string) => `<style>\n${inlined(name)}</style>`,
        )
    },
  }
}
