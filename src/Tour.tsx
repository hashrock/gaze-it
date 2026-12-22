import { useEffect, useRef } from 'react'
import type { Point } from './saliency/strongestPlaces'

/** 目で追える速さ。人の注視時間を表すものではない */
const STAY_MS = 700
const MOVE_MS = 150
const arrivalOf = (stop: number) => stop * (STAY_MS + MOVE_MS)

const percent = (ratio: number) => `${ratio * 100}%`
const appearing = 'animate-in fade-in fill-mode-both motion-reduce:animate-none'

/** 順に巡る輪を 1 回だけ動かす。通った場所には番号と線が残る。 */
export function Tour({ stops }: { stops: Point[] }) {
  const gaze = useRef<HTMLSpanElement>(null)

  useEffect(() => {
    if (stops.length === 0) return
    const duration = arrivalOf(stops.length - 1) + STAY_MS
    const animation = gaze.current!.animate(
      stops.flatMap(({ x, y }, i) => {
        const position = { left: percent(x), top: percent(y), opacity: 1 }
        return [
          { ...position, offset: arrivalOf(i) / duration },
          { ...position, offset: Math.min(1, (arrivalOf(i) + STAY_MS) / duration), easing: 'ease-in-out' },
        ]
      }),
      duration,
    )
    return () => animation.cancel()
  }, [stops])

  return (
    <div aria-hidden className="pointer-events-none absolute inset-0">
      <svg className="absolute size-full">
        {stops.slice(1).map((to, i) => (
          <line
            key={i}
            x1={percent(stops[i].x)}
            y1={percent(stops[i].y)}
            x2={percent(to.x)}
            y2={percent(to.y)}
            className={`stroke-blue-600 stroke-2 ${appearing}`}
            style={{ animationDelay: `${arrivalOf(i + 1)}ms` }}
          />
        ))}
      </svg>
      {stops.map(({ x, y }, i) => (
        <span
          key={i}
          className={`absolute -mt-3 -ml-3 grid size-6 place-items-center rounded-full bg-blue-600 text-xs font-semibold text-white ring-2 ring-white ${appearing}`}
          style={{ left: percent(x), top: percent(y), animationDelay: `${arrivalOf(i)}ms` }}
        >
          {i + 1}
        </span>
      ))}
      <span
        ref={gaze}
        className="absolute size-11 -translate-1/2 rounded-full border-3 border-blue-600 opacity-0 ring-2 ring-white motion-reduce:hidden"
      />
    </div>
  )
}
