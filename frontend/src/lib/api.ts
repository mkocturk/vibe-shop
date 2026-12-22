export type Product = {
  id: number
  name: string
  price: number
  price_text: string
  in_stock: boolean
}

/** An answer from the API that is not a success. The text is English and is not meant for the page. */
export class ApiError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

async function request<T>(method: string, path: string): Promise<T> {
  const response = await fetch(path, { method, signal: AbortSignal.timeout(15_000) })
  if (!response.ok) throw new ApiError(response.status, (await response.text()).trim())
  return response.json()
}

export const listProducts = () => request<Product[]>('GET', '/api/products')
