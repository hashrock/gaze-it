import { Download, Eye, ImagePlus, LoaderCircle, Palette, Sparkles, Target, X } from 'lucide-react'
import { useEffect, useMemo, useRef, useState } from 'react'
import { Button } from '@/components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { About } from './About'
import { download, exportImage } from './exportImage'
import { Guide } from './Guide'
import { drawSample } from './sample'
import { goalOutlook, type Area, type GoalOutlook } from './saliency/goalOutlook'
import { visitOrder } from './saliency/strongestPlaces'
import { Stage } from './Stage'
import { useScreenshot } from './useScreenshot'

type View = 'attention' | 'total'

const VIEWS = {
  attention: { name: '最初に目が行く場所', use: '初めて開いた人に、何の画面かが伝わるかを見ます。' },
  total: { name: 'まわりから浮いている場所', use: '探しているものは、浮いているほど早く見つかります。' },
}

export function App() {
  const { screenshot, error, load } = useScreenshot()
  const [view, setView] = useState<View>('attention')
  const [goal, setGoal] = useState<Area | null>(null)
  const [dropping, setDropping] = useState(false)
  const [saveFailed, setSaveFailed] = useState(false)
  const fileInput = useRef<HTMLInputElement>(null)
  const layers = screenshot?.layers ?? null
  const outlook = useMemo(() => (layers && goal ? goalOutlook(layers.attention, goal) : null), [layers, goal])
  const tour = useMemo(() => (layers ? visitOrder(layers.attention) : []), [layers])
  const isAttention = view === 'attention'

  useEffect(() => {
    setGoal(null)
    setSaveFailed(false)
  }, [screenshot?.url])

  useEffect(() => {
    const listening = new AbortController()
    const { signal } = listening
    const loadFrom = (transfer: DataTransfer | null) => {
      const file = transfer?.files[0]
      if (file) void load(file)
    }
    window.addEventListener('paste', (event) => loadFrom(event.clipboardData), { signal })
    window.addEventListener('dragover', (event) => (event.preventDefault(), setDropping(true)), { signal })
    window.addEventListener('dragleave', () => setDropping(false), { signal })
    window.addEventListener(
      'drop',
      (event) => {
        event.preventDefault()
        setDropping(false)
        loadFrom(event.dataTransfer)
      },
      { signal },
    )
    return () => listening.abort()
  }, [])

  const shownGoal = isAttention ? goal : null
  const shownAhead = isAttention ? (outlook?.ahead ?? []) : []

  async function save() {
    if (!screenshot || !layers) return
    try {
      const blob = await exportImage(screenshot.url, layers[view], shownGoal, shownAhead)
      download(blob, `gaze-it-${VIEWS[view].name}.png`)
    } catch {
      setSaveFailed(true)
    }
  }

  const openButton = (
    <Button variant={screenshot ? 'outline' : 'default'} onClick={() => fileInput.current?.click()}>
      <ImagePlus />
      画像を選ぶ
    </Button>
  )

  return (
    <div
      className={`grid h-dvh grid-rows-[auto_minmax(0,1fr)_auto] bg-muted/50 ${dropping ? 'outline-2 -outline-offset-8 outline-blue-600' : ''}`}
    >
      <header className="flex flex-wrap items-center gap-3 border-b bg-background px-4 py-3">
        <h1 className="font-semibold">gaze-it</h1>
        {screenshot && (
          <Tabs value={view} onValueChange={(value) => setView(value as View)}>
            <TabsList>
              <TabsTrigger value="attention">
                <Eye />
                {VIEWS.attention.name}
              </TabsTrigger>
              <TabsTrigger value="total">
                <Palette />
                {VIEWS.total.name}
              </TabsTrigger>
            </TabsList>
          </Tabs>
        )}
        <div className="ml-auto flex items-center gap-1">
          {screenshot && openButton}
          {layers && (
            <Button variant="outline" onClick={save}>
              <Download />
              画像を保存
            </Button>
          )}
          <About />
        </div>
        {screenshot && <p className="w-full text-sm text-muted-foreground">{VIEWS[view].use}</p>}
      </header>

      <main className="grid min-h-0 place-items-center overflow-hidden p-4">
        {screenshot ? (
          <Stage
            url={screenshot.url}
            heat={layers?.[view] ?? null}
            goal={shownGoal}
            ahead={shownAhead}
            tour={isAttention ? tour : []}
            onGoalDrawn={isAttention ? setGoal : undefined}
          />
        ) : (
          <div className="grid justify-items-center gap-4 text-center">
            <p className="text-lg font-medium">見つけてほしいものは、すぐ目に入る?</p>
            <p className="text-sm text-muted-foreground">
              画面のスクリーンショットをドロップ、または貼り付け。画像は外に送りません。
            </p>
            <div className="flex gap-2">
              {openButton}
              <Button variant="outline" onClick={async () => load(await drawSample())}>
                <Sparkles />
                サンプルで試す
              </Button>
            </div>
          </div>
        )}
      </main>

      <footer
        role="status"
        className="flex min-h-14 items-center justify-center gap-2 px-4 pb-3 text-center text-sm [&>svg]:size-4 [&>svg]:shrink-0"
      >
        {error ? (
          <span className="text-destructive">{error}</span>
        ) : saveFailed ? (
          <span className="text-destructive">画像を保存できませんでした</span>
        ) : !screenshot ? null : !layers ? (
          <>
            <LoaderCircle className="animate-spin" />
            解析中…
          </>
        ) : isAttention ? (
          <>
            <Target />
            {describeGoal(goal, outlook)}
            {goal && (
              <Button variant="ghost" size="icon-sm" aria-label="囲みを消す" onClick={() => setGoal(null)}>
                <X />
              </Button>
            )}
            {outlook && <Guide />}
          </>
        ) : (
          <>
            <Palette />
            押してほしいものより、飾りや広告のほうが浮いていませんか?
          </>
        )}
      </footer>
      <input
        ref={fileInput}
        type="file"
        accept="image/*"
        hidden
        onChange={({ target }) => {
          const file = target.files?.[0]
          target.value = ''
          if (file) void load(file)
        }}
      />
    </div>
  )
}

function describeGoal(goal: Area | null, outlook: GoalOutlook | null): string {
  if (!goal) return '人が見そうな順の一例です。見つけてほしいもの(「保存」ボタンやリストなど)を、ドラッグで囲んでください。'
  if (!outlook) return '囲んだ場所に文字が見当たらないので、推定できません。'
  const { seenWithin3s, ahead } = outlook
  const people = seenWithin3s < 0.1 ? '10% 未満' : `約 ${Math.round(seenWithin3s * 10) * 10}%`
  const reach = `3 秒以内に見る人は、${people}です。`
  return ahead.length === 0 ? reach : `${reach}丸の場所のほうが、先に目に入りそうです。`
}
