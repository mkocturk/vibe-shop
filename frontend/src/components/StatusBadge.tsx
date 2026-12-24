import { Badge } from '@/components/ui/badge'
import type { OrderStatus } from '@/lib/api'
import { statusNames } from '@/lib/status'
import { cn } from '@/lib/utils'

const colors: Record<OrderStatus, string> = {
  received: 'bg-neutral-200 text-neutral-700',
  shipped: 'bg-blue-100 text-blue-800',
  delivered: 'bg-green-100 text-green-800',
  cancelled: 'bg-red-100 text-red-800',
}

export function StatusBadge({ status }: { status: OrderStatus }) {
  return <Badge className={cn('h-6 px-2.5', colors[status])}>{statusNames[status]}</Badge>
}
