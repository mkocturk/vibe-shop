import { useCallback, useRef } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { AdminRow, AdminTable } from '@/components/AdminTable'
import { LoadFailed, Loading } from '@/components/Messages'
import { Pagination } from '@/components/Pagination'
import { MAX_SEARCH, SearchBox } from '@/components/SearchBox'
import { StockBadge } from '@/components/StockBadge'
import { StockBoxes, type StockFilter } from '@/components/StockBoxes'
import { buttonVariants } from '@/components/ui/button'
import { numberIn } from '@/lib/address'
import { listAdminProducts } from '@/lib/api'
import { useAuth } from '@/lib/useAuth'
import { useLastPage } from '@/lib/useLastPage'
import { useLoad } from '@/lib/useLoad'
import { cn } from '@/lib/utils'

/** What the filters are called in the address. */
const slugs = { in: 'stokta', out: 'tukenen' }

function hrefOf({ stock, search, page = 1 }: { stock: StockFilter; search: string; page?: number }) {
  const query = new URLSearchParams()
  if (stock) query.set('stok', slugs[stock])
  if (search) query.set('ara', search)
  if (page > 1) query.set('sayfa', String(page))
  return query.size > 0 ? `/yonetim/urunler?${query}` : '/yonetim/urunler'
}

export function AdminProducts() {
  const { auth } = useAuth()
  const [params] = useSearchParams()
  const navigate = useNavigate()
  const search = (params.get('ara') ?? '').replaceAll('\0', '').trim().slice(0, MAX_SEARCH)
  const stock = (['in', 'out'] as const).find((stock) => slugs[stock] === params.get('stok'))
  const page = numberIn(params.get('sayfa')) ?? 1
  const products = useLoad(useCallback(() => listAdminProducts(auth, { search, stock, page }), [auth, search, stock, page]))

  const list = products.state === 'ready' ? products.data : products.state === 'loading' ? products.previous : undefined
  const pastTheEnd = useLastPage(products.state === 'ready' ? products.data : undefined, page)

  const heading = useRef<HTMLHeadingElement>(null)
  function goToTop() {
    heading.current?.scrollIntoView()
    heading.current?.focus({ preventScroll: true })
  }

  let instead
  if (products.state === 'failed') instead = <LoadFailed onRetry={products.retry} />
  else if (!list || pastTheEnd) instead = <Loading className="p-5" boxes={['h-72']} />
  else if (list.total === 0) {
    instead = (
      <div className="flex flex-col items-center gap-4 px-6 py-16 text-center text-muted-foreground">
        <p aria-live="polite" className="wrap-anywhere">
          {search ? `"${search}" için ürün bulunamadı` : stock ? `${stock === 'in' ? 'Stokta' : 'Tükenen'} ürün yok` : 'Henüz ürün yok'}
        </p>
        {search && (
          <Link to={hrefOf({ stock, search: '' })} className={buttonVariants({ size: 'lg' })}>
            Aramayı temizle
          </Link>
        )}
      </div>
    )
  }

  return (
    <>
      <h1 ref={heading} tabIndex={-1} className="text-3xl font-bold tracking-tight outline-none">
        Ürünler
      </h1>
      <p className="mt-2 mb-6 text-muted-foreground">Ürünler, fiyatlar ve stok</p>
      <StockBoxes counts={list?.stock_counts} current={stock} hrefOf={(stock) => hrefOf({ stock, search })} />
      <AdminTable
        tight
        headings={['ID', 'Ad', 'Kategori', 'Fiyat', 'Stok', 'Durum']}
        busy={products.state === 'loading'}
        top={<SearchBox value={search} onSearch={(search) => navigate(hrefOf({ stock, search }), { replace: true })} />}
        instead={instead}
      >
        {list?.items.map((product) => (
          <AdminRow key={product.id} current={false}>
            <td>{product.id}</td>
            <td className="w-full min-w-24 whitespace-normal">
              <span className="wrap-anywhere">{product.name}</span>
            </td>
            <td className={cn(!product.category && 'text-muted-foreground')}>
              <span title={product.category?.name} className="block max-w-28 truncate">
                {product.category?.name ?? 'Kategorisiz'}
              </span>
            </td>
            <td>{product.price_text}</td>
            <td className={cn(product.stock === 0 && 'text-destructive')}>{product.stock}</td>
            <td>
              <StockBadge inStock={product.in_stock} />
            </td>
          </AdminRow>
        ))}
      </AdminTable>
      {!instead && list && list.page_count > 1 && (
        <Pagination page={page} count={list.page_count} hrefOf={(page) => hrefOf({ stock, search, page })} onChoose={goToTop} />
      )}
    </>
  )
}
