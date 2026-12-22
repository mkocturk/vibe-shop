import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { addCartItem, getCart, type Cart } from '@/lib/api'
import type { Auth } from '@/lib/auth'
import { useAuth } from '@/lib/useAuth'
import { CartContext } from '@/lib/useCart'

/** Keeps the cart of who is logged in, for the menu and the pages. */
export function CartProvider({ children }: { children: ReactNode }) {
  const { auth, state } = useAuth()
  const [cart, setCart] = useState<Cart>()
  const last = useRef<Promise<unknown>>(Promise.resolve())

  // One request at a time: the answers come in the order of the changes, so an old cart never replaces a newer one.
  const run = useCallback(
    (request: (auth: Auth) => Promise<Cart>) => {
      const result = last.current.then(async () => setCart(await request(auth)))
      last.current = result.catch(() => {})
      return result
    },
    [auth],
  )

  const loggedIn = state.status === 'in'
  useEffect(() => {
    if (!loggedIn) return
    run(getCart).catch(() => {}) // the menu then shows no count
    return () => setCart(undefined) // the next one to log in may be someone else
  }, [loggedIn, run])

  const value = useMemo(
    () => ({
      cart,
      addItem: (productId: number, quantity: number) => run((auth) => addCartItem(auth, productId, quantity)),
    }),
    [cart, run],
  )
  return <CartContext value={value}>{children}</CartContext>
}
