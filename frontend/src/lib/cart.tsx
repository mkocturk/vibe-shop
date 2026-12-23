import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { addCartItem, createOrder, getCart, removeCartItem, setCartItemQuantity, type Cart, type Delivery } from '@/lib/api'
import type { Auth } from '@/lib/auth'
import { useAuth } from '@/lib/useAuth'
import { CartContext } from '@/lib/useCart'

const emptyCart: Cart = { items: [], total: 0, total_text: '' }

/** Keeps the cart of who is logged in, for the menu and the pages. */
export function CartProvider({ children }: { children: ReactNode }) {
  const { auth, state } = useAuth()
  const [cart, setCart] = useState<Cart>()
  const [failed, setFailed] = useState(false)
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

  const reload = useCallback(
    () =>
      run(getCart).then(
        () => setFailed(false),
        () => setFailed(true),
      ),
    [run],
  )

  const loggedIn = state.status === 'in'
  useEffect(() => {
    if (!loggedIn) return
    reload()
    return () => setCart(undefined) // the next one to log in may be someone else
  }, [loggedIn, reload])

  const value = useMemo(
    () => ({
      cart,
      failed,
      reload,
      addItem: (productId: number, quantity: number) => run((auth) => addCartItem(auth, productId, quantity)),
      setQuantity: (productId: number, quantity: number) =>
        run((auth) => setCartItemQuantity(auth, productId, quantity)),
      removeItem: (productId: number) => run((auth) => removeCartItem(auth, productId)),
      order: (delivery: Delivery) => run((auth) => createOrder(auth, delivery).then(() => emptyCart)),
    }),
    [cart, failed, reload, run],
  )
  return <CartContext value={value}>{children}</CartContext>
}
