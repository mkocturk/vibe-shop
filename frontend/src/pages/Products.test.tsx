import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, test } from 'vitest'
import { defter, fakeApi, json, kalem, open, page, text, tisort } from '@/test/helpers'

const card = async (name: string) => within((await screen.findByRole('heading', { name })).closest('li')!)

test('shows every product with its photo, price and stock', async () => {
  fakeApi({ 'GET /api/products': json(page(tisort, defter)) })
  open('/')

  const inStock = await card('Tişört')
  expect(inStock.getByText('199,99 TL')).toBeVisible()
  expect(inStock.getByText('Stokta')).toBeVisible()
  expect(inStock.getByRole('img', { name: 'Tişört' })).toBeVisible()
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

describe('categories', () => {
  const clothes = { id: 1, name: 'Giyim' }
  const paper = { id: 2, name: 'Kırtasiye' }
  const products = [{ ...defter, category: paper }, { ...tisort, category: clothes }, { ...kalem, category: paper }]
  const pin = { ...kalem, id: 20, name: 'Rozet' } // in no category

  const names = async () => (await screen.findAllByRole('heading', { level: 3 })).map((heading) => heading.textContent)
  const links = () => within(screen.getByRole('navigation', { name: 'Kategoriler' })).getAllByRole('link')
  const current = () => links().filter((link) => link.getAttribute('aria-current')).map((link) => link.textContent)

  test('shows only the products of the chosen one', async () => {
    fakeApi({ 'GET /api/products': json(page(...products, pin)) })
    open('/')
    expect(await names()).toEqual(['Defter', 'Tişört', 'Kalem', 'Rozet'])
    expect(links().map((link) => link.textContent)).toEqual(['Tümü', 'Giyim', 'Kırtasiye']) // each once, by number
    expect(current()).toEqual(['Tümü'])

    await userEvent.click(screen.getByRole('link', { name: 'Kırtasiye' }))
    expect(await names()).toEqual(['Defter', 'Kalem'])
    expect(current()).toEqual(['Kırtasiye'])
    expect(screen.getByText('2 ürün')).toBeVisible()

    await userEvent.click(screen.getByRole('link', { name: 'Tümü' }))
    expect(await names()).toHaveLength(4)
  })

  test('the address opens the category', async () => {
    fakeApi({ 'GET /api/products': json(page(...products)) })
    open('/?kategori=1')
    expect(await names()).toEqual(['Tişört'])
    expect(current()).toEqual(['Giyim'])
  })

  test.each(['99', 'abc', ''])('an address with the unknown category "%s" shows everything', async (id) => {
    fakeApi({ 'GET /api/products': json(page(...products)) })
    open(`/?kategori=${id}`)
    expect(await names()).toHaveLength(3)
    expect(current()).toEqual(['Tümü'])
  })

  test('without categories there is nothing to choose', async () => {
    fakeApi({ 'GET /api/products': json(page(pin)) })
    open('/')
    expect(await names()).toEqual(['Rozet'])
    expect(screen.queryByRole('navigation', { name: 'Kategoriler' })).not.toBeInTheDocument()
  })
})
