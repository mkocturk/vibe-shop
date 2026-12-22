import { createContext, useContext, useSyncExternalStore } from 'react'
import type { Auth } from '@/lib/auth'

type Context = {
  auth: Auth
  /** Shows the login form over the page. then runs once after the login, or never if the form is closed. */
  openLogin: (then?: () => void) => void
}

export const AuthContext = createContext<Context | null>(null)

export function useAuth() {
  const context = useContext(AuthContext)
  if (!context) throw new Error('useAuth needs an AuthContext')
  const { auth, openLogin } = context
  return { auth, openLogin, state: useSyncExternalStore(auth.subscribe, auth.getState) }
}
