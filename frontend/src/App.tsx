import { useCallback, useMemo, useRef, useState, type ReactNode } from 'react'
import { Navigate, Outlet, Route, Routes } from 'react-router'
import { AdminLayout } from '@/components/AdminLayout'
import { Header } from '@/components/Header'
import { LoginDialog } from '@/components/LoginDialog'
import { RequireLogin } from '@/components/RequireLogin'
import type { Auth } from '@/lib/auth'
import { CartProvider } from '@/lib/cart'
import { AuthContext, useAuth } from '@/lib/useAuth'
import { AdminCategories } from '@/pages/AdminCategories'
import { AdminOrders } from '@/pages/AdminOrders'
import { AdminProducts } from '@/pages/AdminProducts'
import { CartPage } from '@/pages/CartPage'
import { NotFound } from '@/pages/NotFound'
import { Orders } from '@/pages/Orders'
import { ProductPage } from '@/pages/ProductPage'
import { Products } from '@/pages/Products'

function WithMenu({ children = <Outlet /> }: { children?: ReactNode }) {
  return (
    <>
      <Header />
      <main className="mx-auto max-w-6xl px-6 py-8">
        {children}
      </main>
    </>
  )
}

/** Shows the admin pages to an admin. For a customer they do not exist, and others are asked to log in first. */
function AdminArea() {
  const { state } = useAuth()
  if (state.status !== 'in') {
    return (
      <WithMenu>
        <RequireLogin />
      </WithMenu>
    )
  }
  if (!state.isAdmin) {
    return (
      <WithMenu>
        <NotFound />
      </WithMenu>
    )
  }
  return <AdminLayout />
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
              <Route path="/siparisler" element={<Orders />} />
            </Route>
            <Route path="*" element={<NotFound />} />
          </Route>
          <Route path="/yonetim" element={<AdminArea />}>
            <Route index element={<Navigate to="siparisler" replace />} />
            <Route path="siparisler" element={<AdminOrders />} />
            <Route path="urunler" element={<AdminProducts />} />
            <Route path="kategoriler" element={<AdminCategories />} />
            <Route path="*" element={<NotFound />} />
          </Route>
        </Routes>
      </CartProvider>
      <LoginDialog open={loginOpen} onClose={closeLogin} />
    </AuthContext>
  )
}
