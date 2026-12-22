import { useEffect, useRef, useState, type PointerEvent } from 'react'
import { drawHeat } from './heat'
import type { Area } from './saliency/goalOutlook'
import type { Plane } from './saliency/plane'
import type { Point } from './saliency/strongestPlaces'
import { Tour } from './Tour'

/** これより小さいドラッグは、囲んだのではなくクリックとみなす。画像の幅・高さに対する比 */
const SMALLEST_SIDE = 0.005

const percent = (ratio: number) => `${ratio * 100}%`
const clampRatio = (ratio: number) => Math.min(1, Math.max(0, ratio))

const pointAt = (event: PointerEvent): Point => {
  const { left, top, width, height } = event.currentTarget.getBoundingClientRect()
  return { x: clampRatio((event.clientX - left) / width), y: clampRatio((event.clientY - top) / height) }
}
const areaBetween = (a: Point, b: Point): Area => ({
  left: Math.min(a.x, b.x),
  top: Math.min(a.y, b.y),
  right: Math.max(a.x, b.x),
  bottom: Math.max(a.y, b.y),
})

interface Props {
  url: string
  heat: Plane | null
  goal: Area | null
  ahead: Point[]
  /** 囲むまでの間に見せる、巡る順 */
  tour: Point[]
  /** ドラッグで囲んだ場所を知らせる。クリックだけなら null。渡さなければ囲めない */
  onGoalDrawn?: (goal: Area | null) => void
}

export function Stage({ url, heat, goal, ahead, tour, onGoalDrawn }: Props) {
  const canvas = useRef<HTMLCanvasElement>(null)
  const start = useRef<Point | null>(null)
  const [drawing, setDrawing] = useState<Area | null>(null)

  useEffect(() => {
    if (heat) drawHeat(canvas.current!, heat)
  }, [heat])

  const finish = (area: Area | null) => {
    start.current = null
    setDrawing(null)
    onGoalDrawn?.(area)
  }
  const drag = onGoalDrawn && {
    onPointerDown(event: PointerEvent) {
      if (!event.isPrimary || event.button !== 0) return
      event.currentTarget.setPointerCapture(event.pointerId)
      start.current = pointAt(event)
    },
    onPointerMove(event: PointerEvent) {
      if (start.current) setDrawing(areaBetween(start.current, pointAt(event)))
    },
    onPointerUp(event: PointerEvent) {
      if (!start.current) return
      const area = areaBetween(start.current, pointAt(event))
      const isDrawn = Math.min(area.right - area.left, area.bottom - area.top) >= SMALLEST_SIDE
      finish(isDrawn ? area : null)
    },
    onPointerCancel: () => finish(goal),
  }
  const shownGoal = drawing ?? goal

  return (
    <div
      className={`relative overflow-hidden rounded-lg shadow-sm ring-1 ring-border select-none ${drag ? 'cursor-crosshair touch-none' : ''}`}
      {...drag}
    >
      <img
        src={url}
        alt="解析中の画像"
        draggable={false}
        className="block max-h-[calc(100dvh-10rem)] max-w-full"
      />
      <canvas ref={canvas} hidden={!heat} className="absolute inset-0 size-full opacity-75" />
      {!shownGoal && <Tour stops={tour} />}
      {!drawing &&
        ahead.map(({ x, y }) => (
          <span
            key={`${x},${y}`}
            className="absolute size-11 -translate-1/2 rounded-full border-3 border-neutral-900 ring-2 ring-white"
            style={{ left: percent(x), top: percent(y) }}
          />
        ))}
      {shownGoal && (
        <span
          className="absolute rounded-sm border-3 border-blue-600 ring-2 ring-white"
          style={{
            left: percent(shownGoal.left),
            top: percent(shownGoal.top),
            width: percent(shownGoal.right - shownGoal.left),
            height: percent(shownGoal.bottom - shownGoal.top),
          }}
        />
      )}
    </div>
  )
}
