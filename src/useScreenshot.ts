import { useRef, useState } from 'react'
import { analyze, type Layers } from './analyze'
import { toAnalysisImage } from './image'

export interface Screenshot {
  url: string
  /** 解析が終わるまでは null */
  layers: Layers | null
}

export function useScreenshot() {
  const [screenshot, setScreenshot] = useState<Screenshot | null>(null)
  const [error, setError] = useState('')
  const lastRequested = useRef(0)

  async function load(blob: Blob) {
    const request = ++lastRequested.current
    const isLatest = () => request === lastRequested.current
    const url = URL.createObjectURL(blob)
    const image = new Image()
    image.src = url
    try {
      await image.decode()
    } catch {
      URL.revokeObjectURL(url)
      if (isLatest()) setError('画像として読み込めませんでした')
      return
    }
    if (!isLatest()) return URL.revokeObjectURL(url)

    setError('')
    setScreenshot((previous) => {
      if (previous) URL.revokeObjectURL(previous.url)
      return { url, layers: null }
    })
    try {
      const layers = await analyze(toAnalysisImage(image, image.naturalWidth, image.naturalHeight))
      setScreenshot((current) => (current?.url === url ? { url, layers } : current))
    } catch {
      if (isLatest()) setError('解析できませんでした')
    }
  }

  return { screenshot, error, load }
}
