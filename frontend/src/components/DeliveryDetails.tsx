import type { Delivery } from '@/lib/api'
import { phoneText } from '@/lib/delivery'

/** Who gets an order, and where. */
export function DeliveryDetails({ delivery }: { delivery: Delivery }) {
  return (
    <div className="text-sm wrap-anywhere">
      <h3 className="mb-2 font-medium text-muted-foreground">Teslimat bilgileri</h3>
      <p>{delivery.name}</p>
      <p className="mt-1">{phoneText(delivery.phone)}</p>
      <p className="mt-1 whitespace-pre-line">{delivery.address}</p>
      <p className="mt-1">
        {delivery.district} / {delivery.city}
      </p>
    </div>
  )
}
