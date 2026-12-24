import type { AdminOrderItem, CustomerReason, Order, OrderStatus, OrderStep, StockReason } from '@/lib/api'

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

export const stockReasons: Record<StockReason, string> = {
  damaged: 'Kırık ya da hasarlı',
  missing: 'Eksik ya da kayıp',
  used: 'Kullanılmış',
  other: 'Diğer',
}

const withNote = (reason: string, note: string | null) => (note ? `${reason} (${note})` : reason)

/** Why the customer cancelled, if they said so. */
export const customerReasonText = (reason: CustomerReason | null, note: string | null) =>
  reason ? `Nedeni: ${withNote(customerReasons[reason], note)}` : undefined

/** What became of an item when its order was cancelled; undefined for an order that is not. */
export function restockText({ quantity, restocked, restock_reason, restock_note }: AdminOrderItem) {
  if (restocked === null) return undefined
  if (restocked === quantity) return `${restocked} adet stoka döndü`
  if (!restock_reason) return 'Ürün silinmiş, stoka dönmedi'
  return `${restocked} adet stoka döndü, ${quantity - restocked} adet: ${withNote(stockReasons[restock_reason], restock_note)}`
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
