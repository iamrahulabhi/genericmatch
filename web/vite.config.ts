import { defineConfig } from 'vite'
import sources from '../data/sources.json'

const credits = Object.fromEntries(Object.entries(sources).map(([key, source]) => [
  key, {
    publisher: source.publisher,
    source_url: source.source_url,
    last_updated: source.last_updated,
    download_date: source.download_date,
  }
]))

export default defineConfig(({ command }) => ({
  base: command === 'build' ? process.env.PAGES_BASE_PATH || '/genericmatch/' : '/',
  define: {
    __SOURCE_CREDITS__: JSON.stringify(credits),
  },
}))
