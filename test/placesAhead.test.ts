import { expect, test } from 'vitest'
import { createPlane } from '../src/saliency/plane'
import { placesAhead } from '../src/saliency/placesAhead'
import { visitOrder } from '../src/saliency/strongestPlaces'

/** 30×18 マスの 9 行目に、列ごとの強さを置く */
function strengths(byColumn: Record<number, number>) {
  const plane = createPlane(30, 18)
  for (const [x, value] of Object.entries(byColumn)) plane.data[9 * 30 + Number(x)] = value
  return plane
}
const goalAt = (x: number) => ({ left: x / 30, right: (x + 1) / 30, top: 9 / 18, bottom: 10 / 18 })
const columns = (places: ReturnType<typeof placesAhead>) => places?.map((p) => Math.floor(p.x * 30))

test('ゴールよりはっきり強い場所だけを挙げ、差が小さい場所は挙げない', () => {
  expect(columns(placesAhead(strengths({ 2: 1, 12: 0.5, 25: 0.2 }), goalAt(25)))).toEqual([2])
})

test('すぐ隣の山は、1 か所にまとめる', () => {
  expect(columns(placesAhead(strengths({ 2: 1, 4: 0.9, 12: 0.8, 25: 0.2 }), goalAt(25)))).toEqual([2, 12])
})

test('ゴールに文字らしさがなければ、比べない', () => {
  expect(placesAhead(strengths({ 2: 1 }), goalAt(25))).toBeNull()
})

test('巡る順は強い順で、弱い場所には立ち寄らない', () => {
  expect(columns(visitOrder(strengths({ 2: 0.1, 12: 0.8, 25: 1 })))).toEqual([25, 12])
})

test('何もない画面では、どこも巡らない', () => {
  expect(visitOrder(strengths({}))).toEqual([])
})
