import { drawHeat, marksSvg } from './draw'
import { fixationDensity, measureTarget, type Rect } from './gaze/measure'
import type { Point, Scanpath, SimulationSettings } from './gaze/simulate'
import { toAnalysisImage } from './image'
import { runLatest } from './jobs'
import { reportHtml } from './report'
import { drawSample, SAMPLE_TARGET } from './sample'
import type { Feature, SaliencyMaps } from './saliency/saliency'

type View = 'saliency' | 'path' | 'density'

const element = <T extends Element>(selector: string) => document.querySelector<T>(selector)!
const workspace = element<HTMLElement>('#workspace')
const stage = element<HTMLElement>('#stage')
const screenshot = element<HTMLImageElement>('#screenshot')
const heat = element<HTMLCanvasElement>('#heat')
const marks = element<SVGElement>('#marks')
const message = element<HTMLElement>('#message')
const reportBox = element<HTMLElement>('#report')
const fileInput = element<HTMLInputElement>('#file')
const trialInput = element<HTMLInputElement>('#trial')
const opacityInput = element<HTMLInputElement>('#opacity')

const CENTER: Point = { x: 0.5, y: 0.5 }
const DRAG_THRESHOLD = 5

let maps: SaliencyMaps | null = null
let start = CENTER
let target: Rect | null = null
let paths: Scanpath[] = []
let settings = readSettings()

const checkedValue = (name: string) =>
  element<HTMLInputElement>(`input[name="${name}"]:checked`).value
const currentView = () => checkedValue('view') as View

function readNumber(selector: string): number {
  const input = element<HTMLInputElement>(selector)
  const value = Number.isNaN(input.valueAsNumber) ? Number(input.defaultValue) : input.valueAsNumber
  const limited = Math.min(Number(input.max), Math.max(Number(input.min), value))
  input.valueAsNumber = input.type === 'number' ? Math.round(limited) : limited
  return input.valueAsNumber
}

function readSettings(): SimulationSettings {
  return {
    visibleRange: readNumber('#visibleRange'),
    revisitInhibition: readNumber('#revisitInhibition'),
    fixations: readNumber('#fixations'),
    trials: readNumber('#trials'),
    seed: readNumber('#seed'),
  }
}

async function loadImage(blob: Blob, initialTarget: Rect | null = null) {
  const url = URL.createObjectURL(blob)
  const image = new Image()
  image.src = url
  try {
    await image.decode()
  } catch {
    URL.revokeObjectURL(url)
    message.textContent = '画像として読み込めませんでした'
    return
  }

  URL.revokeObjectURL(screenshot.src)
  screenshot.src = url
  maps = null
  paths = []
  start = CENTER
  target = initialTarget
  element<HTMLElement>('#empty').hidden = true
  stage.hidden = false
  element<HTMLElement>('#panel').hidden = false
  message.textContent = '解析中…'
  fitStage(image.naturalWidth, image.naturalHeight)
  render()

  const result = await runLatest(
    'analyze',
    toAnalysisImage(image, image.naturalWidth, image.naturalHeight),
  )
  if (!result) return
  maps = result
  render()
  await updatePaths()
}

async function updatePaths() {
  const analyzed = maps
  if (!analyzed) return
  const requested = readSettings()
  message.textContent = '計算中…'
  const result = await runLatest('simulate', { saliency: analyzed.total, start, settings: requested })
  if (!result || maps !== analyzed) return
  settings = requested
  paths = result
  trialInput.max = String(settings.trials)
  message.textContent = paths[0].length > 1 ? '' : '目立つ場所が見つからない画像です'
  render()
}

function fitStage(width: number, height: number) {
  const padding = 48
  const scale = Math.min(
    (workspace.clientWidth - padding) / width,
    (workspace.clientHeight - padding) / height,
    1,
  )
  stage.style.width = `${width * scale}px`
  stage.style.height = `${height * scale}px`
}

function render() {
  const view = currentView()
  document.body.dataset.view = view
  heat.hidden = !maps || view === 'path'
  heat.style.opacity = opacityInput.value
  if (maps && view === 'saliency') {
    const layer = checkedValue('layer') as Feature | 'total'
    drawHeat(heat, layer === 'total' ? maps.total : maps.features[layer])
  }
  if (maps && view === 'density') {
    drawHeat(heat, fixationDensity(paths, maps.total.width, maps.total.height))
  }
  renderMarks()
  renderReport()
}

function renderMarks() {
  const path = currentView() === 'path' ? (paths[readNumber('#trial') - 1] ?? []) : []
  marks.innerHTML = marksSvg({ start, target, path }, stage.clientWidth, stage.clientHeight)
}

function renderReport() {
  const ready = target !== null && paths.length > 0
  element<HTMLElement>('#target-hint').hidden = target !== null
  reportBox.hidden = !ready
  if (!target || !ready) return
  const imageSize = { width: screenshot.naturalWidth, height: screenshot.naturalHeight }
  reportBox.innerHTML = reportHtml(
    measureTarget(paths, target, settings.fixations, imageSize),
    settings.fixations,
  )
}

function pointOnStage(event: PointerEvent): Point {
  const bounds = stage.getBoundingClientRect()
  const ratio = (v: number) => Math.min(1, Math.max(0, v))
  return {
    x: ratio((event.clientX - bounds.left) / bounds.width),
    y: ratio((event.clientY - bounds.top) / bounds.height),
  }
}

const rectBetween = (a: Point, b: Point): Rect => ({
  x: Math.min(a.x, b.x),
  y: Math.min(a.y, b.y),
  width: Math.abs(a.x - b.x),
  height: Math.abs(a.y - b.y),
})

/** クリックは開始位置、ドラッグは目的領域 */
stage.addEventListener('pointerdown', (down) => {
  if (down.button !== 0) return
  const origin = pointOnStage(down)
  const previousTarget = target
  let dragging = false
  const gesture = new AbortController()
  const on = (type: 'pointermove' | 'pointerup' | 'pointercancel', f: (e: PointerEvent) => void) =>
    stage.addEventListener(type, f, { signal: gesture.signal })
  stage.setPointerCapture(down.pointerId)

  on('pointermove', (move) => {
    dragging ||=
      Math.hypot(move.clientX - down.clientX, move.clientY - down.clientY) >= DRAG_THRESHOLD
    if (!dragging) return
    target = rectBetween(origin, pointOnStage(move))
    renderMarks()
  })
  on('pointerup', () => {
    gesture.abort()
    if (dragging) return renderReport()
    start = origin
    if (currentView() === 'saliency') element<HTMLInputElement>('[value="path"]').checked = true
    render()
    void updatePaths()
  })
  on('pointercancel', () => {
    gesture.abort()
    target = previousTarget
    renderMarks()
  })
})

document.addEventListener('click', async (event) => {
  const action = (event.target as Element).closest<HTMLElement>('[data-action]')?.dataset.action
  if (action === 'open') fileInput.click()
  if (action === 'sample') await loadImage(await drawSample(), SAMPLE_TARGET)
  if (action === 'clear-target') {
    target = null
    render()
  }
})

fileInput.addEventListener('change', () => {
  const file = fileInput.files?.[0]
  fileInput.value = ''
  if (file) void loadImage(file)
})

function loadFrom(transfer: DataTransfer | null) {
  const file = transfer?.files[0]
  if (file) void loadImage(file)
}
window.addEventListener('paste', (event) => loadFrom(event.clipboardData))
window.addEventListener('dragover', (event) => {
  event.preventDefault()
  workspace.classList.add('dropping')
})
window.addEventListener('dragleave', () => workspace.classList.remove('dropping'))
window.addEventListener('drop', (event) => {
  event.preventDefault()
  workspace.classList.remove('dropping')
  loadFrom(event.dataTransfer)
})

element('details').addEventListener('change', () => void updatePaths())
for (const input of document.querySelectorAll('#views input, [name="layer"], #opacity')) {
  input.addEventListener('input', render)
}
trialInput.addEventListener('change', renderMarks)
new ResizeObserver(() => {
  if (stage.hidden) return
  fitStage(screenshot.naturalWidth, screenshot.naturalHeight)
  renderMarks()
}).observe(workspace)
