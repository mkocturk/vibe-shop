import { createContext, useContext, useSyncExternalStore } from 'react'
import type { Auth } from '@/lib/auth'

export const AuthContext = createContext<Auth | null>(null)

export function useAuth() {
  const auth = useContext(AuthContext)
  if (!auth) throw new Error('useAuth needs an AuthContext')
  return { auth, state: useSyncExternalStore(auth.subscribe, auth.getState) }
}
