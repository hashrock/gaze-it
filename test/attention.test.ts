import { expect, test } from 'vitest'
import { estimateAttention } from '../src/saliency/attention'
import { fillBox, solid } from './stimuli'

const WHITE: [number, number, number] = [255, 255, 255]
const BLACK: [number, number, number] = [20, 20, 20]

/** 細い縦線の並びを、文字の代わりに置く */
function drawLines(image: ReturnType<typeof solid>, x: number, y: number) {
  for (let i = 0; i < 24; i++) fillBox(image, { x: x + i * 4, y, width: 2, height: 16 }, BLACK)
}

const valueAt = ({ width, data }: ReturnType<typeof estimateAttention>, x: number, y: number) =>
  data[Math.floor(y / 16) * width + Math.floor(x / 16)]

test('塗りつぶしの箱より、細い線の並びのほうが見られやすい', () => {
  const image = solid(WHITE)
  fillBox(image, { x: 48, y: 48, width: 96, height: 64 }, BLACK)
  drawLines(image, 400, 320)
  const attention = estimateAttention(image)
  expect(valueAt(attention, 440, 328)).toBeGreaterThan(0.9)
  expect(valueAt(attention, 48, 80)).toBe(0)
})

test('同じ文字なら、左上にあるほど見られやすい', () => {
  const image = solid(WHITE)
  drawLines(image, 48, 48)
  drawLines(image, 480, 400)
  const attention = estimateAttention(image)
  expect(valueAt(attention, 96, 56)).toBeGreaterThan(2 * valueAt(attention, 528, 408))
})

test('何もない画面に、偏りだけで山を作らない', () => {
  expect(Math.max(...estimateAttention(solid(WHITE)).data)).toBe(0)
})
