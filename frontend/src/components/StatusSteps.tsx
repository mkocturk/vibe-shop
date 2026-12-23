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

/** The three steps of an order, with the dates of those it has reached. Side by side where there is room, unless vertical. */
export function StatusSteps({ order, vertical = false }: { order: Order; vertical?: boolean }) {
  const current = statuses.indexOf(order.status)
  return (
    <ol aria-label="Sipariş durumu" className={cn('flex flex-col gap-4', !vertical && 'sm:flex-row sm:gap-3')}>
      {statuses.map((status, i) => {
        const reached = i <= current
        const time = reached && timeOf(order, status)
        const { Icon, color } = looks[status]
        return (
          <li
            key={status}
            aria-current={i === current ? 'step' : undefined}
            className={cn('relative flex min-h-12 gap-3', !vertical && 'sm:min-h-0', !vertical && i > 0 && 'sm:flex-1', !reached && 'text-muted-foreground')}
          >
            {i > 0 && (
              <span
                aria-hidden
                className={cn(
                  // From the step above, or from the one at the left.
                  'absolute -top-7 left-[15px] h-6 w-0.5',
                  !vertical && 'sm:static sm:mt-3.5 sm:h-0.5 sm:w-auto sm:min-w-4 sm:flex-1',
                  reached ? 'bg-primary' : 'bg-border',
                )}
              />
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
