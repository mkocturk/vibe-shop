import { useCallback, useEffect, useRef, useState } from 'react'
import { useSearchParams } from 'react-router'
import { DeliveryDetails } from '@/components/DeliveryDetails'
import { FilterLink } from '@/components/FilterLink'
import { Empty, LoadFailed, Loading } from '@/components/Messages'
import { Pagination } from '@/components/Pagination'
import { StatusBadge } from '@/components/StatusBadge'
import { StatusForm } from '@/components/StatusForm'
import { StatusSteps } from '@/components/StatusSteps'
import { numberIn } from '@/lib/address'
import { countOf, listAllOrders, setOrderStatus, type AdminOrder, type OrderStatus } from '@/lib/api'
import { dateText, statuses, statusNames } from '@/lib/status'
import { useAuth } from '@/lib/useAuth'
import { useLoad } from '@/lib/useLoad'
import { cn } from '@/lib/utils'

/** What the statuses are called in the address. */
const slugs: Record<OrderStatus, string> = { received: 'alindi', shipped: 'kargoda', delivered: 'teslim' }

function hrefOf(status: OrderStatus | undefined, page = 1) {
  const query = new URLSearchParams()
  if (status) query.set('durum', slugs[status])
  if (page > 1) query.set('sayfa', String(page))
  return query.size > 0 ? `/yonetim/siparisler?${query}` : '/yonetim/siparisler'
}

const customerName = ({ customer }: AdminOrder) => customer.username ?? `Müşteri ${customer.id}`

export function AdminOrders() {
  const { auth } = useAuth()
  const [params, setParams] = useSearchParams()
  const status = statuses.find((status) => slugs[status] === params.get('durum'))
  const page = numberIn(params.get('sayfa')) ?? 1
  const orders = useLoad(useCallback(() => listAllOrders(auth, { status, page }), [auth, status, page]))

  const list = orders.state === 'ready' ? orders.data : orders.state === 'loading' ? orders.previous : undefined
  const pastTheEnd = orders.state === 'ready' && orders.data.page_count > 0 && page > orders.data.page_count
  const loading = (orders.state === 'loading' && !list) || pastTheEnd

  useEffect(() => {
    if (!pastTheEnd) return
    const last = list!.page_count
    setParams((params) => ({ ...Object.fromEntries(params), sayfa: String(last) }), { replace: true })
  }, [pastTheEnd, list, setParams])

  // The order that was opened, and the list it was opened in: another list starts with its first order.
  const listName = hrefOf(status, page)
  const [opened, setOpened] = useState<{ order: AdminOrder; listName: string }>()
  const inThisList = opened?.listName === listName ? opened.order : undefined
  const shown =
    orders.state === 'ready'
      ? // The one in the list is newer. It may also have left the list since it was opened.
        inThisList
        ? (list?.items.find(({ id }) => id === inThisList.id) ?? inThisList)
        : list?.items[0]
      : orders.state === 'loading'
        ? (opened?.order ?? list?.items[0])
        : inThisList

  async function save(order: AdminOrder, status: OrderStatus) {
    const saved = await setOrderStatus(auth, order.id, status)
    // It stays open, unless another one was opened meanwhile.
    setOpened((opened) => (opened && opened.order.id !== order.id ? opened : { order: saved, listName }))
    orders.retry()
  }

  const heading = useRef<HTMLHeadingElement>(null)
  function goToTop() {
    heading.current?.scrollIntoView()
    heading.current?.focus({ preventScroll: true })
  }

  return (
    <>
      <h1 ref={heading} tabIndex={-1} className="text-3xl font-bold tracking-tight outline-none">
        Siparişler
      </h1>
      <p className="mt-2 text-muted-foreground">Bütün siparişler, en yenisi üstte</p>
      <nav aria-label="Durum" className="my-6 flex flex-wrap gap-2">
        <FilterLink to={hrefOf(undefined)} current={!status}>
          Tümü
        </FilterLink>
        {statuses.map((one) => (
          <FilterLink key={one} to={hrefOf(one)} current={one === status}>
            {statusNames[one]}
          </FilterLink>
        ))}
      </nav>
      {loading ? (
        <Loading className="grid gap-6 xl:grid-cols-[1fr_20rem]" boxes={['h-96', 'h-96']} />
      ) : (
        <div className="grid items-start gap-6 xl:grid-cols-[1fr_20rem]">
          <div className="min-w-0">
            {!list ? (
              <LoadFailed onRetry={orders.retry} />
            ) : list.items.length === 0 ? (
              <Empty>{status ? 'Bu durumda sipariş yok' : 'Henüz sipariş yok'}</Empty>
            ) : (
              <>
                <Table
                  orders={list.items}
                  shown={shown}
                  busy={orders.state === 'loading'}
                  onOpen={(order) => setOpened({ order, listName })}
                />
                {list.page_count > 1 && (
                  <Pagination page={page} count={list.page_count} hrefOf={(n) => hrefOf(status, n)} onChoose={goToTop} />
                )}
              </>
            )}
          </div>
          {shown && <Details key={shown.id} order={shown} onSave={(status) => save(shown, status)} />}
        </div>
      )}
    </>
  )
}

function Table({
  orders,
  shown,
  busy,
  onOpen,
}: {
  orders: AdminOrder[]
  shown: AdminOrder | undefined
  busy: boolean
  onOpen: (order: AdminOrder) => void
}) {
  return (
    <div className="overflow-x-auto rounded-lg border bg-card shadow-xs">
      <table aria-busy={busy} className="w-full text-sm whitespace-nowrap transition-opacity aria-busy:opacity-50">
        <thead className="border-b bg-neutral-50 text-left text-muted-foreground">
          <tr>
            {['Sipariş', 'Tarih', 'Müşteri', 'Ürün', 'Tutar', 'Durum'].map((name) => (
              <th key={name} className="px-3 py-3 font-medium first:pl-5 last:pr-5">
                {name}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="divide-y">
          {orders.map((order) => {
            const current = order.id === shown?.id
            return (
              // The whole row can be clicked. For the keyboard and screen readers it is the button in it, whose click comes here too.
              <tr
                key={order.id}
                onClick={() => onOpen(order)}
                className={cn('cursor-pointer hover:bg-muted *:px-3 *:py-4 *:first:pl-5 *:last:pr-5', current && 'bg-muted')}
              >
                <td>
                  <button
                    type="button"
                    aria-label={`Sipariş #${order.id}`}
                    aria-current={current || undefined}
                    className="cursor-pointer rounded-sm outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
                  >
                    #{order.id}
                  </button>
                </td>
                <td>{dateText(order.created_at)}</td>
                <td>
                  <span title={customerName(order)} className="block max-w-32 truncate">
                    {customerName(order)}
                  </span>
                </td>
                <td>{countOf(order.items)}</td>
                <td>{order.total_text}</td>
                <td>
                  <StatusBadge status={order.status} />
                </td>
              </tr>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}

function Details({ order, onSave }: { order: AdminOrder; onSave: (status: OrderStatus) => Promise<void> }) {
  return (
    <section aria-labelledby="order" className="min-w-0 divide-y rounded-lg border bg-card px-6 shadow-xs *:py-6">
      <div>
        <h2 id="order" className="text-lg font-semibold tracking-tight">
          Sipariş #{order.id}
        </h2>
        <p className="mt-1 mb-5 text-sm wrap-anywhere text-muted-foreground">
          {customerName(order)} · {dateText(order.created_at)}
        </p>
        <StatusSteps order={order} vertical />
      </div>
      {order.delivery ? <DeliveryDetails delivery={order.delivery} /> : <p className="text-sm text-muted-foreground">Teslimat bilgisi yok</p>}
      <ul className="flex flex-col gap-3 text-sm">
        {order.items.map((item) => (
          <li key={item.product_id} className="flex justify-between gap-4">
            <span className="wrap-anywhere">
              {item.name} × {item.quantity}
            </span>
            <span className="whitespace-nowrap">{item.subtotal_text}</span>
          </li>
        ))}
      </ul>
      <p className="flex justify-between gap-4 font-semibold">
        <span>Toplam</span>
        <span>{order.total_text}</span>
      </p>
      <StatusForm order={order} onSave={onSave} />
    </section>
  )
}
