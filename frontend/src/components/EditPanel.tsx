import type { ReactNode, SubmitEvent } from 'react'
import { Button } from '@/components/ui/button'

export type EditState = 'typing' | 'saving' | 'saved'

/** The form beside the table of an admin page. children are its fields, and problem is what went wrong with the saving.
 * While waiting, it cannot be saved yet, but it can be changed. */
export function EditPanel({
  title,
  subtitle,
  state,
  problem,
  waiting = false,
  onSave,
  onCancel,
  children,
}: {
  title: string
  subtitle?: string
  state: EditState
  problem: string | undefined
  waiting?: boolean
  onSave: () => void
  onCancel: () => void
  children: ReactNode
}) {
  const saving = state === 'saving'

  function submit(event: SubmitEvent) {
    event.preventDefault()
    if (!saving && !waiting) onSave()
  }

  return (
    <section aria-labelledby="form" className="min-w-0 rounded-lg border bg-card p-6 shadow-xs">
      <h2 id="form" className="text-lg font-semibold tracking-tight">
        {title}
      </h2>
      {subtitle && <p className="mt-1 text-sm wrap-anywhere text-muted-foreground">{subtitle}</p>}
      <form noValidate onSubmit={submit} className="mt-5">
        <div className="flex flex-col gap-5">{children}</div>
        {problem && (
          <p role="alert" className="mt-4 text-sm text-destructive">
            {problem}
          </p>
        )}
        <p role="status" className="mt-4 min-h-5 text-sm text-green-800">
          {state === 'saved' && 'Kaydedildi'}
        </p>
        <div className="mt-2 flex justify-end gap-2">
          <Button variant="outline" size="lg" disabled={saving} onClick={onCancel}>
            İptal
          </Button>
          <Button type="submit" size="lg" disabled={saving || waiting}>
            Kaydet
          </Button>
        </div>
      </form>
    </section>
  )
}
