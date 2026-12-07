import assert from 'node:assert/strict'
import test from 'node:test'

import { toDoc } from './doc.js'

test('opens external links in an isolated browser tab', () => {
  const calls = []
  globalThis.window = {
    open: (...args) => calls.push(args)
  }

  try {
    toDoc('https://github.com/kumo-group/koauth/')
    assert.deepEqual(calls, [
      ['https://github.com/kumo-group/koauth/', '_blank', 'noopener,noreferrer']
    ])
  } finally {
    delete globalThis.window
  }
})
