import type { Plane } from './plane'
import { strongestPlaces, type Point } from './strongestPlaces'

export interface Area {
  left: number
  top: number
  right: number
  bottom: number
}

export interface GoalOutlook {
  /** 3 秒以内にゴールを見る人の割合。0〜1 */
  seenWithin3s: number
  /** ゴールより先に目に入りそうな場所 */
  ahead: Point[]
}

/** 見られやすさの割合から、3 秒以内に見る人の割合を出す係数。UEyes の学習用画像に合わせた */
const REACH = 5.5
/** ゴールの何倍見られやすければ、先に目に入りそうとみなすか。UEyes では約 8 割が実際に先だった */
const CLEARLY_STRONGER = 3
const MAX_PLACES = 6

/** ゴールに文字らしさがなく、推定できないときは null。 */
export function goalOutlook(attention: Plane, goal: Area): GoalOutlook | null {
  const { width, height } = attention
  const goalShare = shareOf(attention, goal)
  if (goalShare === 0) return null
  const ahead = strongestPlaces(attention, 0, MAX_PLACES).filter((place) => {
    const x = Math.floor(place.x * width)
    const y = Math.floor(place.y * height)
    const around = { left: (x - 1) / width, right: (x + 2) / width, top: (y - 1) / height, bottom: (y + 2) / height }
    return !overlaps(around, goal) && shareOf(attention, around) >= goalShare * CLEARLY_STRONGER
  })
  return { seenWithin3s: 1 - Math.exp(-REACH * goalShare), ahead }
}

/** 範囲内の見られやすさが、画面全体に占める割合 */
function shareOf({ width, height, data }: Plane, area: Area): number {
  const covered = (cell: number, from: number, to: number) =>
    Math.max(0, Math.min(cell + 1, to) - Math.max(cell, from))
  let inside = 0
  let total = 0
  data.forEach((value, i) => {
    total += value
    inside +=
      value *
      covered(i % width, area.left * width, area.right * width) *
      covered(Math.floor(i / width), area.top * height, area.bottom * height)
  })
  return total === 0 ? 0 : inside / total
}

const overlaps = (a: Area, b: Area) =>
  a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom
