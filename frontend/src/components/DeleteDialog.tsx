import { useRef, useState } from 'react'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog'
import { errorText } from '@/lib/api'

/** Asks before something is deleted. onDelete closes the dialog itself, or fails with the error of the API.
 * With a refusal, it only says why it cannot be deleted. */
export function DeleteDialog({
  name,
  description,
  refusal,
  onDelete,
  onClose,
}: {
  name: string
  description: string
  refusal?: string
  onDelete: () => Promise<void>
  onClose: () => void
}) {
  const [deleting, setDeleting] = useState(false)
  const [problem, setProblem] = useState<string>()
  const cancel = useRef<HTMLButtonElement>(null)

  async function press() {
    if (deleting) return
    setDeleting(true)
    setProblem(undefined)
    try {
      await onDelete()
    } catch (error) {
      setProblem(errorText(error))
    } finally {
      setDeleting(false)
    }
  }

  return (
    <Dialog open onOpenChange={(next) => next || deleting || onClose()}>
      <DialogContent showCloseButton={false} initialFocus={cancel} className="p-6 sm:max-w-md">
        <DialogTitle className="text-lg leading-snug font-semibold wrap-anywhere">
          {refusal ? `${name} silinemez` : `${name} silinsin mi?`}
        </DialogTitle>
        <DialogDescription>{refusal ?? description}</DialogDescription>
        {problem && (
          <p role="alert" className="text-destructive">
            {problem}
          </p>
        )}
        <div className="mt-2 flex justify-end gap-2">
          <Button ref={cancel} variant="outline" size="lg" disabled={deleting} onClick={onClose}>
            {refusal ? 'Kapat' : 'Vazgeç'}
          </Button>
          {!refusal && (
            <Button size="lg" disabled={deleting} onClick={press} className="bg-destructive text-white hover:bg-destructive/90">
              Sil
            </Button>
          )}
        </div>
      </DialogContent>
    </Dialog>
  )
}
