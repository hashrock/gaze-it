import { analyze } from './analyze'
import { drawHeat } from './heat'
import { toAnalysisImage } from './image'
import { drawSample } from './sample'
import type { SaliencyMaps } from './saliency/saliency'
import { favorTopLeft } from './saliency/topLeft'
import { visitOrder } from './saliency/visitOrder'
import type { Plane } from './saliency/plane'
import { Tour } from './tour'

const element = <T extends Element>(selector: string) => document.querySelector<T>(selector)!
const workspace = element<HTMLElement>('#workspace')
const stage = element<HTMLElement>('#stage')
const screenshot = element<HTMLImageElement>('#screenshot')
const heat = element<HTMLCanvasElement>('#heat')
const message = element<HTMLElement>('#message')
const fileInput = element<HTMLInputElement>('#file')
const opacityInput = element<HTMLInputElement>('#opacity')
const playButton = element<HTMLButtonElement>('#play')

const reducedMotion = matchMedia('(prefers-reduced-motion: reduce)')
const tour = new Tour(element('#tour'), () => {
  playButton.textContent = tour.playing ? '停止' : '再生'
})

type Layers = Record<string, Plane>
let layers: Layers | null = null
let lastRequested = 0
let shown = 0

async function loadImage(blob: Blob) {
  const request = ++lastRequested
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
  if (request < shown) return URL.revokeObjectURL(url)

  shown = request
  URL.revokeObjectURL(screenshot.src)
  screenshot.src = url
  layers = null
  tour.clear()
  playButton.disabled = true
  element<HTMLElement>('#empty').hidden = true
  element<HTMLElement>('#panel').hidden = false
  stage.hidden = false
  message.textContent = '解析中…'
  fitStage(image.naturalWidth, image.naturalHeight)
  renderHeat()

  const result = await analyze(toAnalysisImage(image, image.naturalWidth, image.naturalHeight))
  if (request !== shown) return
  layers = toLayers(result)
  renderHeat()
  showTour()
}

const toLayers = ({ total, features }: SaliencyMaps): Layers => ({
  total,
  ...features,
  topLeft: favorTopLeft(total),
})

const selectedLayer = () => element<HTMLInputElement>('[name="layer"]:checked').value

/** 内訳を見ている間も、巡る順は総合のまま。左上の偏りだけは順番を変える。 */
const tourLayer = () => (selectedLayer() === 'topLeft' ? 'topLeft' : 'total')
let shownTour = 'total'

function showTour() {
  if (!layers) return
  shownTour = tourLayer()
  const stops = visitOrder(layers[shownTour])
  playButton.disabled = stops.length < 2
  message.textContent = stops.length > 0 ? '' : '目立つ場所が見つからない画像です'
  tour.show(stops, !reducedMotion.matches)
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

function renderHeat() {
  heat.hidden = !layers
  heat.style.opacity = opacityInput.value
  if (layers) drawHeat(heat, layers[selectedLayer()])
}

document.addEventListener('click', async (event) => {
  const action = (event.target as Element).closest<HTMLElement>('[data-action]')?.dataset.action
  if (action === 'open') fileInput.click()
  if (action === 'sample') await loadImage(await drawSample())
})
playButton.addEventListener('click', () => tour.toggle())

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

for (const input of document.querySelectorAll('[name="layer"], #opacity')) {
  input.addEventListener('input', renderHeat)
}
document.addEventListener('change', (event) => {
  if ((event.target as Element).matches('[name="layer"]') && tourLayer() !== shownTour) showTour()
})
new ResizeObserver(() => {
  if (!stage.hidden) fitStage(screenshot.naturalWidth, screenshot.naturalHeight)
}).observe(workspace)
