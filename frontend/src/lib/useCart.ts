import { createContext, useContext } from 'react'
import type { Cart, Delivery } from '@/lib/api'

type CartContextValue = {
  /** Undefined until it is read, and while nobody is logged in. */
  cart: Cart | undefined
  /** The cart could not be read. reload tries again. */
  failed: boolean
  reload: () => Promise<void>
  // These fail with the error of the API, see errorText.
  addItem: (productId: number, quantity: number) => Promise<void>
  setQuantity: (productId: number, quantity: number) => Promise<void>
  removeItem: (productId: number) => Promise<void>
  order: (delivery: Delivery) => Promise<void>
}

export const CartContext = createContext<CartContextValue | null>(null)

export function useCart() {
  const context = useContext(CartContext)
  if (!context) throw new Error('useCart needs a CartProvider')
  return context
}
