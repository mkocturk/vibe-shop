import { Search } from 'lucide-react'
import { useEffect, useEffectEvent, useState } from 'react'

const PAUSE = 300 // ms without typing before the search starts
export const MAX_SEARCH = 100 // the API's limit

/** Calls onSearch after a pause in the typing. value is the search in the address; the box follows it when it changes by itself. */
export function SearchBox({ value, onSearch }: { value: string; onSearch: (search: string) => void }) {
  const [text, setText] = useState(value)
  const [seen, setSeen] = useState(value)
  const [sent, setSent] = useState<string>() // what was given to onSearch and is not in the address yet

  if (value !== seen) {
    setSeen(value)
    setSent(undefined)
    if (value !== sent) setText(value) // Back, a link. After an own search the box keeps what has been typed since.
  }

  const search = useEffectEvent((next: string) => {
    setSent(next)
    onSearch(next)
  })
  useEffect(() => {
    const next = text.trim()
    if (next === value) return
    const timer = setTimeout(() => search(next), PAUSE)
    return () => clearTimeout(timer)
  }, [text, value])

  return (
    <div className="relative w-full sm:w-72">
      <Search aria-hidden className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
      <input
        type="search"
        aria-label="Ürün ara"
        placeholder="Ürün ara"
        maxLength={MAX_SEARCH}
        value={text}
        onChange={(event) => setText(event.target.value)}
        className="h-10 w-full rounded-lg border bg-card pr-3 pl-9 text-sm outline-none placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"
      />
    </div>
  )
}
