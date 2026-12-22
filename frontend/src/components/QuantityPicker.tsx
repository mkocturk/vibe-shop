import { Minus, Plus } from 'lucide-react'
import { useState } from 'react'
import { cn } from '@/lib/utils'

const MAX = 100 // the API's limit for one product in a cart

const button =
  'flex w-11 items-center justify-center outline-none hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50 disabled:pointer-events-none disabled:opacity-40'

/** Chooses a whole number from 1 to 100. A typed number counts when the field is left or Enter is pressed. */
export function QuantityPicker({
  value,
  onChange,
  invalid = false,
}: {
  value: number
  onChange: (value: number) => void
  invalid?: boolean
}) {
  const [typed, setTyped] = useState<string>() // what is in the field while it is being changed

  function finish() {
    if (typed !== undefined && /^\d+$/.test(typed.trim())) {
      const next = Math.min(MAX, Math.max(1, Number(typed)))
      if (next !== value) onChange(next)
    }
    setTyped(undefined)
  }

  return (
    <div className={cn('flex h-11 w-fit overflow-hidden rounded-lg border bg-card', invalid && 'border-destructive')}>
      <button type="button" aria-label="Azalt" className={button} disabled={value <= 1} onClick={() => onChange(value - 1)}>
        <Minus aria-hidden className="size-4" />
      </button>
      <input
        aria-label="Adet"
        aria-invalid={invalid}
        inputMode="numeric"
        autoComplete="off"
        className="w-14 border-x text-center text-sm outline-none focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:ring-inset"
        value={typed ?? value}
        onChange={(event) => setTyped(event.target.value)}
        onBlur={finish}
        onKeyDown={(event) => event.key === 'Enter' && finish()}
      />
      <button type="button" aria-label="Artır" className={button} disabled={value >= MAX} onClick={() => onChange(value + 1)}>
        <Plus aria-hidden className="size-4" />
      </button>
    </div>
  )
}
