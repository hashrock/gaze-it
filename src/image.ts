import { CELL_SIZE, type RgbaImage } from './saliency/saliency'

const ANALYSIS_LONG_SIDE = 640

/** 長辺 640px にそろえて解析する。透過部分は白とみなす。 */
export function toAnalysisImage(source: CanvasImageSource, width: number, height: number): RgbaImage {
  const scale = ANALYSIS_LONG_SIDE / Math.max(width, height)
  const [w, h] = [width, height].map(
    (side) => Math.max(1, Math.round((side * scale) / CELL_SIZE)) * CELL_SIZE,
  )
  const context = new OffscreenCanvas(w, h).getContext('2d')!
  context.fillStyle = '#fff'
  context.fillRect(0, 0, w, h)
  context.imageSmoothingQuality = 'high'
  context.drawImage(source, 0, 0, w, h)
  const { data } = context.getImageData(0, 0, w, h)
  return { width: w, height: h, data: new Uint8ClampedArray(data) }
}
