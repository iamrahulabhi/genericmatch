import { fileURLToPath } from 'node:url'
import { defineConfig, loadEnv } from 'vite'
import sources from '../data/sources.json'
import demoSources from '../testdata/ci/sources.json'

const credits = Object.fromEntries(Object.entries(sources).map(([key, source]) => [
  key, {
    publisher: source.publisher,
    source_url: source.source_url,
    last_updated: source.last_updated,
    download_date: source.download_date,
  }
]))

const policy = [
  "default-src 'none'", "script-src 'self' 'wasm-unsafe-eval'", "worker-src 'self'",
  "connect-src 'self'", "style-src 'self'", "img-src 'self' data: https://tile.openstreetmap.org",
  "base-uri 'none'", "form-action 'none'",
].join('; ')

export default defineConfig(({ command, mode }) => {
  const env = loadEnv(mode, process.cwd())
  return {
    base: command === 'build' ? process.env.PAGES_BASE_PATH || '/genericmatch/' : '/',
    define: {
      __SOURCE_CREDITS__: JSON.stringify(env.VITE_CATALOGUE_MODE === 'demo' ? demoSources : credits),
    },
    build: {
      rollupOptions: {
        input: {
          index: fileURLToPath(new URL('index.html', import.meta.url)),
          about: fileURLToPath(new URL('about.html', import.meta.url)),
        },
      },
    },
    plugins: [{
      name: 'local-ocr-defaults',
      renderChunk(code) {
        return code.includes('https://cdn.jsdelivr.net/npm/tesseract.js@')
          ? code.replaceAll('https://cdn.jsdelivr.net/npm/tesseract.js@', './tesseract.js@')
          : null
      },
    }, {
      name: 'production-content-security-policy',
      apply: 'build',
      transformIndexHtml() {
        return [{
          tag: 'meta',
          attrs: { 'http-equiv': 'Content-Security-Policy', content: policy },
          injectTo: 'head-prepend',
        }]
      },
    }],
  }
})
