export interface Plane {
  width: number
  height: number
  data: Float32Array
}

export function createPlane(width: number, height: number): Plane {
  return { width, height, data: new Float32Array(width * height) }
}

export function mapPlanes(
  planes: [Plane, ...Plane[]],
  combine: (...values: number[]) => number,
): Plane {
  const out = createPlane(planes[0].width, planes[0].height)
  for (let i = 0; i < out.data.length; i++) {
    out.data[i] = combine(...planes.map((p) => p.data[i]))
  }
  return out
}

export function maxOf(plane: Plane): number {
  return plane.data.reduce((a, b) => Math.max(a, b), 0)
}

const clamp = (v: number, max: number) => (v < 0 ? 0 : v > max ? max : v)

/** 端は最も近い画素で延長する。0 で埋めると画像の縁が偽の境界線になる。 */
export function sampleClamped(p: Plane, x: number, y: number): number {
  return p.data[clamp(y, p.height - 1) * p.width + clamp(x, p.width - 1)]
}

const HALVING_KERNEL = [1 / 8, 3 / 8, 3 / 8, 1 / 8]

function halveWidth(p: Plane): Plane {
  const out = createPlane(Math.ceil(p.width / 2), p.height)
  for (let y = 0; y < out.height; y++) {
    for (let x = 0; x < out.width; x++) {
      let sum = 0
      for (let k = 0; k < 4; k++) sum += HALVING_KERNEL[k] * sampleClamped(p, 2 * x - 1 + k, y)
      out.data[y * out.width + x] = sum
    }
  }
  return out
}

function transpose(p: Plane): Plane {
  const out = createPlane(p.height, p.width)
  for (let y = 0; y < p.height; y++) {
    for (let x = 0; x < p.width; x++) out.data[x * p.height + y] = p.data[y * p.width + x]
  }
  return out
}

export const halve = (p: Plane): Plane => transpose(halveWidth(transpose(halveWidth(p))))

/** level n は元の 1/2^n の大きさ。 */
export function gaussianPyramid(base: Plane, topLevel: number): Plane[] {
  const levels = [base]
  while (levels.length <= topLevel) levels.push(halve(levels[levels.length - 1]))
  return levels
}

export function enlarge(p: Plane, factor: number, width: number, height: number): Plane {
  const out = createPlane(width, height)
  for (let y = 0; y < height; y++) {
    const sy = (y + 0.5) / factor - 0.5
    const y0 = Math.floor(sy)
    const fy = sy - y0
    for (let x = 0; x < width; x++) {
      const sx = (x + 0.5) / factor - 0.5
      const x0 = Math.floor(sx)
      const fx = sx - x0
      const top = sampleClamped(p, x0, y0) * (1 - fx) + sampleClamped(p, x0 + 1, y0) * fx
      const bottom = sampleClamped(p, x0, y0 + 1) * (1 - fx) + sampleClamped(p, x0 + 1, y0 + 1) * fx
      out.data[y * width + x] = top * (1 - fy) + bottom * fy
    }
  }
  return out
}
