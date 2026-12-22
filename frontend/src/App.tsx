import { useCallback, useMemo, useRef, useState } from 'react'
import { Outlet, Route, Routes } from 'react-router'
import { Header } from '@/components/Header'
import { LoginDialog } from '@/components/LoginDialog'
import { RequireLogin } from '@/components/RequireLogin'
import type { Auth } from '@/lib/auth'
import { CartProvider } from '@/lib/cart'
import { AuthContext } from '@/lib/useAuth'
import { CartPage } from '@/pages/CartPage'
import { ComingSoon } from '@/pages/ComingSoon'
import { NotFound } from '@/pages/NotFound'
import { ProductPage } from '@/pages/ProductPage'
import { Products } from '@/pages/Products'

function WithMenu() {
  return (
    <>
      <Header />
      <main className="mx-auto max-w-6xl px-6 py-8">
        <Outlet />
      </main>
    </>
  )
}

export default function App({ auth }: { auth: Auth }) {
  const [loginOpen, setLoginOpen] = useState(false)
  const afterLogin = useRef<() => void>(undefined)
  const openLogin = useCallback((then?: () => void) => {
    afterLogin.current = then
    setLoginOpen(true)
  }, [])
  const closeLogin = useCallback(() => {
    const then = afterLogin.current
    afterLogin.current = undefined
    setLoginOpen(false)
    if (auth.getState().status === 'in') then?.()
  }, [auth])
  const context = useMemo(() => ({ auth, openLogin }), [auth, openLogin])

  return (
    <AuthContext value={context}>
      <CartProvider>
        <Routes>
          <Route element={<WithMenu />}>
            <Route path="/" element={<Products />} />
            <Route path="/urunler/:id" element={<ProductPage />} />
            <Route element={<RequireLogin />}>
              <Route path="/sepet" element={<CartPage />} />
              <Route path="/siparisler" element={<ComingSoon title="Siparişlerim" />} />
            </Route>
            <Route path="*" element={<NotFound />} />
          </Route>
        </Routes>
      </CartProvider>
      <LoginDialog open={loginOpen} onClose={closeLogin} />
    </AuthContext>
  )
}
