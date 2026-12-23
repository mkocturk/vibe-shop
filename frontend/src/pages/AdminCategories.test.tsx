import { act, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test } from 'vitest'
import type { CategoryWithCount } from '@/lib/api'
import { admin, ayse, cart, fakeApi, fakeAuth, json, open, text } from '@/test/helpers'

const LIST = 'GET /api/categories'
const ADD = 'POST /api/categories'
const RENAME = 'PUT /api/categories/2'
const DELETE = 'DELETE /api/categories/4'
const PAGE = '/yonetim/kategoriler'
const CART = { 'GET /api/cart': json(cart()) }

const giyim: CategoryWithCount = { id: 1, name: 'Giyim', product_count: 3 }
const mutfak: CategoryWithCount = { id: 2, name: 'Mutfak', product_count: 1 }
const oyuncak: CategoryWithCount = { id: 4, name: 'Oyuncak', product_count: 0 }

type Answers = Parameters<typeof fakeApi>[0]

const empty204 = () => Promise.resolve(new Response(null, { status: 204 }))
const rows = async () => (await screen.findAllByRole('row')).slice(1).map((row) => within(row).getAllByRole('cell').slice(0, 2).map((cell) => cell.textContent))
const button = (name: string) => screen.getByRole('button', { name })
const nameBox = () => screen.getByRole('textbox', { name: 'Ad' })
const changes = (fetch: ReturnType<typeof fakeApi>) =>
  fetch.mock.calls
    .filter(([, init]) => init?.method && init.method !== 'GET')
    .map(([url, init]) => [init!.method, url, init!.body && JSON.parse(String(init!.body))])

/** The answers can still be changed afterwards. */
async function openPage(answers: Answers) {
  const fetch = fakeApi(Object.assign(answers, CART))
  open(PAGE, fakeAuth(admin))
  await screen.findByRole('table')
  return fetch
}

async function retype(value: string) {
  await userEvent.clear(nameBox())
  if (value) await userEvent.type(nameBox(), value)
}

test('lists every category, also the empty ones', async () => {
  await openPage({ [LIST]: json([giyim, mutfak, oyuncak]) })
  expect(await rows()).toEqual([
    ['Giyim', '3'],
    ['Mutfak', '1'],
    ['Oyuncak', '0'],
  ])
  expect(screen.getByText('Düzenlemek için bir kategori seç')).toBeVisible()
  const menu = within(screen.getByRole('navigation', { name: 'Yönetim menüsü' }))
  expect(menu.getAllByRole('link').map((link) => [link.textContent, link.getAttribute('href')])).toEqual([
    ['Siparişler', '/yonetim/siparisler'],
    ['Ürünler', '/yonetim/urunler'],
    ['Kategoriler', PAGE],
    ['Mağazaya dön', '/'],
  ])
  expect(menu.getByRole('link', { name: 'Kategoriler' })).toHaveAttribute('aria-current', 'page')
})

test('a category is added and stays open', async () => {
  const answers: Answers = { [LIST]: json([giyim]), [ADD]: json({ id: 4, name: 'Oyuncak' }, 201) }
  const fetch = await openPage(answers)
  await userEvent.click(button('Yeni kategori'))
  expect(screen.getByRole('region', { name: 'Yeni kategori' })).toBeVisible()
  expect(nameBox()).toHaveFocus()
  await userEvent.type(nameBox(), '  Oyuncak ')
  answers[LIST] = json([giyim, oyuncak])
  await userEvent.keyboard('{Enter}')
  expect(await screen.findByText('Kaydedildi')).toBeVisible()
  await waitFor(async () => expect(await rows()).toHaveLength(2))
  expect(screen.getByRole('region', { name: 'Kategoriyi düzenle' })).toBeVisible()
  expect(nameBox()).toHaveValue('Oyuncak')
  expect(changes(fetch)).toEqual([['POST', '/api/categories', { name: 'Oyuncak' }]])

  await userEvent.type(nameBox(), 'lar')
  expect(screen.queryByText('Kaydedildi')).not.toBeInTheDocument()
})

test('a category gets another name', async () => {
  const answers: Answers = { [LIST]: json([giyim, mutfak]), [RENAME]: json({ id: 2, name: 'Ev' }) }
  const fetch = await openPage(answers)
  await userEvent.click(button('Düzenle: Mutfak'))
  expect(nameBox()).toHaveValue('Mutfak')
  await retype('Ev')
  answers[LIST] = json([giyim, { ...mutfak, name: 'Ev' }])
  await userEvent.click(button('Kaydet'))
  await waitFor(async () => expect(await rows()).toEqual([['Giyim', '3'], ['Ev', '1']]))
  expect(await screen.findByText('Kaydedildi')).toBeVisible()
  expect(changes(fetch)).toEqual([['PUT', '/api/categories/2', { name: 'Ev' }]])
})

test.each([
  ['', 'Adı yaz'],
  ['   ', 'Adı yaz'],
  ['ş'.repeat(51), 'En fazla 50 karakter olabilir'],
])('the name "%s" is not sent', async (name, message) => {
  const fetch = await openPage({ [LIST]: json([mutfak]) })
  await userEvent.click(button('Düzenle: Mutfak'))
  await retype(name)
  await userEvent.click(button('Kaydet'))
  expect(nameBox()).toHaveAccessibleDescription(message)
  expect(nameBox()).toBeInvalid()
  expect(nameBox()).toHaveFocus()
  expect(changes(fetch)).toEqual([])
})

test('a name that is taken is said under the box, and what was typed stays', async () => {
  await openPage({ [LIST]: json([giyim, mutfak]), [RENAME]: text('a category with this name already exists', 409) })
  await userEvent.click(button('Düzenle: Mutfak'))
  await retype('GİYİM')
  await userEvent.click(button('Kaydet'))
  await waitFor(() => expect(nameBox()).toHaveAccessibleDescription('Bu adda bir kategori zaten var'))
  expect(nameBox()).toHaveValue('GİYİM')
  await userEvent.type(nameBox(), '2')
  expect(nameBox()).toBeValid()
})

test('what was typed stays when it cannot be saved', async () => {
  await openPage({ [LIST]: json([mutfak]), [RENAME]: text('internal server error', 500) })
  await userEvent.click(button('Düzenle: Mutfak'))
  await retype('Ev')
  await userEvent.click(button('Kaydet'))
  expect(await screen.findByRole('alert')).toHaveTextContent('Bir şeyler ters gitti, tekrar dene')
  expect(nameBox()).toHaveValue('Ev')
})

test('says when the category to save is gone, and loads the table again', async () => {
  const answers: Answers = { [LIST]: json([giyim, mutfak]), [RENAME]: text('category not found', 404) }
  await openPage(answers)
  await userEvent.click(button('Düzenle: Mutfak'))
  await retype('Ev')
  answers[LIST] = json([giyim])
  await userEvent.click(button('Kaydet'))
  expect(await screen.findByRole('alert')).toHaveTextContent('Bu kategori artık yok')
  await waitFor(async () => expect(await rows()).toHaveLength(1))
})

test('cancel takes back what was typed, and closes the form of a new category', async () => {
  const fetch = await openPage({ [LIST]: json([mutfak]) })
  await userEvent.click(button('Düzenle: Mutfak'))
  await retype('Ev')
  await userEvent.click(button('İptal'))
  expect(nameBox()).toHaveValue('Mutfak')

  await userEvent.click(button('Yeni kategori'))
  expect(nameBox()).toHaveValue('')
  await userEvent.type(nameBox(), 'Ev')
  await userEvent.click(button('İptal'))
  expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
  expect(changes(fetch)).toEqual([])
})

test('a double click adds one, and another category opened meanwhile stays open', async () => {
  let answer: (response: Response) => void = () => {}
  const fetch = await openPage({ [LIST]: json([mutfak]), [ADD]: () => new Promise((resolve) => (answer = resolve)) })
  await userEvent.click(button('Yeni kategori'))
  await userEvent.type(nameBox(), 'Oyuncak')
  await userEvent.dblClick(button('Kaydet'))
  await waitFor(() => expect(changes(fetch)).toHaveLength(1))
  await userEvent.click(button('Düzenle: Mutfak'))
  await act(async () => answer(Response.json({ id: 4, name: 'Oyuncak' }, { status: 201 })))
  expect(nameBox()).toHaveValue('Mutfak')
  expect(changes(fetch)).toHaveLength(1)
})

test('a category is deleted only after the question', async () => {
  const answers: Answers = { [LIST]: json([mutfak, oyuncak]), [DELETE]: empty204 }
  const fetch = await openPage(answers)
  await userEvent.click(button('Düzenle: Oyuncak'))
  await userEvent.click(button('Sil: Oyuncak'))
  const dialog = await screen.findByRole('dialog', { name: 'Oyuncak silinsin mi?' })
  expect(dialog).toHaveAccessibleDescription('Bu işlem geri alınamaz.')
  await waitFor(() => expect(within(dialog).getByRole('button', { name: 'Vazgeç' })).toHaveFocus())
  await userEvent.click(within(dialog).getByRole('button', { name: 'Vazgeç' }))
  await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
  await userEvent.click(button('Sil: Oyuncak'))
  await screen.findByRole('dialog')
  await userEvent.keyboard('{Escape}')
  await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
  expect(changes(fetch)).toEqual([])

  await userEvent.click(button('Sil: Oyuncak'))
  answers[LIST] = json([mutfak])
  await userEvent.dblClick(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Sil' }))
  await waitFor(async () => expect(await rows()).toEqual([['Mutfak', '1']]))
  expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  expect(changes(fetch)).toEqual([['DELETE', '/api/categories/4', undefined]])
  expect(screen.queryByRole('textbox')).not.toBeInTheDocument() // its form is closed
})

test('a category with products cannot be deleted, and the dialog says why', async () => {
  const fetch = await openPage({ [LIST]: json([giyim]) })
  await userEvent.click(button('Sil: Giyim'))
  const dialog = await screen.findByRole('dialog', { name: 'Giyim silinemez' })
  expect(dialog).toHaveAccessibleDescription('İçinde 3 ürün var. Önce ürünlerin kategorisini değiştir.')
  expect(within(dialog).queryByRole('button', { name: 'Sil' })).not.toBeInTheDocument()
  await userEvent.click(within(dialog).getByRole('button', { name: 'Kapat' }))
  await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
  expect(changes(fetch)).toEqual([])
})

test('also when a product was added to it meanwhile', async () => {
  const answers: Answers = { [LIST]: json([oyuncak]), [DELETE]: text('category still has products', 409) }
  await openPage(answers)
  await userEvent.click(button('Sil: Oyuncak'))
  answers[LIST] = json([{ ...oyuncak, product_count: 1 }])
  await userEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Sil' }))
  const dialog = await screen.findByRole('dialog', { name: 'Oyuncak silinemez' })
  await waitFor(() => expect(dialog).toHaveAccessibleDescription('İçinde 1 ürün var. Önce ürünlerin kategorisini değiştir.'))
})

test('says when the category to delete is already gone', async () => {
  const answers: Answers = { [LIST]: json([mutfak, oyuncak]), [DELETE]: text('category not found', 404) }
  await openPage(answers)
  await userEvent.click(button('Sil: Oyuncak'))
  answers[LIST] = json([mutfak])
  await userEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Sil' }))
  expect(await screen.findByText('Bu kategori artık yok')).toBeVisible()
  await waitFor(async () => expect(await rows()).toHaveLength(1))
  expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
})

test('the question stays open when it cannot be deleted', async () => {
  await openPage({ [LIST]: json([oyuncak]), [DELETE]: text('internal server error', 500) })
  await userEvent.click(button('Sil: Oyuncak'))
  const dialog = await screen.findByRole('dialog')
  await userEvent.click(within(dialog).getByRole('button', { name: 'Sil' }))
  expect(await within(dialog).findByRole('alert')).toHaveTextContent('Bir şeyler ters gitti, tekrar dene')
})

test('loading, failed and empty', async () => {
  const answers: Answers = { ...CART, [LIST]: text('internal server error', 500) }
  fakeApi(answers)
  open(PAGE, fakeAuth(admin))
  expect(screen.getByRole('status', { name: 'Yükleniyor' })).toBeInTheDocument()
  expect(await screen.findByRole('alert')).toHaveTextContent('Bir şeyler ters gitti, tekrar dene')
  answers[LIST] = json([])
  await userEvent.click(button('Tekrar dene'))
  expect(await screen.findByText('Henüz kategori yok')).toBeVisible()
})

test('a customer does not find the page', async () => {
  const fetch = fakeApi(CART)
  open(PAGE, fakeAuth(ayse))
  expect(await screen.findByRole('heading', { name: 'Sayfa bulunamadı' })).toBeVisible()
  expect(fetch.mock.calls.map(([url]) => url)).not.toContain('/api/categories')
})
