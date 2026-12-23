import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test } from 'vitest'
import { ayse, cart, fakeApi, fakeAuth, item, json, kalem, open, text, tisort } from '@/test/helpers'

const ORDERS = 'GET /api/orders'
const CART = 'GET /api/cart'
const newer = { ...cart(item(tisort, 2), item(kalem, 1)), id: 12, created_at: '2026-12-22T10:00:00Z', total_text: '414,98 TL' }
const older = { ...cart(item(kalem, 1)), id: 9, created_at: '2026-12-18T10:00:00Z', total_text: '15,00 TL' }

const details = () => within(screen.getByRole('region', { name: /^Sipariş #/ }))

test('lists the orders, with the newest one open', async () => {
  const fetch = fakeApi({ [ORDERS]: json([newer, older]), [CART]: json(cart()) })
  open('/siparisler', fakeAuth(ayse))
  const buttons = await screen.findAllByRole('button', { name: /^Sipariş #/ })
  expect(buttons).toHaveLength(2)
  expect(buttons[0]).toHaveTextContent('Sipariş #12414,98 TL22 Aralık 2026 · 3 ürün')
  expect(buttons[0]).toHaveAttribute('aria-current', 'true')
  expect(buttons[1]).not.toHaveAttribute('aria-current')

  expect(details().getByRole('heading', { name: 'Sipariş #12' })).toBeVisible()
  expect(details().getByText('Tişört')).toBeVisible()
  expect(details().getByText('199,99 TL / adet')).toBeVisible()
  expect(details().getByText('2 adet')).toBeVisible()
  expect(details().getByText('2 x 199,99 TL')).toBeVisible()
  expect(details().getByText('414,98 TL')).toBeVisible()
  const init = fetch.mock.calls.find(([url]) => url === '/api/orders')![1]!
  expect(new Headers(init.headers).get('Authorization')).toBe('Bearer test-token')
})

test('another order can be opened', async () => {
  fakeApi({ [ORDERS]: json([newer, older]), [CART]: json(cart()) })
  open('/siparisler', fakeAuth(ayse))
  await userEvent.click(await screen.findByRole('button', { name: /^Sipariş #9/ }))
  expect(details().getByRole('heading', { name: 'Sipariş #9' })).toBeVisible()
  expect(details().queryByText('Tişört')).not.toBeInTheDocument()
  expect(screen.getByRole('button', { name: /^Sipariş #9/ })).toHaveAttribute('aria-current', 'true')
})

test('without orders it says so', async () => {
  fakeApi({ [ORDERS]: json([]), [CART]: json(cart()) })
  open('/siparisler', fakeAuth(ayse))
  expect(await screen.findByText('Henüz siparişin yok')).toBeVisible()
})

test('says that it is loading, and offers to try again after a failure', async () => {
  const answers = { [ORDERS]: text('internal server error', 500), [CART]: json(cart()) }
  fakeApi(answers)
  open('/siparisler', fakeAuth(ayse))
  expect(screen.getByRole('status', { name: 'Yükleniyor' })).toBeInTheDocument()
  expect(await screen.findByRole('alert')).toHaveTextContent('Bir şeyler ters gitti, tekrar dene')
  answers[ORDERS] = json([older])
  await userEvent.click(screen.getByRole('button', { name: 'Tekrar dene' }))
  expect(await screen.findByRole('heading', { name: 'Sipariş #9' })).toBeVisible()
})

test('after ordering, the new order is open', async () => {
  const delivery = { name: 'Ayşe Yılmaz', phone: '05550000000', city: 'İstanbul', district: 'Kadıköy', address: 'Örnek Sokak No: 1' }
  fakeApi({ [ORDERS]: json([{ ...newer, delivery }, older]), [CART]: json(newer), 'POST /api/orders': json(newer, 201) })
  open('/sepet', fakeAuth(ayse))
  await screen.findByDisplayValue('Ayşe Yılmaz')
  await userEvent.click(await screen.findByRole('button', { name: 'Siparişi ver' }))
  expect(await screen.findByRole('heading', { name: 'Sipariş #12' })).toBeVisible()
})
