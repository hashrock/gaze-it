import { expect, test } from 'vitest'
import { promoteUniquePeaks } from '../src/saliency/normalize'
import type { Plane } from '../src/saliency/plane'
import { visitOrder } from '../src/saliency/visitOrder'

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

test('高い山から順に巡り、近くの山と弱い山には立ち寄らない', () => {
  const row = Array<number>(30).fill(0)
  row[25] = 1
  row[23] = 0.9
  row[5] = 0.8
  row[14] = 0.1
  const map = plane(...Array.from({ length: 18 }, (_, y) => (y === 9 ? row : row.map(() => 0))))
  expect(visitOrder(map).map((p) => Math.floor(p.x * 30))).toEqual([25, 5])
})

test('目立つ場所がなければどこにも立ち寄らない', () => {
  expect(visitOrder(plane([0, 0], [0, 0]))).toEqual([])
})
