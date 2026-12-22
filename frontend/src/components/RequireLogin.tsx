import { useEffect } from 'react'
import { Outlet, useLocation, useNavigate } from 'react-router'
import { LoadFailed } from '@/components/Messages'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuth } from '@/lib/useAuth'

/** Shows the pages inside it only to someone who is logged in, and sends others to Keycloak first. */
export function RequireLogin() {
  const { state } = useAuth()
  if (state.status === 'in') return <Outlet />
  if (state.status === 'out') return <GoToLogin />
  if (state.status === 'unavailable') {
    return <LoadFailed message="Giriş şu an yapılamıyor, birazdan tekrar dene" onRetry={() => location.reload()} />
  }
  return (
    <div role="status" aria-label="Yükleniyor">
      <Skeleton className="h-96 bg-neutral-200/70" />
    </div>
  )
}

function GoToLogin() {
  const { auth } = useAuth()
  const { pathname, search } = useLocation()
  const navigate = useNavigate()
  useEffect(() => {
    auth.login(pathname + search)
    // Leaves the start page in the history, so that the back button does not end up here and at Keycloak again.
    navigate('/', { replace: true })
  }, [auth, pathname, search, navigate])
  return null
}
