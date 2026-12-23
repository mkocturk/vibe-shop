import type { ReactNode } from 'react'
import { cn } from '@/lib/utils'

/** The look of a box to type in. The height is up to the box. */
export const box =
  'w-full rounded-lg border bg-card px-3 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 aria-invalid:border-destructive'

type BoxProps = { id: string; 'aria-invalid': boolean; 'aria-describedby': string | undefined }

/** A box with its label above it, and what is wrong with it below. children gets what the box needs to belong to them. */
export function Field({
  id,
  label,
  problem,
  className,
  children,
}: {
  id: string
  label: string
  problem: string | undefined
  className?: string
  children: (props: BoxProps) => ReactNode
}) {
  const problemId = `${id}-problem`
  return (
    <div className={cn('flex flex-col gap-2', className)}>
      <label htmlFor={id} className="text-sm font-medium">
        {label}
      </label>
      {children({ id, 'aria-invalid': problem !== undefined, 'aria-describedby': problem && problemId })}
      {problem && (
        <p id={problemId} className="text-xs text-destructive">
          {problem}
        </p>
      )}
    </div>
  )
}
