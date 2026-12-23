import { Check, Package, Truck } from 'lucide-react'
import type { Order } from '@/lib/api'
import { dateText, statuses, statusNames, timeOf } from '@/lib/status'
import { cn } from '@/lib/utils'

// How the step the order is at looks. The ones before it are all a dark check.
const looks = {
  received: { Icon: Check, color: 'bg-primary text-primary-foreground' },
  shipped: { Icon: Truck, color: 'bg-blue-600 text-white' },
  delivered: { Icon: Package, color: 'bg-green-700 text-white' },
}

/** The three steps of an order, with the dates of those it has reached. */
export function StatusSteps({ order }: { order: Order }) {
  const current = statuses.indexOf(order.status)
  return (
    <ol aria-label="Sipariş durumu" className="flex flex-col gap-4 sm:flex-row sm:gap-3">
      {statuses.map((status, i) => {
        const reached = i <= current
        const time = reached && timeOf(order, status)
        const { Icon, color } = looks[status]
        return (
          <li
            key={status}
            aria-current={i === current ? 'step' : undefined}
            className={cn('flex gap-3', i > 0 && 'sm:flex-1', !reached && 'text-muted-foreground')}
          >
            {i > 0 && (
              <span aria-hidden className={cn('mt-3.5 hidden h-0.5 min-w-4 flex-1 sm:block', reached ? 'bg-primary' : 'bg-border')} />
            )}
            <span
              aria-hidden
              className={cn(
                'flex size-8 shrink-0 items-center justify-center rounded-full',
                i < current ? looks.received.color : reached ? color : 'bg-neutral-200 text-neutral-500',
              )}
            >
              {i < current ? <Check className="size-4" /> : <Icon className="size-4" />}
            </span>
            <span className="text-sm">
              <span className="block pt-1.5 font-medium whitespace-nowrap">
                {statusNames[status]}
                <span className="sr-only">, {i === current ? 'şu anki durum' : reached ? 'tamamlandı' : 'bekliyor'}</span>
              </span>
              {time && <span className="mt-0.5 block text-xs whitespace-nowrap text-muted-foreground">{dateText(time)}</span>}
            </span>
          </li>
        )
      })}
    </ol>
  )
}
