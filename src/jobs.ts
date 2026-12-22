import type { Handlers, JobName } from './worker'

const worker = new Worker(new URL('./worker.ts', import.meta.url), { type: 'module' })
let lastId = 0
const latest = new Map<JobName, number>()

/** 同じ種類の新しい依頼が後から来ていたら null を返す。 */
export function runLatest<N extends JobName>(
  name: N,
  input: Parameters<Handlers[N]>[0],
): Promise<ReturnType<Handlers[N]> | null> {
  const id = ++lastId
  latest.set(name, id)
  return new Promise((resolve) => {
    const receive = ({ data }: MessageEvent) => {
      if (data.id !== id) return
      worker.removeEventListener('message', receive)
      resolve(latest.get(name) === id ? data.output : null)
    }
    worker.addEventListener('message', receive)
    worker.postMessage({ id, name, input })
  })
}
