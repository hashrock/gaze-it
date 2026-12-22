import { createPlane, maxOf, type Plane } from './plane'

/**
 * 端から端までの減り方。一様な画面で注視の 43.3% が左上の 4 分の 1 に入るように決めた値。
 * 実測はスマホ UI のもの(Leiva ほか 2020)で、Web や PC の画面では未検証。
 */
const DECAY = 1.308

/** 左上に近いほど見られやすい、という偏りを注目度に掛ける。最大は 1。 */
export function favorTopLeft(saliency: Plane): Plane {
  const { width, height } = saliency
  const out = createPlane(width, height)
  for (let i = 0; i < out.data.length; i++) {
    const x = ((i % width) + 0.5) / width
    const y = (Math.floor(i / width) + 0.5) / height
    out.data[i] = saliency.data[i] * Math.exp(-DECAY * (x + y))
  }
  const max = maxOf(out)
  if (max > 0) for (let i = 0; i < out.data.length; i++) out.data[i] /= max
  return out
}
