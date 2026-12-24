import type { CustomerReason, Order, OrderStatus, OrderStep } from '@/lib/api'

/** What the site calls the statuses, in the order an order goes through them. The last one can come after any other. */
export const statusNames: Record<OrderStatus, string> = {
  received: 'Sipariş alındı',
  shipped: 'Kargoya verildi',
  delivered: 'Teslim edildi',
  cancelled: 'İptal edildi',
}

export const statuses = Object.keys(statusNames) as OrderStatus[]
export const steps: OrderStep[] = ['received', 'shipped', 'delivered']

export const customerReasons: Record<CustomerReason, string> = {
  changed_mind: 'Vazgeçtim',
  wrong_product: 'Yanlış ürün',
  wrong_address: 'Yanlış adres',
  other: 'Diğer',
}

/** The most characters a note about a cancellation can have. */
export const MAX_NOTE = 200

type AnyOrder = Pick<Order, 'status' | 'created_at' | 'shipped_at' | 'delivered_at' | 'cancelled_at'>

/** When the order got this status; null if it has not, or if the step was skipped. */
export const timeOf = (order: AnyOrder, status: OrderStatus) =>
  ({ received: order.created_at, shipped: order.shipped_at, delivered: order.delivered_at, cancelled: order.cancelled_at })[status]

/** The steps to show: all three, or for a cancelled order those it had reached and then the cancellation. */
export function stepsOf(order: AnyOrder): OrderStatus[] {
  if (order.status !== 'cancelled') return steps
  const reached = steps.findLastIndex((step) => timeOf(order, step))
  return [...steps.slice(0, reached + 1), 'cancelled']
}

/** A time from the API as a date: 24 Aralık 2026. */
export const dateText = (time: string) => new Date(time).toLocaleDateString('tr-TR', { dateStyle: 'long' })
