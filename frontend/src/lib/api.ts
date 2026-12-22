import type { Auth } from '@/lib/auth'

export type Product = {
  id: number
  name: string
  price: number
  price_text: string
  in_stock: boolean
}

export type CartItem = {
  product_id: number
  name: string
  price: number
  price_text: string
  quantity: number
  subtotal: number
  subtotal_text: string
}

export type Cart = { items: CartItem[]; total: number; total_text: string }

/** An answer from the API that is not a success. The text is English and is not meant for the page. */
export class ApiError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

/** What to tell the customer when a request fails. The only place that knows the API's English texts. */
export function errorText(error: unknown) {
  if (error instanceof ApiError) {
    const outOfStock = /^not enough stock: (.*)/.exec(error.message)
    if (outOfStock) return `Stok yetersiz: ${outOfStock[1]}`
    if (error.message.startsWith('a cart can hold at most')) return 'Bir üründen sepette en fazla 100 adet olabilir'
    if (error.message === 'product not found') return 'Bu ürün artık satılmıyor'
  }
  return 'Bir şeyler ters gitti, tekrar dene'
}

/** With auth, the request is sent in the name of who is logged in. */
async function request<T>(method: string, path: string, { auth, body }: { auth?: Auth; body?: unknown } = {}): Promise<T> {
  const headers = new Headers()
  if (auth) {
    const token = await auth.token()
    if (!token) throw new ApiError(401, 'nobody is logged in')
    headers.set('Authorization', `Bearer ${token}`)
  }
  if (body !== undefined) headers.set('Content-Type', 'application/json')
  const response = await fetch(path, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
    signal: AbortSignal.timeout(15_000),
  })
  if (!response.ok) throw new ApiError(response.status, (await response.text()).trim())
  return response.json()
}

export const listProducts = () => request<Product[]>('GET', '/api/products')
export const getProduct = (id: string) => request<Product>('GET', `/api/products/${id}`)

// The requests that change the cart answer with the cart as it is after the change.
export const getCart = (auth: Auth) => request<Cart>('GET', '/api/cart', { auth })
export const addCartItem = (auth: Auth, productId: number, quantity: number) =>
  request<Cart>('POST', '/api/cart/items', { auth, body: { product_id: productId, quantity } })
