import { ArrowLeft, Trash2, TriangleAlert } from 'lucide-react'
import { useCallback, useEffect, useRef, useState } from 'react'
import { Link, useNavigate } from 'react-router'
import { DeliveryForm } from '@/components/DeliveryForm'
import { Empty, LoadFailed, Loading } from '@/components/Messages'
import { ProductPhoto } from '@/components/ProductPhoto'
import { QuantityPicker } from '@/components/QuantityPicker'
import { Button, buttonVariants } from '@/components/ui/button'
import { countOf, errorText, listOrders, outOfStockName, type Cart, type CartItem, type Delivery } from '@/lib/api'
import { checkDelivery, emptyDelivery, phoneText } from '@/lib/delivery'
import { useAuth } from '@/lib/useAuth'
import { useCart } from '@/lib/useCart'
import { useLoad } from '@/lib/useLoad'

type Problem = { text: string; outOfStock?: string }

/** The delivery details in the form: those of the last order, under what the customer has typed. */
function useDelivery() {
  const { auth } = useAuth()
  const [typed, setTyped] = useState<Partial<Delivery>>({})
  const orders = useLoad(useCallback(() => listOrders(auth), [auth]))
  const last = orders.state === 'ready' ? orders.data.find((order) => order.delivery)?.delivery : undefined
  return {
    delivery: { ...emptyDelivery, ...last, ...(last && { phone: phoneText(last.phone) }), ...typed },
    type: (change: Partial<Delivery>) => setTyped((typed) => ({ ...typed, ...change })),
  }
}

export function CartPage() {
  const { cart, failed, reload } = useCart()
  const form = useDelivery() // here, since the contents go away when the cart cannot be read
  // Prices or stock may have changed since the cart was read. When it is not read yet, that is already under way.
  const readBefore = useRef(cart !== undefined)
  useEffect(() => {
    if (readBefore.current) reload()
  }, [reload])

  return (
    <>
      <h1 className="mb-6 text-3xl font-bold tracking-tight">Sepetim</h1>
      {failed ? (
        <LoadFailed onRetry={reload} />
      ) : cart ? (
        <Contents cart={cart} {...form} />
      ) : (
        <Loading boxes={['h-72']} />
      )}
    </>
  )
}

function Contents({ cart, delivery, type }: { cart: Cart } & ReturnType<typeof useDelivery>) {
  const { order, reload, removeItem, setQuantity } = useCart()
  const navigate = useNavigate()
  const [problem, setProblem] = useState<Problem>()
  const [running, setRunning] = useState(0)
  const pressed = useRef<{ cart: Cart; problem?: Problem }>(undefined)
  const form = useRef<HTMLElement>(null)
  const [checked, setChecked] = useState(false) // mistakes are shown from the first try to order on
  const { delivery: toSend, problems } = checkDelivery(delivery)
  const wrongField = Object.keys(problems)[0]

  /** Returns whether the change was made. If not, the page says why. */
  async function change(request: () => Promise<void>) {
    setRunning((n) => n + 1)
    try {
      await request()
      setProblem(undefined)
      return true
    } catch (error) {
      const outOfStock = outOfStockName(error)
      setProblem({ text: errorText(error), outOfStock })
      if (!outOfStock) await reload() // the cart may not be what is on the page
      return false
    } finally {
      setRunning((n) => n - 1)
    }
  }

  async function placeOrder() {
    // Pressing the button also leaves the quantity field, which changes the cart.
    // The customer should see the new total, or that the quantity was refused, before ordering.
    const before = pressed.current
    pressed.current = undefined
    if (before && (before.cart !== cart || before.problem !== problem)) return
    if (wrongField) {
      setChecked(true)
      form.current?.querySelector<HTMLElement>(`[name="${wrongField}"]`)?.focus()
      return
    }
    if (await change(() => order(toSend))) navigate('/siparisler')
  }

  return (
    <>
      {problem && <ProblemMessage problem={problem} />}
      {cart.items.length === 0 ? (
        <Empty>
          Sepetin boş
          <Link to="/" className={buttonVariants({ size: 'lg' })}>
            Ürünlere bak
          </Link>
        </Empty>
      ) : (
        <div className="grid items-start gap-6 lg:grid-cols-[1fr_20rem]">
          <div className="min-w-0">
            <div className="overflow-x-auto rounded-lg border bg-card shadow-xs">
              <table className="w-full text-sm">
                <thead className="border-b bg-neutral-50 text-left text-muted-foreground">
                  <tr>
                    <th className="px-5 py-3 font-medium">Ürün</th>
                    <th className="px-3 py-3 font-medium">Fiyat</th>
                    <th className="px-3 py-3 font-medium">Adet</th>
                    <th className="px-3 py-3 text-right font-medium">Tutar</th>
                    <th className="px-3 py-3">
                      <span className="sr-only">Çıkar</span>
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y">
                  {cart.items.map((item) => (
                    <Row
                      key={item.product_id}
                      item={item}
                      outOfStock={item.name === problem?.outOfStock}
                      onQuantity={(quantity) => change(() => setQuantity(item.product_id, quantity))}
                      onRemove={() => change(() => removeItem(item.product_id))}
                    />
                  ))}
                </tbody>
              </table>
            </div>
            <DeliveryForm ref={form} value={delivery} problems={checked ? problems : {}} onChange={type} />
            <Link
              to="/"
              className="mt-6 inline-flex items-center gap-2 text-sm font-medium text-muted-foreground hover:text-foreground"
            >
              <ArrowLeft aria-hidden className="size-4" />
              Alışverişe devam et
            </Link>
          </div>

          <section aria-labelledby="summary" className="flex flex-col gap-4 rounded-lg border bg-card p-6 shadow-xs">
            <h2 id="summary" className="text-lg font-semibold tracking-tight">
              Sipariş özeti
            </h2>
            <p className="flex justify-between gap-4 border-b pb-4 text-sm text-muted-foreground">
              <span>Ara toplam ({countOf(cart.items)} ürün)</span>
              <span>{cart.total_text}</span>
            </p>
            <p className="flex justify-between gap-4 text-lg font-semibold tracking-tight">
              <span>Toplam</span>
              <span>{cart.total_text}</span>
            </p>
            <Button
              size="lg"
              disabled={running > 0}
              onMouseDown={() => (pressed.current = { cart, problem })}
              onClick={placeOrder}
            >
              Siparişi ver
            </Button>
            <p className="text-xs text-muted-foreground">Sipariş verilince sepet boşalır ve stok düşer.</p>
          </section>
        </div>
      )}
    </>
  )
}

function ProblemMessage({ problem }: { problem: Problem }) {
  return (
    <div role="alert" className="mb-6 flex gap-4 rounded-lg border border-red-200 bg-red-50 p-5 text-red-800">
      <TriangleAlert aria-hidden className="size-5 shrink-0" />
      <div className="text-sm">
        <p className="font-semibold">{problem.text}</p>
        {problem.outOfStock && <p className="mt-1">Adedini azalt ya da ürünü çıkar, sonra tekrar dene.</p>}
      </div>
    </div>
  )
}

function Row({
  item,
  outOfStock,
  onQuantity,
  onRemove,
}: {
  item: CartItem
  outOfStock: boolean
  onQuantity: (quantity: number) => Promise<boolean>
  onRemove: () => void
}) {
  // What was asked for last, shown until the answer comes, so that quick clicks count on from it.
  const [wanted, setWanted] = useState<{ quantity: number }>()

  async function change(quantity: number) {
    const mine = { quantity }
    setWanted(mine)
    await onQuantity(quantity)
    setWanted((latest) => (latest === mine ? undefined : latest))
  }

  return (
    <tr>
      <td className="px-5 py-4">
        <div className="flex items-center gap-4">
          <ProductPhoto id={item.product_id} name="" className="size-16 shrink-0 rounded-md border" />
          <div className="min-w-0">
            <Link to={`/urunler/${item.product_id}`} className="font-semibold wrap-anywhere hover:underline">
              {item.name}
            </Link>
            {outOfStock && <p className="text-xs text-destructive">Stok yetersiz</p>}
          </div>
        </div>
      </td>
      <td className="px-3 py-4 whitespace-nowrap">{item.price_text}</td>
      <td className="px-3 py-4">
        <QuantityPicker value={wanted?.quantity ?? item.quantity} onChange={change} invalid={outOfStock} />
      </td>
      <td className="px-3 py-4 text-right font-semibold whitespace-nowrap">{item.subtotal_text}</td>
      <td className="px-3 py-4 text-right">
        <Button
          variant="ghost"
          size="icon"
          aria-label={`${item.name} ürününü çıkar`}
          className="text-muted-foreground"
          onClick={onRemove}
        >
          <Trash2 aria-hidden />
        </Button>
      </td>
    </tr>
  )
}
