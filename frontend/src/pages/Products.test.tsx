import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test } from 'vitest'
import { defter, fakeApi, json, kalem, open, text, tisort } from '@/test/helpers'

const card = async (name: string) => within((await screen.findByRole('heading', { name })).closest('li')!)

test('shows every product with its photo, price and stock', async () => {
  fakeApi({ 'GET /api/products': json([tisort, defter]) })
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
  fakeApi({ 'GET /api/products': json([kalem]) })
  open('/')
  expect((await card('Kalem')).queryByRole('img')).not.toBeInTheDocument()
})

test('says that it is loading', () => {
  fakeApi({ 'GET /api/products': () => new Promise(() => {}) })
  open('/')
  expect(screen.getByRole('status', { name: 'Yükleniyor' })).toBeInTheDocument()
})

test('says when there are no products', async () => {
  fakeApi({ 'GET /api/products': json([]) })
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

  answers['GET /api/products'] = json([tisort])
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
