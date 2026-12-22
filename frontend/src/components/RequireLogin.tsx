import { Navigate, Outlet, useLocation } from 'react-router'
import { Skeleton } from '@/components/ui/skeleton'
import { loginPath } from '@/lib/returnPath'
import { useAuth } from '@/lib/useAuth'

/** Shows the pages inside it only to someone who is logged in, and sends others to log in first. */
export function RequireLogin() {
  const { state } = useAuth()
  const { pathname, search } = useLocation()
  if (state.status === 'in') return <Outlet />
  if (state.status === 'loading') {
    return (
      <div role="status" aria-label="Yükleniyor">
        <Skeleton className="h-96 bg-neutral-200/70" />
      </div>
    )
  }
  return <Navigate to={loginPath(pathname + search)} replace />
}
