import { expect, test } from 'vitest'
import { promoteUniquePeaks } from '../src/saliency/normalize'
import type { Plane } from '../src/saliency/plane'

const plane = (...rows: number[][]): Plane => ({
  width: rows[0].length,
  height: rows.length,
  data: Float32Array.from(rows.flat()),
})

test('平らにつながった山は 1 つと数え、上下反転しても同じ結果になる', () => {
  const rows = [
    [1, 0, 1],
    [1, 1, 1],
  ]
  expect(promoteUniquePeaks(plane(...rows))).toEqual(plane(...rows))
  expect(promoteUniquePeaks(plane(...rows.toReversed()))).toEqual(plane(...rows.toReversed()))
})

test('高い山の中腹にある平らな場所は山と数えない', () => {
  const slope = plane([1, 0.5, 0.5, 0.5])
  expect(promoteUniquePeaks(slope)).toEqual(slope)
})
