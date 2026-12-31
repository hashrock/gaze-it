import { createPlane, maxOf, type Plane } from './plane'
import { CELL_SIZE, type RgbaImage } from './saliency'

// CLI(cli/gaze-it)にも同じ計算がある。変えるときは両方を変え、`pnpm test -u` で期待値を作り直す。

/** 隣の画素とこれ以上違えば、線の縁とみなす(0〜255) */
const STROKE_EDGE = 24
/** 端から端までの左上への偏り。UEyes の Web・PC・スマホ・ポスターで、最も合う値の近く */
const TOP_LEFT_DECAY = 1.308

/**
 * 見られやすさ = √文字らしさ × 左上の偏り。最大は 1。
 * UEyes(1,980 枚)の実測で、目立ちやすさ(色・輝度・方向)を足しても合い方は良くならなかった。
 */
export function estimateAttention(image: RgbaImage): Plane {
  const text = smooth(strokeAlternation(image))
  const { width, height } = text
  const out = createPlane(width, height)
  for (let i = 0; i < out.data.length; i++) {
    const x = ((i % width) + 0.5) / width
    const y = (Math.floor(i / width) + 0.5) / height
    out.data[i] = Math.sqrt(text.data[i]) * Math.exp(-TOP_LEFT_DECAY * (x + y))
  }
  const max = maxOf(out)
  if (max > 0) for (let i = 0; i < out.data.length; i++) out.data[i] /= max
  return out
}

/** 横に見て明暗が入れ替わる回数。細い線が並ぶ文字で多く、写真や塗りの縁では少ない。 */
function strokeAlternation({ width, height, data }: RgbaImage): Plane {
  const out = createPlane(width / CELL_SIZE, height / CELL_SIZE)
  const gray = (i: number) => 0.299 * data[i * 4] + 0.587 * data[i * 4 + 1] + 0.114 * data[i * 4 + 2]
  for (let y = 0; y < height; y++) {
    let lastSign = 0
    for (let x = 1; x < width; x++) {
      if (x % CELL_SIZE === 0) lastSign = 0
      const step = gray(y * width + x) - gray(y * width + x - 1)
      if (Math.abs(step) <= STROKE_EDGE) continue
      const sign = Math.sign(step)
      if (lastSign === -sign) {
        out.data[Math.floor(y / CELL_SIZE) * out.width + Math.floor(x / CELL_SIZE)]++
      }
      lastSign = sign
    }
  }
  return out
}

function smooth({ width, height, data }: Plane): Plane {
  const out = createPlane(width, height)
  for (let y = 0; y < height; y++) {
    for (let x = 0; x < width; x++) {
      let sum = 0
      let weights = 0
      for (let ny = Math.max(0, y - 1); ny <= Math.min(height - 1, y + 1); ny++) {
        for (let nx = Math.max(0, x - 1); nx <= Math.min(width - 1, x + 1); nx++) {
          const weight = (nx === x ? 2 : 1) * (ny === y ? 2 : 1)
          sum += weight * data[ny * width + nx]
          weights += weight
        }
      }
      out.data[y * width + x] = sum / weights
    }
  }
  return out
}
