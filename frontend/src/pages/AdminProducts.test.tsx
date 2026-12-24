import { act, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test } from 'vitest'
import type { AdminProduct } from '@/lib/api'
import { admin, ayse, cart, defter, fakeApi, fakeAuth, json, kalem, open, photosIn, text, tisort } from '@/test/helpers'

const LIST = 'GET /api/products'
const PAGE = '/yonetim/urunler'
const CART = { 'GET /api/cart': json(cart()) }

type Answers = Parameters<typeof fakeApi>[0]

const pen: AdminProduct = { ...kalem, stock: 40 }
const notebook: AdminProduct = { ...defter, stock: 0, category: { id: 3, name: 'Kırtasiye' } }
const shirt: AdminProduct = { ...tisort, stock: 100, category: { id: 1, name: 'Giyim' } }

const counts = (all: number, sold: number) => ({ all, in: all - sold, out: sold })
const list = (items: AdminProduct[], { page = 1, count = 1, stock = counts(items.length, 0) } = {}) =>
  json({ items, total: items.length, page, page_count: count, stock_counts: stock })
const rows = async () =>
  (await screen.findAllByRole('row')).slice(1).map((row) => within(row).getAllByRole('cell').slice(0, 6).map((cell) => cell.textContent))
const names = async () => (await rows()).map(([, name]) => name)
const box = (name: string) => within(screen.getByRole('navigation', { name: 'Stok durumu' })).getByRole('link', { name: new RegExp(`^${name}`) })
const asked = (fetch: ReturnType<typeof fakeApi>) => fetch.mock.calls.map(([url]) => url).filter((url) => url.startsWith('/api/products'))

/** The answers can still be changed afterwards. */
function openPage(answers: Answers, query = '') {
  const fetch = fakeApi(Object.assign(answers, CART))
  open(PAGE + query, fakeAuth(admin))
  return fetch
}

test('lists the products with their stock, and counts them', async () => {
  const fetch = openPage({ [LIST]: list([pen, notebook, shirt], { stock: counts(14, 1) }) })
  expect(await rows()).toEqual([
    ['12', 'Kalem', 'Kategorisiz', '15,00 TL', '40', 'Stokta'],
    ['3', 'Defter', 'Kırtasiye', '45,00 TL', '0', 'Tükendi'],
    ['1', 'Tişört', 'Giyim', '199,99 TL', '100', 'Stokta'],
  ])
  expect(photosIn(screen.getByRole('table'))).toEqual([notebook.photo_url, shirt.photo_url])
  expect(box('Toplam ürün')).toHaveTextContent('14')
  expect(box('Toplam ürün')).toHaveAttribute('aria-current', 'true')
  expect(box('Stokta')).toHaveTextContent('13')
  expect(box('Tükenen')).toHaveTextContent('1')
  const init = fetch.mock.calls.find(([url]) => url === '/api/products')![1]!
  expect(new Headers(init.headers).get('Authorization')).toBe('Bearer test-token')
})

test('the boxes filter the table, from the first page', async () => {
  const fetch = openPage(
    {
      [LIST + '?page=2']: list([shirt], { page: 2, count: 2, stock: counts(13, 1) }),
      [LIST + '?stock=out']: list([notebook], { stock: counts(13, 1) }),
      [LIST + '?stock=in']: list([pen], { stock: counts(13, 1) }),
    },
    '?sayfa=2',
  )
  expect(await names()).toEqual(['Tişört'])
  expect(box('Tükenen')).toHaveAttribute('href', PAGE + '?stok=tukenen')
  await userEvent.click(box('Tükenen'))
  await waitFor(async () => expect(await names()).toEqual(['Defter']))
  expect(box('Tükenen')).toHaveAttribute('aria-current', 'true')
  expect(box('Toplam ürün')).not.toHaveAttribute('aria-current')
  await userEvent.click(box('Stokta'))
  await waitFor(async () => expect(await names()).toEqual(['Kalem']))
  expect(asked(fetch)).toEqual(['/api/products?page=2', '/api/products?stock=out', '/api/products?stock=in'])
})

test('a search keeps the box and starts from the first page', async () => {
  const fetch = openPage(
    {
      [LIST + '?stock=in&page=2']: list([shirt], { page: 2, count: 2, stock: counts(14, 1) }),
      [LIST + '?q=kalem&stock=in']: list([pen], { stock: counts(1, 0) }),
    },
    '?stok=stokta&sayfa=2',
  )
  await screen.findByText('Tişört')
  await userEvent.type(screen.getByRole('searchbox', { name: 'Ürün ara' }), 'kalem')
  await waitFor(async () => expect(await names()).toEqual(['Kalem']))
  expect(box('Toplam ürün')).toHaveTextContent('1')
  expect(box('Tükenen')).toHaveAttribute('href', PAGE + '?stok=tukenen&ara=kalem')
  expect(screen.getByRole('searchbox')).toHaveFocus()
  expect(asked(fetch)).toEqual(['/api/products?stock=in&page=2', '/api/products?q=kalem&stock=in'])
})

test('the pages keep the search and the box', async () => {
  openPage(
    {
      [LIST + '?q=a&stock=out']: list([notebook], { count: 2 }),
      [LIST + '?q=a&stock=out&page=2']: list([{ ...notebook, name: 'Ajanda' }], { page: 2, count: 2 }),
    },
    '?ara=a&stok=tukenen',
  )
  await screen.findByText('Defter')
  await userEvent.click(screen.getByRole('link', { name: 'Sonraki' }))
  expect(await screen.findByText('Ajanda')).toBeVisible()
  expect(screen.getByRole('heading', { name: 'Ürünler' })).toHaveFocus()
})

test.each([
  ['?stok=abc&sayfa=x', ''],
  ['?stok=out&sayfa=0', ''],
  ['?stok=tukenen&ara=%20kupa%20&sayfa=3', '?q=kupa&stock=out&page=3'],
])('the address %s asks for "%s"', async (address, query) => {
  const fetch = openPage({ [LIST + query]: list([pen], { count: 3 }) }, address)
  expect(await names()).toEqual(['Kalem'])
  expect(asked(fetch)).toEqual(['/api/products' + query])
})

test('a page after the last one shows the last', async () => {
  const fetch = openPage({ [LIST + '?page=99']: list([], { page: 99, count: 2 }), [LIST + '?page=2']: list([shirt], { page: 2, count: 2 }) }, '?sayfa=99')
  expect(await screen.findByText('Tişört')).toBeVisible()
  expect(asked(fetch)).toEqual(['/api/products?page=99', '/api/products?page=2'])
})

test('the old table stays until the new one is there', async () => {
  let answer: (response: Response) => void = () => {}
  openPage({ [LIST]: list([pen]), [LIST + '?stock=out']: () => new Promise((resolve) => (answer = resolve)) })
  await screen.findByText('Kalem')
  await userEvent.click(box('Tükenen'))
  expect(screen.getByText('Kalem')).toBeVisible()
  expect(screen.getByRole('table')).toHaveAttribute('aria-busy', 'true')
  await act(async () => answer(await list([notebook])()))
  expect(await names()).toEqual(['Defter'])
})

test.each([
  ['', 'Henüz ürün yok'],
  ['?stok=tukenen', 'Tükenen ürün yok'],
  ['?stok=stokta', 'Stokta ürün yok'],
])('without products, %s says "%s"', async (address, message) => {
  const query = { '': '', '?stok=tukenen': '?stock=out', '?stok=stokta': '?stock=in' }[address]
  openPage({ [LIST + query]: list([], { count: 0 }) }, address)
  expect(await screen.findByText(message)).toBeVisible()
})

test('a search that finds nothing can be cleared, and keeps the box', async () => {
  openPage({ [LIST + '?q=xyz&stock=out']: list([], { count: 0 }), [LIST + '?stock=out']: list([notebook]) }, '?ara=xyz&stok=tukenen')
  expect(await screen.findByText('"xyz" için ürün bulunamadı')).toBeVisible()
  await userEvent.click(screen.getByRole('link', { name: 'Aramayı temizle' }))
  expect(await screen.findByText('Defter')).toBeVisible()
  expect(screen.getByRole('searchbox')).toHaveValue('')
})

test('says that it is loading, and offers to try again after a failure', async () => {
  const answers: Answers = { [LIST]: text('internal server error', 500) }
  openPage(answers)
  expect(screen.getByRole('status', { name: 'Yükleniyor' })).toBeInTheDocument()
  expect(await screen.findByRole('alert')).toHaveTextContent('Bir şeyler ters gitti, tekrar dene')
  answers[LIST] = list([pen])
  await userEvent.click(screen.getByRole('button', { name: 'Tekrar dene' }))
  expect(await names()).toEqual(['Kalem'])
})

test('typing goes on in the search box while a failed list loads again', async () => {
  openPage({ [LIST]: text('internal server error', 500), [LIST + '?q=kal']: list([pen]) })
  await screen.findByRole('alert')
  await userEvent.type(screen.getByRole('searchbox'), 'kal')
  expect(await names()).toEqual(['Kalem'])
  expect(screen.getByRole('searchbox')).toHaveFocus()
})

test('a customer does not find the page', async () => {
  const fetch = fakeApi(CART)
  open(PAGE, fakeAuth(ayse))
  expect(await screen.findByRole('heading', { name: 'Sayfa bulunamadı' })).toBeVisible()
  expect(asked(fetch)).toEqual([])
})

const kitchen = { id: 2, name: 'Mutfak' }
const mug: AdminProduct = { id: 2, name: 'Kupa', price: 8990, price_text: '89,90 TL', in_stock: true, stock: 40, category: kitchen, photo_url: null }
const CATEGORIES = 'GET /api/categories'
const categories = json([{ id: 1, name: 'Giyim', product_count: 1 }, { ...kitchen, product_count: 1 }])
const SAVE = 'PUT /api/products/2'
const ADD = 'POST /api/products'

const button = (name: string) => screen.getByRole('button', { name })
const field = (name: string) => screen.getByLabelText(name)
const values = () => ['Ad', 'Kategori', 'Fiyat (TL)', 'Stok'].map((name) => (field(name) as HTMLInputElement).value)
const sent = (fetch: ReturnType<typeof fakeApi>) =>
  fetch.mock.calls
    .filter(([, init]) => init?.method && init.method !== 'GET')
    .map(([url, init]) => [init!.method, url, init!.body && JSON.parse(String(init!.body))])

async function retype(name: string, value: string) {
  await userEvent.clear(field(name))
  if (value) await userEvent.type(field(name), value)
}

async function openForm(answers: Answers, name = 'Düzenle: Kupa') {
  const fetch = openPage(Object.assign(answers, { [LIST]: answers[LIST] ?? list([mug]), [CATEGORIES]: answers[CATEGORIES] ?? categories }))
  await screen.findByRole('table')
  expect(screen.getByText('Düzenlemek için bir ürün seç')).toBeVisible()
  await userEvent.click(button(name))
  if (answers[CATEGORIES] === categories) await waitFor(() => expect(field('Kategori')).toBeEnabled())
  return fetch
}

test('a product is changed, and the table, the counts and the form show it', async () => {
  const saved: AdminProduct = { ...mug, name: 'Büyük kupa', price: 199990, price_text: '1.999,90 TL', stock: 0, in_stock: false, category: null }
  const answers: Answers = { [SAVE]: json(saved) }
  const fetch = await openForm(answers)
  const form = within(screen.getByRole('region', { name: 'Ürünü düzenle' }))
  expect(form.getByText('Kupa · ID 2')).toBeVisible()
  expect(values()).toEqual(['Kupa', '2', '89,90', '40'])
  await retype('Ad', ' Büyük kupa ')
  await userEvent.selectOptions(field('Kategori'), 'Kategorisiz')
  await retype('Fiyat (TL)', '1999,9')
  await retype('Stok', '0')
  answers[LIST] = list([saved], { stock: counts(1, 1) })
  await userEvent.click(button('Kaydet'))
  expect(await screen.findByText('Kaydedildi')).toBeVisible()
  await waitFor(async () => expect(await rows()).toEqual([['2', 'Büyük kupa', 'Kategorisiz', '1.999,90 TL', '0', 'Tükendi']]))
  expect(box('Tükenen')).toHaveTextContent('1')
  expect(values()).toEqual(['Büyük kupa', '', '1.999,90', '0'])
  expect(sent(fetch)).toEqual([
    ['PUT', '/api/products/2', { name: 'Büyük kupa', price: 199990, stock: 0, category_id: null, expected_stock: 40 }],
  ])

  // The next change is checked against the stock that was just saved.
  await retype('Stok', '5')
  expect(screen.queryByText('Kaydedildi')).not.toBeInTheDocument()
  await userEvent.click(button('Kaydet'))
  await waitFor(() => expect(sent(fetch)).toHaveLength(2))
  expect(sent(fetch)[1][2]).toMatchObject({ stock: 5, expected_stock: 0 })
})

test('a product is added once, also with a double click, and stays open', async () => {
  let answer: (response: Response) => void = () => {}
  const answers: Answers = { [ADD]: () => new Promise((resolve) => (answer = resolve)) }
  const fetch = await openForm(answers, 'Yeni ürün')
  expect(screen.getByRole('region', { name: 'Yeni ürün' })).toBeVisible()
  expect(values()).toEqual(['', '', '', ''])
  expect(field('Ad')).toHaveFocus()
  await userEvent.type(field('Ad'), 'Kalem')
  await userEvent.selectOptions(field('Kategori'), 'Giyim')
  await userEvent.type(field('Fiyat (TL)'), '15')
  await userEvent.type(field('Stok'), '40')
  answers[LIST] = list([pen, mug])
  await userEvent.dblClick(button('Kaydet'))
  await waitFor(() => expect(sent(fetch)).toHaveLength(1))
  await act(async () => answer(Response.json({ ...pen, category: { id: 1, name: 'Giyim' } }, { status: 201 })))
  expect(await screen.findByText('Kaydedildi')).toBeVisible()
  await waitFor(async () => expect(await names()).toEqual(['Kalem', 'Kupa']))
  expect(screen.getByRole('region', { name: 'Ürünü düzenle' })).toBeVisible()
  expect(screen.getByText('Kalem · ID 12')).toBeVisible()
  expect(sent(fetch)).toEqual([['POST', '/api/products', { name: 'Kalem', price: 1500, stock: 40, category_id: 1 }]])
})

test('every wrong field is said, the first one gets the focus, and nothing is sent', async () => {
  const fetch = await openForm({}, 'Yeni ürün')
  await userEvent.click(button('Kaydet'))
  expect(field('Ad')).toHaveAccessibleDescription('Adı yaz')
  expect(field('Fiyat (TL)')).toHaveAccessibleDescription('Fiyatı yaz')
  expect(field('Stok')).toHaveAccessibleDescription('Stoku yaz')
  expect(field('Ad')).toHaveFocus()
  await userEvent.type(field('Ad'), 'Kalem')
  expect(field('Ad')).toBeValid()
  expect(field('Stok')).toBeInvalid()
  await userEvent.type(field('Fiyat (TL)'), '19.99')
  await userEvent.click(button('Kaydet'))
  expect(field('Fiyat (TL)')).toHaveAccessibleDescription('Kuruşu virgülle yaz: 19,99')
  expect(field('Fiyat (TL)')).toHaveFocus()
  expect(sent(fetch)).toEqual([])
})

test.each([
  ['Ad', 'ş'.repeat(101), 'En fazla 100 karakter olabilir'],
  ['Stok', '1000001', 'Stok 0 ile 1.000.000 arasında tam sayı olmalı, örneğin 40'],
  ['Stok', '-1', 'Stok 0 ile 1.000.000 arasında tam sayı olmalı, örneğin 40'],
  ['Stok', '1,5', 'Stok 0 ile 1.000.000 arasında tam sayı olmalı, örneğin 40'],
])('the limits of the API: %s', async (name, value, message) => {
  const fetch = await openForm({})
  await userEvent.clear(field(name))
  await userEvent.click(field(name))
  await userEvent.paste(value)
  await userEvent.click(button('Kaydet'))
  expect(field(name)).toHaveAccessibleDescription(message)
  expect(sent(fetch)).toEqual([])
})

const ONE = 'GET /api/products/2'
const changed = text('stock has changed', 409)
const WARNING = 'Stok bu arada 35 oldu. Kontrol edip yeniden kaydet.'

test('when the stock has changed meanwhile, what was typed stays and the new stock comes', async () => {
  const answers: Answers = { [SAVE]: changed, [ONE]: json({ ...mug, stock: 35 }) }
  const fetch = await openForm(answers)
  await retype('Fiyat (TL)', '94,90')
  answers[LIST] = list([{ ...mug, stock: 35 }])
  await userEvent.click(button('Kaydet'))
  expect(await screen.findByText(WARNING)).toBeVisible()
  expect(values()).toEqual(['Kupa', '2', '94,90', '35'])
  await waitFor(async () => expect((await rows())[0][4]).toBe('35'))
  expect(screen.queryByText('Kaydedildi')).not.toBeInTheDocument()

  answers[SAVE] = json({ ...mug, price: 9490, price_text: '94,90 TL', stock: 35 })
  await userEvent.click(button('Kaydet'))
  expect(await screen.findByText('Kaydedildi')).toBeVisible()
  expect(screen.queryByText(WARNING)).not.toBeInTheDocument()
  expect(sent(fetch).map(([, , body]) => [body.price, body.stock, body.expected_stock])).toEqual([
    [9490, 40, 40],
    [9490, 35, 35],
  ])
})

test('a stock that was typed stays when the stock has changed meanwhile', async () => {
  const answers: Answers = { [SAVE]: changed, [ONE]: json({ ...mug, stock: 35 }) }
  const fetch = await openForm(answers)
  await retype('Stok', '60')
  await userEvent.click(button('Kaydet'))
  expect(await screen.findByText(WARNING)).toBeVisible()
  expect(field('Stok')).toHaveValue('60')
  answers[SAVE] = json({ ...mug, stock: 60 })
  await userEvent.click(button('Kaydet'))
  await screen.findByText('Kaydedildi')
  expect(sent(fetch)[1][2]).toMatchObject({ stock: 60, expected_stock: 35 })
})

test('when the new stock cannot be read, saving can be tried again', async () => {
  await openForm({ [SAVE]: changed, [ONE]: text('internal server error', 500) })
  await userEvent.click(button('Kaydet'))
  expect(await screen.findByRole('alert')).toHaveTextContent('Bir şeyler ters gitti, tekrar dene')
  expect(button('Kaydet')).toBeEnabled()
})

test('what was typed stays when it cannot be saved, and cancel takes it back', async () => {
  await openForm({ [SAVE]: text('internal server error', 500) })
  await retype('Ad', 'Bardak')
  await userEvent.click(button('Kaydet'))
  expect(await screen.findByRole('alert')).toHaveTextContent('Bir şeyler ters gitti, tekrar dene')
  expect(field('Ad')).toHaveValue('Bardak')
  await userEvent.click(button('İptal'))
  expect(values()).toEqual(['Kupa', '2', '89,90', '40'])
  expect(screen.queryByRole('alert')).not.toBeInTheDocument()

  await userEvent.click(button('Yeni ürün'))
  await userEvent.type(field('Ad'), 'Bardak')
  await userEvent.click(button('İptal'))
  expect(screen.getByText('Düzenlemek için bir ürün seç')).toBeVisible()
})

test('says when the product to save is gone, and loads the table again', async () => {
  const answers: Answers = { [SAVE]: text('product not found', 404) }
  await openForm(answers)
  answers[LIST] = list([pen])
  await userEvent.click(button('Kaydet'))
  expect(await screen.findByRole('alert')).toHaveTextContent('Bu ürün artık yok')
  await waitFor(async () => expect(await names()).toEqual(['Kalem']))
})

test('a category that is gone is said at the field', async () => {
  const answers: Answers = { [SAVE]: text('category not found', 404) }
  await openForm(answers)
  await userEvent.selectOptions(field('Kategori'), 'Giyim')
  answers[CATEGORIES] = json([{ ...kitchen, product_count: 1 }])
  await userEvent.click(button('Kaydet'))
  await waitFor(() => expect(field('Kategori')).toHaveAccessibleDescription('Bu kategori artık yok'))
  await waitFor(() => expect(within(field('Kategori')).queryByRole('option', { name: 'Giyim' })).not.toBeInTheDocument())
  expect(field('Kategori')).toHaveDisplayValue('Kategorisiz')
})

test('without the categories, the other fields can be saved and the category stays', async () => {
  const fetch = await openForm({ [CATEGORIES]: text('internal server error', 500), [SAVE]: json({ ...mug, stock: 41 }) })
  await waitFor(() => expect(screen.getByText('Kategoriler yüklenemedi, kategori değiştirilemez')).toBeVisible())
  expect(field('Kategori')).toBeDisabled()
  expect(field('Kategori')).toHaveDisplayValue('Mutfak')
  await retype('Stok', '41')
  await userEvent.click(button('Kaydet'))
  expect(await screen.findByText('Kaydedildi')).toBeVisible()
  expect(sent(fetch)[0][2]).toEqual({ name: 'Kupa', price: 8990, stock: 41, expected_stock: 40 })
})

const REMOVE = 'DELETE /api/products/2'
const gone = () => Promise.resolve(new Response(null, { status: 204 }))
const dialog = () => screen.findByRole('dialog', { name: 'Kupa silinsin mi?' })
const pressDelete = async () => userEvent.click(within(await dialog()).getByRole('button', { name: 'Sil' }))
const noDialog = () => waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())

test('a product is deleted only after the question, and its form closes', async () => {
  const answers: Answers = { [LIST]: list([pen, mug]), [REMOVE]: gone }
  const fetch = await openForm(answers)
  await userEvent.click(button('Sil: Kupa'))
  expect(await dialog()).toHaveAccessibleDescription(
    'Ürün sepetlerden de çıkar. Bu işlem geri alınamaz. Eski siparişler değişmez.',
  )
  await waitFor(() => expect(button('Vazgeç')).toHaveFocus())
  await userEvent.click(button('Vazgeç'))
  await noDialog()
  await userEvent.click(button('Sil: Kupa'))
  await dialog()
  await userEvent.keyboard('{Escape}')
  await noDialog()
  expect(sent(fetch)).toEqual([])

  await userEvent.click(button('Sil: Kupa'))
  await dialog()
  answers[LIST] = list([pen])
  await pressDelete()
  await noDialog()
  await waitFor(async () => expect(await names()).toEqual(['Kalem']))
  expect(box('Toplam ürün')).toHaveTextContent('1')
  expect(screen.getByText('Düzenlemek için bir ürün seç')).toBeVisible()
  expect(sent(fetch)).toEqual([['DELETE', '/api/products/2', undefined]])
})

test('the form of another product stays open with what was typed', async () => {
  const answers: Answers = { [LIST]: list([pen, mug]), [REMOVE]: gone }
  await openForm(answers, 'Düzenle: Kalem')
  await retype('Ad', 'Tükenmez')
  await userEvent.click(button('Sil: Kupa'))
  answers[LIST] = list([pen])
  await pressDelete()
  await waitFor(async () => expect(await names()).toEqual(['Kalem']))
  expect(field('Ad')).toHaveValue('Tükenmez')
})

test('says when the product to delete is already gone', async () => {
  const answers: Answers = { [LIST]: list([pen, mug]), [REMOVE]: text('product not found', 404) }
  await openForm(answers)
  await userEvent.click(button('Sil: Kupa'))
  answers[LIST] = list([pen])
  await pressDelete()
  expect(await screen.findByText('Bu ürün artık yok')).toBeVisible()
  await waitFor(async () => expect(await names()).toEqual(['Kalem']))
  await noDialog()
})

test('the question stays when the product cannot be deleted, and a second try works', async () => {
  const answers: Answers = { [LIST]: list([pen, mug]), [REMOVE]: text('internal server error', 500) }
  await openForm(answers)
  await userEvent.click(button('Sil: Kupa'))
  await pressDelete()
  expect(await within(await dialog()).findByRole('alert')).toHaveTextContent('Bir şeyler ters gitti, tekrar dene')
  answers[REMOVE] = gone
  await pressDelete()
  await noDialog()
})

test('after the last product of the last page, the page before it opens', async () => {
  const answers: Answers = {
    [LIST + '?page=2']: list([mug], { page: 2, count: 2, stock: counts(13, 0) }),
    [LIST]: list([pen], { stock: counts(12, 0) }),
    [CATEGORIES]: categories,
    [REMOVE]: gone,
  }
  openPage(answers, '?sayfa=2')
  await screen.findByText('Kupa')
  await userEvent.click(button('Sil: Kupa'))
  answers[LIST + '?page=2'] = list([], { page: 2, count: 1, stock: counts(12, 0) })
  await pressDelete()
  await waitFor(async () => expect(await names()).toEqual(['Kalem']))
})
