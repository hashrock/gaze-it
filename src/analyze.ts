import type { Plane } from './saliency/plane'
import type { Feature, RgbaImage } from './saliency/saliency'

/** attention は見られやすさ、total は目立ちやすさの総合 */
export type Layers = Record<'attention' | 'total' | Feature, Plane>

export function analyze(image: RgbaImage): Promise<Layers> {
  const worker = new Worker(new URL('./worker.ts', import.meta.url), { type: 'module' })
  return new Promise<Layers>((resolve, reject) => {
    worker.onmessage = ({ data }) => resolve(data)
    worker.onerror = reject
    worker.postMessage(image)
  }).finally(() => worker.terminate())
}
