import { createPlane, maxOf, type Plane } from './plane'

function localMaxima({ data, width, height }: Plane): number[] {
  const peaks: number[] = []
  for (let y = 0; y < height; y++) {
    for (let x = 0; x < width; x++) {
      const v = data[y * width + x]
      if (v > 0 && isPeak(x, y, v)) peaks.push(v)
    }
  }
  return peaks

  // 同じ値が隣り合うときは、走査順で最初の 1 つだけを数える
  function isPeak(x: number, y: number, v: number): boolean {
    for (let dy = -1; dy <= 1; dy++) {
      for (let dx = -1; dx <= 1; dx++) {
        const nx = x + dx
        const ny = y + dy
        if ((!dx && !dy) || nx < 0 || ny < 0 || nx >= width || ny >= height) continue
        const neighbor = data[ny * width + nx]
        const visitedEarlier = dy < 0 || (dy === 0 && dx < 0)
        if (visitedEarlier ? neighbor >= v : neighbor > v) return false
      }
    }
    return true
  }
}

/**
 * Itti–Koch の正規化 N(.)。突出した山が 1 つの地図を強め、似た山が並ぶ地図を弱める。
 * 最大値が imperceptible 以下の地図は、誤差を引き伸ばさないよう 0 にする。
 */
export function promoteUniquePeaks(map: Plane, imperceptible = 0): Plane {
  const out = createPlane(map.width, map.height)
  const max = maxOf(map)
  if (max <= imperceptible) return out

  const peaks = localMaxima(map)
  const others = peaks.length - 1
  const meanOfOthers = others > 0 ? (peaks.reduce((a, b) => a + b, 0) / max - 1) / others : 0
  const weight = (1 - meanOfOthers) ** 2
  for (let i = 0; i < out.data.length; i++) out.data[i] = (map.data[i] / max) * weight
  return out
}
