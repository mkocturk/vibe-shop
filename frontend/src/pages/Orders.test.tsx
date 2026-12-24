import { act, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test } from 'vitest'
import { ayse, cart, fakeApi, fakeAuth, item, json, kalem, open, photosIn, text, tisort } from '@/test/helpers'

const ORDERS = 'GET /api/orders'
const CART = 'GET /api/cart'
const delivery = { name: 'Ayşe Yılmaz', phone: '05550000000', city: 'İstanbul', district: 'Kadıköy', address: 'Örnek Sokak No: 1\nDaire: 2' }
const received = { status: 'received', shipped_at: null, delivered_at: null, cancelled_at: null, cancelled_by: null, delivery }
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

const CANCEL = 'POST /api/orders/12/cancel'
const cancelledAt = '2026-12-27T09:00:00Z'
const cancelled = { ...newer, status: 'cancelled', cancelled_at: cancelledAt, cancelled_by: 'customer' }
const first = 'Sipariş alındı, tamamlandı22 Aralık 2026'

test.each([
  [null, null, 'customer', [first, 'İptal edildi, şu anki durum27 Aralık 2026Sen iptal ettin']],
  [shippedAt, null, 'admin', [first, 'Kargoya verildi, tamamlandı24 Aralık 2026', 'İptal edildi, şu anki durum27 Aralık 2026Mağaza iptal etti']],
  // Shipping was skipped.
  [null, deliveredAt, 'admin', [first, 'Kargoya verildi, tamamlandı', 'Teslim edildi, tamamlandı26 Aralık 2026', 'İptal edildi, şu anki durum27 Aralık 2026Mağaza iptal etti']],
])('a cancelled order keeps the steps it reached (%s, %s)', async (shipped_at, delivered_at, cancelled_by, steps) => {
  fakeApi({ [ORDERS]: json([{ ...cancelled, shipped_at, delivered_at, cancelled_by }]), [CART]: json(cart()) })
  open('/siparisler', fakeAuth(ayse))
  const list = within(await screen.findByRole('list', { name: 'Sipariş durumu' })).getAllByRole('listitem')
  expect(list.map((step) => step.textContent)).toEqual(steps)
  expect(screen.getByRole('button', { name: /^Sipariş #12/ })).toHaveTextContent('İptal edildi')
  expect(cancelButton()).not.toBeInTheDocument()
})

const cancelButton = () => details().queryByRole('button', { name: 'Siparişi iptal et' })
const dialog = () => within(screen.getByRole('dialog', { name: 'Sipariş #12 iptal edilsin mi?' }))
const confirm = () => dialog().getByRole('button', { name: 'Siparişi iptal et' })
const sent = (fetch: ReturnType<typeof fakeApi>) =>
  fetch.mock.calls.filter(([, init]) => init?.method === 'POST').map(([url, init]) => [url, JSON.parse(String(init!.body))])

async function openDialog(answers: Parameters<typeof fakeApi>[0] = {}) {
  const table: typeof answers = { [ORDERS]: json([newer, older]), [CART]: json(cart()), ...answers }
  const fetch = fakeApi(table)
  open('/siparisler', fakeAuth(ayse))
  await screen.findByRole('heading', { name: 'Sipariş #12' })
  await userEvent.click(cancelButton()!)
  return { fetch, table }
}

test('only an order that is not shipped can be cancelled', async () => {
  const shipped = { ...older, id: 10, status: 'shipped', shipped_at: shippedAt }
  const delivered = { ...older, id: 9, status: 'delivered', delivered_at: deliveredAt }
  fakeApi({ [ORDERS]: json([newer, shipped, delivered]), [CART]: json(cart()) })
  open('/siparisler', fakeAuth(ayse))
  await screen.findByRole('heading', { name: 'Sipariş #12' })
  expect(cancelButton()).toBeVisible()
  for (const name of [/^Sipariş #10/, /^Sipariş #9/]) {
    await userEvent.click(screen.getByRole('button', { name }))
    expect(cancelButton()).not.toBeInTheDocument()
  }
})

test('cancels without a reason, after asking', async () => {
  const { fetch } = await openDialog({ [CANCEL]: json(cancelled) })
  expect(dialog().getByText('Bu işlem geri alınamaz.')).toBeVisible()
  const reasons = within(dialog().getByRole('group', { name: 'Neden iptal ediyorsun? (isteğe bağlı)' })).getAllByRole('radio')
  expect(reasons.map((radio) => radio.closest('label')!.textContent)).toEqual(['Vazgeçtim', 'Yanlış ürün', 'Yanlış adres', 'Diğer'])
  expect(reasons.filter((radio) => (radio as HTMLInputElement).checked)).toEqual([])
  expect(dialog().queryByRole('textbox')).not.toBeInTheDocument()
  expect(sent(fetch)).toEqual([])

  await userEvent.click(confirm())
  await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
  expect(sent(fetch)).toEqual([['/api/orders/12/cancel', {}]])
  expect(details().getByText('Sen iptal ettin')).toBeVisible()
  expect(screen.getByRole('heading', { name: 'Sipariş #12' })).toHaveFocus()
  expect(screen.getByRole('button', { name: /^Sipariş #12/ })).toHaveTextContent('İptal edildi')
  expect(screen.getByRole('button', { name: /^Sipariş #9/ })).toHaveTextContent('Sipariş alındı')
  expect(cancelButton()).not.toBeInTheDocument()
})

test.each([
  ['Vazgeçtim', undefined, { reason: 'changed_mind' }],
  ['Yanlış ürün', undefined, { reason: 'wrong_product' }],
  ['Yanlış adres', undefined, { reason: 'wrong_address' }],
  ['Diğer', undefined, { reason: 'other' }],
  ['Diğer', '  ', { reason: 'other' }],
  ['Diğer', ' Hediye olacaktı ', { reason: 'other', note: 'Hediye olacaktı' }],
])('sends the reason %s with the note %s', async (name, note, body) => {
  const { fetch } = await openDialog({ [CANCEL]: json(cancelled) })
  await userEvent.click(dialog().getByRole('radio', { name }))
  if (note) await userEvent.type(dialog().getByRole('textbox', { name: 'Not (isteğe bağlı)' }), note)
  await userEvent.click(confirm())
  await waitFor(() => expect(sent(fetch)).toEqual([['/api/orders/12/cancel', body]]))
})

test('a note is only sent with the reason it belongs to', async () => {
  const { fetch } = await openDialog({ [CANCEL]: json(cancelled) })
  await userEvent.click(dialog().getByRole('radio', { name: 'Diğer' }))
  expect(dialog().getByRole('textbox')).toHaveAttribute('maxlength', '200')
  await userEvent.type(dialog().getByRole('textbox'), 'a')
  await userEvent.click(dialog().getByRole('radio', { name: 'Vazgeçtim' }))
  expect(dialog().queryByRole('textbox')).not.toBeInTheDocument()
  await userEvent.click(confirm())
  await waitFor(() => expect(sent(fetch)).toEqual([['/api/orders/12/cancel', { reason: 'changed_mind' }]]))
})

test('nothing is cancelled when the dialog is closed', async () => {
  const { fetch } = await openDialog()
  await userEvent.click(dialog().getByRole('button', { name: 'Vazgeç' }))
  await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
  await userEvent.click(cancelButton()!)
  await userEvent.keyboard('{Escape}')
  await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
  expect(sent(fetch)).toEqual([])
  expect(cancelButton()).toHaveFocus()
})

test.each([
  ['order has already been shipped', 'Sipariş kargoya verildi, artık iptal edilemez', { ...newer, status: 'shipped', shipped_at: shippedAt }, 'Kargoya verildi, şu anki durum'],
  ['order is cancelled', 'Bu sipariş zaten iptal edilmiş', { ...cancelled, cancelled_by: 'admin' }, 'Mağaza iptal etti'],
])('when meanwhile the %s, it says so and shows the order as it is', async (error, message, now, shown) => {
  await openDialog({ [CANCEL]: text(error, 409), 'GET /api/orders/12': json(now) })
  await userEvent.click(confirm())
  expect(await dialog().findByRole('alert')).toHaveTextContent(message)
  expect(dialog().queryByRole('button', { name: 'Siparişi iptal et' })).not.toBeInTheDocument()
  expect(dialog().queryByRole('radio')).not.toBeInTheDocument()
  expect(dialog().getByRole('button', { name: 'Kapat' })).toHaveFocus()
  await userEvent.click(dialog().getByRole('button', { name: 'Kapat' }))
  await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
  expect(screen.getByRole('list', { name: 'Sipariş durumu' })).toHaveTextContent(shown)
  expect(cancelButton()).not.toBeInTheDocument()
})

test('after another failure the choice stays, and it can be tried again', async () => {
  const { fetch, table } = await openDialog({ [CANCEL]: text('internal server error', 500) })
  await userEvent.click(dialog().getByRole('radio', { name: 'Diğer' }))
  await userEvent.type(dialog().getByRole('textbox'), 'Hediye')
  await userEvent.click(confirm())
  expect(await dialog().findByRole('alert')).toHaveTextContent('Bir şeyler ters gitti, tekrar dene')
  expect(dialog().getByRole('radio', { name: 'Diğer' })).toBeChecked()
  expect(dialog().getByRole('textbox')).toHaveValue('Hediye')
  table[CANCEL] = json(cancelled)
  await userEvent.click(confirm())
  expect(await screen.findByText('Sen iptal ettin')).toBeVisible()
  expect(sent(fetch)).toHaveLength(2)
})

test('a double click cancels once, and the dialog stays until there is an answer', async () => {
  let answer: (response: Response) => void = () => {}
  const { fetch } = await openDialog({ [CANCEL]: () => new Promise<Response>((resolve) => (answer = resolve)) })
  await userEvent.dblClick(confirm())
  await userEvent.keyboard('{Escape}')
  expect(dialog().getByRole('button', { name: 'Vazgeç' })).toBeDisabled()
  await act(async () => answer(Response.json(cancelled)))
  await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
  expect(sent(fetch)).toHaveLength(1)
})
