import { Outlet, Route, Routes } from 'react-router'
import { Header } from '@/components/Header'
import { RequireLogin } from '@/components/RequireLogin'
import type { Auth } from '@/lib/auth'
import { AuthContext } from '@/lib/useAuth'
import { ComingSoon } from '@/pages/ComingSoon'
import { Login } from '@/pages/Login'
import { NotFound } from '@/pages/NotFound'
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
  return (
    <AuthContext value={auth}>
      <Routes>
        <Route path="/giris" element={<Login />} />
        <Route element={<WithMenu />}>
          <Route path="/" element={<Products />} />
          <Route element={<RequireLogin />}>
            <Route path="/sepet" element={<ComingSoon title="Sepetim" />} />
            <Route path="/siparisler" element={<ComingSoon title="Siparişlerim" />} />
          </Route>
          <Route path="*" element={<NotFound />} />
        </Route>
      </Routes>
    </AuthContext>
  )
}
