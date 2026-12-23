import { copyFileSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'

const path = (value) => new URL(value, import.meta.url)
const out = path('../public/ocr/')
mkdirSync(out, { recursive: true })

// The worker receives explicit asset URLs. Replace upstream CDN defaults as
// well, so a missing option cannot send a request to the CDN.
const worker = readFileSync(path('../node_modules/tesseract.js/dist/worker.min.js'), 'utf8')
writeFileSync(new URL('worker.min.js', out), worker.replaceAll('https://cdn.jsdelivr.net/npm/', './'))
for (const core of ['tesseract-core-lstm.wasm.js', 'tesseract-core-simd-lstm.wasm.js']) {
  copyFileSync(path('../node_modules/tesseract.js-core/' + core), new URL(core, out))
}
copyFileSync(path('../node_modules/@tesseract.js-data/eng/4.0.0_best_int/eng.traineddata.gz'), new URL('eng.traineddata.gz', out))
copyFileSync(path('../node_modules/tesseract.js/LICENSE.md'), new URL('tesseract-license.txt', out))
copyFileSync(path('../node_modules/tesseract.js-core/LICENSE'), new URL('core-license.txt', out))
