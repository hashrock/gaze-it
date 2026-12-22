import { expect, test } from 'vitest'
import { createPlane } from '../src/saliency/plane'
import { favorTopLeft } from '../src/saliency/topLeft'

test('一様な画面では、左上と右下の割合が実測(43.3% と 13.1%)に近い', () => {
  const uniform = createPlane(40, 20)
  uniform.data.fill(1)
  const { data, width, height } = favorTopLeft(uniform)
  let total = 0
  let topLeft = 0
  let bottomRight = 0
  data.forEach((v, i) => {
    const left = i % width < width / 2
    const top = i < (width * height) / 2
    total += v
    if (left && top) topLeft += v
    if (!left && !top) bottomRight += v
  })
  expect(topLeft / total).toBeCloseTo(0.433, 2)
  expect(Math.abs(bottomRight / total - 0.131)).toBeLessThan(0.02)
})

test('目立つものがない画面に、偏りだけで山を作らない', () => {
  expect(Math.max(...favorTopLeft(createPlane(8, 8)).data)).toBe(0)
})
