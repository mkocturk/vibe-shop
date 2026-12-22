import { useEffect, useState } from 'react'

type Finished<T> = { state: 'failed'; error: unknown } | { state: 'ready'; data: T }

/** Calls load when the page opens, and again each time load changes or retry is called. load must keep its identity.
 * While loading, previous is what was there before, if anything. */
export function useLoad<T>(load: () => Promise<T>) {
  const [attempt, setAttempt] = useState(0)
  const [last, setLast] = useState<{ load: () => Promise<T>; attempt: number; result: Finished<T> }>()

  useEffect(() => {
    let current = true
    const finish = (result: Finished<T>) => current && setLast({ load, attempt, result })
    load().then(
      (data) => finish({ state: 'ready', data }),
      (error) => finish({ state: 'failed', error }),
    )
    return () => {
      current = false
    }
  }, [load, attempt])

  // A result that belongs to an earlier load or attempt is not shown.
  const result: Finished<T> | { state: 'loading'; previous?: T } =
    last?.load === load && last.attempt === attempt
      ? last.result
      : { state: 'loading', previous: last?.result.state === 'ready' ? last.result.data : undefined }
  return { ...result, retry: () => setAttempt((n) => n + 1) }
}
