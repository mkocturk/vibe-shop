import { useState } from 'react'
import { CancelDialog } from '@/components/CancelDialog'
import { box } from '@/components/Field'
import type { CustomerReason } from '@/lib/api'
import { customerReasons, MAX_NOTE } from '@/lib/status'
import { cn } from '@/lib/utils'

/** Where a customer cancels their order, and may say why. */
export function CancelOwnDialog({
  orderId,
  onCancel,
  onClose,
}: {
  orderId: number
  onCancel: (reason?: CustomerReason, note?: string) => Promise<void>
  onClose: () => void
}) {
  const [reason, setReason] = useState<CustomerReason>()
  const [note, setNote] = useState('')
  const typed = reason === 'other' ? note.trim() : ''
  return (
    <CancelDialog
      orderId={orderId}
      description="Bu işlem geri alınamaz."
      onCancel={() => onCancel(reason, typed || undefined)}
      onClose={onClose}
    >
      <fieldset>
        <legend className="mb-3 font-medium">Neden iptal ediyorsun? (isteğe bağlı)</legend>
        <div className="flex flex-col gap-3">
          {(Object.keys(customerReasons) as CustomerReason[]).map((one) => (
            <label key={one} className="flex w-fit cursor-pointer items-center gap-3">
              <input
                type="radio"
                name="reason"
                checked={one === reason}
                onChange={() => setReason(one)}
                className="size-4 cursor-pointer accent-primary"
              />
              {customerReasons[one]}
            </label>
          ))}
        </div>
      </fieldset>
      {reason === 'other' && (
        <textarea
          aria-label="Not (isteğe bağlı)"
          rows={2}
          maxLength={MAX_NOTE}
          value={note}
          onChange={(event) => setNote(event.target.value)}
          className={cn(box, 'mt-3 block resize-none py-2')}
        />
      )}
    </CancelDialog>
  )
}
