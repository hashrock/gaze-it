import { expect, test } from 'vitest'
import { goalOutlook } from '../src/saliency/goalOutlook'
import { createPlane } from '../src/saliency/plane'
import { visitOrder } from '../src/saliency/strongestPlaces'

/** 30×18 マスの 9 行目に、列ごとの強さを置く */
function strengths(byColumn: Record<number, number>) {
  const plane = createPlane(30, 18)
  for (const [x, value] of Object.entries(byColumn)) plane.data[9 * 30 + Number(x)] = value
  return plane
}
const columnsFrom = (first: number, last: number) => ({ left: first / 30, right: (last + 1) / 30, top: 9 / 18, bottom: 10 / 18 })
const columns = (places: { x: number }[] = []) => places.map((p) => Math.floor(p.x * 30))

test('ゴールよりはっきり見られやすい場所だけを挙げ、差が小さい場所は挙げない', () => {
  expect(columns(goalOutlook(strengths({ 2: 1, 12: 0.5, 25: 0.2 }), columnsFrom(25, 25))?.ahead)).toEqual([2])
})

test('弱い文字でも、広く囲めば見る人が増え、先に見られる場所は減る', () => {
  const list = strengths({ 2: 1, ...Object.fromEntries(Array.from({ length: 12 }, (_, i) => [15 + i, 0.2])) })
  const row = goalOutlook(list, columnsFrom(25, 25))!
  const whole = goalOutlook(list, columnsFrom(15, 26))!
  expect(whole.seenWithin3s).toBeGreaterThan(row.seenWithin3s)
  expect(columns(row.ahead)).toContain(2)
  expect(whole.ahead).toEqual([])
})

test('ゴールに文字らしさがなければ、推定しない', () => {
  expect(goalOutlook(strengths({ 2: 1 }), columnsFrom(25, 25))).toBeNull()
})

test('巡る順は強い順で、弱い場所には立ち寄らない', () => {
  expect(columns(visitOrder(strengths({ 2: 0.1, 12: 0.8, 25: 1 })))).toEqual([25, 12])
})

test('何もない画面では、どこも巡らない', () => {
  expect(visitOrder(strengths({}))).toEqual([])
})
