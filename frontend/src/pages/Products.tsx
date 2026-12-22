import kupa from '@/assets/kupa.webp'
import tisort from '@/assets/tisort.webp'
import { Empty, LoadFailed } from '@/components/Messages'
import { ProductCard } from '@/components/ProductCard'
import { Skeleton } from '@/components/ui/skeleton'
import { listProducts } from '@/lib/api'
import { useLoad } from '@/lib/useLoad'

const grid = 'grid gap-6 sm:grid-cols-2 lg:grid-cols-3'

export function Products() {
  const products = useLoad(listProducts)
  return (
    <>
      <section className="flex items-stretch justify-between overflow-hidden rounded-lg border bg-card shadow-xs">
        <div className="flex flex-col gap-2 p-8">
          <h1 className="text-3xl font-bold tracking-tight">Yeni sezon ürünleri</h1>
          <p className="text-muted-foreground">Stok durumu anlık güncellenir</p>
        </div>
        <div aria-hidden className="hidden w-96 gap-4 px-8 opacity-60 md:flex">
          <img src={tisort} alt="" className="h-full w-1/2 object-cover" />
          <img src={kupa} alt="" className="h-full w-1/2 object-cover" />
        </div>
      </section>

      <section aria-labelledby="products" className="mt-10">
        <h2 id="products" className="text-xl font-semibold tracking-tight">
          Ürünler
        </h2>
        <p className="mt-1 mb-6 min-h-5 text-sm text-muted-foreground">
          {products.state === 'ready' && products.data.length > 0 && `${products.data.length} ürün`}
        </p>
        {products.state === 'loading' && (
          <div role="status" aria-label="Yükleniyor" className={grid}>
            {[1, 2, 3].map((n) => (
              <Skeleton key={n} className="h-96 bg-neutral-200/70" />
            ))}
          </div>
        )}
        {products.state === 'failed' && <LoadFailed onRetry={products.retry} />}
        {products.state === 'ready' &&
          (products.data.length === 0 ? (
            <Empty>Henüz ürün yok</Empty>
          ) : (
            <ul className={grid}>
              {products.data.map((product) => (
                <ProductCard key={product.id} product={product} />
              ))}
            </ul>
          ))}
      </section>
    </>
  )
}
