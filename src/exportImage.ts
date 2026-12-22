import { drawHeat } from './heat'
import type { Area } from './saliency/goalOutlook'
import type { Plane } from './saliency/plane'
import type { Point } from './saliency/strongestPlaces'

const HEAT_OPACITY = 0.75

/** 元の画像と同じ大きさで、色分けと、囲んだときの印を重ねる。巡る順は一例なので入れない。 */
export async function exportImage(url: string, heat: Plane, goal: Area | null, ahead: Point[]): Promise<Blob> {
  const image = new Image()
  image.src = url
  await image.decode()
  const { naturalWidth: width, naturalHeight: height } = image
  const canvas = document.createElement('canvas')
  canvas.width = width
  canvas.height = height
  const context = canvas.getContext('2d')!
  context.drawImage(image, 0, 0)

  const heatCanvas = document.createElement('canvas')
  drawHeat(heatCanvas, heat)
  context.globalAlpha = HEAT_OPACITY
  context.drawImage(heatCanvas, 0, 0, width, height)
  context.globalAlpha = 1

  const line = Math.max(2, Math.max(width, height) / 480)
  const outline = (path: Path2D, color: string) => {
    context.lineWidth = line * 2
    context.strokeStyle = '#fff'
    context.stroke(path)
    context.lineWidth = line
    context.strokeStyle = color
    context.stroke(path)
  }
  for (const { x, y } of ahead) {
    const ring = new Path2D()
    ring.arc(x * width, y * height, line * 7, 0, Math.PI * 2)
    outline(ring, '#171717')
  }
  if (goal) {
    const frame = new Path2D()
    frame.rect(goal.left * width, goal.top * height, (goal.right - goal.left) * width, (goal.bottom - goal.top) * height)
    outline(frame, '#2563eb')
  }
  return new Promise((resolve, reject) =>
    canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error('書き出せない大きさの画像です'))), 'image/png'),
  )
}

export function download(blob: Blob, name: string) {
  const link = document.createElement('a')
  link.href = URL.createObjectURL(blob)
  link.download = name
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 10_000)
}
