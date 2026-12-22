import { useEffect, useState } from 'react'

type Finished<T> = { state: 'failed'; error: unknown } | { state: 'ready'; data: T }

/** Calls load when the page opens, and again each time load changes or retry is called. load must keep its identity. */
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
  const result = last?.load === load && last.attempt === attempt ? last.result : { state: 'loading' as const }
  return { ...result, retry: () => setAttempt((n) => n + 1) }
}
