import { createPlane, type Plane } from '../saliency/plane'
import { seededRandom, type Random } from './random'

/** 画像の左上を (0, 0)、右下を (1, 1) とする位置 */
export interface Point {
  x: number
  y: number
}

/** 先頭は開始位置。以降が注視 1 回目、2 回目… */
export type Scanpath = Point[]

export interface GazeModel {
  /** 見えやすさの広がり(ガウス分布の σ)。画像の長辺に対する比 */
  visibleRange: number
  /** 直前の注視位置をどれだけ避けるか。0 で抑制なし、1 で完全に避ける */
  revisitInhibition: number
}

export interface SimulationSettings extends GazeModel {
  fixations: number
  trials: number
  seed: number
}

/** 再注視抑制の広がり。画像の長辺に対する比 */
const INHIBITION_RANGE = 0.05
/** 抑制は注視 1 回ごとに 1/10 ずつ弱まる(DeepGaze++ の重み 1 - 0.1(i-1)) */
const MEMORY = 10

function gaussian(from: Point, to: Point, range: number, { width, height }: Plane): number {
  const unit = range * Math.max(width, height)
  const dx = (from.x - to.x) * width
  const dy = (from.y - to.y) * height
  return Math.exp(-(dx * dx + dy * dy) / (2 * unit * unit))
}

const cellCenter = (index: number, { width, height }: Plane): Point => ({
  x: ((index % width) + 0.5) / width,
  y: (Math.floor(index / width) + 0.5) / height,
})

/** 次の注視位置の選ばれやすさ = 注目度 × 見えやすさ × (1 - 再注視抑制) */
export function nextFixationWeights(saliency: Plane, path: Scanpath, model: GazeModel): Plane {
  const weights = createPlane(saliency.width, saliency.height)
  const gaze = path[path.length - 1]
  const recent = path.slice(-MEMORY).reverse()
  for (let i = 0; i < weights.data.length; i++) {
    if (saliency.data[i] === 0) continue
    const cell = cellCenter(i, saliency)
    const inhibition = recent.reduce(
      (sum, past, age) =>
        sum + (1 - age / MEMORY) * gaussian(past, cell, INHIBITION_RANGE, saliency),
      0,
    )
    weights.data[i] =
      saliency.data[i] *
      gaussian(gaze, cell, model.visibleRange, saliency) *
      (1 - model.revisitInhibition * Math.min(1, inhibition))
  }
  return weights
}

function pickPoint(weights: Plane, random: Random): Point | null {
  const total = weights.data.reduce((a, b) => a + b, 0)
  if (total <= 0) return null
  let remaining = random() * total
  let picked = 0
  for (let i = 0; i < weights.data.length; i++) {
    if (weights.data[i] === 0) continue
    picked = i
    remaining -= weights.data[i]
    if (remaining < 0) break
  }
  return {
    x: ((picked % weights.width) + random()) / weights.width,
    y: (Math.floor(picked / weights.width) + random()) / weights.height,
  }
}

/** 目立つ場所がない画像では、注視が進まず開始位置だけの経路になる。 */
export function simulate(
  saliency: Plane,
  start: Point,
  { fixations, trials, seed, ...model }: SimulationSettings,
): Scanpath[] {
  return Array.from({ length: trials }, (_, trial) => {
    const random = seededRandom(seed, trial)
    const path: Scanpath = [start]
    while (path.length <= fixations) {
      const next = pickPoint(nextFixationWeights(saliency, path, model), random)
      if (!next) break
      path.push(next)
    }
    return path
  })
}
