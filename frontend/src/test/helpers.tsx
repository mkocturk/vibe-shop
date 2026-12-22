import { render } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { vi } from 'vitest'
import App from '@/App'
import type { Product } from '@/lib/api'
import type { Auth, AuthState } from '@/lib/auth'

export const tisort: Product = { id: 1, name: 'Tişört', price: 19999, price_text: '199,99 TL', in_stock: true }
export const defter: Product = { id: 3, name: 'Defter', price: 4500, price_text: '45,00 TL', in_stock: false }
export const kalem: Product = { id: 12, name: 'Kalem', price: 1500, price_text: '15,00 TL', in_stock: true }

export const json = (body: unknown, status = 200) => () =>
  Promise.resolve(new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } }))

export const text = (body: string, status: number) => () => Promise.resolve(new Response(body + '\n', { status }))

/** Answers API requests from the given table, for example { 'GET /api/products': json([]) }. */
export function fakeApi(answers: Record<string, () => Promise<Response>>) {
  const fetch = vi.fn((url: string, init?: RequestInit) => {
    const request = `${init?.method ?? 'GET'} ${url}`
    const answer = answers[request]
    return answer ? answer() : Promise.reject(new Error(`unexpected request: ${request}`))
  })
  vi.stubGlobal('fetch', fetch)
  return fetch
}

export const ayse: AuthState = { status: 'in', username: 'ayse' }

/** Starts in the given state; without one, nobody is logged in. refresh() finds that ayse has logged in. */
export function fakeAuth(state: AuthState = { status: 'out' }) {
  const listeners = new Set<() => void>()
  return {
    getState: () => state,
    subscribe: (listener: () => void) => {
      listeners.add(listener)
      return () => listeners.delete(listener)
    },
    token: vi.fn(async () => (state.status === 'in' ? 'test-token' : undefined)),
    loginUrl: vi.fn(async () => '/auth/login-form'),
    refresh: vi.fn(async () => {
      state = ayse
      listeners.forEach((listener) => listener())
    }),
    logout: vi.fn(async () => {}),
  } satisfies Auth
}

export function open(path: string, auth: Auth = fakeAuth()) {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <App auth={auth} />
    </MemoryRouter>,
  )
}
