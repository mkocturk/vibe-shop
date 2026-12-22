import { Info } from 'lucide-react'
import { useCallback, useState } from 'react'
import { Link, useParams } from 'react-router'
import { AddToCart } from '@/components/AddToCart'
import { LoadFailed } from '@/components/Messages'
import { ProductPhoto } from '@/components/ProductPhoto'
import { QuantityPicker } from '@/components/QuantityPicker'
import { StockBadge } from '@/components/StockBadge'
import { Skeleton } from '@/components/ui/skeleton'
import { ApiError, getProduct, type Product } from '@/lib/api'
import { useLoad } from '@/lib/useLoad'
import { NotFound } from '@/pages/NotFound'

export function ProductPage() {
  const { id = '' } = useParams()
  // The key starts the page afresh for another product, with its quantity back at 1.
  return /^\d+$/.test(id) ? <LoadedProduct key={id} id={id} /> : <NotFound title="Ürün bulunamadı" />
}

function LoadedProduct({ id }: { id: string }) {
  const product = useLoad(useCallback(() => getProduct(id), [id]))
  if (product.state === 'ready') return <Details product={product.data} />
  if (product.state === 'loading') {
    return (
      <div role="status" aria-label="Yükleniyor" className="mt-10 grid gap-10 md:grid-cols-2">
        <Skeleton className="aspect-[1.34] bg-neutral-200/70" />
        <Skeleton className="h-72 bg-neutral-200/70" />
      </div>
    )
  }
  // 400 is for a number too big to be a product's.
  if (product.error instanceof ApiError && [400, 404].includes(product.error.status)) {
    return <NotFound title="Ürün bulunamadı" />
  }
  return <LoadFailed onRetry={product.retry} />
}

function Details({ product }: { product: Product }) {
  const [quantity, setQuantity] = useState(1)
  return (
    <>
      <nav aria-label="Konum" className="mb-8 flex gap-3 text-sm text-muted-foreground">
        <Link to="/" className="hover:text-foreground">
          Ürünler
        </Link>
        <span aria-hidden>/</span>
        <span aria-current="page" className="min-w-0 truncate">
          {product.name}
        </span>
      </nav>
      <div className="grid gap-10 md:grid-cols-2">
        <ProductPhoto id={product.id} name={product.name} className="aspect-[1.34] w-full rounded-lg border" />
        <div className="flex min-w-0 flex-col gap-4">
          <StockBadge inStock={product.in_stock} />
          <h1 className="text-3xl font-bold tracking-tight wrap-anywhere">{product.name}</h1>
          <p className="border-b pb-6 text-2xl font-semibold tracking-tight">{product.price_text}</p>
          {product.in_stock && (
            <div className="mt-2 flex flex-col gap-2">
              <span aria-hidden className="text-sm text-muted-foreground">
                Adet
              </span>
              <QuantityPicker value={quantity} onChange={setQuantity} />
            </div>
          )}
          <AddToCart product={product} quantity={quantity} className="mt-2" />
          <p className="flex items-center gap-3 rounded-lg border bg-card px-4 py-4 text-sm">
            <Info aria-hidden className="size-4 shrink-0 text-muted-foreground" />
            Bir üründen sepette en fazla 100 adet olabilir.
          </p>
        </div>
      </div>
    </>
  )
}
