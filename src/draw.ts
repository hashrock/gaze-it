import { contains, type Rect } from './gaze/measure'
import type { Point, Scanpath } from './gaze/simulate'
import type { Plane } from './saliency/plane'

const HEAT_COLOR = [225, 40, 20]
const PATH_COLOR = '#257de0'
const TARGET_COLOR = '#008a17'

/** 1 マス 1 画素で描き、拡大時の補間はブラウザに任せる。 */
export function drawHeat(canvas: HTMLCanvasElement, map: Plane) {
  canvas.width = map.width
  canvas.height = map.height
  const pixels = new ImageData(map.width, map.height)
  map.data.forEach((v, i) => pixels.data.set([...HEAT_COLOR, v * 255], i * 4))
  canvas.getContext('2d')!.putImageData(pixels, 0, 0)
}

interface Marks {
  start: Point
  target: Rect | null
  path: Scanpath
}

export function marksSvg({ start, target, path }: Marks, width: number, height: number): string {
  const at = (p: Point) => [p.x * width, p.y * height].map((v) => v.toFixed(1))
  const parts: string[] = []

  if (target) {
    const [x, y] = at(target)
    const size = `width="${target.width * width}" height="${target.height * height}"`
    parts.push(
      `<rect x="${x}" y="${y}" ${size} fill="none" stroke="#fff" stroke-width="5"/>`,
      `<rect x="${x}" y="${y}" ${size} fill="none" stroke="${TARGET_COLOR}" stroke-width="2"/>`,
    )
  }
  if (path.length > 1) {
    const points = path.map((p) => at(p).join(',')).join(' ')
    parts.push(
      `<polyline points="${points}" fill="none" stroke="#fff" stroke-width="4" stroke-linejoin="round" opacity=".7"/>`,
      `<polyline points="${points}" fill="none" stroke="${PATH_COLOR}" stroke-width="2" stroke-linejoin="round"/>`,
    )
  }
  path.slice(1).forEach((p, i) => {
    const [x, y] = at(p)
    const color = target && contains(target, p) ? TARGET_COLOR : PATH_COLOR
    parts.push(
      `<circle cx="${x}" cy="${y}" r="10" fill="${color}" stroke="#fff" stroke-width="2"/>`,
      `<text x="${x}" y="${y}" fill="#fff" font-size="11" font-weight="600" text-anchor="middle" dominant-baseline="central">${i + 1}</text>`,
    )
  })

  const [x, y] = at(start)
  parts.push(
    `<circle cx="${x}" cy="${y}" r="9" fill="none" stroke="#fff" stroke-width="6"/>`,
    `<circle cx="${x}" cy="${y}" r="9" fill="none" stroke="#191919" stroke-width="2.5"/>`,
    `<circle cx="${x}" cy="${y}" r="2.5" fill="#191919" stroke="#fff"/>`,
  )
  return parts.join('')
}
