import { Eye, ImagePlus, LoaderCircle, Palette, Sparkles, Target, X } from 'lucide-react'
import { useEffect, useMemo, useRef, useState } from 'react'
import { Button } from '@/components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { About } from './About'
import { drawSample } from './sample'
import { placesAhead, type Area } from './saliency/placesAhead'
import { visitOrder } from './saliency/strongestPlaces'
import { Stage } from './Stage'
import { useScreenshot } from './useScreenshot'

type View = 'attention' | 'total'

export function App() {
  const { screenshot, error, load } = useScreenshot()
  const [view, setView] = useState<View>('attention')
  const [goal, setGoal] = useState<Area | null>(null)
  const [dropping, setDropping] = useState(false)
  const fileInput = useRef<HTMLInputElement>(null)
  const layers = screenshot?.layers ?? null
  const ahead = useMemo(() => (layers && goal ? placesAhead(layers.attention, goal) : []), [layers, goal])
  const tour = useMemo(() => (layers ? visitOrder(layers.attention) : []), [layers])
  const isAttention = view === 'attention'

  useEffect(() => setGoal(null), [screenshot?.url])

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
                見られやすさ
              </TabsTrigger>
              <TabsTrigger value="total">
                <Palette />
                目立ち方
              </TabsTrigger>
            </TabsList>
          </Tabs>
        )}
        <div className="ml-auto flex items-center gap-1">
          {screenshot && openButton}
          <About />
        </div>
      </header>

      <main className="grid min-h-0 place-items-center overflow-hidden p-4">
        {screenshot ? (
          <Stage
            url={screenshot.url}
            heat={layers?.[view] ?? null}
            goal={isAttention ? goal : null}
            ahead={isAttention ? (ahead ?? []) : []}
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
        ) : !screenshot ? null : !layers ? (
          <>
            <LoaderCircle className="animate-spin" />
            解析中…
          </>
        ) : isAttention ? (
          <>
            <Target />
            {describeGoal(goal, ahead)}
            {goal && (
              <Button variant="ghost" size="icon-sm" aria-label="囲みを消す" onClick={() => setGoal(null)}>
                <X />
              </Button>
            )}
          </>
        ) : (
          <>
            <Palette />
            色や形が浮いている場所です。大事なボタンより、飾りや広告が目立っていませんか?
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

function describeGoal(goal: Area | null, ahead: ReturnType<typeof placesAhead>): string {
  if (!goal) return '人が見そうな順の一例です。見つけてほしいもの(「保存」ボタンなど)を、ドラッグで囲んでください。'
  if (!ahead) return '囲んだ場所に文字が見当たらないので、比べられません。'
  if (ahead.length === 0) return 'はっきり先に目に入りそうな場所は見当たりません。'
  return '丸の場所が、先に目に入りそうです。目的に関係ないものは、弱める候補です。'
}
