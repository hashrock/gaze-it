import { expect, test } from 'vitest'
import { measureTarget } from '../src/gaze/measure'
import { nextFixationWeights, simulate, type Point } from '../src/gaze/simulate'
import { createPlane } from '../src/saliency/plane'

const uniform = createPlane(40, 30)
uniform.data.fill(1)

const settings = { visibleRange: 0.2, revisitInhibition: 1, fixations: 10, trials: 200, seed: 1 }
const center: Point = { x: 0.5, y: 0.5 }

const distance = (a: Point, b: Point) => Math.hypot((a.x - b.x) * 40, (a.y - b.y) * 30)
const average = (values: number[]) => values.reduce((a, b) => a + b, 0) / values.length

test('同じシードは同じ経路、違うシードと違う試行は違う経路', () => {
  const paths = simulate(uniform, center, settings)
  expect(simulate(uniform, center, settings)).toEqual(paths)
  expect(simulate(uniform, center, { ...settings, seed: 2 })[0]).not.toEqual(paths[0])
  expect(paths[1]).not.toEqual(paths[0])
})

test('最初の注視は開始位置の近くに集まる', () => {
  const [left, right] = [0.1, 0.9].map((x) =>
    average(simulate(uniform, { x, y: 0.5 }, settings).map((path) => path[1].x)),
  )
  expect(left).toBeLessThan(0.4)
  expect(right).toBeGreaterThan(0.6)
})

test('再注視抑制があると、直前の位置に留まりにくい', () => {
  const stays = (revisitInhibition: number) =>
    average(
      simulate(uniform, center, { ...settings, revisitInhibition }).map(
        (path) => path.slice(1).filter((p, i) => distance(p, path[i]) < 2).length,
      ),
    )
  expect(stays(1)).toBeLessThan(stays(0) / 2)
})

test('抑制は古い注視ほど弱い', () => {
  const visited = { x: 20.5 / 40, y: 5.5 / 30 }
  const elsewhere = { x: 20.5 / 40, y: 25.5 / 30 }
  const weightAtVisited = (pause: number) => {
    const path = [visited, ...Array<Point>(pause).fill(elsewhere)]
    return nextFixationWeights(uniform, path, settings).data[5 * 40 + 20]
  }
  expect(weightAtVisited(1)).toBeLessThan(weightAtVisited(5))
  expect(weightAtVisited(5)).toBeLessThan(weightAtVisited(10))
})

test('目立つ場所がなければ注視は進まない', () => {
  expect(simulate(createPlane(40, 30), center, settings)[0]).toEqual([center])
})

test('届かなかった試行を数え、領域外と距離の平均からも除かない', () => {
  const inside = { x: 0.9, y: 0.5 }
  const outside = { x: 0.1, y: 0.5 }
  const report = measureTarget(
    [
      [outside, inside, outside],
      [outside, outside, outside],
    ],
    { x: 0.8, y: 0.4, width: 0.2, height: 0.2 },
    2,
    { width: 100, height: 100 },
  )
  expect(report).toMatchObject({ trials: 2, reached: 1, arrivals: [0, 1, 0], medianArrival: 1 })
  expect(report.meanOutside).toBe(1.5)
  expect(report.meanDistance).toBeCloseTo(80)
})
