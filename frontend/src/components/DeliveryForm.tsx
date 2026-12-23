import type { Ref } from 'react'
import { box, Field } from '@/components/Field'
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
          const shared = {
            name: field,
            autoComplete,
            required: true,
            value: value[field],
            onChange: (event: { target: { value: string } }) => onChange({ [field]: event.target.value }),
          }
          return (
            <Field
              key={field}
              id={`delivery-${field}`}
              label={label}
              problem={problems[field]}
              className={cn(field === 'address' && 'sm:col-span-2')}
            >
              {(props) =>
                field === 'address' ? (
                  <textarea {...props} {...shared} rows={3} className={cn(box, 'py-2')} />
                ) : (
                  <input {...props} {...shared} type={type} className={cn(box, 'h-10')} />
                )
              }
            </Field>
          )
        })}
      </div>
    </section>
  )
}
