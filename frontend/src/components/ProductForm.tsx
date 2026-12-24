import { useEffect, useRef, useState } from 'react'
import { EditPanel, type EditState } from '@/components/EditPanel'
import { box, Field } from '@/components/Field'
import { PhotoField } from '@/components/PhotoField'
import { adminErrorText, isCategoryGone, type AdminProduct, type Category, type ProductInput } from '@/lib/api'
import { shrinkPhoto } from '@/lib/photo'
import { parsePrice, priceInput } from '@/lib/price'
import { cn } from '@/lib/utils'

// The API's limits.
const MAX_NAME = 100
const MAX_STOCK = 1_000_000

/** What is in the boxes. category is an id, or nothing. */
type Typed = { name: string; category: string; price: string; stock: string }
type Problems = Partial<Typed & { photo: string }>
/** What saving does with the photo: nothing when undefined, remove it when null. */
export type PhotoChange = Blob | null | undefined
export type Saved = { product: AdminProduct; stockChanged?: boolean; photoFailed?: boolean }

const typedOf = (product: AdminProduct | undefined): Typed =>
  product
    ? {
        name: product.name,
        category: String(product.category?.id ?? ''),
        price: priceInput(product.price_text),
        stock: String(product.stock),
      }
    : { name: '', category: '', price: '', stock: '' }

/** The product as it is sent, and what is wrong with it, by field. */
function check(typed: Typed) {
  const problems: Problems = {}
  const name = typed.name.replaceAll('\0', '').trim()
  if (!name) problems.name = 'Adı yaz'
  else if ([...name].length > MAX_NAME) problems.name = `En fazla ${MAX_NAME} karakter olabilir`

  const price = parsePrice(typed.price)
  if ('problem' in price) problems.price = price.problem

  const stock = typed.stock.trim()
  if (!stock) problems.stock = 'Stoku yaz'
  else if (!/^\d+$/.test(stock) || Number(stock) > MAX_STOCK) {
    problems.stock = 'Stok 0 ile 1.000.000 arasında tam sayı olmalı, örneğin 40'
  }
  return { problems, input: { name, price: 'price' in price ? price.price : 0, stock: Number(stock) } }
}

/** Without a product, it asks for a new one. Without categories, the category cannot be changed.
 * onSave gives the product as it is now. When its stock had changed meanwhile, nothing was saved. When only the photo failed,
 * the rest was saved. It fails with the error of the API. */
export function ProductForm({
  product,
  categories,
  categoriesFailed,
  onSave,
  onClose,
}: {
  product: AdminProduct | undefined
  categories: Category[] | undefined
  categoriesFailed: boolean
  onSave: (input: ProductInput, photo: PhotoChange) => Promise<Saved>
  onClose: () => void
}) {
  const [typed, setTyped] = useState(() => typedOf(product))
  const [state, setState] = useState<EditState>('typing')
  const [problems, setProblems] = useState<Problems>({})
  const [problem, setProblem] = useState<string>()
  const [newStock, setNewStock] = useState<number>() // when it had changed meanwhile
  const [chosen, setChosen] = useState<{ photo: Blob; url: string } | null>() // null to remove the photo
  const [opening, setOpening] = useState(false)
  const choices = useRef(0) // counts them, because a file is opened while another can be chosen
  const fields = useRef<HTMLDivElement>(null)

  useEffect(() => () => void (chosen && URL.revokeObjectURL(chosen.url)), [chosen])

  const focus = (field: string) => fields.current?.querySelector<HTMLElement>(`[name=${field}]`)?.focus()

  function changed(...names: string[]) {
    setProblems((problems) => Object.fromEntries(Object.entries(problems).filter(([field]) => !names.includes(field))))
    setProblem(undefined)
    setState('typing')
  }

  function type(change: Partial<Typed>) {
    setTyped({ ...typed, ...change })
    changed(...Object.keys(change))
  }

  /** Leaves out a file that is still being opened. */
  function changePhoto(to: typeof chosen) {
    choices.current++
    setOpening(false)
    setChosen(to)
  }

  async function choosePhoto(file: File) {
    const choice = ++choices.current
    setOpening(true)
    changed('photo')
    const photo = await shrinkPhoto(file).catch(() => undefined)
    if (choice !== choices.current) return
    if (photo) changePhoto({ photo, url: URL.createObjectURL(photo) })
    else {
      setOpening(false)
      setProblems((problems) => ({ ...problems, photo: 'Bu dosya açılamadı. JPEG, PNG ya da WebP seç.' }))
    }
  }

  function cancel() {
    if (!product) return onClose()
    changePhoto(undefined)
    setTyped(typedOf(product))
    setProblems({})
    setProblem(undefined)
    setNewStock(undefined)
    setState('typing')
  }

  async function save() {
    const { problems, input } = check(typed)
    setProblems(problems)
    setProblem(undefined)
    const wrong = (['name', 'price', 'stock'] as const).find((field) => problems[field])
    if (wrong) return focus(wrong)

    setNewStock(undefined)
    setState('saving')
    try {
      const now = await onSave({ ...input, category_id: categories && (typed.category ? Number(typed.category) : null) }, chosen && chosen.photo)
      if (now.stockChanged) {
        if (typed.stock === typedOf(product).stock) setTyped({ ...typed, stock: String(now.product.stock) })
        setNewStock(now.product.stock)
        setState('typing')
        focus('stock')
      } else {
        setTyped(typedOf(now.product))
        if (now.photoFailed) {
          setState('typing')
          setProblem('Ürün kaydedildi ama fotoğraf kaydedilemedi, tekrar dene')
        } else {
          changePhoto(undefined)
          setState('saved')
        }
      }
    } catch (error) {
      setState('typing')
      if (isCategoryGone(error)) {
        setTyped({ ...typed, category: '' })
        setProblems({ category: adminErrorText(error) })
        focus('category')
      } else setProblem(adminErrorText(error))
    }
  }

  // The category of the product is in the list even when the others are not there.
  const own = product?.category
  const options = categories ?? []
  const all = own && !options.some(({ id }) => id === own.id) ? [own, ...options] : options
  const readOnly = state === 'saving'

  return (
    <EditPanel
      title={product ? 'Ürünü düzenle' : 'Yeni ürün'}
      subtitle={product && `${product.name} · ID ${product.id}`}
      state={state}
      problem={problem}
      waiting={opening}
      onSave={save}
      onCancel={cancel}
    >
      <PhotoField
        url={chosen === undefined ? (product?.photo_url ?? null) : (chosen?.url ?? null)}
        opening={opening}
        disabled={readOnly}
        problem={problems.photo}
        onChoose={choosePhoto}
        onRemove={() => {
          changePhoto(null)
          changed('photo')
        }}
      />
      <div ref={fields} className="contents">
        <Field id="product-name" label="Ad" problem={problems.name}>
          {(props) => (
            <input
              {...props}
              name="name"
              autoFocus
              required
              autoComplete="off"
              readOnly={readOnly}
              value={typed.name}
              onChange={(event) => type({ name: event.target.value })}
              className={cn(box, 'h-10')}
            />
          )}
        </Field>
        <Field id="product-category" label="Kategori" problem={problems.category}>
          {(props) => (
            <>
              <select
                {...props}
                name="category"
                disabled={!categories}
                value={typed.category}
                onChange={(event) => type({ category: event.target.value })}
                className={cn(box, 'h-10 disabled:opacity-60')}
              >
                <option value="">Kategorisiz</option>
                {all.map(({ id, name }) => (
                  <option key={id} value={id}>
                    {name}
                  </option>
                ))}
              </select>
              {categoriesFailed && <p className="text-xs text-muted-foreground">Kategoriler yüklenemedi, kategori değiştirilemez</p>}
            </>
          )}
        </Field>
        <Field id="product-price" label="Fiyat (TL)" problem={problems.price}>
          {(props) => (
            <input
              {...props}
              name="price"
              required
              autoComplete="off"
              inputMode="decimal"
              readOnly={readOnly}
              value={typed.price}
              onChange={(event) => type({ price: event.target.value })}
              className={cn(box, 'h-10')}
            />
          )}
        </Field>
        <Field id="product-stock" label="Stok" problem={problems.stock}>
          {(props) => (
            <>
              <input
                {...props}
                name="stock"
                required
                autoComplete="off"
                inputMode="numeric"
                readOnly={readOnly}
                value={typed.stock}
                onChange={(event) => type({ stock: event.target.value })}
                className={cn(box, 'h-10')}
              />
              {newStock !== undefined && (
                <p role="alert" className="text-xs text-amber-700">
                  Stok bu arada {newStock} oldu. Kontrol edip yeniden kaydet.
                </p>
              )}
            </>
          )}
        </Field>
      </div>
    </EditPanel>
  )
}
