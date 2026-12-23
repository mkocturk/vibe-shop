import { useEffect } from 'react'
import { useSearchParams } from 'react-router'

/** Moves the address to the last page when the one in it is after that. Returns true meanwhile. list is there once it is loaded. */
export function useLastPage(list: { page_count: number } | undefined, page: number) {
  const [, setParams] = useSearchParams()
  const last = list && list.page_count > 0 && page > list.page_count ? list.page_count : undefined
  useEffect(() => {
    if (last === undefined) return
    setParams((params) => ({ ...Object.fromEntries(params), sayfa: String(last) }), { replace: true })
  }, [last, setParams])
  return last !== undefined
}
