import { useCallback, useState } from 'react'
import { Link } from 'react-router'
import { Empty, LoadFailed } from '@/components/Messages'
import { ProductPhoto } from '@/components/ProductPhoto'
import { buttonVariants } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { countOf, listOrders, type Order } from '@/lib/api'
import { useAuth } from '@/lib/useAuth'
import { useLoad } from '@/lib/useLoad'
import { cn } from '@/lib/utils'

const dateOf = (order: Order) => new Date(order.created_at).toLocaleDateString('tr-TR', { dateStyle: 'long' })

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
        <div role="status" aria-label="Yükleniyor" className="grid gap-6 lg:grid-cols-[22rem_1fr]">
          <Skeleton className="h-48 bg-neutral-200/70" />
          <Skeleton className="h-72 bg-neutral-200/70" />
        </div>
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
              <span className="text-sm text-muted-foreground">
                {dateOf(order)} · {countOf(order.items)} ürün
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
      <p className="mt-1 text-sm text-muted-foreground">{dateOf(order)}</p>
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
    </section>
  )
}
