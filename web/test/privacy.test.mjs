import assert from 'node:assert/strict'
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { spawnSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { gzipSync } from 'node:zlib'
import { test } from 'node:test'
import { auditDirectory, unexpectedDomains } from '../scripts/check-domains.mjs'

test('permits local assets and known attribution links; identifies unlisted hosts', () => {
  const cases = [
    ['/genericmatch/assets/local.js https://tile.openstreetmap.org/1/2/3.png', []],
    ['https://www.w3.org/2000/svg https://www.google.com/maps/dir/', []],
    ['//www.kaggle.com/datasets/example', []],
    ["img-src 'self' https://tile.openstreetmap.org; worker-src 'self'", []],
    ['https://new.example/api wss://socket.example', ['new.example', 'socket.example']],
    ['//tile.openstreetmap.org.example/tiles', ['tile.openstreetmap.org.example']],
    [String.raw`https:\/\/tracker.example/ https:\u002f\u002fother.example/`, ['other.example', 'tracker.example']],
    ['https&colon;&sol;&sol;collector.example/', ['collector.example']],
  ]
  for (const [contents, expected] of cases) assert.deepEqual(unexpectedDomains(contents), expected)
})

test('fails the build check for an unlisted domain in a compressed catalogue', t => {
  const root = mkdtempSync(join(tmpdir(), 'genericmatch-domains-'))
  t.after(() => rmSync(root, { recursive: true, force: true }))
  writeFileSync(join(root, 'index.html'), '<main>Local app</main>')
  const script = fileURLToPath(new URL('../scripts/check-domains.mjs', import.meta.url))
  const run = () => spawnSync(process.execPath, [script, root], { encoding: 'utf8' })
  assert.equal(run().status, 0)
  writeFileSync(join(root, 'index.json.gz'), gzipSync('{"source_url":"https://unreviewed.example/data"}'))
  const rejected = run()
  assert.equal(rejected.status, 1)
  assert.match(rejected.stderr, /index\.json\.gz: unreviewed\.example/)
})

test('accepts the Go runtime diagnostic only in WASM and still audits every other URL', t => {
  const root = mkdtempSync(join(tmpdir(), 'genericmatch-wasm-audit-'))
  t.after(() => rmSync(root, { recursive: true, force: true }))
  const runtimeDiagnostic = 'https://go.dev/doc/godebug#go-1'
  const header = Buffer.from([0, 97, 115, 109, 1, 0, 0, 0])
  const wasm = Buffer.concat([header, Buffer.from(runtimeDiagnostic + ' https://other.example/')])
  writeFileSync(join(root, 'engine.wasm'), wasm)
  writeFileSync(join(root, 'engine.wasm.gz'), gzipSync(wasm))
  writeFileSync(join(root, 'app.js'), runtimeDiagnostic)
  writeFileSync(join(root, 'other.wasm'), runtimeDiagnostic)
  assert.deepEqual(auditDirectory(root).sort(), [
    join(root, 'app.js') + ': go.dev',
    join(root, 'engine.wasm.gz') + ': other.example',
    join(root, 'engine.wasm') + ': other.example',
    join(root, 'other.wasm') + ': go.dev',
  ].sort())
})

test('keeps medicine inputs out of native form submissions and safety outside match-only results', () => {
  const page = readFileSync(new URL('../index.html', import.meta.url), 'utf8')
  for (const id of ['brand-search', 'prescription-input', 'locator-pin']) {
    const field = page.match(new RegExp(`<(?:input|textarea)\\b[^>]*id="${id}"[^>]*>`))?.[0]
    assert.ok(field)
    assert.doesNotMatch(field, /\sname\s*=/i)
  }
  const safety = 'Confirm with your doctor or pharmacist before switching.'
  const result = page.match(/<section id="result"[^>]*>([\s\S]*?)<\/section>/)?.[1]
  const summary = page.match(/<section id="prescription-summary"[^>]*>([\s\S]*?)<\/section>/)?.[1]
  assert.ok(result?.slice(result.lastIndexOf('</div>')).includes(safety))
  assert.ok(summary?.includes(safety))
  assert.match(page, /href="\.\/about\.html"/)
})
