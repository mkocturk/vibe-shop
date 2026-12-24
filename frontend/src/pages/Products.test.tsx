import { act, fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, test, vi } from 'vitest'
import { defter, fakeApi, json, kalem, open, page, text, tisort } from '@/test/helpers'
import type { Product } from '@/lib/api'

const card = async (name: string) => within((await screen.findByRole('heading', { name })).closest('li')!)

test('shows every product with its photo, price and stock', async () => {
  fakeApi({ 'GET /api/products': json(page(tisort, defter)) })
  open('/')

  const inStock = await card('Tişört')
  expect(inStock.getByText('199,99 TL')).toBeVisible()
  expect(inStock.getByText('Stokta')).toBeVisible()
  expect(inStock.getByRole('img', { name: 'Tişört' })).toHaveAttribute('src', tisort.photo_url)
  expect(inStock.getByRole('button', { name: 'Sepete ekle' })).toBeEnabled()

  const soldOut = await card('Defter')
  expect(soldOut.getByText('Tükendi')).toBeVisible()
  expect(soldOut.getByRole('button', { name: 'Stokta yok' })).toBeDisabled()
  expect(soldOut.queryByRole('button', { name: 'Sepete ekle' })).not.toBeInTheDocument()

  expect(screen.getByText('2 ürün')).toBeVisible()
})

test('shows a placeholder for a product without a photo', async () => {
  fakeApi({ 'GET /api/products': json(page(kalem)) })
  open('/')
  expect((await card('Kalem')).queryByRole('img')).not.toBeInTheDocument()
})

test('says that it is loading', () => {
  fakeApi({ 'GET /api/products': () => new Promise(() => {}) })
  open('/')
  expect(screen.getByRole('status', { name: 'Yükleniyor' })).toBeInTheDocument()
})

test('says when there are no products', async () => {
  fakeApi({ 'GET /api/products': json(page()) })
  open('/')
  expect(await screen.findByText('Henüz ürün yok')).toBeVisible()
})

test.each([
  ['the API fails', text('internal server error', 500)],
  ['the API cannot be reached', () => Promise.reject(new TypeError('Failed to fetch'))],
  ['something else answers', () => Promise.resolve(new Response('<html>'))],
])('offers to try again when %s', async (_, failure) => {
  const answers = { 'GET /api/products': failure }
  fakeApi(answers)
  open('/')
  expect(await screen.findByRole('alert')).toHaveTextContent('Bir şeyler ters gitti, tekrar dene')
  expect(screen.queryByText(/internal server error/)).not.toBeInTheDocument()

  answers['GET /api/products'] = json(page(tisort))
  await userEvent.click(screen.getByRole('button', { name: 'Tekrar dene' }))
  expect(await screen.findByRole('heading', { name: 'Tişört' })).toBeVisible()
  expect(screen.queryByRole('alert')).not.toBeInTheDocument()
})

test('an unknown address opens the not found page', async () => {
  fakeApi({})
  open('/yok/boyle/bir/sayfa')
  expect(screen.getByRole('heading', { name: 'Sayfa bulunamadı' })).toBeVisible()
  expect(screen.getByRole('link', { name: 'Ürünlere dön' })).toHaveAttribute('href', '/')
})

const names = async () => (await screen.findAllByRole('heading', { level: 3 })).map((heading) => heading.textContent)
const links = (nav: string) => within(screen.getByRole('navigation', { name: nav })).getAllByRole('link')
const texts = (elements: HTMLElement[]) => elements.map((element) => element.textContent)
const current = (nav: string) => texts(links(nav).filter((link) => link.getAttribute('aria-current')))
const never = () => new Promise<Response>(() => {})

const CATEGORIES = 'GET /api/categories'
const categories = json([
  { id: 1, name: 'Giyim', product_count: 1 },
  { id: 2, name: 'Kırtasiye', product_count: 2 },
  { id: 3, name: 'Boş', product_count: 0 },
])
const noCategory = text('category not found', 404)

describe('categories', () => {
  const answers = {
    [CATEGORIES]: categories,
    'GET /api/products': json(page(kalem, defter, tisort)),
    'GET /api/products?category_id=1': json(page(tisort)),
    'GET /api/products?category_id=2': json(page(kalem, defter)),
    'GET /api/products?category_id=3': json(page()),
    'GET /api/products?category_id=99': noCategory,
  }

  test('shows only the products of the chosen one', async () => {
    fakeApi(answers)
    open('/')
    expect(await names()).toEqual(['Kalem', 'Defter', 'Tişört'])
    expect(texts(links('Kategoriler'))).toEqual(['Tümü', 'Giyim', 'Kırtasiye']) // not the empty one
    expect(current('Kategoriler')).toEqual(['Tümü'])

    await userEvent.click(screen.getByRole('link', { name: 'Kırtasiye' }))
    expect(await screen.findByText('2 ürün')).toBeVisible()
    expect(await names()).toEqual(['Kalem', 'Defter'])
    expect(current('Kategoriler')).toEqual(['Kırtasiye'])

    await userEvent.click(screen.getByRole('link', { name: 'Tümü' }))
    expect(await screen.findByText('3 ürün')).toBeVisible()
  })

  test('the address opens the category, with one request', async () => {
    const fetch = fakeApi(answers)
    open('/?kategori=1')
    expect(await names()).toEqual(['Tişört'])
    expect(current('Kategoriler')).toEqual(['Giyim'])
    expect(fetch.mock.calls.map(([url]) => url).filter((url) => url.startsWith('/api/products'))).toEqual(['/api/products?category_id=1'])
  })

  test.each(['99', '3', 'abc', '0', '-1', '1.5', ''])('an address with the unknown or empty category "%s" shows everything', async (id) => {
    fakeApi(answers)
    open(`/?kategori=${id}`)
    expect(await screen.findByText('3 ürün')).toBeVisible()
    expect(current('Kategoriler')).toEqual(['Tümü'])
  })

  test('without categories there is nothing to choose', async () => {
    fakeApi({ 'GET /api/products': json(page(kalem)) })
    open('/')
    expect(await names()).toEqual(['Kalem'])
    expect(screen.queryByRole('navigation', { name: 'Kategoriler' })).not.toBeInTheDocument()
  })

  test.each(['/', '/?kategori=99'])('shows the products of %s when the categories cannot be loaded', async (address) => {
    fakeApi({ ...answers, [CATEGORIES]: text('internal server error', 500) })
    open(address)
    expect(await names()).toHaveLength(3)
    expect(screen.queryByRole('navigation', { name: 'Kategoriler' })).not.toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })
})

describe('pages', () => {
  const of = (number: number, product: Product, count = 3) => json({ items: [product], total: count * 12, page: number, page_count: count })
  const answers = {
    [CATEGORIES]: categories,
    'GET /api/products': of(1, kalem),
    'GET /api/products?page=2': of(2, defter),
    'GET /api/products?page=3': of(3, tisort),
  }

  test('are chosen with the buttons under the list', async () => {
    fakeApi(answers)
    open('/')
    expect(await names()).toEqual(['Kalem'])
    expect(screen.getByText('36 ürün')).toBeVisible() // all of them, not only this page
    expect(texts(links('Sayfalar'))).toEqual(['1', '2', '3', 'Sonraki']) // there is nothing before the first page
    expect(current('Sayfalar')).toEqual(['1'])

    await userEvent.click(screen.getByRole('link', { name: 'Sonraki' }))
    expect(await screen.findByRole('heading', { name: 'Defter' })).toBeVisible()
    expect(current('Sayfalar')).toEqual(['2'])
    expect(screen.getByRole('heading', { name: 'Ürünler' })).toHaveFocus() // the top of the list

    await userEvent.click(screen.getByRole('link', { name: '3' }))
    expect(await screen.findByRole('heading', { name: 'Tişört' })).toBeVisible()
    expect(texts(links('Sayfalar'))).toEqual(['Önceki', '1', '2', '3'])

    await userEvent.click(screen.getByRole('link', { name: 'Önceki' }))
    expect(await screen.findByRole('heading', { name: 'Defter' })).toBeVisible()
  })

  test.each([
    [1, 20, '1 2 … 20'],
    [3, 20, '1 2 3 4 … 20'],
    [4, 20, '1 2 3 4 5 … 20'], // … would stand for a single page
    [10, 20, '1 … 9 10 11 … 20'],
    [20, 20, '1 … 19 20'],
    [2, 2, '1 2'],
  ])('page %i of %i shows %s', async (number, count, want) => {
    const address = number > 1 ? `?page=${number}` : ''
    fakeApi({ [`GET /api/products${address}`]: of(number, kalem, count) })
    open(`/?sayfa=${number}`)
    await names()
    const shown = within(screen.getByRole('navigation', { name: 'Sayfalar' })).getAllByRole('listitem')
    expect(texts(shown).filter((text) => /^[\d…]/.test(text)).join(' ')).toBe(want)
  })

  test('one page needs no buttons', async () => {
    fakeApi({ 'GET /api/products': json(page(kalem)) })
    open('/')
    await names()
    expect(screen.queryByRole('navigation', { name: 'Sayfalar' })).not.toBeInTheDocument()
  })

  test.each(['0', '-1', 'abc', '1.5', '', '99999999999999999999'])('the address with the invalid page "%s" shows the first', async (number) => {
    fakeApi(answers)
    open(`/?sayfa=${number}`)
    expect(await names()).toEqual(['Kalem'])
  })

  test('the address with a page after the last one shows the last', async () => {
    fakeApi({ ...answers, 'GET /api/products?page=99': json({ items: [], total: 36, page: 99, page_count: 3 }) })
    open('/?sayfa=99')
    expect(await names()).toEqual(['Tişört'])
    expect(current('Sayfalar')).toEqual(['3'])
  })

  test('stay in the category, and another category starts from the first page', async () => {
    fakeApi({
      ...answers,
      'GET /api/products?category_id=2&page=2': of(2, defter, 2),
      'GET /api/products?category_id=2': of(1, kalem, 2),
      'GET /api/products?category_id=1': json(page(tisort)),
    })
    open('/?kategori=2&sayfa=2')
    expect(await names()).toEqual(['Defter'])
    await userEvent.click(screen.getByRole('link', { name: '1' }))
    expect(await screen.findByRole('heading', { name: 'Kalem' })).toBeVisible()
    await userEvent.click(screen.getByRole('link', { name: 'Sonraki' }))
    await screen.findByRole('heading', { name: 'Defter' })
    await userEvent.click(screen.getByRole('link', { name: 'Giyim' }))
    expect(await screen.findByRole('heading', { name: 'Tişört' })).toBeVisible()
  })

  test('the old list stays until the new one is there', async () => {
    fakeApi({ ...answers, 'GET /api/products?page=2': never })
    open('/')
    expect(await names()).toEqual(['Kalem'])
    await userEvent.click(screen.getByRole('link', { name: '2' }))
    expect(await names()).toEqual(['Kalem'])
    expect(screen.getByRole('heading', { name: 'Kalem' }).closest('ul')).toHaveAttribute('aria-busy', 'true')
    expect(screen.queryByRole('status', { name: 'Yükleniyor' })).not.toBeInTheDocument()
  })
})

describe('search', () => {
  const none = json(page())
  const answers = {
    [CATEGORIES]: categories,
    'GET /api/products': json(page(kalem, defter, tisort)),
    'GET /api/products?q=tisort': json(page(tisort)),
    'GET /api/products?q=kal': json(page(kalem)),
    'GET /api/products?q=yok': none,
    'GET /api/products?q=kal&category_id=1': none,
    'GET /api/products?q=kal&category_id=2': json(page(kalem)),
  }
  const box = () => screen.getByRole<HTMLInputElement>('searchbox', { name: 'Ürün ara' })
  const searches = (fetch: ReturnType<typeof fakeApi>) => fetch.mock.calls.map(([url]) => url).filter((url) => url.includes('q='))

  test('starts by itself after a pause in the typing, with one request', async () => {
    const fetch = fakeApi(answers)
    open('/')
    await names()
    await userEvent.type(box(), 'tisort')
    expect(searches(fetch)).toEqual([])
    expect(await screen.findByText('1 ürün')).toBeVisible()
    expect(await names()).toEqual(['Tişört'])
    expect(searches(fetch)).toEqual(['/api/products?q=tisort'])
    expect(box()).toHaveFocus()
    expect(box()).toHaveValue('tisort')
  })

  test('waits 300 ms', async () => {
    const fetch = fakeApi(answers)
    open('/')
    await names()
    vi.useFakeTimers()
    try {
      fireEvent.change(box(), { target: { value: 'ka' } })
      await act(() => vi.advanceTimersByTimeAsync(200))
      fireEvent.change(box(), { target: { value: 'kal' } })
      await act(() => vi.advanceTimersByTimeAsync(299))
      expect(searches(fetch)).toEqual([])
      await act(() => vi.advanceTimersByTimeAsync(1))
      expect(searches(fetch)).toEqual(['/api/products?q=kal'])
    } finally {
      vi.useRealTimers()
    }
  })

  test('keeps the spaces that are being typed, but does not search for them', async () => {
    const fetch = fakeApi(answers)
    open('/')
    await names()
    await userEvent.type(box(), ' kal ')
    expect(await screen.findByText('1 ürün')).toBeVisible()
    expect(box()).toHaveValue(' kal ')
    expect(searches(fetch)).toEqual(['/api/products?q=kal'])
  })

  test('an answer that comes late does not replace a newer one', async () => {
    let answerLate: (response: Response) => void
    fakeApi({ ...answers, 'GET /api/products?q=kal': () => new Promise((resolve) => (answerLate = resolve)) })
    open('/?ara=kal')
    await userEvent.clear(box())
    await userEvent.type(box(), 'tisort')
    expect(await names()).toEqual(['Tişört'])
    await act(async () => answerLate(await json(page(kalem))()))
    expect(await names()).toEqual(['Tişört'])
  })

  test('the address opens it, and works together with a category', async () => {
    fakeApi(answers)
    open('/?ara=kal&kategori=2')
    expect(await names()).toEqual(['Kalem'])
    expect(box()).toHaveValue('kal')
    expect(texts(links('Kategoriler'))).toEqual(['Tümü', 'Giyim', 'Kırtasiye']) // the search does not hide any

    await userEvent.click(screen.getByRole('link', { name: 'Giyim' }))
    expect(await screen.findByText('"kal" için ürün bulunamadı')).toBeVisible()
    expect(box()).toHaveValue('kal')
    await userEvent.click(screen.getByRole('link', { name: 'Tümü' }))
    expect(await names()).toEqual(['Kalem'])
  })

  test('starts from the first page and stays in the category', async () => {
    fakeApi({ ...answers, 'GET /api/products?category_id=2&page=2': json({ items: [defter], total: 13, page: 2, page_count: 2 }) })
    open('/?kategori=2&sayfa=2')
    expect(await names()).toEqual(['Defter'])
    await userEvent.type(box(), 'kal')
    expect(await screen.findByRole('heading', { name: 'Kalem' })).toBeVisible()
    expect(current('Kategoriler')).toEqual(['Kırtasiye'])
  })

  test('can be cleared when nothing is found', async () => {
    fakeApi(answers)
    open('/')
    await names()
    await userEvent.type(box(), 'yok')
    expect(await screen.findByText('"yok" için ürün bulunamadı')).toBeVisible()
    await userEvent.click(screen.getByRole('link', { name: 'Aramayı temizle' }))
    expect(await names()).toHaveLength(3)
    expect(box()).toHaveValue('')
  })

  test('the box follows the address when the menu is used', async () => {
    const fetch = fakeApi(answers)
    open('/?ara=kal')
    expect(await names()).toEqual(['Kalem'])
    await userEvent.type(box(), 'x') // not searched for yet
    await userEvent.click(within(screen.getByRole('banner')).getByRole('link', { name: 'Ürünler' }))
    expect(box()).toHaveValue('')
    expect(await screen.findByText('3 ürün')).toBeVisible()
    await new Promise((resolve) => setTimeout(resolve, 350))
    expect(searches(fetch)).toEqual(['/api/products?q=kal'])
  })

  test('takes at most the 100 characters the API allows', async () => {
    const long = 'a'.repeat(100)
    fakeApi({ ...answers, [`GET /api/products?q=${long}`]: none })
    open(`/?ara=${long}bbb`)
    expect(await screen.findByText(`"${long}" için ürün bulunamadı`)).toBeVisible()
    expect(box()).toHaveAttribute('maxLength', '100')
  })
})
