import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { errorText, type AdminOrder, type OrderStep } from '@/lib/api'
import { statusNames, steps } from '@/lib/status'

/** Chooses another status for an order. Nothing changes until it is saved. onSave fails with the error of the API. */
export function StatusForm({ order, onSave }: { order: AdminOrder; onSave: (status: OrderStep) => Promise<void> }) {
  const [chosen, setChosen] = useState<OrderStep>()
  const [saving, setSaving] = useState(false)
  const [problem, setProblem] = useState<string>()
  const value = chosen ?? order.status

  async function save() {
    setSaving(true)
    setProblem(undefined)
    try {
      if (chosen) await onSave(chosen)
      setChosen(undefined)
    } catch (error) {
      setProblem(errorText(error))
    } finally {
      setSaving(false)
    }
  }

  function cancel() {
    setChosen(undefined)
    setProblem(undefined)
  }

  const unchanged = value === order.status
  return (
    <div className="text-sm">
      <fieldset disabled={saving}>
        <legend className="mb-3 font-medium">Durumu değiştir</legend>
        <div className="flex flex-col gap-3">
          {steps.map((status) => (
            <label key={status} className="flex w-fit cursor-pointer items-center gap-3">
              <input
                type="radio"
                name="status"
                checked={status === value}
                onChange={() => setChosen(status)}
                className="size-4 cursor-pointer accent-primary"
              />
              {statusNames[status]}
            </label>
          ))}
        </div>
      </fieldset>
      {problem && (
        <p role="alert" className="mt-4 text-destructive">
          {problem}
        </p>
      )}
      <div className="mt-5 flex justify-end gap-2">
        <Button variant="outline" size="lg" disabled={saving || unchanged} onClick={cancel}>
          İptal
        </Button>
        <Button size="lg" disabled={saving || unchanged} onClick={save}>
          Kaydet
        </Button>
      </div>
    </div>
  )
}
