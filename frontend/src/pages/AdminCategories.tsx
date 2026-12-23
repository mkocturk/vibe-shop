import { Plus } from 'lucide-react'
import { useRef, useState, type SubmitEvent } from 'react'
import { AdminRow, AdminTable, RowActions } from '@/components/AdminTable'
import { DeleteDialog } from '@/components/DeleteDialog'
import { box, Field } from '@/components/Field'
import { Empty, LoadFailed, Loading } from '@/components/Messages'
import { Button } from '@/components/ui/button'
import {
  ApiError,
  createCategory,
  deleteCategory,
  errorText,
  isNotFound,
  listCategories,
  renameCategory,
  type Category,
  type CategoryWithCount,
} from '@/lib/api'
import { useAuth } from '@/lib/useAuth'
import { useLoad } from '@/lib/useLoad'
import { cn } from '@/lib/utils'

const MAX_NAME = 50 // the API's limit
const grid = 'grid gap-6 xl:grid-cols-[1fr_20rem]'

export function AdminCategories() {
  const { auth } = useAuth()
  const categories = useLoad(listCategories)
  const list = categories.state === 'ready' ? categories.data : categories.state === 'loading' ? categories.previous : undefined

  // The form that is open. A new category has none yet; the key stays the same when it gets one, so that the form stays too.
  const [opened, setOpened] = useState<{ key: number; category?: Category }>()
  const [asking, setAsking] = useState<CategoryWithCount>()
  const [notice, setNotice] = useState<string>()
  const heading = useRef<HTMLHeadingElement>(null)

  function openForm(category?: Category) {
    setNotice(undefined)
    setOpened((opened) => ({ key: (opened?.key ?? 0) + 1, category }))
  }

  async function save(key: number, category: Category | undefined, name: string) {
    try {
      const saved = category ? await renameCategory(auth, category.id, name) : await createCategory(auth, name)
      setOpened((opened) => (opened?.key === key ? { key, category: saved } : opened))
      categories.retry()
      return saved
    } catch (error) {
      if (isNotFound(error)) categories.retry()
      throw error
    }
  }

  async function remove({ id }: Category) {
    setNotice(undefined)
    try {
      await deleteCategory(auth, id)
    } catch (error) {
      if (error instanceof ApiError && error.status === 409) return categories.retry() // the new count is the reason
      if (!isNotFound(error)) throw error
      setNotice('Bu kategori artık yok')
    }
    setAsking(undefined)
    setOpened((opened) => (opened?.category?.id === id ? undefined : opened))
    categories.retry()
    heading.current?.focus() // the button that was pressed is gone
  }

  const asked = asking && (list?.find(({ id }) => id === asking.id) ?? asking)

  return (
    <>
      <div className="mb-6 flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 ref={heading} tabIndex={-1} className="text-3xl font-bold tracking-tight outline-none">
            Kategoriler
          </h1>
          <p className="mt-2 text-muted-foreground">Ürünlerin mağazada gruplandığı başlıklar</p>
        </div>
        <Button size="lg" onClick={() => openForm()}>
          <Plus aria-hidden />
          Yeni kategori
        </Button>
      </div>
      {notice && (
        <p role="alert" className="mb-4 text-sm text-destructive">
          {notice}
        </p>
      )}
      {categories.state === 'loading' && !list ? (
        <Loading className={grid} boxes={['h-72', 'h-48']} />
      ) : (
        <div className={cn(grid, 'items-start')}>
          <div className="min-w-0">
            {!list ? (
              <LoadFailed onRetry={categories.retry} />
            ) : list.length === 0 ? (
              <Empty>Henüz kategori yok</Empty>
            ) : (
              <AdminTable headings={['Ad', 'Ürün', 'İşlem']} busy={categories.state === 'loading'}>
                {list.map((category) => (
                  <AdminRow key={category.id} current={category.id === opened?.category?.id}>
                    <td className="w-full whitespace-normal">
                      <span className="wrap-anywhere">{category.name}</span>
                    </td>
                    <td>{category.product_count}</td>
                    <td>
                      <RowActions name={category.name} onEdit={() => openForm(category)} onDelete={() => setAsking(category)} />
                    </td>
                  </AdminRow>
                ))}
              </AdminTable>
            )}
          </div>
          {opened ? (
            <CategoryForm
              key={opened.key}
              category={opened.category}
              onSave={(name) => save(opened.key, opened.category, name)}
              onClose={() => setOpened(undefined)}
            />
          ) : (
            <Empty>Düzenlemek için bir kategori seç</Empty>
          )}
        </div>
      )}
      {asked && (
        <DeleteDialog
          name={asked.name}
          description="Bu işlem geri alınamaz."
          refusal={asked.product_count > 0 ? `İçinde ${asked.product_count} ürün var. Önce ürünlerin kategorisini değiştir.` : undefined}
          onDelete={() => remove(asked)}
          onClose={() => setAsking(undefined)}
        />
      )}
    </>
  )
}

/** Without a category, it asks for a new one. onSave fails with the error of the API. */
function CategoryForm({
  category,
  onSave,
  onClose,
}: {
  category: Category | undefined
  onSave: (name: string) => Promise<Category>
  onClose: () => void
}) {
  const [text, setText] = useState(category?.name ?? '')
  const [state, setState] = useState<'typing' | 'saving' | 'saved'>('typing')
  const [nameProblem, setNameProblem] = useState<string>()
  const [problem, setProblem] = useState<string>()
  const input = useRef<HTMLInputElement>(null)

  function type(next: string) {
    setText(next)
    setState('typing')
    setNameProblem(undefined)
    setProblem(undefined)
  }

  function refuse(message: string) {
    setNameProblem(message)
    input.current?.focus()
  }

  async function submit(event: SubmitEvent) {
    event.preventDefault()
    if (state === 'saving') return
    const name = text.replaceAll('\0', '').trim()
    if (!name) return refuse('Adı yaz')
    if ([...name].length > MAX_NAME) return refuse(`En fazla ${MAX_NAME} karakter olabilir`)
    setProblem(undefined)
    setState('saving')
    try {
      setText((await onSave(name)).name)
      setState('saved')
    } catch (error) {
      setState('typing')
      if (error instanceof ApiError && error.status === 409) refuse(errorText(error))
      else setProblem(errorText(error))
    }
  }

  return (
    <section aria-labelledby="form" className="min-w-0 rounded-lg border bg-card p-6 shadow-xs">
      <h2 id="form" className="mb-5 text-lg font-semibold tracking-tight">
        {category ? 'Kategoriyi düzenle' : 'Yeni kategori'}
      </h2>
      <form noValidate onSubmit={submit}>
        <Field id="category-name" label="Ad" problem={nameProblem}>
          {(props) => (
            <input
              {...props}
              ref={input}
              autoFocus
              required
              autoComplete="off"
              readOnly={state === 'saving'}
              value={text}
              onChange={(event) => type(event.target.value)}
              className={cn(box, 'h-10')}
            />
          )}
        </Field>
        {problem && (
          <p role="alert" className="mt-4 text-sm text-destructive">
            {problem}
          </p>
        )}
        <p role="status" className="mt-4 min-h-5 text-sm text-green-800">
          {state === 'saved' && 'Kaydedildi'}
        </p>
        <div className="mt-2 flex justify-end gap-2">
          <Button
            variant="outline"
            size="lg"
            disabled={state === 'saving'}
            onClick={() => (category ? type(category.name) : onClose())}
          >
            İptal
          </Button>
          <Button type="submit" size="lg" disabled={state === 'saving'}>
            Kaydet
          </Button>
        </div>
      </form>
    </section>
  )
}
