import { Plus } from 'lucide-react'
import { useCallback, useRef, useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { AdminRow, AdminTable, RowActions } from '@/components/AdminTable'
import { DeleteDialog } from '@/components/DeleteDialog'
import { Empty, LoadFailed, Loading } from '@/components/Messages'
import { Pagination } from '@/components/Pagination'
import { ProductForm, type PhotoChange, type Saved } from '@/components/ProductForm'
import { ProductPhoto } from '@/components/ProductPhoto'
import { MAX_SEARCH, SearchBox } from '@/components/SearchBox'
import { StockBadge } from '@/components/StockBadge'
import { StockBoxes, type StockFilter } from '@/components/StockBoxes'
import { Button, buttonVariants } from '@/components/ui/button'
import { numberIn } from '@/lib/address'
import {
  adminErrorText,
  createProduct,
  deletePhoto,
  deleteProduct,
  getAdminProduct,
  isCategoryGone,
  isNotFound,
  isPhotoGone,
  isStockChanged,
  listAdminProducts,
  listCategories,
  setPhoto,
  updateProduct,
  type AdminProduct,
  type ProductInput,
} from '@/lib/api'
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

  const categories = useLoad(listCategories)
  const categoryList =
    categories.state === 'ready' ? categories.data : categories.state === 'loading' ? categories.previous : undefined

  // The form that is open. A new product has none yet; the key stays the same when it gets one, so that the form stays too.
  const [opened, setOpened] = useState<{ key: number; product?: AdminProduct }>()

  const [asking, setAsking] = useState<AdminProduct>()
  const [notice, setNotice] = useState<string>()

  function openForm(product?: AdminProduct) {
    setNotice(undefined)
    setOpened((opened) => ({ key: (opened?.key ?? 0) + 1, product }))
  }

  /** The product comes first, and is in the form before its photo is sent: a second try then changes it instead of adding it again. */
  async function save(key: number, product: AdminProduct | undefined, input: ProductInput, photo: PhotoChange): Promise<Saved> {
    const finish = (now: AdminProduct, what: Omit<Saved, 'product'> = {}) => {
      setOpened((opened) => (opened?.key === key ? { key, product: now } : opened))
      products.retry()
      return { product: now, ...what }
    }
    try {
      let now: AdminProduct
      try {
        now = product ? await updateProduct(auth, product.id, input, product.stock) : await createProduct(auth, input)
      } catch (error) {
        if (!product || !isStockChanged(error)) throw error
        return finish(await getAdminProduct(auth, product.id), { stockChanged: true })
      }
      const saved = finish(now)
      if (photo === undefined || (photo === null && !now.photo_url)) return saved
      try {
        return finish(await changePhoto(now, photo))
      } catch (error) {
        if (isNotFound(error)) throw error // the product was deleted in between
        return { product: now, photoFailed: true }
      }
    } catch (error) {
      if (isCategoryGone(error)) categories.retry()
      else if (isNotFound(error)) products.retry()
      throw error
    }
  }

  async function changePhoto(product: AdminProduct, photo: Blob | null) {
    if (photo) return setPhoto(auth, product.id, photo)
    await deletePhoto(auth, product.id).catch((error) => {
      if (!isPhotoGone(error)) throw error // when it is gone, that is what was asked for
    })
    return { ...product, photo_url: null }
  }

  async function remove({ id }: AdminProduct) {
    setNotice(undefined)
    try {
      await deleteProduct(auth, id)
    } catch (error) {
      if (!isNotFound(error)) throw error
      setNotice(adminErrorText(error))
    }
    setAsking(undefined)
    setOpened((opened) => (opened?.product?.id === id ? undefined : opened))
    products.retry()
    heading.current?.focus() // the button that was pressed is gone
  }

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
      <div className="mb-6 flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 ref={heading} tabIndex={-1} className="text-3xl font-bold tracking-tight outline-none">
            Ürünler
          </h1>
          <p className="mt-2 text-muted-foreground">Ürünler, fiyatlar ve stok</p>
        </div>
        <Button size="lg" onClick={() => openForm()}>
          <Plus aria-hidden />
          Yeni ürün
        </Button>
      </div>
      {notice && (
        <p role="alert" className="mb-4 text-sm text-destructive">
          {notice}
        </p>
      )}
      <StockBoxes counts={list?.stock_counts} current={stock} hrefOf={(stock) => hrefOf({ stock, search })} />
      <div className="grid items-start gap-6 xl:grid-cols-[1fr_18rem]">
        <div className="min-w-0">
          <AdminTable
            tight
            headings={['ID', 'Ad', 'Kategori', 'Fiyat', 'Stok', 'Durum', 'İşlem']}
            busy={products.state === 'loading'}
            top={<SearchBox value={search} onSearch={(search) => navigate(hrefOf({ stock, search }), { replace: true })} />}
            instead={instead}
          >
            {list?.items.map((product) => (
              <AdminRow key={product.id} current={product.id === opened?.product?.id}>
                <td>{product.id}</td>
                <td className="w-full min-w-36 whitespace-normal">
                  <div className="flex items-center gap-3">
                    <ProductPhoto url={product.photo_url} name="" className="size-10 shrink-0 rounded-md" />
                    <span className="wrap-anywhere">{product.name}</span>
                  </div>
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
                <td>
                  <RowActions name={product.name} onEdit={() => openForm(product)} onDelete={() => setAsking(product)} />
                </td>
              </AdminRow>
            ))}
          </AdminTable>
          {!instead && list && list.page_count > 1 && (
            <Pagination page={page} count={list.page_count} hrefOf={(page) => hrefOf({ stock, search, page })} onChoose={goToTop} />
          )}
        </div>
        {opened ? (
          <ProductForm
            key={opened.key}
            product={opened.product}
            categories={categoryList}
            categoriesFailed={categories.state === 'failed'}
            onSave={(input, photo) => save(opened.key, opened.product, input, photo)}
            onClose={() => setOpened(undefined)}
          />
        ) : (
          <Empty>Düzenlemek için bir ürün seç</Empty>
        )}
      </div>
      {asking && (
        <DeleteDialog
          name={asking.name}
          description="Ürün sepetlerden de çıkar. Bu işlem geri alınamaz. Eski siparişler değişmez."
          onDelete={() => remove(asking)}
          onClose={() => setAsking(undefined)}
        />
      )}
    </>
  )
}
