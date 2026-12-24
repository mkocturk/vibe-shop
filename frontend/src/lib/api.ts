import type { Auth } from '@/lib/auth'

export type Category = { id: number; name: string }
export type CategoryWithCount = Category & { product_count: number }

export type Product = {
  id: number
  name: string
  price: number
  price_text: string
  in_stock: boolean
  category: Category | null
  photo_url: string | null
}

/** One page of a product list. total and page_count are about the whole list. */
export type ProductPage = { items: Product[]; total: number; page: number; page_count: number }

/** A product as an admin sees it. */
export type AdminProduct = Product & { stock: number }
/** stock_counts is about the search, whatever the stock filter is. */
export type AdminProductPage = Omit<ProductPage, 'items'> & {
  items: AdminProduct[]
  stock_counts: { all: number; in: number; out: number }
}

export type CartItem = {
  product_id: number
  name: string
  price: number
  price_text: string
  quantity: number
  subtotal: number
  subtotal_text: string
  photo_url: string | null // of the product as it is now, also in an order
}

export type Cart = { items: CartItem[]; total: number; total_text: string }

/** Who gets an order, and where. */
export type Delivery = { name: string; phone: string; city: string; district: string; address: string }

/** The statuses an order goes through, which an admin can choose. */
export type OrderStep = 'received' | 'shipped' | 'delivered'
export type OrderStatus = OrderStep | 'cancelled'

/** The times are null for a step that is not reached or was skipped, and delivery for the orders from before V13. */
export type Order = Cart & {
  id: number
  created_at: string
  status: OrderStatus
  shipped_at: string | null
  delivered_at: string | null
  cancelled_at: string | null
  cancelled_by: 'customer' | 'admin' | null
  delivery: Delivery | null
}

/** Why a customer cancels their order. */
export type CustomerReason = 'changed_mind' | 'wrong_product' | 'wrong_address' | 'other'
/** Why something in a cancelled order cannot be sold again. */
export type StockReason = 'damaged' | 'missing' | 'used' | 'other'

/** restocked is null until the order is cancelled. Without a reason, 0 means that the product had been deleted. */
export type AdminOrderItem = CartItem & { restocked: number | null; restock_reason: StockReason | null; restock_note: string | null }

/** An order as an admin sees it. The username is null until the customer's first visit since V13. */
export type AdminOrder = Omit<Order, 'items'> & {
  items: AdminOrderItem[]
  cancel_reason: CustomerReason | null
  cancel_note: string | null
  customer: { id: number; username: string | null }
}
export type AdminOrderPage = { items: AdminOrder[]; total: number; page: number; page_count: number }

/** How many products these are together: two shirts and a mug are 3. */
export const countOf = (items: CartItem[]) => items.reduce((sum, item) => sum + item.quantity, 0)

/** An answer from the API that is not a success. The text is English and is not meant for the page. */
export class ApiError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

/** The product there is not enough of, if that is why the request was refused. */
export function outOfStockName(error: unknown) {
  return error instanceof ApiError ? /^not enough stock: (.*)/.exec(error.message)?.[1] : undefined
}

export const isNotFound = (error: unknown) => error instanceof ApiError && error.status === 404

const ALREADY_SHIPPED = 'order has already been shipped'
const ALREADY_CANCELLED = 'order is cancelled'

/** Whether an order was not cancelled because of what became of it meanwhile. */
export const isTooLateToCancel = (error: unknown) =>
  error instanceof ApiError && (error.message === ALREADY_SHIPPED || error.message === ALREADY_CANCELLED)

/** What to tell the person when a request fails. The only place that knows the API's English texts. */
export function errorText(error: unknown) {
  if (error instanceof ApiError) {
    const outOfStock = outOfStockName(error)
    if (outOfStock) return `Stok yetersiz: ${outOfStock}`
    if (error.message.startsWith('a cart can hold at most')) return 'Bir üründen sepette en fazla 100 adet olabilir'
    if (error.message === 'product not found') return 'Bu ürün artık satılmıyor'
    if (error.message === 'product is not in the cart') return 'Bu ürün artık sepetinde değil'
    // Also what a second try finds when the answer to the first one was lost.
    if (error.message === 'cart is empty') return 'Az önce sipariş verdiysen Siparişlerim sayfasındadır'
    if (error.message === 'a category with this name already exists') return 'Bu adda bir kategori zaten var'
    if (error.message === 'category not found') return 'Bu kategori artık yok'
    if (error.message === ALREADY_SHIPPED) return 'Sipariş kargoya verildi, artık iptal edilemez'
    if (error.message === ALREADY_CANCELLED) return 'Bu sipariş zaten iptal edilmiş'
  }
  return 'Bir şeyler ters gitti, tekrar dene'
}

/** The same for an admin, to whom a product is not something to buy. */
export const adminErrorText = (error: unknown) =>
  error instanceof ApiError && error.message === 'product not found' ? 'Bu ürün artık yok' : errorText(error)

export const isCategoryGone = (error: unknown) => error instanceof ApiError && error.message === 'category not found'
export const isStockChanged = (error: unknown) => error instanceof ApiError && error.message === 'stock has changed'

export const isPhotoGone = (error: unknown) => error instanceof ApiError && error.message === 'photo not found'

/** With auth, the request is sent in the name of who is logged in. The body is a file, or something to send as JSON. */
async function request<T>(method: string, path: string, { auth, body }: { auth?: Auth; body?: unknown } = {}): Promise<T> {
  const headers = new Headers()
  if (auth) {
    const token = await auth.token()
    if (!token) throw new ApiError(401, 'nobody is logged in')
    headers.set('Authorization', `Bearer ${token}`)
  }
  if (body !== undefined) headers.set('Content-Type', body instanceof Blob ? body.type : 'application/json')
  const response = await fetch(path, {
    method,
    headers,
    body: body === undefined || body instanceof Blob ? body : JSON.stringify(body),
    signal: AbortSignal.timeout(15_000),
  })
  if (!response.ok) throw new ApiError(response.status, (await response.text()).trim())
  return response.status === 204 ? (undefined as T) : response.json() // 204 has no body
}

export type ProductQuery = { search: string; category?: number; page: number }

/** One page of the products whose name has search in it, in the given category if there is one. */
export function listProducts({ search, category, page }: ProductQuery) {
  const query = new URLSearchParams()
  if (search) query.set('q', search)
  if (category !== undefined) query.set('category_id', String(category))
  if (page > 1) query.set('page', String(page))
  return request<ProductPage>('GET', query.size > 0 ? `/api/products?${query}` : '/api/products')
}

export const listCategories = () => request<CategoryWithCount[]>('GET', '/api/categories')
export const getProduct = (id: string) => request<Product>('GET', `/api/products/${id}`)

// The requests that change the cart answer with the cart as it is after the change.
export const getCart = (auth: Auth) => request<Cart>('GET', '/api/cart', { auth })
export const addCartItem = (auth: Auth, productId: number, quantity: number) =>
  request<Cart>('POST', '/api/cart/items', { auth, body: { product_id: productId, quantity } })
export const setCartItemQuantity = (auth: Auth, productId: number, quantity: number) =>
  request<Cart>('PUT', `/api/cart/items/${productId}`, { auth, body: { quantity } })
export const removeCartItem = (auth: Auth, productId: number) =>
  request<Cart>('DELETE', `/api/cart/items/${productId}`, { auth })

/** Turns the cart into an order. The cart is empty afterwards. */
export const createOrder = (auth: Auth, delivery: Delivery) => request<Order>('POST', '/api/orders', { auth, body: { delivery } })
/** The orders of who is logged in, newest first. */
export const listOrders = (auth: Auth) => request<Order[]>('GET', '/api/orders', { auth })

export const getOrder = (auth: Auth, id: number) => request<Order>('GET', `/api/orders/${id}`, { auth })
/** Cancels an own order that is not shipped yet, and returns it as it is then. A note belongs to the reason other. */
export const cancelOwnOrder = (auth: Auth, id: number, reason?: CustomerReason, note?: string) =>
  request<Order>('POST', `/api/orders/${id}/cancel`, { auth, body: { reason, note } })

/** What an admin says about one product of an order they cancel. The reason is there only when not everything is fit,
 * and the note only with the reason other. */
export type RestockItem = { product_id: number; restock: number; reason?: StockReason; note?: string }
/** Cancels any order, and returns it as it is then. For an admin. */
export const cancelAnyOrder = (auth: Auth, id: number, items: RestockItem[]) =>
  request<AdminOrder>('POST', `/api/admin/orders/${id}/cancel`, { auth, body: { items } })

/** One page of the orders of everyone, newest first, only those with the status if there is one. For an admin. */
export function listAllOrders(auth: Auth, { status, page }: { status?: OrderStatus; page: number }) {
  const query = new URLSearchParams()
  if (status) query.set('status', status)
  if (page > 1) query.set('page', String(page))
  return request<AdminOrderPage>('GET', query.size > 0 ? `/api/admin/orders?${query}` : '/api/admin/orders', { auth })
}

/** Gives an order another status, and returns the order as it is then. For an admin. */
export const setOrderStatus = (auth: Auth, id: number, status: OrderStep) =>
  request<AdminOrder>('PUT', `/api/admin/orders/${id}/status`, { auth, body: { status } })

/** One page of the products whose name has search in it, only those in stock or sold out if asked. For an admin. */
export function listAdminProducts(auth: Auth, { search, stock, page }: { search: string; stock?: 'in' | 'out'; page: number }) {
  const query = new URLSearchParams()
  if (search) query.set('q', search)
  if (stock) query.set('stock', stock)
  if (page > 1) query.set('page', String(page))
  return request<AdminProductPage>('GET', query.size > 0 ? `/api/products?${query}` : '/api/products', { auth })
}

/** Without category_id, the category stays as it is. */
export type ProductInput = { name: string; price: number; stock: number; category_id?: number | null }

export const getAdminProduct = (auth: Auth, id: number) => request<AdminProduct>('GET', `/api/products/${id}`, { auth })
export const createProduct = (auth: Auth, input: ProductInput) => request<AdminProduct>('POST', '/api/products', { auth, body: input })
/** Fails with a 409 when the stock is not expectedStock any more, because of an order for example. */
export const updateProduct = (auth: Auth, id: number, input: ProductInput, expectedStock: number) =>
  request<AdminProduct>('PUT', `/api/products/${id}`, { auth, body: { ...input, expected_stock: expectedStock } })

/** Takes the place of the photo the product may have. */
export const setPhoto = (auth: Auth, id: number, photo: Blob) =>
  request<AdminProduct>('PUT', `/api/products/${id}/photo`, { auth, body: photo })
export const deletePhoto = (auth: Auth, id: number) => request<void>('DELETE', `/api/products/${id}/photo`, { auth })

/** Takes the product out of the carts too. The orders keep it. */
export const deleteProduct = (auth: Auth, id: number) => request<void>('DELETE', `/api/products/${id}`, { auth })

// Only an admin can change the categories.
export const createCategory = (auth: Auth, name: string) => request<Category>('POST', '/api/categories', { auth, body: { name } })
export const renameCategory = (auth: Auth, id: number, name: string) =>
  request<Category>('PUT', `/api/categories/${id}`, { auth, body: { name } })
/** Fails with a 409 when the category still has products. */
export const deleteCategory = (auth: Auth, id: number) => request<void>('DELETE', `/api/categories/${id}`, { auth })
