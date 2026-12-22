import type { TargetReport } from './gaze/measure'

const percent = (ratio: number) => `${(ratio * 100).toFixed(ratio > 0 && ratio < 0.1 ? 1 : 0)}%`

export function reportHtml(report: TargetReport, fixations: number): string {
  const { trials, reached, arrivals, medianArrival, meanOutside, meanDistance } = report
  const missed = trials - reached
  const tallest = Math.max(...arrivals, 1)
  const first = arrivals[0] > 0 ? 0 : 1
  const bars = arrivals
    .slice(first)
    .map((count, i) => {
      const label = `${i + first}回目に到達: ${count}回 (${percent(count / trials)})`
      return `<div style="--share:${count / tallest}" title="${label}" role="img" aria-label="${label}"></div>`
    })
    .join('')
  const arrival = medianArrival === null ? '到達なし' : `${medianArrival}回`

  return `
    <div class="headline">
      <strong>${percent(reached / trials)}</strong>
      <span>が到達 <span class="quiet">${reached} / ${trials}回</span></span>
    </div>
    <div>
      <div class="bars">${bars}</div>
      <div class="axis quiet"><span>${first}</span><span>初めて届いた注視(最多 ${percent(tallest / trials)})</span><span>${fixations}回目</span></div>
    </div>
    <dl>
      <dt>未到達</dt><dd>${percent(missed / trials)}</dd>
      <dt>初回到達まで<br /><span class="quiet">届いた試行だけの中央値</span></dt><dd>${arrival}</dd>
      <dt>領域外への注視<br /><span class="quiet">全試行の平均</span></dt><dd>${meanOutside.toFixed(1)}回</dd>
      <dt>総移動距離<br /><span class="quiet">全試行の平均</span></dt><dd>${Math.round(meanDistance).toLocaleString()}px</dd>
    </dl>
    <button type="button" data-action="clear-target">領域を消す</button>`
}
