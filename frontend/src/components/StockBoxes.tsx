import { Package, TriangleAlert } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link } from 'react-router'
import type { AdminProductPage } from '@/lib/api'
import { cn } from '@/lib/utils'

export type StockFilter = 'in' | 'out' | undefined

const boxes: { filter: StockFilter; count: 'all' | 'in' | 'out'; label: string; icon: ReactNode }[] = [
  { filter: undefined, count: 'all', label: 'Toplam ürün', icon: <Package className="size-5" /> },
  {
    filter: 'in',
    count: 'in',
    label: 'Stokta',
    icon: (
      <span className="grid size-5 place-items-center rounded-sm bg-green-100">
        <span className="size-2 rounded-full bg-green-600" />
      </span>
    ),
  },
  { filter: 'out', count: 'out', label: 'Tükenen', icon: <TriangleAlert className="size-5" /> },
]

/** How many products there are. Each box is a link that shows only those in the table. counts is missing until it is loaded. */
export function StockBoxes({
  counts,
  current,
  hrefOf,
}: {
  counts: AdminProductPage['stock_counts'] | undefined
  current: StockFilter
  hrefOf: (filter: StockFilter) => string
}) {
  return (
    <nav aria-label="Stok durumu" className="mb-6 grid gap-6 sm:grid-cols-3">
      {boxes.map(({ filter, count, label, icon }) => (
        <Link
          key={count}
          to={hrefOf(filter)}
          aria-current={filter === current || undefined}
          className="rounded-lg border bg-card p-5 shadow-xs outline-none hover:bg-muted focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 aria-[current]:border-foreground"
        >
          <span className="flex items-center justify-between text-sm text-muted-foreground">
            {label}
            <span aria-hidden>{icon}</span>
          </span>
          <span className={cn('mt-1 block text-2xl font-bold', count === 'out' && counts && counts.out > 0 && 'text-destructive')}>
            {counts ? counts[count].toLocaleString('tr') : '–'}
          </span>
        </Link>
      ))}
    </nav>
  )
}
