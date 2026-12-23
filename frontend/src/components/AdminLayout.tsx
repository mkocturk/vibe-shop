import { ArrowLeft, ClipboardList, Package, Tag } from 'lucide-react'
import { Link, NavLink, Outlet } from 'react-router'
import { cn } from '@/lib/utils'

const entry = 'flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium'

const pages = [
  { to: '/yonetim/siparisler', name: 'Siparişler', Icon: ClipboardList },
  { to: '/yonetim/urunler', name: 'Ürünler', Icon: Package },
  { to: '/yonetim/kategoriler', name: 'Kategoriler', Icon: Tag },
]

/** The admin pages have their own menu, at the side, in place of the one of the shop. */
export function AdminLayout() {
  return (
    <div className="flex min-h-screen flex-col md:flex-row">
      <aside className="shrink-0 border-b p-4 md:w-60 md:border-r md:border-b-0">
        <div className="flex items-center gap-3 px-3 py-2">
          <Package aria-hidden className="size-6" />
          <div>
            <p className="font-semibold tracking-tight">vibe-shop</p>
            <p className="text-xs text-muted-foreground">Yönetim</p>
          </div>
        </div>
        <nav aria-label="Yönetim menüsü" className="mt-4">
          {pages.map(({ to, name, Icon }) => (
            <NavLink
              key={to}
              to={to}
              className={({ isActive }) => cn(entry, 'mb-1 hover:bg-neutral-100', isActive ? 'bg-neutral-100' : 'text-muted-foreground')}
            >
              <Icon aria-hidden className="size-4" />
              {name}
            </NavLink>
          ))}
          <Link to="/" className={cn(entry, 'mt-3 rounded-none border-t pt-4 text-muted-foreground hover:text-foreground')}>
            <ArrowLeft aria-hidden className="size-4" />
            Mağazaya dön
          </Link>
        </nav>
      </aside>
      <main className="min-w-0 flex-1 p-8">
        <Outlet />
      </main>
    </div>
  )
}
