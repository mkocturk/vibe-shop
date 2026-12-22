import { cn } from 'cn'
import { Link, useSearchParams } from 'react-router'
import kupa from '@/assets/kupa.webp'
import tisort from '@/assets/tisort.webp'
import { Empty, LoadFailed, Loading } from '@/components/Messages'
import { ProductCard } from '@/components/ProductCard'
import { buttonVariants } from '@/components/ui/button'
import { listProducts, type Category, type Product } from '@/lib/api'
import { useLoad } from '@/lib/useLoad'

const grid = 'grid gap-6 sm:grid-cols-2 lg:grid-cols-3'

/** The categories of these products, each once, by number. A category without products is not among them. */
function categoriesOf(products: Product[]) {
  const byId = new Map<number, Category>()
  for (const { category } of products) if (category) byId.set(category.id, category)
  return [...byId.values()].sort((a, b) => a.id - b.id)
}

function CategoryLink({ to, current, children }: { to: string; current: boolean; children: string }) {
  return (
    <Link
      to={to}
      aria-current={current || undefined}
      // cn, since both the base style and the outline variant set the color of the border.
      className={cn(buttonVariants({ variant: current ? 'default' : 'outline' }), !current && 'bg-card')}
    >
      {children}
    </Link>
  )
}

export function Products() {
  const products = useLoad(listProducts)
  const [params] = useSearchParams()
  const all = products.state === 'ready' ? products.data.items : []
  const categories = categoriesOf(all)
  // An unknown number in the address shows every product.
  const chosen = categories.find((category) => String(category.id) === params.get('kategori'))
  const shown = chosen ? all.filter((product) => product.category?.id === chosen.id) : all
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
          {shown.length > 0 && `${shown.length} ürün`}
        </p>
        {categories.length > 0 && (
          <nav aria-label="Kategoriler" className="mb-6 flex flex-wrap gap-2">
            <CategoryLink to="/" current={!chosen}>
              Tümü
            </CategoryLink>
            {categories.map((category) => (
              <CategoryLink key={category.id} to={`/?kategori=${category.id}`} current={category === chosen}>
                {category.name}
              </CategoryLink>
            ))}
          </nav>
        )}
        {products.state === 'loading' && (
          <Loading className={grid} boxes={['h-96', 'h-96', 'h-96']} />
        )}
        {products.state === 'failed' && <LoadFailed onRetry={products.retry} />}
        {products.state === 'ready' &&
          (all.length === 0 ? (
            <Empty>Henüz ürün yok</Empty>
          ) : (
            <ul className={grid}>
              {shown.map((product) => (
                <ProductCard key={product.id} product={product} />
              ))}
            </ul>
          ))}
      </section>
    </>
  )
}
