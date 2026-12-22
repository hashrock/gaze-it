import type { Plane } from './plane'

export interface Peak {
  value: number
  /** 山を成すマスの中心の平均。マス単位 */
  x: number
  y: number
}

/** 同じ値でつながったマスを 1 つの領域とみなし、周囲により高い値がないものを山とする。 */
export function findPeaks({ data, width, height }: Plane): Peak[] {
  const visited = new Uint8Array(data.length)
  const peaks: Peak[] = []
  for (let i = 0; i < data.length; i++) {
    if (visited[i] || data[i] === 0) continue
    const peak = exploreRegion(i)
    if (peak) peaks.push(peak)
  }
  return peaks

  function exploreRegion(first: number): Peak | null {
    const value = data[first]
    const region = [first]
    visited[first] = 1
    let sumX = 0
    let sumY = 0
    let surrounded = true
    for (const i of region) {
      const x = i % width
      const y = Math.floor(i / width)
      sumX += x + 0.5
      sumY += y + 0.5
      for (let ny = Math.max(0, y - 1); ny <= Math.min(height - 1, y + 1); ny++) {
        for (let nx = Math.max(0, x - 1); nx <= Math.min(width - 1, x + 1); nx++) {
          const n = ny * width + nx
          if (data[n] > value) surrounded = false
          if (data[n] !== value || visited[n]) continue
          visited[n] = 1
          region.push(n)
        }
      }
    }
    return surrounded ? { value, x: sumX / region.length, y: sumY / region.length } : null
  }
}
