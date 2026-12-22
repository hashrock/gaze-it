import { computeSaliency, type RgbaImage } from './saliency/saliency'

self.onmessage = ({ data }: MessageEvent<RgbaImage>) => self.postMessage(computeSaliency(data))
