import { KeyRound, Lock } from 'lucide-react'
import { Link, Navigate, useLocation } from 'react-router'
import photo from '@/assets/giris.webp'
import { Button } from '@/components/ui/button'
import { returnPath } from '@/lib/returnPath'
import { useAuth } from '@/lib/useAuth'

export function Login() {
  const { auth, state } = useAuth()
  const path = returnPath(useLocation().search)
  if (state.status === 'in') return <Navigate to={path} replace />

  return (
    <div className="grid min-h-screen lg:grid-cols-2">
      <main className="flex flex-col items-center justify-center gap-6 px-6 py-12">
        <Link to="/" className="text-lg font-bold tracking-tight">
          vibe-shop
        </Link>
        <div className="flex w-full max-w-sm flex-col gap-5 rounded-lg border bg-card p-6 text-center shadow-xs">
          <div>
            <h1 className="text-2xl font-bold tracking-tight">Hoş geldin</h1>
            <p className="mt-2 text-sm text-balance text-muted-foreground">
              Sepetini ve siparişlerini görmek için hesabınla giriş yap.
            </p>
          </div>
          {state.status === 'unavailable' ? (
            <div role="alert" className="flex flex-col gap-3 text-sm text-destructive">
              Giriş şu an yapılamıyor. Birazdan tekrar dene.
              <Button size="lg" variant="outline" className="text-foreground" onClick={() => location.reload()}>
                Tekrar dene
              </Button>
            </div>
          ) : (
            <div className="flex flex-col gap-3">
              <Button size="lg" disabled={state.status === 'loading'} onClick={() => auth.login(path)}>
                <KeyRound aria-hidden />
                Giriş yap
              </Button>
              <Button
                size="lg"
                variant="outline"
                disabled={state.status === 'loading'}
                onClick={() => auth.register(path)}
              >
                Hesap oluştur
              </Button>
            </div>
          )}
          <div className="flex items-center gap-3 text-xs text-muted-foreground">
            <span className="h-px flex-1 bg-border" />
            ya da
            <span className="h-px flex-1 bg-border" />
          </div>
          <Link to="/" className="text-sm text-muted-foreground underline underline-offset-4 hover:text-foreground">
            Giriş yapmadan ürünlere göz at
          </Link>
        </div>
        <p className="flex items-center gap-2 text-xs text-muted-foreground">
          <Lock aria-hidden className="size-3.5" />
          Giriş Keycloak ile güvenli şekilde yapılır.
        </p>
      </main>
      <img src={photo} alt="" className="hidden h-screen w-full object-cover lg:sticky lg:top-0 lg:block" />
    </div>
  )
}
