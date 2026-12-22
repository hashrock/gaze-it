import type { Plane } from './plane'
import { strongestPlaces, type Point } from './strongestPlaces'

export interface Area {
  left: number
  top: number
  right: number
  bottom: number
}

/** ゴールの何倍強ければ、先に目に入りそうとみなすか。UEyes では 1.5 倍未満だと、ほぼ当たらない */
const CLEARLY_STRONGER = 3
const MAX_PLACES = 5

/** ゴールより先に目に入りそうな場所。ゴールに文字らしさがなく比べられないときは null。 */
export function placesAhead(attention: Plane, goal: Area): Point[] | null {
  const { width, height, data } = attention
  const isInGoal = (x: number, y: number) =>
    x + 1 > goal.left * width && x < goal.right * width && y + 1 > goal.top * height && y < goal.bottom * height
  const goalStrength = data.reduce(
    (max, value, i) => (isInGoal(i % width, Math.floor(i / width)) ? Math.max(max, value) : max),
    0,
  )
  if (goalStrength === 0) return null
  return strongestPlaces(attention, goalStrength * CLEARLY_STRONGER, MAX_PLACES)
}
