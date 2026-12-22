import { promoteUniquePeaks } from './normalize'
import { orientationEnergy, ORIENTATIONS } from './orientation'
import { createPlane, enlarge, gaussianPyramid, halve, mapPlanes, maxOf, type Plane } from './plane'

export interface RgbaImage {
  width: number
  height: number
  data: Uint8ClampedArray
}

export const FEATURES = ['intensity', 'color', 'orientation'] as const
export type Feature = (typeof FEATURES)[number]

/** total は features の平均。全体の最大が 1 になるよう同じ倍率をかけてある。 */
export interface SaliencyMaps {
  total: Plane
  features: Record<Feature, Plane>
}

const CENTER_LEVELS = [2, 3, 4]
const SURROUND_OFFSETS = [3, 4]
const TOP_LEVEL = 8
const MAP_LEVEL = 4

/** 解析する画像の縦横はこの倍数にする。地図の 1 マスが画像を余りなく覆う。 */
export const CELL_SIZE = 2 ** MAP_LEVEL

/** 計算誤差やわずかな濃淡を拾わないための仮の値。論文に根拠はない */
const NEGLIGIBLE_CONTRAST = 0.01

function earlyFeatures({ width, height, data }: RgbaImage) {
  const intensity = createPlane(width, height)
  for (let i = 0; i < intensity.data.length; i++) {
    intensity.data[i] = (data[i * 4] + data[i * 4 + 1] + data[i * 4 + 2]) / 765
  }
  const hueVisibleAbove = maxOf(intensity) / 10

  const redGreen = createPlane(width, height)
  const blueYellow = createPlane(width, height)
  for (let i = 0; i < intensity.data.length; i++) {
    if (intensity.data[i] <= hueVisibleAbove) continue
    const sum = intensity.data[i] * 765
    const r = data[i * 4] / sum
    const g = data[i * 4 + 1] / sum
    const b = data[i * 4 + 2] / sum
    const red = Math.max(0, r - (g + b) / 2)
    const green = Math.max(0, g - (r + b) / 2)
    const blue = Math.max(0, b - (r + g) / 2)
    const yellow = Math.max(0, (r + g) / 2 - Math.abs(r - g) / 2 - b)
    redGreen.data[i] = red - green
    blueYellow.data[i] = blue - yellow
  }
  return { intensity, redGreen, blueYellow }
}

function reduceToMapLevel(p: Plane, level: number): Plane {
  return level < MAP_LEVEL ? reduceToMapLevel(halve(p), level + 1) : p
}

function sum(planes: Plane[]): Plane {
  const out = createPlane(planes[0].width, planes[0].height)
  for (const p of planes) for (let i = 0; i < out.data.length; i++) out.data[i] += p.data[i]
  return out
}

/** 中心(細かい階層)と周辺(粗い階層)の差を正規化し、全階層分を足し合わせる。 */
function centerSurround(pyramid: Plane[]): Plane {
  const contrasts = CENTER_LEVELS.flatMap((c) =>
    SURROUND_OFFSETS.map((offset) => {
      const center = pyramid[c]
      const surround = enlarge(pyramid[c + offset], 2 ** offset, center.width, center.height)
      const contrast = mapPlanes([center, surround], (a, b) => Math.abs(a - b))
      return reduceToMapLevel(promoteUniquePeaks(contrast, NEGLIGIBLE_CONTRAST), c)
    }),
  )
  return sum(contrasts)
}

export function computeSaliency(image: RgbaImage): SaliencyMaps {
  const { intensity, redGreen, blueYellow } = earlyFeatures(image)
  const intensityPyramid = gaussianPyramid(intensity, TOP_LEVEL)
  const energyPyramid = intensityPyramid.map((p, level) =>
    level < CENTER_LEVELS[0] ? [] : orientationEnergy(p),
  )

  const conspicuity: Record<Feature, Plane> = {
    intensity: centerSurround(intensityPyramid),
    color: sum([redGreen, blueYellow].map((p) => centerSurround(gaussianPyramid(p, TOP_LEVEL)))),
    orientation: sum(
      ORIENTATIONS.map((_, i) => promoteUniquePeaks(centerSurround(energyPyramid.map((e) => e[i])))),
    ),
  }

  const features = {
    intensity: promoteUniquePeaks(conspicuity.intensity),
    color: promoteUniquePeaks(conspicuity.color),
    orientation: promoteUniquePeaks(conspicuity.orientation),
  }
  const total = mapPlanes(
    [features.intensity, features.color, features.orientation],
    (i, c, o) => (i + c + o) / 3,
  )
  const peak = maxOf(total)
  if (peak > 0) {
    for (const p of [total, ...Object.values(features)]) {
      for (let i = 0; i < p.data.length; i++) p.data[i] /= peak
    }
  }
  return { total, features }
}
