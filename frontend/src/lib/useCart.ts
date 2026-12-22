import { createContext, useContext } from 'react'
import type { Cart } from '@/lib/api'

type CartContextValue = {
  /** Undefined until it is read, and while nobody is logged in. */
  cart: Cart | undefined
  /** Fails with the error of the API, see errorText. */
  addItem: (productId: number, quantity: number) => Promise<void>
}

export const CartContext = createContext<CartContextValue | null>(null)

export function useCart() {
  const context = useContext(CartContext)
  if (!context) throw new Error('useCart needs a CartProvider')
  return context
}
