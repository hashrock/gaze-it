import { ArrowRight, Lightbulb } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle, SheetTrigger } from '@/components/ui/sheet'

/** 画面の略図に置く四角。[x, y, 幅, 高さ]、全体は 80×50 */
type Box = [number, number, number, number]
interface Sketch {
  goal: Box
  others: Box[]
  /** ゴール以外も同じくらい強い色にする */
  loud?: boolean
  /** ゴールの中身。省くと塗りつぶし */
  goalAs?: 'image' | 'text'
}
interface Source {
  label: string
  url: string
}
interface Tip {
  title: string
  finding: string
  reflectedIn: string
  before: Sketch
  after: Sketch
  sources: Source[]
}

const BUSCHER = { label: 'Buscher et al. (2009)', url: 'https://doi.org/10.1145/1518701.1518705' }
const UEYES = { label: 'Jiang et al. (2023)', url: 'https://arxiv.org/abs/2402.05202' }
const DJAMASBI = { label: 'Djamasbi et al. (2010)', url: 'https://doi.org/10.1016/j.ijhcs.2009.12.006' }
const WOLFE = { label: 'Wolfe & Horowitz (2017)', url: 'https://doi.org/10.1038/s41562-017-0058' }

const LINES: Box[] = [[6, 20, 40, 4], [6, 28, 34, 4], [6, 36, 38, 4]]
const GRID: Box[] = [[6, 8, 18, 14], [31, 8, 18, 14], [6, 28, 18, 14], [31, 28, 18, 14], [56, 28, 18, 14]]

const TIPS: Tip[] = [
  {
    title: '左上に寄せる',
    finding: 'Web で何かを探す人は、左上を早く見ました。右側を見るまでには約 3 秒かかりました。',
    reflectedIn: '「最初に目が行く場所」に出る',
    before: { goal: [58, 38, 16, 7], others: LINES },
    after: { goal: [6, 7, 16, 7], others: LINES },
    sources: [BUSCHER, UEYES],
  },
  {
    title: '大きくする',
    finding: 'Web の部品がどれだけ見られるかに、最も強く関わったのは大きさでした。',
    reflectedIn: '「最初に目が行く場所」に出る',
    before: { goal: [6, 8, 12, 5], others: LINES },
    after: { goal: [6, 5, 44, 11], others: LINES },
    sources: [BUSCHER],
  },
  {
    title: '短い言葉で見せる',
    finding: '文字は画像より見られやすい傾向でした。ただし、長い文章のかたまりは最初に見られにくいものでした。',
    reflectedIn: '一部だけ出る(長い文章も強く出る)',
    before: { goal: [6, 7, 34, 14], others: [[6, 28, 66, 4], [6, 36, 58, 4]], goalAs: 'image' },
    after: { goal: [6, 7, 34, 14], others: [[6, 28, 66, 4], [6, 36, 58, 4]], goalAs: 'text' },
    sources: [UEYES, DJAMASBI],
  },
  {
    title: '1 つだけ違う見た目にする',
    finding: 'まわりと違い、まわりどうしが似ているほど目立ちます。色・大きさ・向き・動きの違いが効きます。',
    reflectedIn: '色と向きは「まわりから浮いている場所」に出る',
    before: { goal: [56, 8, 18, 14], others: GRID, loud: true },
    after: { goal: [56, 8, 18, 14], others: GRID },
    sources: [WOLFE],
  },
  {
    title: 'ありそうな場所に置く',
    finding: '目的がある人は、目立つものより、ありそうな場所や知っている特徴を手がかりに探します。',
    reflectedIn: 'gaze-it では測れない',
    before: { goal: [32, 20, 14, 7], others: [[6, 8, 40, 4], [6, 34, 30, 4]] },
    after: { goal: [58, 38, 16, 7], others: [[6, 8, 40, 4], [6, 16, 30, 4], [6, 24, 36, 4], [38, 38, 16, 7]] },
    sources: [WOLFE],
  },
]

export function Guide() {
  // 画面の丸を見ながら読めるように、背景を覆わない
  return (
    <Sheet modal={false}>
      <SheetTrigger asChild>
        <Button variant="outline" size="sm">
          <Lightbulb />
          順位を変えるには
        </Button>
      </SheetTrigger>
      <SheetContent className="gap-0 overflow-y-auto">
        <SheetHeader>
          <SheetTitle>見られる順位を変えるには</SheetTitle>
          <SheetDescription>
            青が見つけてほしいものです。先に見られては困るものには、逆のことをします。
          </SheetDescription>
        </SheetHeader>
        <ol className="grid gap-6 px-4 pb-6">
          {TIPS.map((tip, i) => (
            <li key={tip.title} className="grid gap-2 text-sm">
              <h3 className="font-medium">
                {i + 1}. {tip.title}
              </h3>
              <div className="flex items-center gap-2">
                <SketchView {...tip.before} />
                <ArrowRight className="size-4 shrink-0 text-muted-foreground" />
                <SketchView {...tip.after} />
              </div>
              <p>{tip.finding}</p>
              <p className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
                <Badge variant="secondary">{tip.reflectedIn}</Badge>
                {tip.sources.map(({ label, url }) => (
                  <a key={url} className="underline" href={url} target="_blank" rel="noreferrer">
                    {label}
                  </a>
                ))}
              </p>
            </li>
          ))}
        </ol>
        <p className="border-t px-4 py-3 text-xs text-muted-foreground">
          論文で見られた傾向です。変えたら、もう一度スクリーンショットを撮って比べてください。
        </p>
      </SheetContent>
    </Sheet>
  )
}

function SketchView({ goal, others, loud, goalAs }: Sketch) {
  const [x, y, , height] = goal
  const rect = ([x, y, width, height]: Box) => ({ x, y, width, height, rx: 1.5 })
  const loudColors = ['fill-orange-400', 'fill-rose-400', 'fill-emerald-400', 'fill-violet-400', 'fill-amber-400']
  return (
    <svg viewBox="0 0 80 50" aria-hidden className="min-w-0 flex-1 rounded-md border bg-background">
      {others.map((box, i) => (
        <rect key={i} {...rect(box)} className={loud ? loudColors[i % loudColors.length] : 'fill-muted-foreground/25'} />
      ))}
      {goalAs === 'text' ? (
        <text x={x} y={y + height - 3} className="fill-blue-600 text-[10px] font-bold">
          今すぐ試す
        </text>
      ) : (
        <rect {...rect(goal)} className="fill-blue-600" />
      )}
      {goalAs === 'image' && (
        <g className="fill-white/80">
          <circle cx={x + 9} cy={y + 5} r={2} />
          <path d={`M${x + 5} ${y + height - 2} l8 -6 l5 4 l5 -6 l7 8 z`} />
        </g>
      )}
    </svg>
  )
}
