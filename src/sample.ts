import type { Rect } from './gaze/measure'

const WIDTH = 1440
const HEIGHT = 900
const SAVE_BUTTON = { x: 1188, y: 800, width: 132, height: 44 }

export const SAMPLE_TARGET: Rect = {
  x: (SAVE_BUTTON.x - 8) / WIDTH,
  y: (SAVE_BUTTON.y - 8) / HEIGHT,
  width: (SAVE_BUTTON.width + 16) / WIDTH,
  height: (SAVE_BUTTON.height + 16) / HEIGHT,
}

/** 架空の設定画面 */
export function drawSample(): Promise<Blob> {
  const canvas = new OffscreenCanvas(WIDTH, HEIGHT)
  const c = canvas.getContext('2d')!

  const box = (x: number, y: number, w: number, h: number, fill: string, stroke?: string, r = 6) => {
    c.beginPath()
    c.roundRect(x, y, w, h, r)
    c.fillStyle = fill
    c.fill()
    if (stroke) {
      c.strokeStyle = stroke
      c.stroke()
    }
  }
  const text = (value: string, x: number, y: number, size = 16, color = '#333', weight = 400) => {
    c.font = `${weight} ${size}px system-ui, sans-serif`
    c.fillStyle = color
    c.fillText(value, x, y)
  }

  box(0, 0, WIDTH, HEIGHT, '#fff', undefined, 0)
  box(0, 0, 240, HEIGHT, '#f4f5f7', undefined, 0)
  text('Notebook', 32, 52, 20, '#222', 700)
  ;['ホーム', 'ノート', '共有', 'お知らせ', '設定'].forEach((label, i) => {
    if (label === '設定') box(16, 88 + i * 48, 208, 40, '#e2e6ec')
    text(label, 36, 114 + i * 48, 16)
  })
  box(180, 243, 28, 20, '#e5383b', undefined, 10)
  text('3', 190, 258, 13, '#fff', 700)

  text('プロフィール設定', 300, 76, 28, '#222', 700)
  box(300, 108, 1020, 72, '#fff4d6')
  text('有料プランなら、保存できるノートの数が無制限になります', 328, 150, 16, '#5c4a14')
  box(1160, 124, 136, 40, '#f0a202')
  text('詳しく見る', 1188, 150, 16, '#222', 600)

  ;[
    ['表示名', '山田 はな'],
    ['メールアドレス', 'hana@example.com'],
    ['言語', '日本語'],
    ['タイムゾーン', '東京 (GMT+9)'],
  ].forEach(([label, value], i) => {
    const y = 232 + i * 96
    text(label, 300, y, 14, '#666')
    box(300, y + 14, 560, 44, '#fff', '#c9ced6')
    text(value, 316, y + 42)
  })
  c.beginPath()
  c.arc(1120, 340, 84, 0, Math.PI * 2)
  c.fillStyle = '#7fb7be'
  c.fill()
  text('はな', 1076, 356, 44, '#fff', 600)
  text('画像を変更', 1080, 464, 16, '#2b6cb0')

  text('通知', 300, 648, 18, '#222', 600)
  ;['メールで受け取る', '週に一度まとめて受け取る'].forEach((label, i) => {
    box(300, 672 + i * 40, 20, 20, '#fff', '#9aa3af', 4)
    text(label, 332, 688 + i * 40)
  })

  box(1040, 800, 132, 44, '#fff', '#c9ced6')
  text('キャンセル', 1066, 828)
  box(SAVE_BUTTON.x, SAVE_BUTTON.y, SAVE_BUTTON.width, SAVE_BUTTON.height, '#2b6cb0')
  text('保存', 1238, 828, 16, '#fff', 600)
  return canvas.convertToBlob()
}
