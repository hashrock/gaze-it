import type { Layers } from './analyze'
import { estimateAttention } from './saliency/attention'
import { computeSaliency, type RgbaImage } from './saliency/saliency'

self.onmessage = ({ data }: MessageEvent<RgbaImage>) => {
  self.postMessage({ attention: estimateAttention(data), total: computeSaliency(data).total } satisfies Layers)
}
