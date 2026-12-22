import { findPeaks } from './peaks'
import { createPlane, maxOf, type Plane } from './plane'

/**
 * Itti–Koch の正規化 N(.)。突出した山が 1 つの地図を強め、似た山が並ぶ地図を弱める。
 * 最大値が negligible 以下の地図は、誤差を引き伸ばさないよう 0 にする。
 */
export function promoteUniquePeaks(map: Plane, negligible = 0): Plane {
  const out = createPlane(map.width, map.height)
  const max = maxOf(map)
  if (max <= negligible) return out

  const peaks = findPeaks(map)
  const others = peaks.length - 1
  const meanOfOthers =
    others > 0 ? (peaks.reduce((sum, p) => sum + p.value, 0) / max - 1) / others : 0
  const weight = (1 - meanOfOthers) ** 2
  for (let i = 0; i < out.data.length; i++) out.data[i] = (map.data[i] / max) * weight
  return out
}
