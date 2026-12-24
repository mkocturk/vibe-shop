import { useCallback, useRef, useState, type Ref } from 'react'
import { useSearchParams } from 'react-router'
import { AdminRow, AdminTable } from '@/components/AdminTable'
import { CancelAnyDialog } from '@/components/CancelAnyDialog'
import { CancelButton } from '@/components/CancelDialog'
import { DeliveryDetails } from '@/components/DeliveryDetails'
import { FilterLink } from '@/components/FilterLink'
import { Empty, LoadFailed, Loading } from '@/components/Messages'
import { Pagination } from '@/components/Pagination'
import { StatusBadge } from '@/components/StatusBadge'
import { StatusForm } from '@/components/StatusForm'
import { StatusSteps } from '@/components/StatusSteps'
import { numberIn } from '@/lib/address'
import {
  cancelAnyOrder,
  countOf,
  getOrder,
  isTooLateToCancel,
  listAllOrders,
  setOrderStatus,
  type AdminOrder,
  type OrderStatus,
  type OrderStep,
} from '@/lib/api'
import { customerReasonText, dateText, restockText, statuses, statusNames } from '@/lib/status'
import { useAuth } from '@/lib/useAuth'
import { useLastPage } from '@/lib/useLastPage'
import { useLoad } from '@/lib/useLoad'

/** What the statuses are called in the address. */
const slugs: Record<OrderStatus, string> = { received: 'alindi', shipped: 'kargoda', delivered: 'teslim', cancelled: 'iptal' }

function hrefOf(status: OrderStatus | undefined, page = 1) {
  const query = new URLSearchParams()
  if (status) query.set('durum', slugs[status])
  if (page > 1) query.set('sayfa', String(page))
  return query.size > 0 ? `/yonetim/siparisler?${query}` : '/yonetim/siparisler'
}

const customerName = ({ customer }: AdminOrder) => customer.username ?? `Müşteri ${customer.id}`

export function AdminOrders() {
  const { auth } = useAuth()
  const [params] = useSearchParams()
  const status = statuses.find((status) => slugs[status] === params.get('durum'))
  const page = numberIn(params.get('sayfa')) ?? 1
  const orders = useLoad(useCallback(() => listAllOrders(auth, { status, page }), [auth, status, page]))

  const list = orders.state === 'ready' ? orders.data : orders.state === 'loading' ? orders.previous : undefined
  const pastTheEnd = useLastPage(orders.state === 'ready' ? orders.data : undefined, page)
  const loading = (orders.state === 'loading' && !list) || pastTheEnd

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

  const [asking, setAsking] = useState<AdminOrder>() // the order the dialog is about
  const details = useRef<HTMLHeadingElement>(null)

  /** Shows the order as request returns it, and reads the list again. */
  async function change(order: AdminOrder, request: Promise<AdminOrder>) {
    // It stays open, unless another one was opened meanwhile.
    const show = (order: AdminOrder) => {
      setOpened((opened) => (opened && opened.order.id !== order.id ? opened : { order, listName }))
      orders.retry()
    }
    try {
      show(await request)
    } catch (error) {
      // It was cancelled meanwhile. This answer has no reasons in it; the list has, if the order is still in there.
      if (isTooLateToCancel(error)) getOrder(auth, order.id).then((now) => show({ ...order, ...now, items: order.items }), () => {})
      throw error
    }
  }

  function closeDialog() {
    setAsking(undefined)
    if (shown?.status === 'cancelled') details.current?.focus() // the button that was pressed is gone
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
          {shown && (
            <Details
              key={shown.id}
              order={shown}
              heading={details}
              onSave={(status) => change(shown, setOrderStatus(auth, shown.id, status))}
              onCancel={() => {
                setOpened({ order: shown, listName })
                setAsking(shown)
              }}
            />
          )}
        </div>
      )}
      {asking && (
        <CancelAnyDialog
          order={asking}
          onCancel={async (items) => {
            await change(asking, cancelAnyOrder(auth, asking.id, items))
            setAsking(undefined)
            details.current?.focus() // the button that was pressed is gone
          }}
          onClose={closeDialog}
        />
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
    <AdminTable headings={['Sipariş', 'Tarih', 'Müşteri', 'Ürün', 'Tutar', 'Durum']} busy={busy}>
      {orders.map((order) => {
        const current = order.id === shown?.id
        return (
          // The whole row can be clicked. For the keyboard and screen readers it is the button in it, whose click comes here too.
          <AdminRow key={order.id} current={current} onClick={() => onOpen(order)}>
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
          </AdminRow>
        )
      })}
    </AdminTable>
  )
}

function Details({
  order,
  heading,
  onSave,
  onCancel,
}: {
  order: AdminOrder
  heading: Ref<HTMLHeadingElement>
  onSave: (status: OrderStep) => Promise<void>
  onCancel: () => void
}) {
  const reason = customerReasonText(order.cancel_reason, order.cancel_note)
  return (
    <section aria-labelledby="order" className="min-w-0 divide-y rounded-lg border bg-card px-6 shadow-xs *:py-6">
      <div>
        <h2 id="order" ref={heading} tabIndex={-1} className="text-lg font-semibold tracking-tight outline-none">
          Sipariş #{order.id}
        </h2>
        <p className="mt-1 mb-5 text-sm wrap-anywhere text-muted-foreground">
          {customerName(order)} · {dateText(order.created_at)}
        </p>
        <StatusSteps order={order} cancelledBy={order.cancelled_by === 'admin' ? 'Mağaza iptal etti' : 'Müşteri iptal etti'} vertical />
        {reason && <p className="mt-4 text-sm wrap-anywhere text-muted-foreground">{reason}</p>}
      </div>
      {order.delivery ? <DeliveryDetails delivery={order.delivery} /> : <p className="text-sm text-muted-foreground">Teslimat bilgisi yok</p>}
      <ul className="flex flex-col gap-3 text-sm">
        {order.items.map((item) => (
          <li key={item.product_id}>
            <span className="flex justify-between gap-4">
              <span className="wrap-anywhere">
                {item.name} × {item.quantity}
              </span>
              <span className="whitespace-nowrap">{item.subtotal_text}</span>
            </span>
            {item.restocked !== null && <span className="mt-0.5 block text-xs wrap-anywhere text-muted-foreground">{restockText(item)}</span>}
          </li>
        ))}
      </ul>
      <p className="flex justify-between gap-4 font-semibold">
        <span>Toplam</span>
        <span>{order.total_text}</span>
      </p>
      {order.status !== 'cancelled' && (
        <>
          <StatusForm order={order} onSave={onSave} />
          <div>
            <CancelButton onClick={onCancel} />
          </div>
        </>
      )}
    </section>
  )
}
