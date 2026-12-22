import { Check, ShoppingCart } from 'lucide-react'
import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { errorText, type Product } from '@/lib/api'
import { useAuth } from '@/lib/useAuth'
import { useCart } from '@/lib/useCart'
import { cn } from '@/lib/utils'

type Result = { state: 'adding' | 'added' } | { state: 'failed'; message: string }

/** The button, with what came of pressing it below. Without login it asks for that first, and adds afterwards. */
export function AddToCart({ product, quantity, className }: { product: Product; quantity: number; className?: string }) {
  const { auth, openLogin, state } = useAuth()
  const { addItem } = useCart()
  const [result, setResult] = useState<Result>()

  async function add() {
    setResult({ state: 'adding' })
    try {
      await addItem(product.id, quantity)
      setResult({ state: 'added' })
    } catch (error) {
      if (auth.getState().status === 'out') {
        // The session had ended without our knowing.
        setResult(undefined)
        openLogin(add)
      } else {
        setResult({ state: 'failed', message: errorText(error) })
      }
    }
  }

  if (!product.in_stock) {
    return (
      <Button size="lg" variant="outline" disabled className={cn('w-full', className)}>
        Stokta yok
      </Button>
    )
  }
  return (
    <div className={cn('flex flex-col gap-2', className)}>
      <Button
        size="lg"
        disabled={state.status === 'loading' || result?.state === 'adding'}
        onClick={() => (state.status === 'in' ? add() : openLogin(add))}
      >
        <ShoppingCart aria-hidden />
        Sepete ekle
      </Button>
      {result?.state === 'added' && (
        <p role="status" className="flex items-center justify-center gap-1.5 text-sm text-green-800">
          <Check aria-hidden className="size-4" />
          Sepete eklendi
        </p>
      )}
      {result?.state === 'failed' && (
        <p role="alert" className="text-center text-sm text-destructive">
          {result.message}
        </p>
      )}
    </div>
  )
}
