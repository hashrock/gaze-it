import type { Point } from './saliency/visitOrder'

/** 目で追える速さ。人の注視時間を表すものではない */
const STAY_MS = 700
const MOVE_MS = 150

const percent = (ratio: number) => `${ratio * 100}%`

/** 目立つ場所を順に巡る点の動き。通った場所には番号と線が残る。 */
export class Tour {
  private animations: Animation[] = []

  constructor(
    private readonly container: HTMLElement,
    private readonly onChange: () => void,
  ) {}

  get playing(): boolean {
    return this.animations.some((a) => a.playState === 'running')
  }

  show(stops: Point[], autoplay: boolean) {
    this.clear()
    if (stops.length === 0) return
    const duration = stops.length * STAY_MS + (stops.length - 1) * MOVE_MS
    const arrival = (stop: number) => (stop * (STAY_MS + MOVE_MS)) / duration
    const departure = (stop: number) => arrival(stop) + STAY_MS / duration
    const animate = (element: Element, keyframes: Keyframe[]) =>
      this.animations.push(element.animate(keyframes, { duration, fill: 'both' }))
    const appear = (element: Element, offset: number) =>
      animate(element, [
        { opacity: 0, easing: 'step-end' },
        { opacity: 1, offset },
        { opacity: 1 },
      ])

    const lines = document.createElementNS('http://www.w3.org/2000/svg', 'svg')
    lines.setAttribute('viewBox', '0 0 1 1')
    lines.setAttribute('preserveAspectRatio', 'none')
    lines.innerHTML = stops
      .slice(1)
      .map((to, i) => `<line x1="${stops[i].x}" y1="${stops[i].y}" x2="${to.x}" y2="${to.y}"/>`)
      .join('')

    const numbers = stops.map(({ x, y }, i) => {
      const number = document.createElement('span')
      number.className = 'stop'
      number.textContent = String(i + 1)
      number.style.left = percent(x)
      number.style.top = percent(y)
      return number
    })

    const gaze = document.createElement('span')
    gaze.className = 'gaze'

    this.container.replaceChildren(lines, ...numbers, gaze)
    ;[...lines.children].forEach((line, i) => appear(line, arrival(i + 1)))
    numbers.forEach((number, i) => appear(number, arrival(i)))
    animate(gaze, [
      ...stops.flatMap(({ x, y }, i) => {
        const position = { left: percent(x), top: percent(y), opacity: 1 }
        return [
          { ...position, offset: arrival(i) },
          { ...position, offset: Math.min(1, departure(i)), easing: 'ease-in-out' },
        ]
      }),
      { opacity: 0, offset: 1 },
    ])

    this.animations[this.animations.length - 1].onfinish = this.onChange
    if (!autoplay) this.animations.forEach((a) => a.finish())
    this.onChange()
  }

  toggle() {
    const { playing } = this
    this.animations.forEach((a) => (playing ? a.pause() : a.play()))
    this.onChange()
  }

  clear() {
    this.animations.forEach((a) => a.cancel())
    this.animations = []
    this.container.replaceChildren()
    this.onChange()
  }
}
