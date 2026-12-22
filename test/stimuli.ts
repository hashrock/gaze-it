import type { RgbaImage } from '../src/saliency/saliency'

export type Rgb = [number, number, number]

export interface Box {
  x: number
  y: number
  width: number
  height: number
}

export function solid(color: Rgb, width = 640, height = 480): RgbaImage {
  const data = new Uint8ClampedArray(width * height * 4)
  for (let i = 0; i < data.length; i += 4) data.set([...color, 255], i)
  return { width, height, data }
}

export function fillBox(image: RgbaImage, box: Box, color: Rgb) {
  for (let y = box.y; y < box.y + box.height; y++) {
    for (let x = box.x; x < box.x + box.width; x++) image.data.set(color, (y * image.width + x) * 4)
  }
}

export function fillDot(image: RgbaImage, cx: number, cy: number, radius: number, color: Rgb) {
  for (let y = cy - radius; y <= cy + radius; y++) {
    for (let x = cx - radius; x <= cx + radius; x++) {
      if ((x - cx) ** 2 + (y - cy) ** 2 <= radius ** 2) image.data.set(color, (y * image.width + x) * 4)
    }
  }
}

export const SPACING = 80
export const COLUMNS = 8
export const ROWS = 6
export const centerOf = (cell: number) => cell * SPACING + SPACING / 2

export function eachCell(draw: (cx: number, cy: number, column: number, row: number) => void) {
  for (let row = 0; row < ROWS; row++) {
    for (let column = 0; column < COLUMNS; column++) {
      draw(centerOf(column), centerOf(row), column, row)
    }
  }
}
