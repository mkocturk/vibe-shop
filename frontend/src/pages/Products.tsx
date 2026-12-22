import { useCallback, useEffect, useRef } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import kupa from '@/assets/kupa.webp'
import tisort from '@/assets/tisort.webp'
import { Empty, LoadFailed, Loading } from '@/components/Messages'
import { Pagination } from '@/components/Pagination'
import { ProductCard } from '@/components/ProductCard'
import { MAX_SEARCH, SearchBox } from '@/components/SearchBox'
import { buttonVariants } from '@/components/ui/button'
import { isNotFound, listCategories, listProducts, type ProductQuery } from '@/lib/api'
import { useLoad } from '@/lib/useLoad'
import { cn } from '@/lib/utils'

const grid = 'grid gap-6 sm:grid-cols-2 lg:grid-cols-3'

/** A number from 1 up in the address, or undefined if there is none. */
const numberIn = (text: string | null) => (text !== null && /^[1-9]\d{0,14}$/.test(text) ? Number(text) : undefined)

/** An unknown category shows every product. The list of categories may be missing, so the API's answer counts too. */
async function loadPage(query: ProductQuery) {
  try {
    return await listProducts(query)
  } catch (error) {
    if (query.category === undefined || !isNotFound(error)) throw error
    return listProducts({ ...query, category: undefined })
  }
}

function useProducts({ search, category, page }: ProductQuery) {
  return useLoad(useCallback(() => loadPage({ search, category, page }), [search, category, page]))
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
  const [params, setParams] = useSearchParams()
  const navigate = useNavigate()
  const categories = useLoad(listCategories)
  const withProducts = categories.state === 'ready' ? categories.data.filter((category) => category.product_count > 0) : []

  const search = (params.get('ara') ?? '').replaceAll('\0', '').trim().slice(0, MAX_SEARCH)
  const page = numberIn(params.get('sayfa')) ?? 1
  const wanted = numberIn(params.get('kategori'))
  const chosen = withProducts.find((category) => category.id === wanted)?.id
  // Both requests start at once; until the categories are there, the one in the address is taken as it is.
  const category = categories.state === 'ready' ? chosen : wanted
  const products = useProducts({ search, category, page })

  const list = products.state === 'ready' ? products.data : products.state === 'loading' ? products.previous : undefined
  const pastTheEnd = products.state === 'ready' && products.data.page_count > 0 && page > products.data.page_count
  const loading = categories.state === 'loading' || (products.state !== 'failed' && !list) || pastTheEnd

  useEffect(() => {
    if (!pastTheEnd) return
    const last = list!.page_count
    setParams((params) => ({ ...Object.fromEntries(params), sayfa: String(last) }), { replace: true })
  }, [pastTheEnd, list, setParams])

  /** The address with these changes. Everything but a new page starts from the first page. */
  function hrefWith(changes: Record<string, string | undefined>) {
    const next = new URLSearchParams(params)
    for (const [name, value] of Object.entries({ sayfa: undefined, ...changes })) {
      if (value === undefined) next.delete(name)
      else next.set(name, value)
    }
    return next.size > 0 ? `/?${next}` : '/'
  }

  function retry() {
    products.retry()
    if (categories.state === 'failed') categories.retry()
  }

  const heading = useRef<HTMLHeadingElement>(null)
  function goToTop() {
    heading.current?.scrollIntoView()
    heading.current?.focus({ preventScroll: true })
  }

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
        <div className="mb-6 flex flex-wrap items-center justify-between gap-4">
          <div>
            <h2 id="products" ref={heading} tabIndex={-1} className="text-xl font-semibold tracking-tight outline-none">
              Ürünler
            </h2>
            <p aria-live="polite" className="mt-1 min-h-5 text-sm text-muted-foreground">
              {!loading && list && list.total > 0 && `${list.total} ürün`}
            </p>
          </div>
          <SearchBox value={search} onSearch={(next) => navigate(hrefWith({ ara: next || undefined }), { replace: true })} />
        </div>
        {withProducts.length > 0 && (
          <nav aria-label="Kategoriler" className="mb-6 flex flex-wrap gap-2">
            <CategoryLink to={hrefWith({ kategori: undefined })} current={!chosen}>
              Tümü
            </CategoryLink>
            {withProducts.map(({ id, name }) => (
              <CategoryLink key={id} to={hrefWith({ kategori: String(id) })} current={id === chosen}>
                {name}
              </CategoryLink>
            ))}
          </nav>
        )}
        {loading && <Loading className={grid} boxes={['h-96', 'h-96', 'h-96']} />}
        {!loading && products.state === 'failed' && <LoadFailed onRetry={retry} />}
        {!loading &&
          list &&
          (list.total === 0 ? (
            <Empty>
              {search ? (
                <>
                  <p aria-live="polite">{`"${search}" için ürün bulunamadı`}</p>
                  <Link to={hrefWith({ ara: undefined })} className={buttonVariants({ size: 'lg' })}>
                    Aramayı temizle
                  </Link>
                </>
              ) : (
                'Henüz ürün yok'
              )}
            </Empty>
          ) : (
            <>
              <ul aria-busy={products.state === 'loading'} className={cn(grid, 'transition-opacity aria-busy:opacity-50')}>
                {list.items.map((product) => (
                  <ProductCard key={product.id} product={product} />
                ))}
              </ul>
              {list.page_count > 1 && (
                <Pagination
                  page={page}
                  count={list.page_count}
                  hrefOf={(n) => hrefWith({ sayfa: n > 1 ? String(n) : undefined })}
                  onChoose={goToTop}
                />
              )}
            </>
          ))}
      </section>
    </>
  )
}
