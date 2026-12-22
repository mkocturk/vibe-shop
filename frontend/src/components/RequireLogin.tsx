import { useEffect } from 'react'
import { Outlet } from 'react-router'
import { Empty, LoadFailed, Loading } from '@/components/Messages'
import { Button } from '@/components/ui/button'
import { useAuth } from '@/lib/useAuth'

/** Shows the pages inside it only to someone who is logged in, and asks others to log in first. */
export function RequireLogin() {
  const { auth, state } = useAuth()
  if (state.status === 'in') return <Outlet />
  if (state.status === 'out') return <LoginNeeded />
  if (state.status === 'unavailable') {
    return <LoadFailed message="Giriş şu an yapılamıyor, birazdan tekrar dene" onRetry={auth.refresh} />
  }
  return <Loading boxes={['h-96']} />
}

function LoginNeeded() {
  const { openLogin } = useAuth()
  useEffect(() => openLogin(), [openLogin])
  return (
    <Empty>
      Bu sayfayı görmek için giriş yap
      <Button size="lg" onClick={() => openLogin()}>
        Giriş yap
      </Button>
    </Empty>
  )
}
