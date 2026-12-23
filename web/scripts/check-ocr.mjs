import { readFile } from 'node:fs/promises'
import { fileURLToPath } from 'node:url'
import { createWorker, OEM, PSM } from 'tesseract.js'
import { ocrQueries } from '../src/ocr-candidates.ts'

const fixtureDir = new URL('../../testdata/ocr/', import.meta.url)
const samples = JSON.parse(await readFile(new URL('samples.json', fixtureDir), 'utf8'))
const worker = await createWorker('eng', OEM.LSTM_ONLY, {
  langPath: fileURLToPath(new URL('../node_modules/@tesseract.js-data/eng/4.0.0_best_int', import.meta.url)),
  cacheMethod: 'none',
})
let recognized = 0
try {
  await worker.setParameters({ tessedit_pageseg_mode: PSM.SPARSE_TEXT })
  for (const { file, expected } of samples) {
    const image = await readFile(new URL(file, fixtureDir))
    const { data } = await worker.recognize(image)
    const detected = ocrQueries(data.text).includes(expected)
    recognized += Number(detected)
    console.log(`${file}: ${detected ? 'recognized' : 'missed'} (${expected})`)
  }
} finally {
  await worker.terminate()
}
console.log(`Recognized ${recognized}/${samples.length} synthetic strip images.`)
if (recognized !== samples.length) process.exitCode = 1
