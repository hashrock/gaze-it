import { findPeaks } from './peaks'
import type { Plane } from './plane'

/** 画像の左上を (0, 0)、右下を (1, 1) とする位置 */
export interface Point {
  x: number
  y: number
}

const MAX_STOPS = 6
/** 最も高い山に対する比。これより低い山には立ち寄らない */
const WEAKEST_STOP = 0.3

/**
 * 最も高い山を選び、その周囲を抑えて次を選ぶ(winner-take-all と再注視抑制)。
 * 抑える範囲は、Itti–Koch の注意の範囲と同じ「短辺の 1/6 を半径とする円」。
 */
export function visitOrder(saliency: Plane): Point[] {
  const { width, height } = saliency
  const inhibitionRadius = Math.min(width, height) / 6
  const candidates = findPeaks(saliency).sort((a, b) => b.value - a.value)
  const stops: typeof candidates = []
  for (const peak of candidates) {
    if (stops.length === MAX_STOPS || peak.value < candidates[0].value * WEAKEST_STOP) break
    if (stops.every((s) => Math.hypot(s.x - peak.x, s.y - peak.y) > inhibitionRadius)) {
      stops.push(peak)
    }
  }
  return stops.map(({ x, y }) => ({ x: x / width, y: y / height }))
}
