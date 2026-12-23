import type { Order, OrderStatus } from '@/lib/api'

/** What the site calls the statuses, in the order an order goes through them. */
export const statusNames: Record<OrderStatus, string> = {
  received: 'Sipariş alındı',
  shipped: 'Kargoya verildi',
  delivered: 'Teslim edildi',
}

export const statuses = Object.keys(statusNames) as OrderStatus[]

/** When the order got this status; null if it has not, or if the step was skipped. */
export const timeOf = (order: Order, status: OrderStatus) =>
  ({ received: order.created_at, shipped: order.shipped_at, delivered: order.delivered_at })[status]

/** A time from the API as a date: 24 Aralık 2026. */
export const dateText = (time: string) => new Date(time).toLocaleDateString('tr-TR', { dateStyle: 'long' })
