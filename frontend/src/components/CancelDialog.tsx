import { useEffect, useRef, useState, type ReactNode } from 'react'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog'
import { errorText, isTooLateToCancel } from '@/lib/api'

/** Asks before an order is cancelled; children is what there is to fill in. While check returns false, nothing is sent. onCancel closes the dialog itself,
 * or fails with the error of the API. When the order can no longer be cancelled, the dialog only says so. */
export function CancelDialog({
  orderId,
  description,
  children,
  check = () => true,
  onCancel,
  onClose,
}: {
  orderId: number
  description: string
  children: ReactNode
  check?: () => boolean
  onCancel: () => Promise<void>
  onClose: () => void
}) {
  const [sending, setSending] = useState(false)
  const [error, setError] = useState<unknown>()
  const close = useRef<HTMLButtonElement>(null)
  const tooLate = isTooLateToCancel(error)

  useEffect(() => {
    if (tooLate) close.current?.focus() // the button that was pressed is gone
  }, [tooLate, sending]) // while sending, this one is disabled

  async function press() {
    if (sending || !check()) return
    setSending(true)
    setError(undefined)
    try {
      await onCancel()
    } catch (error) {
      setError(error)
    } finally {
      setSending(false)
    }
  }

  return (
    <Dialog open onOpenChange={(next) => next || sending || onClose()}>
      <DialogContent showCloseButton={false} initialFocus={close} className="flex max-h-[calc(100dvh-2rem)] flex-col p-6 sm:max-w-md">
        <DialogTitle className="text-lg leading-snug font-semibold">Sipariş #{orderId} iptal edilsin mi?</DialogTitle>
        {!tooLate && (
          <>
            <DialogDescription>{description}</DialogDescription>
            {/* The padding leaves room for the ring around what has the focus. A fieldset itself does not scroll in every browser. */}
            <div className="-mx-6 min-h-0 overflow-y-auto px-6 py-1">
              <fieldset disabled={sending} className="min-w-0">
                {children}
              </fieldset>
            </div>
          </>
        )}
        {error !== undefined && (
          <p role="alert" className="text-destructive">
            {errorText(error)}
          </p>
        )}
        <div className="mt-2 flex justify-end gap-2">
          <Button ref={close} variant="outline" size="lg" disabled={sending} onClick={onClose}>
            {tooLate ? 'Kapat' : 'Vazgeç'}
          </Button>
          {!tooLate && (
            <Button size="lg" disabled={sending} onClick={press} className="bg-destructive text-white hover:bg-destructive/90">
              Siparişi iptal et
            </Button>
          )}
        </div>
      </DialogContent>
    </Dialog>
  )
}

/** Opens a CancelDialog. */
export function CancelButton({ onClick }: { onClick: () => void }) {
  return (
    <Button variant="outline" size="lg" onClick={onClick} className="border-destructive text-destructive hover:bg-destructive/10 hover:text-destructive">
      Siparişi iptal et
    </Button>
  )
}
