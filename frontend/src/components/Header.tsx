import { ShoppingCart } from 'lucide-react'
import { Link, NavLink } from 'react-router'
import { buttonVariants } from '@/components/ui/button'
import { cn } from '@/lib/utils'

const navLink = ({ isActive }: { isActive: boolean }) =>
  cn('py-2 text-sm font-medium hover:text-foreground', isActive ? 'text-foreground' : 'text-muted-foreground')

export function Header() {
  return (
    <header className="border-b bg-card">
      <div className="mx-auto flex h-16 max-w-6xl items-center gap-8 px-6">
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
        </nav>
        <Link to="/sepet" aria-label="Sepet" className={cn(buttonVariants({ variant: 'outline' }), 'size-10')}>
          <ShoppingCart aria-hidden />
        </Link>
      </div>
    </header>
  )
}
