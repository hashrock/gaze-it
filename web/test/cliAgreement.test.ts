import { readFileSync } from 'node:fs'
import { gunzipSync } from 'node:zlib'
import { expect, test } from 'vitest'
import { estimateAttention } from '../src/saliency/attention'
import { goalOutlook } from '../src/saliency/goalOutlook'
import { computeSaliency } from '../src/saliency/saliency'
import { visitOrder } from '../src/saliency/strongestPlaces'

const TESTDATA = new URL('../../cli/gaze-it/testdata/', import.meta.url)
const GOALS = {
  save: { left: 0.825, top: 0.889, right: 0.917, bottom: 0.938 },
  fields: { left: 0.206, top: 0.236, right: 0.594, bottom: 0.653 },
  blank: { left: 0.625, top: 0.622, right: 0.681, bottom: 0.711 },
}

test('CLI(Go)と同じ画像から、同じ結果を出す', async () => {
  const rgb = gunzipSync(readFileSync(new URL('screen-640x400.rgb.gz', TESTDATA)))
  const image = { width: 640, height: 400, data: new Uint8ClampedArray(640 * 400 * 4).fill(255) }
  for (let i = 0; i < 640 * 400; i++) image.data.set(rgb.subarray(i * 3, i * 3 + 3), i * 4)
  const attention = estimateAttention(image)
  const expected = {
    attention: [...attention.data].map((v) => Number(v.toFixed(6))),
    salience: [...computeSaliency(image).total.data].map((v) => Number(v.toFixed(6))),
    visitOrder: visitOrder(attention),
    goals: Object.entries(GOALS).map(([name, area]) => ({ name, area, outlook: goalOutlook(attention, area) })),
  }
  await expect(JSON.stringify(expected) + '\n').toMatchFileSnapshot('../../cli/gaze-it/testdata/expected.json')
})
