import { act, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test } from 'vitest'
import type { AdminProduct } from '@/lib/api'
import { admin, ayse, cart, defter, fakeApi, fakeAuth, json, kalem, open, text, tisort } from '@/test/helpers'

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
const box = (name: string) => within(screen.getByRole('navigation', { name: 'Stok' })).getByRole('link', { name: new RegExp(`^${name}`) })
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
