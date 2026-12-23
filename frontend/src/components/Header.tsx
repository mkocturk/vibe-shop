import { ShoppingCart } from 'lucide-react'
import { Link, NavLink } from 'react-router'
import { Button, buttonVariants } from '@/components/ui/button'
import { countOf } from '@/lib/api'
import { useAuth } from '@/lib/useAuth'
import { useCart } from '@/lib/useCart'
import { cn } from '@/lib/utils'

const navLink = ({ isActive }: { isActive: boolean }) =>
  cn('py-2 text-sm font-medium hover:text-foreground', isActive ? 'text-foreground' : 'text-muted-foreground')

export function Header() {
  const { state } = useAuth()
  return (
    <header className="border-b bg-card">
      <div className="mx-auto flex h-16 max-w-6xl items-center gap-6 px-6">
        <Link to="/" className="text-lg font-bold tracking-tight">
          vibe-shop
        </Link>
        <nav aria-label="Ana menü" className="flex flex-1 gap-6">
          <NavLink to="/" end className={navLink}>
            Ürünler
          </NavLink>
          <NavLink to="/siparisler" className={navLink}>
            Siparişlerim
          </NavLink>
          {state.status === 'in' && state.isAdmin && (
            <NavLink to="/yonetim/siparisler" className={navLink}>
              Yönetim
            </NavLink>
          )}
        </nav>
        <CartLink />
        <Account />
      </div>
    </header>
  )
}

function CartLink() {
  const { cart } = useCart()
  const count = cart ? countOf(cart.items) : 0
  return (
    <Link
      to="/sepet"
      aria-label={count > 0 ? `Sepet, ${count} ürün` : 'Sepet'}
      className={cn(buttonVariants({ variant: 'outline' }), 'relative size-10')}
    >
      <ShoppingCart aria-hidden />
      {count > 0 && (
        <span className="absolute -top-2 -right-2 flex h-5 min-w-5 items-center justify-center rounded-full bg-primary px-1 text-xs text-primary-foreground">
          {count}
        </span>
      )}
    </Link>
  )
}

function Account() {
  const { auth, openLogin, state } = useAuth()
  if (state.status === 'loading') return null
  if (state.status !== 'in') {
    return (
      <Button className="h-10 px-4" disabled={state.status === 'unavailable'} onClick={() => openLogin()}>
        Giriş yap
      </Button>
    )
  }
  return (
    <div className="flex items-center gap-3">
      <span
        aria-hidden
        className="flex size-9 items-center justify-center rounded-full bg-neutral-100 text-sm font-medium uppercase"
      >
        {state.username.slice(0, 2)}
      </span>
      <span className="max-w-40 truncate text-sm font-medium">{state.username}</span>
      <Button variant="ghost" className="h-10" onClick={() => auth.logout()}>
        Çıkış yap
      </Button>
    </div>
  )
}
