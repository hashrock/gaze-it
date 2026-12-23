import { CircleHelp } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'

export function About() {
  return (
    <Popover>
      <PopoverTrigger asChild>
        <Button variant="ghost" size="icon" aria-label="どのくらい当たる?">
          <CircleHelp />
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" className="gap-3 text-sm">
        <p className="font-medium">どのくらい当たる?</p>
        <p>「3 秒以内に見る人」は、平均するとよく合いますが、画面によって 20% ほどずれます。小さいものほど低く出ます。</p>
        <p>丸の場所がゴールより先に見られていたのは、5 回に 4 回でした。</p>
        <p className="text-muted-foreground">
          目的なしに画面を眺めた人の記録に合わせました。何かを探す人の記録でも、値が高い場所ほど早く見られ、まわりから浮いているものほど早く見つかっていました。
        </p>
        <p className="text-xs text-muted-foreground">
          参考:{' '}
          <a className="underline" href="https://doi.org/10.1145/3544548.3581096" target="_blank" rel="noreferrer">
            UEyes (2023)
          </a>
          {' / '}
          <a className="underline" href="https://osf.io/hmg9b/" target="_blank" rel="noreferrer">
            VSGUI10K (2025)
          </a>
          {' / '}
          <a className="underline" href="https://doi.org/10.1109/34.730558" target="_blank" rel="noreferrer">
            Itti et al. (1998)
          </a>
        </p>
      </PopoverContent>
    </Popover>
  )
}
