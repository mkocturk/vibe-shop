import Keycloak from 'keycloak-js'

export type AuthState =
  | { status: 'loading' }
  | { status: 'out' }
  | { status: 'in'; username: string }
  | { status: 'unavailable' }

export type Auth = {
  getState: () => AuthState
  subscribe: (listener: () => void) => () => void
  /** The token to send to the API, or undefined when nobody is logged in. */
  token: () => Promise<string | undefined>
  /** Leaves for Keycloak's own page and comes back to path. */
  login: (path: string) => Promise<void>
  logout: () => Promise<void>
}

// A token lives an hour, but Keycloak ends a session it has not heard from for half an hour.
// Refreshing a token older than five minutes keeps the session of someone who is shopping open.
const MIN_VALIDITY_SECONDS = 55 * 60

/** Starts looking for an open Keycloak session. The tokens stay in memory, inside keycloak-js. */
export function createAuth(): Auth {
  let keycloak: Keycloak | undefined
  let state: AuthState = { status: 'loading' }
  const listeners = new Set<() => void>()

  function setState(next: AuthState) {
    state = next
    listeners.forEach((listener) => listener())
  }

  async function start() {
    // keycloak-js waits ten seconds for a Keycloak that is down. This finds out at once.
    const { ok } = await fetch('/auth/realms/vibe-shop', { signal: AbortSignal.timeout(5_000) })
    if (!ok) throw new Error('Keycloak is down')
    keycloak = new Keycloak({ url: location.origin + '/auth', realm: 'vibe-shop', clientId: 'vibe-shop-web' })
    const found = await keycloak.init({
      onLoad: 'check-sso',
      pkceMethod: 'S256',
      logoutMethod: 'POST', // with GET the token would be in the address, and so in logs
      silentCheckSsoRedirectUri: location.origin + '/silent-check-sso.html',
      checkLoginIframe: false,
    })
    setState(found ? { status: 'in', username: keycloak.tokenParsed?.preferred_username ?? '' } : { status: 'out' })
  }
  start().catch(() => setState({ status: 'unavailable' }))

  const back = (path: string) => ({ redirectUri: location.origin + path })

  return {
    getState: () => state,
    subscribe(listener) {
      listeners.add(listener)
      return () => listeners.delete(listener)
    },
    async token() {
      if (!keycloak?.authenticated) return undefined
      try {
        await keycloak.updateToken(MIN_VALIDITY_SECONDS)
      } catch (error) {
        // keycloak-js forgets the token when Keycloak refuses to refresh it: the session has ended.
        if (!keycloak.authenticated) {
          setState({ status: 'out' })
          return undefined
        }
        if (keycloak.isTokenExpired()) throw error
      }
      return keycloak.token
    },
    login: async (path) => keycloak?.login(back(path)),
    logout: async () => keycloak?.logout(back('/')),
  }
}
