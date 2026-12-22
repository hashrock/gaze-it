import type { RgbaImage, SaliencyMaps } from './saliency/saliency'

export function analyze(image: RgbaImage): Promise<SaliencyMaps> {
  const worker = new Worker(new URL('./worker.ts', import.meta.url), { type: 'module' })
  return new Promise<SaliencyMaps>((resolve, reject) => {
    worker.onmessage = ({ data }) => resolve(data)
    worker.onerror = reject
    worker.postMessage(image)
  }).finally(() => worker.terminate())
}
