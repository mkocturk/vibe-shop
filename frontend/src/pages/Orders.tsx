import { useCallback, useState } from 'react'
import { Link } from 'react-router'
import { DeliveryDetails } from '@/components/DeliveryDetails'
import { Empty, LoadFailed, Loading } from '@/components/Messages'
import { ProductPhoto } from '@/components/ProductPhoto'
import { StatusBadge } from '@/components/StatusBadge'
import { StatusSteps } from '@/components/StatusSteps'
import { buttonVariants } from '@/components/ui/button'
import { countOf, listOrders, type Order } from '@/lib/api'
import { dateText } from '@/lib/status'
import { useAuth } from '@/lib/useAuth'
import { useLoad } from '@/lib/useLoad'
import { cn } from '@/lib/utils'

export function Orders() {
  const { auth } = useAuth()
  const orders = useLoad(useCallback(() => listOrders(auth), [auth]))
  return (
    <>
      <section className="mb-6 rounded-lg border bg-card p-8 text-center shadow-xs">
        <h1 className="text-3xl font-bold tracking-tight">Siparişlerim</h1>
        <p className="mt-2 text-muted-foreground">Verdiğin siparişler, en yenisi üstte</p>
      </section>
      {orders.state === 'loading' && (
        <Loading className="grid gap-6 lg:grid-cols-[22rem_1fr]" boxes={['h-48', 'h-72']} />
      )}
      {orders.state === 'failed' && <LoadFailed onRetry={orders.retry} />}
      {orders.state === 'ready' &&
        (orders.data.length === 0 ? (
          <Empty>
            Henüz siparişin yok
            <Link to="/" className={buttonVariants({ size: 'lg' })}>
              Ürünlere bak
            </Link>
          </Empty>
        ) : (
          <OrderList orders={orders.data} />
        ))}
    </>
  )
}

/** The newest order, the first one, is open at the start. So after ordering, that is the one just made. */
function OrderList({ orders }: { orders: Order[] }) {
  const [selected, setSelected] = useState(orders[0])
  return (
    <div className="grid items-start gap-6 lg:grid-cols-[22rem_1fr]">
      <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-xs">
        {orders.map((order) => (
          <li key={order.id}>
            <button
              type="button"
              aria-current={order === selected || undefined}
              onClick={() => setSelected(order)}
              className={cn(
                'flex w-full flex-col gap-1 border-l-4 border-transparent px-5 py-4 text-left outline-none hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:ring-inset',
                order === selected && 'border-primary bg-muted',
              )}
            >
              <span className="flex justify-between gap-4 font-semibold">
                <span>Sipariş #{order.id}</span>
                <span>{order.total_text}</span>
              </span>
              <span className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
                <span className="text-sm text-muted-foreground">
                  {dateText(order.created_at)} · {countOf(order.items)} ürün
                </span>
                <StatusBadge status={order.status} />
              </span>
            </button>
          </li>
        ))}
      </ul>
      <Details order={selected} />
    </div>
  )
}

function Details({ order }: { order: Order }) {
  return (
    <section aria-labelledby="order" className="min-w-0 rounded-lg border bg-card p-6 shadow-xs">
      <h2 id="order" className="text-xl font-semibold tracking-tight">
        Sipariş #{order.id}
      </h2>
      <p className="mt-1 mb-6 text-sm text-muted-foreground">{dateText(order.created_at)}</p>
      <StatusSteps order={order} />
      <ul className="my-6 flex flex-col gap-4 border-y py-6">
        {order.items.map((item) => (
          <li key={item.product_id} className="flex items-center gap-4">
            <ProductPhoto id={item.product_id} name="" className="size-16 shrink-0 rounded-md border" />
            <div className="min-w-0 flex-1">
              <p className="font-semibold wrap-anywhere">{item.name}</p>
              <p className="text-sm text-muted-foreground">{item.price_text} / adet</p>
            </div>
            <span className="text-sm whitespace-nowrap">{item.quantity} adet</span>
            <span className="w-32 text-right font-semibold whitespace-nowrap">{item.subtotal_text}</span>
          </li>
        ))}
      </ul>
      <p className="flex justify-between gap-4 text-lg font-semibold tracking-tight">
        <span>Toplam</span>
        <span>{order.total_text}</span>
      </p>
      {order.delivery && (
        <div className="mt-6 border-t pt-6">
          <DeliveryDetails delivery={order.delivery} />
        </div>
      )}
    </section>
  )
}
