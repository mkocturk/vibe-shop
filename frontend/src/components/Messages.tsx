import { CircleAlert } from 'lucide-react'
import type { ReactNode } from 'react'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { cn } from '@/lib/utils'

/** Grey boxes in place of what is still being loaded: one for each size. */
export function Loading({ boxes, className }: { boxes: string[]; className?: string }) {
  return (
    <div role="status" aria-label="Yükleniyor" className={className}>
      {boxes.map((size, i) => (
        <Skeleton key={i} className={cn('bg-neutral-200/70', size)} />
      ))}
    </div>
  )
}

/** Shown in place of a list that has nothing in it. */
export function Empty({ children }: { children: ReactNode }) {
  return (
    <div className="flex flex-col items-center gap-4 rounded-lg border border-dashed bg-card px-6 py-16 text-center text-muted-foreground">
      {children}
    </div>
  )
}

export function LoadFailed({
  message = 'Bir şeyler ters gitti, tekrar dene',
  onRetry,
}: {
  message?: string
  onRetry: () => void
}) {
  return (
    <div role="alert" className="flex flex-col items-center gap-4 rounded-lg border bg-card px-6 py-16 text-center">
      <CircleAlert aria-hidden className="size-6 text-destructive" />
      <p>{message}</p>
      <Button variant="outline" size="lg" onClick={onRetry}>
        Tekrar dene
      </Button>
    </div>
  )
}
