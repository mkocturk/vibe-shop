import { act, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { vi } from 'vitest'
import App from '@/App'
import type { Cart, CartItem, Product, ProductPage } from '@/lib/api'
import type { Auth, AuthState } from '@/lib/auth'

export const tisort: Product = { id: 1, name: 'Tişört', price: 19999, price_text: '199,99 TL', in_stock: true, category: null, photo_url: '/api/products/1/photo?v=a1' }
export const defter: Product = { id: 3, name: 'Defter', price: 4500, price_text: '45,00 TL', in_stock: false, category: null, photo_url: '/api/products/3/photo?v=a1' }
export const kalem: Product = { id: 12, name: 'Kalem', price: 1500, price_text: '15,00 TL', in_stock: true, category: null, photo_url: null }

export const item = (product: Product, quantity: number): CartItem => ({
  product_id: product.id,
  name: product.name,
  price: product.price,
  price_text: product.price_text,
  quantity,
  subtotal: product.price * quantity,
  subtotal_text: `${quantity} x ${product.price_text}`,
  photo_url: product.photo_url,
})

export const cart = (...items: CartItem[]): Cart => ({ items, total: 1, total_text: 'toplam' })

/** The addresses of the photos in it, also of those that only decorate. */
export const photosIn = (element: HTMLElement) => [...element.querySelectorAll('img')].map((img) => img.getAttribute('src'))

/** The answer to a list request when these are all the products. */
export const page = (...items: Product[]): ProductPage => ({ items, total: items.length, page: 1, page_count: items.length > 0 ? 1 : 0 })

export const json = (body: unknown, status = 200) => () =>
  Promise.resolve(new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } }))

export const text = (body: string, status: number) => () => Promise.resolve(new Response(body + '\n', { status }))

/** Answers API requests from the given table, for example { 'GET /api/products': json(page()) }.. There are no categories unless the table has them. */
export function fakeApi(answers: Record<string, () => Promise<Response>>) {
  const fetch = vi.fn((url: string, init?: RequestInit) => {
    const request = `${init?.method ?? 'GET'} ${url}`
    const answer = answers[request] ?? (request === 'GET /api/categories' ? json([]) : undefined)
    return answer ? answer() : Promise.reject(new Error(`unexpected request: ${request}`))
  })
  vi.stubGlobal('fetch', fetch)
  return fetch
}

export const ayse: AuthState = { status: 'in', username: 'ayse', isAdmin: false }
export const admin: AuthState = { status: 'in', username: 'yonetici', isAdmin: true }

/** Starts in the given state; without one, nobody is logged in. refresh() finds that ayse has logged in. */
export function fakeAuth(state: AuthState = { status: 'out' }) {
  const listeners = new Set<() => void>()
  const setState = (next: AuthState) => {
    state = next
    listeners.forEach((listener) => listener())
  }
  return {
    endSession: () => setState({ status: 'out' }),
    getState: () => state,
    subscribe: (listener: () => void) => {
      listeners.add(listener)
      return () => listeners.delete(listener)
    },
    token: vi.fn(async () => (state.status === 'in' ? 'test-token' : undefined)),
    loginUrl: vi.fn(async () => '/auth/login-form'),
    refresh: vi.fn(async () => setState(ayse)),
    logout: vi.fn(async () => {}),
  } satisfies Auth & { endSession: () => void }
}

/** Does what silent-check-sso.html does when Keycloak comes back to it. */
export async function finishLogin() {
  const frame = await screen.findByTitle<HTMLIFrameElement>('Giriş formu')
  await act(async () => {
    fireEvent(window, new MessageEvent('message', { source: frame.contentWindow, origin: location.origin }))
  })
}

export function open(path: string, auth: Auth = fakeAuth()) {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <App auth={auth} />
    </MemoryRouter>,
  )
}
