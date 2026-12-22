import { simulate, type Point, type Scanpath, type SimulationSettings } from './gaze/simulate'
import type { Plane } from './saliency/plane'
import { computeSaliency, type RgbaImage, type SaliencyMaps } from './saliency/saliency'

const handlers = {
  analyze: (image: RgbaImage): SaliencyMaps => computeSaliency(image),
  simulate: (input: {
    saliency: Plane
    start: Point
    settings: SimulationSettings
  }): Scanpath[] => simulate(input.saliency, input.start, input.settings),
}

export type Handlers = typeof handlers
export type JobName = keyof Handlers

self.onmessage = ({ data }: MessageEvent<{ id: number; name: JobName; input: never }>) => {
  self.postMessage({ id: data.id, output: handlers[data.name](data.input) })
}
