import assert from 'node:assert/strict'
import test from 'node:test'
import { readFileSync } from 'node:fs'

const source = readFileSync(new URL('../view/config.vue', import.meta.url), 'utf8')

test('report config page exposes export and delivery worker switches', () => {
  for (const field of ['exportWorkerEnabled', 'deliveryWorkerEnabled']) {
    assert.match(source, new RegExp(field), `${field} is missing from the report config page`)
  }

  assert.match(source, /导出 Worker/)
  assert.match(source, /邮件投递 Worker/)
})
