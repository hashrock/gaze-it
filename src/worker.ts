import type { Layers } from './analyze'
import { estimateAttention } from './saliency/attention'
import { computeSaliency, type RgbaImage } from './saliency/saliency'

self.onmessage = ({ data }: MessageEvent<RgbaImage>) => {
  const { total, features } = computeSaliency(data)
  self.postMessage({ attention: estimateAttention(data), total, ...features } satisfies Layers)
}
