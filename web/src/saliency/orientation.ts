import { createPlane, sampleClamped, type Plane } from './plane'

const RADIUS = 5
const SIGMA = 2
const WAVELENGTH = 5
const SIZE = 2 * RADIUS + 1

export const ORIENTATIONS = [0, 45, 90, 135] as const

interface GaborPair {
  even: Float32Array
  odd: Float32Array
}

function gaborPair(degrees: number): GaborPair {
  const angle = (degrees * Math.PI) / 180
  const even = new Float32Array(SIZE * SIZE)
  const odd = new Float32Array(SIZE * SIZE)
  const envelope = new Float32Array(SIZE * SIZE)
  for (let i = 0; i < even.length; i++) {
    const x = (i % SIZE) - RADIUS
    const y = Math.floor(i / SIZE) - RADIUS
    const phase = (2 * Math.PI * (x * Math.cos(angle) + y * Math.sin(angle))) / WAVELENGTH
    envelope[i] = Math.exp(-(x * x + y * y) / (2 * SIGMA * SIGMA))
    even[i] = envelope[i] * Math.cos(phase)
    odd[i] = envelope[i] * Math.sin(phase)
  }
  const sum = (a: Float32Array) => a.reduce((s, v) => s + v, 0)
  const total = sum(envelope)
  // 一様な明るさに反応しないよう直流成分を除く
  const dc = sum(even) / total
  for (let i = 0; i < even.length; i++) {
    even[i] = (even[i] - dc * envelope[i]) / total
    odd[i] /= total
  }
  return { even, odd }
}

const FILTERS = ORIENTATIONS.map(gaborPair)

export function orientationEnergy(intensity: Plane): Plane[] {
  return FILTERS.map(({ even, odd }) => {
    const out = createPlane(intensity.width, intensity.height)
    for (let y = 0; y < out.height; y++) {
      for (let x = 0; x < out.width; x++) {
        let e = 0
        let o = 0
        for (let i = 0; i < even.length; i++) {
          const v = sampleClamped(
            intensity,
            x + (i % SIZE) - RADIUS,
            y + Math.floor(i / SIZE) - RADIUS,
          )
          e += even[i] * v
          o += odd[i] * v
        }
        out.data[y * out.width + x] = Math.hypot(e, o)
      }
    }
    return out
  })
}
