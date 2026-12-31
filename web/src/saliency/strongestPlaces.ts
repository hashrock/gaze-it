import { findPeaks } from './peaks'
import { maxOf, type Plane } from './plane'

/** 画像の左上を (0, 0)、右下を (1, 1) とする位置 */
export interface Point {
  x: number
  y: number
}

/** 強い順に、互いに離れた場所を選ぶ。離す距離は、Itti–Koch の注意の範囲と同じ短辺の 1/6。 */
export function strongestPlaces(map: Plane, weakest: number, limit: number): Point[] {
  const { width, height } = map
  const spacing = Math.min(width, height) / 6
  const places: Point[] = []
  for (const peak of findPeaks(map).sort((a, b) => b.value - a.value)) {
    if (places.length === limit || peak.value < weakest) break
    if (places.every((p) => Math.hypot(p.x - peak.x, p.y - peak.y) > spacing)) places.push(peak)
  }
  return places.map(({ x, y }) => ({ x: x / width, y: y / height }))
}

/** 目で追う順番の一例。最も強い場所の 3 割より弱い場所には立ち寄らない。 */
export const visitOrder = (map: Plane) => strongestPlaces(map, maxOf(map) * 0.3, 6)
