import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test } from 'vitest'
import { ayse, cart, fakeApi, fakeAuth, item, json, kalem, open, photosIn, text, tisort } from '@/test/helpers'

const ORDERS = 'GET /api/orders'
const CART = 'GET /api/cart'
const delivery = { name: 'Ayşe Yılmaz', phone: '05550000000', city: 'İstanbul', district: 'Kadıköy', address: 'Örnek Sokak No: 1\nDaire: 2' }
const received = { status: 'received', shipped_at: null, delivered_at: null, delivery }
const newer = { ...cart(item(tisort, 2), item(kalem, 1)), id: 12, created_at: '2026-12-22T10:00:00Z', total_text: '414,98 TL', ...received }
const older = { ...cart(item(kalem, 1)), id: 9, created_at: '2026-12-18T10:00:00Z', total_text: '15,00 TL', ...received }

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
  expect(photosIn(screen.getByRole('region', { name: 'Sipariş #12' }))).toEqual([tisort.photo_url])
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
  fakeApi({ [ORDERS]: json([newer, older]), [CART]: json(newer), 'POST /api/orders': json(newer, 201) })
  open('/sepet', fakeAuth(ayse))
  await screen.findByDisplayValue('Ayşe Yılmaz')
  await userEvent.click(await screen.findByRole('button', { name: 'Siparişi ver' }))
  expect(await screen.findByRole('heading', { name: 'Sipariş #12' })).toBeVisible()
})

const shippedAt = '2026-12-24T09:00:00Z'
const deliveredAt = '2026-12-26T09:00:00Z'

test('the list shows the status of each order', async () => {
  const shipped = { ...older, id: 10, status: 'shipped', shipped_at: shippedAt }
  const delivered = { ...older, id: 9, status: 'delivered', shipped_at: shippedAt, delivered_at: deliveredAt }
  fakeApi({ [ORDERS]: json([newer, shipped, delivered]), [CART]: json(cart()) })
  open('/siparisler', fakeAuth(ayse))
  const buttons = await screen.findAllByRole('button', { name: /^Sipariş #/ })
  expect(buttons.map((button) => button.textContent!.replace(/.*ürün/, ''))).toEqual(['Sipariş alındı', 'Kargoya verildi', 'Teslim edildi'])
})

test.each([
  ['received', null, null, ['Sipariş alındı, şu anki durum22 Aralık 2026', 'Kargoya verildi, bekliyor', 'Teslim edildi, bekliyor']],
  ['shipped', shippedAt, null, ['Sipariş alındı, tamamlandı22 Aralık 2026', 'Kargoya verildi, şu anki durum24 Aralık 2026', 'Teslim edildi, bekliyor']],
  ['delivered', shippedAt, deliveredAt, ['Sipariş alındı, tamamlandı22 Aralık 2026', 'Kargoya verildi, tamamlandı24 Aralık 2026', 'Teslim edildi, şu anki durum26 Aralık 2026']],
  // Shipping was skipped.
  ['delivered', null, deliveredAt, ['Sipariş alındı, tamamlandı22 Aralık 2026', 'Kargoya verildi, tamamlandı', 'Teslim edildi, şu anki durum26 Aralık 2026']],
])('the steps of an order that is %s (%s, %s)', async (status, shipped_at, delivered_at, steps) => {
  fakeApi({ [ORDERS]: json([{ ...newer, status, shipped_at, delivered_at }]), [CART]: json(cart()) })
  open('/siparisler', fakeAuth(ayse))
  const list = within(await screen.findByRole('list', { name: 'Sipariş durumu' })).getAllByRole('listitem')
  expect(list.map((step) => step.textContent)).toEqual(steps)
  expect(list.map((step) => step.getAttribute('aria-current')).filter(Boolean)).toEqual(['step'])
})

test('shows who gets the order, and where', async () => {
  fakeApi({ [ORDERS]: json([newer, { ...older, delivery: null }]), [CART]: json(cart()) })
  open('/siparisler', fakeAuth(ayse))
  expect(await screen.findByRole('heading', { name: 'Teslimat bilgileri' })).toBeVisible()
  expect(details().getByText('Ayşe Yılmaz')).toBeVisible()
  expect(details().getByText('0555 000 00 00')).toBeVisible()
  expect(details().getByText(/^Örnek Sokak No: 1\s+Daire: 2$/)).toBeVisible()
  expect(details().getByText('Kadıköy / İstanbul')).toBeVisible()

  // An order from before V13 has no details.
  await userEvent.click(screen.getByRole('button', { name: /^Sipariş #9/ }))
  expect(screen.queryByRole('heading', { name: 'Teslimat bilgileri' })).not.toBeInTheDocument()
})
