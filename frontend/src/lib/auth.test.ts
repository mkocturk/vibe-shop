import { beforeEach, expect, test, vi } from 'vitest'
import { createAuth } from '@/lib/auth'

// Stands in for keycloak-js, which needs a real Keycloak to talk to.
const keycloak = vi.hoisted(() => ({
  init: vi.fn(),
  createLoginUrl: vi.fn(),
  logout: vi.fn(),
  updateToken: vi.fn(),
  isTokenExpired: vi.fn(),
  authenticated: false,
  token: undefined as string | undefined,
  tokenParsed: undefined as object | undefined,
}))
const Keycloak = vi.hoisted(() => vi.fn())
vi.mock('keycloak-js', () => ({ default: Keycloak }))

beforeEach(() => {
  Keycloak.mockImplementation(function () {
    return keycloak
  })
  vi.stubGlobal('fetch', () => Promise.resolve(new Response('{}')))
  for (const f of [keycloak.logout, keycloak.updateToken]) f.mockResolvedValue(undefined)
  Object.assign(keycloak, { authenticated: false, token: undefined, tokenParsed: undefined })
  keycloak.init.mockResolvedValue(false)
})

function loggedIn(roles?: string[]) {
  keycloak.init.mockImplementation(async () => {
    Object.assign(keycloak, { authenticated: true, token: 'token-1', tokenParsed: { preferred_username: 'ayse', realm_access: roles && { roles } } })
    return true
  })
}

async function started() {
  const auth = createAuth()
  await vi.waitFor(() => expect(auth.getState().status).not.toBe('loading'))
  return auth
}

test('finds an open Keycloak session without leaving the page', async () => {
  loggedIn()
  const auth = createAuth()
  expect(auth.getState()).toEqual({ status: 'loading' })
  const changed = vi.fn()
  auth.subscribe(changed)
  await vi.waitFor(() => expect(auth.getState()).toEqual({ status: 'in', username: 'ayse', isAdmin: false }))
  expect(changed).toHaveBeenCalled()
  expect(Keycloak).toHaveBeenCalledWith({ url: location.origin + '/auth', realm: 'vibe-shop', clientId: 'vibe-shop-web' })
  expect(keycloak.init).toHaveBeenCalledWith(
    expect.objectContaining({
      onLoad: 'check-sso',
      pkceMethod: 'S256',
      logoutMethod: 'POST', // with GET the token would be in the address, and so in logs
      silentCheckSsoRedirectUri: location.origin + '/silent-check-sso.html',
    }),
  )
})

test('is out without a session, and has no token', async () => {
  const auth = await started()
  expect(auth.getState()).toEqual({ status: 'out' })
  expect(await auth.token()).toBeUndefined()
})

test('is unavailable when Keycloak cannot be reached', async () => {
  keycloak.init.mockRejectedValue(new Error('timeout'))
  expect((await started()).getState()).toEqual({ status: 'unavailable' })

  // nginx answers for a Keycloak that is down. Asking keycloak-js then would take ten seconds.
  keycloak.init.mockReset()
  vi.stubGlobal('fetch', () => Promise.resolve(new Response('', { status: 502 })))
  expect((await started()).getState()).toEqual({ status: 'unavailable' })
  expect(keycloak.init).not.toHaveBeenCalled()
})

test('the login form ends at our own page, and logout at the start', async () => {
  const auth = await started()
  keycloak.createLoginUrl.mockResolvedValue('http://keycloak.test/form')
  expect(await auth.loginUrl()).toBe('http://keycloak.test/form')
  expect(keycloak.createLoginUrl).toHaveBeenCalledWith({ redirectUri: location.origin + '/silent-check-sso.html' })
  await auth.logout()
  expect(keycloak.logout).toHaveBeenCalledWith({ redirectUri: location.origin + '/' })
})

test('there is no login form while Keycloak is down', async () => {
  const auth = await started()
  vi.stubGlobal('fetch', () => Promise.resolve(new Response('', { status: 502 })))
  await expect(auth.loginUrl()).rejects.toThrow()
})

test('the login form opens once Keycloak is back', async () => {
  vi.stubGlobal('fetch', () => Promise.resolve(new Response('', { status: 502 })))
  const auth = await started()
  expect(auth.getState()).toEqual({ status: 'unavailable' })
  vi.stubGlobal('fetch', () => Promise.resolve(new Response('{}')))
  keycloak.createLoginUrl.mockResolvedValue('http://keycloak.test/form')
  expect(await auth.loginUrl()).toBe('http://keycloak.test/form')
})

test('refresh finds a session opened after the page', async () => {
  const auth = await started()
  loggedIn()
  await auth.refresh()
  expect(auth.getState()).toEqual({ status: 'in', username: 'ayse', isAdmin: false })
  expect(await auth.token()).toBe('token-1')
})

test('gives a refreshed token', async () => {
  loggedIn()
  const auth = await started()
  keycloak.updateToken.mockImplementation(async () => {
    keycloak.token = 'token-2'
    return true
  })
  expect(await auth.token()).toBe('token-2')
})

test('is out once the Keycloak session has ended', async () => {
  loggedIn()
  const auth = await started()
  keycloak.updateToken.mockImplementation(async () => {
    Object.assign(keycloak, { authenticated: false, token: undefined }) // what keycloak-js does when the refresh is refused
    throw new Error('refused')
  })
  expect(await auth.token()).toBeUndefined()
  expect(auth.getState()).toEqual({ status: 'out' })
})

test('keeps using a token that is still valid while Keycloak is down', async () => {
  loggedIn()
  const auth = await started()
  keycloak.updateToken.mockRejectedValue(new Error('network'))
  keycloak.isTokenExpired.mockReturnValue(false)
  expect(await auth.token()).toBe('token-1')

  keycloak.isTokenExpired.mockReturnValue(true)
  await expect(auth.token()).rejects.toThrow()
  expect(auth.getState()).toEqual({ status: 'in', username: 'ayse', isAdmin: false })
})

test('knows an admin by the role in the token', async () => {
  loggedIn(['default-roles-vibe-shop', 'admin'])
  expect((await started()).getState()).toEqual({ status: 'in', username: 'ayse', isAdmin: true })
  loggedIn(['default-roles-vibe-shop'])
  expect((await started()).getState()).toEqual({ status: 'in', username: 'ayse', isAdmin: false })
})
