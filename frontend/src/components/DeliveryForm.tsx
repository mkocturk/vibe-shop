import type { Ref } from 'react'
import type { Delivery } from '@/lib/api'
import type { DeliveryField } from '@/lib/delivery'
import { cn } from '@/lib/utils'

const fields: { field: DeliveryField; label: string; type?: string; autoComplete: string }[] = [
  { field: 'name', label: 'Ad soyad', autoComplete: 'name' },
  { field: 'phone', label: 'Telefon', type: 'tel', autoComplete: 'tel' },
  { field: 'city', label: 'İl', autoComplete: 'address-level1' },
  { field: 'district', label: 'İlçe', autoComplete: 'address-level2' },
  { field: 'address', label: 'Açık adres', autoComplete: 'street-address' },
]

const box =
  'w-full rounded-lg border bg-card px-3 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 aria-invalid:border-destructive'

/** Asks who gets the order, and where. Each field has the name of its field in the API. */
export function DeliveryForm({
  ref,
  value,
  problems,
  onChange,
}: {
  ref: Ref<HTMLElement>
  value: Delivery
  problems: Partial<Delivery>
  onChange: (change: Partial<Delivery>) => void
}) {
  return (
    <section ref={ref} aria-labelledby="delivery" className="mt-6 rounded-lg border bg-card p-6 shadow-xs">
      <h2 id="delivery" className="mb-4 text-lg font-semibold tracking-tight">
        Teslimat bilgileri
      </h2>
      <div className="grid items-start gap-x-6 gap-y-4 sm:grid-cols-2">
        {fields.map(({ field, label, type, autoComplete }) => {
          const problem = problems[field]
          const shared = {
            id: `delivery-${field}`,
            name: field,
            autoComplete,
            required: true,
            'aria-invalid': problem !== undefined,
            'aria-describedby': problem && `delivery-${field}-problem`,
            value: value[field],
            onChange: (event: { target: { value: string } }) => onChange({ [field]: event.target.value }),
          }
          return (
            <div key={field} className={cn('flex flex-col gap-2', field === 'address' && 'sm:col-span-2')}>
              <label htmlFor={shared.id} className="text-sm font-medium">
                {label}
              </label>
              {field === 'address' ? (
                <textarea {...shared} rows={3} className={cn(box, 'py-2')} />
              ) : (
                <input {...shared} type={type} className={cn(box, 'h-10')} />
              )}
              {problem && (
                <p id={`delivery-${field}-problem`} className="text-xs text-destructive">
                  {problem}
                </p>
              )}
            </div>
          )
        })}
      </div>
    </section>
  )
}
