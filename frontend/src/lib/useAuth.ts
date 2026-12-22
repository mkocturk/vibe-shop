import { createContext, useContext, useSyncExternalStore } from 'react'
import type { Auth } from '@/lib/auth'

/** openLogin shows the login form over the page. */
export const AuthContext = createContext<{ auth: Auth; openLogin: () => void } | null>(null)

export function useAuth() {
  const context = useContext(AuthContext)
  if (!context) throw new Error('useAuth needs an AuthContext')
  const { auth, openLogin } = context
  return { auth, openLogin, state: useSyncExternalStore(auth.subscribe, auth.getState) }
}
