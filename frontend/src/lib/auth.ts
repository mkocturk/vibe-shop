import Keycloak from 'keycloak-js'

export type AuthState =
  | { status: 'loading' }
  | { status: 'out' }
  | { status: 'in'; username: string; isAdmin: boolean } // the API checks the role itself; this is only for what to show
  | { status: 'unavailable' }

export type Auth = {
  getState: () => AuthState
  subscribe: (listener: () => void) => () => void
  /** The token to send to the API, or undefined when nobody is logged in. */
  token: () => Promise<string | undefined>
  /** The address of Keycloak's login form, for a frame. It ends at silent-check-sso.html. */
  loginUrl: () => Promise<string>
  /** Looks for an open session again, for example after the login form. Never fails: see getState. */
  refresh: () => Promise<void>
  logout: () => Promise<void>
}

// A token lives an hour, but Keycloak ends a session it has not heard from for half an hour.
// Refreshing a token older than five minutes keeps the session of someone who is shopping open.
const MIN_VALIDITY_SECONDS = 55 * 60

const checkPage = location.origin + '/silent-check-sso.html'

/** Starts looking for an open Keycloak session. The tokens stay in memory, inside keycloak-js. */
export function createAuth(): Auth {
  let keycloak: Keycloak | undefined
  let state: AuthState = { status: 'loading' }
  const listeners = new Set<() => void>()

  function setState(next: AuthState) {
    state = next
    listeners.forEach((listener) => listener())
  }

  // keycloak-js waits ten seconds for a Keycloak that is down. This finds out at once.
  async function checkKeycloak() {
    const { ok } = await fetch('/auth/realms/vibe-shop', { signal: AbortSignal.timeout(5_000) })
    if (!ok) throw new Error('Keycloak is down')
  }

  async function refresh() {
    try {
      await checkKeycloak()
      // An instance can look for a session only once.
      const next = new Keycloak({ url: location.origin + '/auth', realm: 'vibe-shop', clientId: 'vibe-shop-web' })
      const found = await next.init({
        onLoad: 'check-sso',
        pkceMethod: 'S256',
        logoutMethod: 'POST', // with GET the token would be in the address, and so in logs
        silentCheckSsoRedirectUri: checkPage,
        checkLoginIframe: false,
      })
      keycloak = next
      const { preferred_username: username = '', realm_access } = next.tokenParsed ?? {}
      setState(found ? { status: 'in', username, isAdmin: realm_access?.roles.includes('admin') ?? false } : { status: 'out' })
    } catch {
      setState({ status: 'unavailable' })
    }
  }
  refresh()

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
    async loginUrl() {
      if (keycloak) await checkKeycloak()
      else await refresh() // it was down until now
      if (!keycloak) throw new Error('Keycloak is down')
      return keycloak.createLoginUrl({ redirectUri: checkPage })
    },
    refresh,
    logout: async () => keycloak?.logout({ redirectUri: location.origin + '/' }),
  }
}
