import type { Plane } from './saliency/plane'

const HEAT_COLOR = [225, 40, 20]

/** 1 マス 1 画素で描き、拡大時の補間はブラウザに任せる。 */
export function drawHeat(canvas: HTMLCanvasElement, map: Plane) {
  canvas.width = map.width
  canvas.height = map.height
  const pixels = new ImageData(map.width, map.height)
  map.data.forEach((v, i) => pixels.data.set([...HEAT_COLOR, v * 255], i * 4))
  canvas.getContext('2d')!.putImageData(pixels, 0, 0)
}
