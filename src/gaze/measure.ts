import { createPlane, maxOf, type Plane } from '../saliency/plane'
import type { Point, Scanpath } from './simulate'

export interface Rect {
  x: number
  y: number
  width: number
  height: number
}

export interface TargetReport {
  trials: number
  reached: number
  /** arrivals[n] = n 回目の注視で初めて届いた試行の数。0 は開始位置が領域内 */
  arrivals: number[]
  /** 届いた試行だけの中央値。1 つも届かなければ null */
  medianArrival: number | null
  /** 以下は届かなかった試行も含む、経路全体の平均 */
  meanOutside: number
  meanDistance: number
}

export function contains(rect: Rect, p: Point): boolean {
  return (
    p.x >= rect.x && p.x <= rect.x + rect.width && p.y >= rect.y && p.y <= rect.y + rect.height
  )
}

function median(values: number[]): number | null {
  if (values.length === 0) return null
  const sorted = values.toSorted((a, b) => a - b)
  const middle = sorted.length / 2
  return (sorted[Math.ceil(middle) - 1] + sorted[Math.floor(middle)]) / 2
}

const mean = (values: number[]) => values.reduce((a, b) => a + b, 0) / values.length

function pathLength(path: Scanpath, image: { width: number; height: number }): number {
  let length = 0
  for (let i = 1; i < path.length; i++) {
    length += Math.hypot(
      (path[i].x - path[i - 1].x) * image.width,
      (path[i].y - path[i - 1].y) * image.height,
    )
  }
  return length
}

export function measureTarget(
  paths: Scanpath[],
  target: Rect,
  fixations: number,
  image: { width: number; height: number },
): TargetReport {
  const firstArrivals = paths
    .map((path) => path.findIndex((p) => contains(target, p)))
    .filter((n) => n >= 0)
  const arrivals = new Array<number>(fixations + 1).fill(0)
  for (const n of firstArrivals) arrivals[n]++

  return {
    trials: paths.length,
    reached: firstArrivals.length,
    arrivals,
    medianArrival: median(firstArrivals),
    meanOutside: mean(paths.map((p) => p.slice(1).filter((f) => !contains(target, f)).length)),
    meanDistance: mean(paths.map((p) => pathLength(p, image))),
  }
}

/** 全試行の注視の集まり。開始位置は含めない。最大を 1 にそろえる。 */
export function fixationDensity(paths: Scanpath[], width: number, height: number): Plane {
  const density = createPlane(width, height)
  for (const path of paths) {
    for (const { x, y } of path.slice(1)) {
      density.data[Math.floor(y * height) * width + Math.floor(x * width)]++
    }
  }
  const max = maxOf(density)
  if (max > 0) for (let i = 0; i < density.data.length; i++) density.data[i] /= max
  return density
}
