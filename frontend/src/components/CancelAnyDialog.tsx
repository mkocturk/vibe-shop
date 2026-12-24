import { useRef, useState } from 'react'
import { flushSync } from 'react-dom'
import { CancelDialog } from '@/components/CancelDialog'
import { box, Field } from '@/components/Field'
import type { AdminOrder, AdminOrderItem, RestockItem, StockReason } from '@/lib/api'
import { MAX_NOTE, stockReasons } from '@/lib/status'
import { cn } from '@/lib/utils'

type Typed = { restock: string; reason: StockReason | ''; note: string }

/** How many of the item are fit for the stock, or undefined when that is not filled in well. */
function fitOf(item: AdminOrderItem, { restock }: Typed) {
  const fit = /^\d+$/.test(restock) ? Number(restock) : undefined
  return fit !== undefined && fit <= item.quantity ? fit : undefined
}

function problemsOf(item: AdminOrderItem, typed: Typed) {
  const fit = fitOf(item, typed)
  if (fit === undefined) return { restock: `0 ile ${item.quantity} arasında bir sayı yaz` }
  if (fit === item.quantity) return {}
  if (!typed.reason) return { reason: 'Bir neden seç' }
  return typed.reason === 'other' && !typed.note.trim() ? { note: 'Açıklama yaz' } : {}
}

/** Where an admin cancels an order, and says of each product how many go back to the stock. */
export function CancelAnyDialog({
  order,
  onCancel,
  onClose,
}: {
  order: AdminOrder
  onCancel: (items: RestockItem[]) => Promise<void>
  onClose: () => void
}) {
  // What was shipped has to be looked at first, so nothing is filled in for that.
  const [typed, setTyped] = useState(() =>
    order.items.map((item): Typed => ({ restock: order.status === 'received' ? String(item.quantity) : '', reason: '', note: '' })),
  )
  const [checked, setChecked] = useState(false) // from the first try on, the problems are shown
  const fields = useRef<HTMLDivElement>(null)

  const change = (i: number, next: Partial<Typed>) => setTyped((all) => all.map((one, j) => (j === i ? { ...one, ...next } : one)))

  function check() {
    flushSync(() => setChecked(true))
    const wrong = fields.current?.querySelector<HTMLElement>('[aria-invalid=true]')
    wrong?.focus()
    return !wrong
  }

  function send() {
    return onCancel(
      order.items.map((item, i) => {
        const { reason, note } = typed[i]
        const restock = fitOf(item, typed[i])!
        if (restock === item.quantity || !reason) return { product_id: item.product_id, restock }
        return { product_id: item.product_id, restock, reason, note: reason === 'other' ? note.trim() : undefined }
      }),
    )
  }

  return (
    <CancelDialog
      orderId={order.id}
      description="Bu işlem geri alınamaz. Yalnızca uygun adetler stoka döner."
      check={check}
      onCancel={send}
      onClose={onClose}
    >
      <div ref={fields} className="divide-y">
        {order.items.map((item, i) => {
          const { restock, reason, note } = typed[i]
          const problems: { restock?: string; reason?: string; note?: string } = checked ? problemsOf(item, typed[i]) : {}
          const fit = fitOf(item, typed[i])
          const id = `restock-${item.product_id}`
          return (
            <div key={item.product_id} role="group" aria-labelledby={id} className="flex flex-col gap-4 py-4 first:pt-0 last:pb-0">
              <div className="flex items-start justify-between gap-4">
                <div className="min-w-0 pt-1">
                  <p id={id} className="font-semibold wrap-anywhere">
                    {item.name}
                  </p>
                  <p className="mt-0.5 text-muted-foreground">{item.quantity} adet</p>
                </div>
                <Field id={`${id}-fit`} label="Stoka uygun" problem={problems.restock} className="w-28 shrink-0">
                  {(props) => (
                    <input
                      {...props}
                      type="number"
                      min={0}
                      max={item.quantity}
                      value={restock}
                      onChange={(event) => change(i, { restock: event.target.value })}
                      onWheel={(event) => event.currentTarget.blur()} // scrolling must not change the number
                      className={cn(box, 'h-10')}
                    />
                  )}
                </Field>
              </div>
              {fit !== undefined && fit < item.quantity && (
                <>
                  <Field id={`${id}-reason`} label="Neden uygun değil?" problem={problems.reason}>
                    {(props) => (
                      <select
                        {...props}
                        value={reason}
                        onChange={(event) => change(i, { reason: event.target.value as StockReason | '' })}
                        className={cn(box, 'h-10')}
                      >
                        <option value="">Seç</option>
                        {Object.entries(stockReasons).map(([value, name]) => (
                          <option key={value} value={value}>
                            {name}
                          </option>
                        ))}
                      </select>
                    )}
                  </Field>
                  {reason === 'other' && (
                    <Field id={`${id}-note`} label="Açıklama" problem={problems.note}>
                      {(props) => (
                        <input
                          {...props}
                          autoComplete="off"
                          maxLength={MAX_NOTE}
                          value={note}
                          onChange={(event) => change(i, { note: event.target.value })}
                          className={cn(box, 'h-10')}
                        />
                      )}
                    </Field>
                  )}
                </>
              )}
            </div>
          )
        })}
      </div>
    </CancelDialog>
  )
}
