import { describe, expect, test } from 'vitest'
import type { Plane } from '../src/saliency/plane'
import { CELL_SIZE, computeSaliency, type RgbaImage } from '../src/saliency/saliency'
import { COLUMNS, eachCell, fillBox, fillDot, ROWS, solid, SPACING, type Rgb } from './stimuli'

const GRAY: Rgb = [128, 128, 128]
const ODD_POSITIONS = [
  [0, 0],
  [5, 2],
  [7, 5],
]

function dots(oddColumn: number, oddRow: number): RgbaImage {
  const image = solid(GRAY)
  eachCell((x, y, column, row) => {
    const odd = column === oddColumn && row === oddRow
    fillDot(image, x, y, 14, odd ? [220, 40, 40] : [40, 160, 40])
  })
  return image
}

function bars(oddColumn: number, oddRow: number): RgbaImage {
  const image = solid([255, 255, 255])
  eachCell((x, y, column, row) => {
    const horizontal = column === oddColumn && row === oddRow
    const [width, height] = horizontal ? [40, 8] : [8, 40]
    fillBox(image, { x: x - width / 2, y: y - height / 2, width, height }, [0, 0, 0])
  })
  return image
}

function mostSalientCell(map: Plane): number[] {
  const i = map.data.indexOf(Math.max(...map.data))
  return [i % map.width, Math.floor(i / map.width)].map((v) => Math.floor((v * CELL_SIZE) / SPACING))
}

describe('仲間外れが最も目立つ', () => {
  test.each(ODD_POSITIONS)('緑の点の中の赤い点 (%i, %i)', (column, row) => {
    expect(mostSalientCell(computeSaliency(dots(column, row)).total)).toEqual([column, row])
  })

  test.each(ODD_POSITIONS)('縦線の中の横線 (%i, %i)', (column, row) => {
    expect(mostSalientCell(computeSaliency(bars(column, row)).total)).toEqual([column, row])
  })
})

test.each<[string, Rgb]>([
  ['黒', [0, 0, 0]],
  ['白', [255, 255, 255]],
  ['赤', [255, 0, 0]],
  ['中間色', [37, 122, 201]],
])('単色(%s)には目立つ場所がない', (_, color) => {
  const { total, features } = computeSaliency(solid(color))
  for (const map of [total, ...Object.values(features)]) {
    expect(map.data.every((v) => v === 0)).toBe(true)
  }
})

test('同じ部品が並ぶ画像で、端の部品が内側より目立たない', () => {
  const image = solid(GRAY)
  eachCell((x, y) => fillDot(image, x, y, 14, [40, 160, 40]))
  const { total } = computeSaliency(image)
  const cells = SPACING / CELL_SIZE
  const edge: number[] = []
  const inner: number[] = []
  total.data.forEach((v, i) => {
    const column = Math.floor((i % total.width) / cells)
    const row = Math.floor(i / total.width / cells)
    const onEdge = column === 0 || row === 0 || column === COLUMNS - 1 || row === ROWS - 1
    ;(onEdge ? edge : inner).push(v)
  })
  expect(Math.max(...edge)).toBeLessThanOrEqual(Math.max(...inner) * 1.1)
})
