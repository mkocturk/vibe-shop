import { act, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test } from 'vitest'
import type { AdminOrder } from '@/lib/api'
import { admin, ayse, cart, fakeApi, fakeAuth, finishLogin, item, json, kalem, open, page, text, tisort } from '@/test/helpers'

const LIST = 'GET /api/admin/orders'
const CART = { 'GET /api/cart': json(cart()) }
const PAGE = '/yonetim/siparisler'

const order = (id: number, username: string | null, changes: Partial<AdminOrder> = {}): AdminOrder => ({
  ...cart(),
  items: [item(tisort, 2), item(kalem, 1)].map((one) => ({ ...one, restocked: null, restock_reason: null, restock_note: null })),
  id,
  created_at: '2026-12-22T10:00:00Z',
  total_text: `${id},00 TL`,
  status: 'received',
  shipped_at: null,
  delivered_at: null,
  cancelled_at: null,
  cancelled_by: null,
  cancel_reason: null,
  cancel_note: null,
  delivery: { name: 'Ayşe Yılmaz', phone: '05550000000', city: 'İstanbul', district: 'Kadıköy', address: 'Örnek Sokak No: 1' },
  customer: { id: 7, username },
  ...changes,
})
const shipped = order(12, 'ayse', { status: 'shipped', shipped_at: '2026-12-24T09:00:00Z' })
const old = order(9, null, { delivery: null })

const list = (items: AdminOrder[], number = 1, count = 1) => json({ items, total: items.length, page: number, page_count: count })
const rows = async () => (await screen.findAllByRole('row')).slice(1).map((row) => row.textContent)
const details = (id: number) => screen.findByRole('region', { name: `Sipariş #${id}` })
const asked = (fetch: ReturnType<typeof fakeApi>) => fetch.mock.calls.map(([url]) => url).filter((url) => url.startsWith('/api/admin'))

test('lists the orders of everyone, with the newest one open', async () => {
  const fetch = fakeApi({ [LIST]: list([shipped, old]), ...CART })
  open(PAGE, fakeAuth(admin))
  expect(await rows()).toEqual(['#1222 Aralık 2026ayse312,00 TLKargoya verildi', '#922 Aralık 2026Müşteri 739,00 TLSipariş alındı'])
  const region = within(await details(12))
  expect(region.getByText('ayse · 22 Aralık 2026')).toBeVisible()
  expect(region.getByRole('list', { name: 'Sipariş durumu' })).toHaveTextContent('Kargoya verildi, şu anki durum24 Aralık 2026')
  expect(region.getByText('Ayşe Yılmaz')).toBeVisible()
  expect(region.getByText('0555 000 00 00')).toBeVisible()
  expect(region.getByText('Tişört × 2')).toBeVisible()
  expect(region.getByText('2 x 199,99 TL')).toBeVisible()
  expect(region.getByText('12,00 TL')).toBeVisible()
  const init = fetch.mock.calls.find(([url]) => url === '/api/admin/orders')![1]!
  expect(new Headers(init.headers).get('Authorization')).toBe('Bearer test-token')
})

test('another order can be opened, also with the keyboard', async () => {
  fakeApi({ [LIST]: list([shipped, old]), ...CART })
  open(PAGE, fakeAuth(admin))
  await userEvent.click(await screen.findByText('Müşteri 7'))
  const region = within(await details(9))
  expect(region.getByText('Müşteri 7 · 22 Aralık 2026')).toBeVisible()
  expect(region.getByText('Teslimat bilgisi yok')).toBeVisible()
  expect(screen.getByRole('button', { name: 'Sipariş #9' })).toHaveAttribute('aria-current', 'true')

  screen.getByRole('button', { name: 'Sipariş #12' }).focus()
  await userEvent.keyboard('{Enter}')
  expect(await details(12)).toBeVisible()
})

test('the buttons above show the orders with one status, from the first page', async () => {
  const fetch = fakeApi({
    [LIST + '?page=2']: list([order(1, 'mehmet')], 2, 2),
    [LIST + '?status=shipped']: list([shipped]),
    [LIST]: list([old]),
    ...CART,
  })
  open(PAGE + '?sayfa=2', fakeAuth(admin))
  expect(await details(1)).toBeVisible()
  const filters = within(screen.getByRole('navigation', { name: 'Durum' }))
  expect(filters.getAllByRole('link').map((link) => link.textContent)).toEqual(['Tümü', 'Sipariş alındı', 'Kargoya verildi', 'Teslim edildi', 'İptal edildi'])
  expect(filters.getByRole('link', { name: 'Tümü' })).toHaveAttribute('aria-current', 'true')

  await userEvent.click(filters.getByRole('link', { name: 'Kargoya verildi' }))
  expect(await details(12)).toBeVisible()
  expect(filters.getByRole('link', { name: 'Kargoya verildi' })).toHaveAttribute('aria-current', 'true')
  expect(filters.getByRole('link', { name: 'Kargoya verildi' })).toHaveAttribute('href', PAGE + '?durum=kargoda')

  await userEvent.click(filters.getByRole('link', { name: 'Tümü' }))
  expect(await details(9)).toBeVisible()
  expect(asked(fetch)).toEqual(['/api/admin/orders?page=2', '/api/admin/orders?status=shipped', '/api/admin/orders'])
})

test('the pages keep the status', async () => {
  fakeApi({
    [LIST + '?status=received']: list([order(20, 'ayse')], 1, 2),
    [LIST + '?status=received&page=2']: list([order(3, 'zeynep')], 2, 2),
    ...CART,
  })
  open(PAGE + '?durum=alindi', fakeAuth(admin))
  await details(20)
  const next = screen.getByRole('link', { name: 'Sonraki' })
  expect(next).toHaveAttribute('href', PAGE + '?durum=alindi&sayfa=2')
  await userEvent.click(next)
  expect(await details(3)).toBeVisible()
  expect(screen.getByRole('heading', { name: 'Siparişler' })).toHaveFocus()
})

test.each([
  ['?durum=teslim&sayfa=2', '?status=delivered&page=2'],
  ['?durum=paid&sayfa=abc', ''],
  ['?durum=shipped&sayfa=0', ''],
])('the address %s asks for %s', async (address, query) => {
  const fetch = fakeApi({ [LIST + query]: list([shipped], 2, 2), ...CART })
  open(PAGE + address, fakeAuth(admin))
  expect(await details(12)).toBeVisible()
  expect(asked(fetch)).toEqual(['/api/admin/orders' + query])
})

test('a page after the last one shows the last', async () => {
  const fetch = fakeApi({ [LIST + '?page=99']: list([], 99, 3), [LIST + '?page=3']: list([old], 3, 3), ...CART })
  open(PAGE + '?sayfa=99', fakeAuth(admin))
  expect(await details(9)).toBeVisible()
  expect(asked(fetch)).toEqual(['/api/admin/orders?page=99', '/api/admin/orders?page=3'])
})

test('the old list and order stay until the new ones are there', async () => {
  let answer: (response: Response) => void = () => {}
  fakeApi({ [LIST]: list([shipped, old]), [LIST + '?status=received']: () => new Promise((resolve) => (answer = resolve)), ...CART })
  open(PAGE, fakeAuth(admin))
  await userEvent.click(await screen.findByRole('button', { name: 'Sipariş #9' }))
  await userEvent.click(screen.getByRole('link', { name: 'Sipariş alındı' }))
  expect(await details(9)).toBeVisible()
  expect(screen.getByRole('table')).toHaveAttribute('aria-busy', 'true')
  await act(async () => answer(Response.json({ items: [order(5, 'mehmet'), old], total: 2, page: 1, page_count: 1 })))
  expect(await details(5)).toBeVisible()
})

test('says when there are no orders, and none with a status', async () => {
  fakeApi({ [LIST]: list([], 1, 0), [LIST + '?status=delivered']: list([], 1, 0), ...CART })
  open(PAGE, fakeAuth(admin))
  expect(await screen.findByText('Henüz sipariş yok')).toBeVisible()
  await userEvent.click(screen.getByRole('link', { name: 'Teslim edildi' }))
  expect(await screen.findByText('Bu durumda sipariş yok')).toBeVisible()
  expect(screen.queryByRole('region')).not.toBeInTheDocument()
})

test('says that it is loading, and offers to try again after a failure', async () => {
  const answers = { [LIST]: text('internal server error', 500), ...CART }
  fakeApi(answers)
  open(PAGE, fakeAuth(admin))
  expect(screen.getByRole('status', { name: 'Yükleniyor' })).toBeInTheDocument()
  expect(await screen.findByRole('alert')).toHaveTextContent('Bir şeyler ters gitti, tekrar dene')
  answers[LIST] = list([old])
  await userEvent.click(screen.getByRole('button', { name: 'Tekrar dene' }))
  expect(await details(9)).toBeVisible()
})

test('only an admin sees the link in the menu', async () => {
  const answers = { 'GET /api/products': json(page(tisort)), [LIST]: list([old]), ...CART }
  fakeApi(answers)
  const customer = open('/', fakeAuth(ayse))
  await screen.findByRole('heading', { name: 'Tişört' })
  expect(screen.queryByRole('link', { name: 'Yönetim' })).not.toBeInTheDocument()
  customer.unmount()

  open('/', fakeAuth(admin))
  await userEvent.click(await screen.findByRole('link', { name: 'Yönetim' }))
  expect(await details(9)).toBeVisible()
  expect(screen.getByRole('link', { name: 'Mağazaya dön' })).toHaveAttribute('href', '/')
})

test.each(['/yonetim', PAGE])('a customer does not find %s', async (address) => {
  const fetch = fakeApi(CART)
  open(address, fakeAuth(ayse))
  expect(await screen.findByRole('heading', { name: 'Sayfa bulunamadı' })).toBeVisible()
  expect(screen.getByRole('link', { name: 'Siparişlerim' })).toBeVisible() // the menu of the shop
  expect(asked(fetch)).toEqual([])
})

test('/yonetim opens the orders, and an unknown address in it is not found', async () => {
  fakeApi({ [LIST]: list([old]), ...CART })
  const first = open('/yonetim', fakeAuth(admin))
  expect(await details(9)).toBeVisible()
  first.unmount()
  open('/yonetim/yok', fakeAuth(admin))
  expect(await screen.findByRole('heading', { name: 'Sayfa bulunamadı' })).toBeVisible()
})

test('someone who is not logged in is asked to, and a customer then finds nothing', async () => {
  const fetch = fakeApi(CART)
  open(PAGE, fakeAuth())
  await finishLogin() // as ayse, a customer
  expect(await screen.findByRole('heading', { name: 'Sayfa bulunamadı' })).toBeVisible()
  await waitFor(() => expect(asked(fetch)).toEqual([]))
})

const SAVE = 'PUT /api/admin/orders/12/status'
const deliveredNow = { ...shipped, status: 'delivered' as const, delivered_at: '2026-12-26T09:00:00Z' }
const sent = (fetch: ReturnType<typeof fakeApi>) =>
  fetch.mock.calls.filter(([, init]) => init?.method === 'PUT').map(([url, init]) => [url, JSON.parse(String(init!.body))])
const radio = (name: string) => screen.getByRole('radio', { name })
const saveButton = () => screen.getByRole('button', { name: 'Kaydet' })

test('a status is saved only with the button, and then the page shows it', async () => {
  const answers = { [LIST]: list([shipped, old]), [SAVE]: json(deliveredNow), ...CART }
  const fetch = fakeApi(answers)
  open(PAGE, fakeAuth(admin))
  const region = within(await details(12))
  expect(radio('Kargoya verildi')).toBeChecked()
  expect(saveButton()).toBeDisabled()

  await userEvent.click(radio('Teslim edildi'))
  expect(sent(fetch)).toEqual([])
  answers[LIST] = list([deliveredNow, old])
  await userEvent.click(saveButton())
  expect(await region.findByText('26 Aralık 2026')).toBeVisible()
  await waitFor(async () => expect((await rows())[0]).toContain('Teslim edildi'))
  expect(sent(fetch)).toEqual([['/api/admin/orders/12/status', { status: 'delivered' }]])
  expect(radio('Teslim edildi')).toBeChecked()
  expect(saveButton()).toBeDisabled()
})

test('cancel takes the choice back', async () => {
  const fetch = fakeApi({ [LIST]: list([shipped, old]), ...CART })
  open(PAGE, fakeAuth(admin))
  await details(12)
  await userEvent.click(radio('Sipariş alındı'))
  await userEvent.click(screen.getByRole('button', { name: 'İptal' }))
  expect(radio('Kargoya verildi')).toBeChecked()
  expect(saveButton()).toBeDisabled()

  // A choice does not move on to another order either.
  await userEvent.click(radio('Teslim edildi'))
  await userEvent.click(screen.getByRole('button', { name: 'Sipariş #9' }))
  expect(radio('Sipariş alındı')).toBeChecked()
  expect(saveButton()).toBeDisabled()
  expect(sent(fetch)).toEqual([])
})

test('an order that no longer has the chosen status leaves the table and stays open', async () => {
  const other = order(10, 'mehmet', { status: 'shipped', shipped_at: '2026-12-24T09:00:00Z' })
  const answers: Parameters<typeof fakeApi>[0] = { [LIST + '?status=shipped']: list([shipped, other]), [SAVE]: json(deliveredNow), ...CART }
  fakeApi(answers)
  open(PAGE + '?durum=kargoda', fakeAuth(admin))
  await details(12)
  await userEvent.click(radio('Teslim edildi'))
  answers[LIST + '?status=shipped'] = list([other])
  await userEvent.click(saveButton())
  await waitFor(async () => expect(await rows()).toHaveLength(1))
  expect(within(await details(12)).getByText('26 Aralık 2026')).toBeVisible()
  expect(radio('Teslim edildi')).toBeChecked()
})

test('the choice stays when it cannot be saved', async () => {
  const answers = { [LIST]: list([shipped, old]), [SAVE]: text('internal server error', 500), ...CART }
  const fetch = fakeApi(answers)
  open(PAGE, fakeAuth(admin))
  await details(12)
  await userEvent.click(radio('Teslim edildi'))
  await userEvent.click(saveButton())
  expect(await screen.findByRole('alert')).toHaveTextContent('Bir şeyler ters gitti, tekrar dene')
  expect(radio('Teslim edildi')).toBeChecked()
  expect((await rows())[0]).toContain('Kargoya verildi')

  answers[SAVE] = json(deliveredNow)
  answers[LIST] = list([deliveredNow, old])
  await userEvent.click(saveButton())
  await waitFor(async () => expect((await rows())[0]).toContain('Teslim edildi'))
  expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  expect(sent(fetch)).toHaveLength(2)
})

test('a double click saves once, and an order opened meanwhile stays open', async () => {
  let answer: (response: Response) => void = () => {}
  const answers = { [LIST]: list([shipped, old]), [SAVE]: () => new Promise<Response>((resolve) => (answer = resolve)), ...CART }
  const fetch = fakeApi(answers)
  open(PAGE, fakeAuth(admin))
  await details(12)
  await userEvent.click(radio('Teslim edildi'))
  await userEvent.dblClick(saveButton())
  await waitFor(() => expect(sent(fetch)).toHaveLength(1))
  await userEvent.click(screen.getByRole('button', { name: 'Sipariş #9' }))
  answers[LIST] = list([deliveredNow, old])
  await act(async () => answer(Response.json(deliveredNow)))
  await waitFor(async () => expect((await rows())[0]).toContain('Teslim edildi'))
  expect(await details(9)).toBeVisible()
  expect(sent(fetch)).toHaveLength(1)
})

const CANCEL = 'POST /api/admin/orders/12/cancel'
const deliveredOrder = order(12, 'ayse', { status: 'delivered', delivered_at: '2026-12-26T09:00:00Z' })
const nothing = { restocked: null, restock_reason: null, restock_note: null }
const cancelled = (by: 'customer' | 'admin', changes: Partial<AdminOrder> = {}) =>
  order(12, 'ayse', {
    status: 'cancelled',
    cancelled_at: '2026-12-27T09:00:00Z',
    cancelled_by: by,
    items: [
      { ...item(tisort, 2), ...nothing, restocked: 2 },
      { ...item(kalem, 1), ...nothing, restocked: 1 },
    ],
    ...changes,
  })

const openButton = () => screen.queryByRole('button', { name: 'Siparişi iptal et' })
const dialog = () => within(screen.getByRole('dialog', { name: 'Sipariş #12 iptal edilsin mi?' }))
const product = (name: string) => within(dialog().getByRole('group', { name }))
const fit = (name: string) => product(name).getByRole('spinbutton', { name: 'Stoka uygun' })
const why = (name: string) => product(name).queryByRole('combobox', { name: 'Neden uygun değil?' })
const note = (name: string) => product(name).queryByRole('textbox', { name: 'Açıklama' })
const confirm = () => userEvent.click(dialog().getByRole('button', { name: 'Siparişi iptal et' }))
const cancellations = (fetch: ReturnType<typeof fakeApi>) =>
  fetch.mock.calls.filter(([, init]) => init?.method === 'POST').map(([url, init]) => [url, JSON.parse(String(init!.body))])

async function openDialog(one: AdminOrder, answers: Parameters<typeof fakeApi>[0] = {}, path = PAGE) {
  const table: typeof answers = { [LIST]: list([one, old]), ...CART, ...answers }
  const fetch = fakeApi(table)
  open(path, fakeAuth(admin))
  await details(12)
  await userEvent.click(openButton()!)
  return { fetch, table }
}

test('an order that is not shipped goes back to the stock as a whole, unless the admin says otherwise', async () => {
  const { fetch, table } = await openDialog(order(12, 'ayse'), { [CANCEL]: json(cancelled('admin')) })
  expect(dialog().getByText('Bu işlem geri alınamaz. Yalnızca uygun adetler stoka döner.')).toBeVisible()
  expect(product('Tişört').getByText('2 adet')).toBeVisible()
  expect(fit('Tişört')).toHaveValue(2)
  expect(fit('Kalem')).toHaveValue(1)
  expect(why('Tişört')).not.toBeInTheDocument()

  table[LIST] = list([cancelled('admin'), old])
  await confirm()
  await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
  expect(cancellations(fetch)).toEqual([['/api/admin/orders/12/cancel', { items: [{ product_id: 1, restock: 2 }, { product_id: 12, restock: 1 }] }]])
  expect(screen.getByRole('heading', { name: 'Sipariş #12' })).toHaveFocus()
  const region = within(await details(12))
  expect(region.getByText('Mağaza iptal etti')).toBeVisible()
  expect(region.queryByRole('radio')).not.toBeInTheDocument()
  expect(openButton()).not.toBeInTheDocument()
  await waitFor(async () => expect((await rows())[0]).toContain('İptal edildi'))
})

test('after shipping, the admin has to fill in how many are fit, and why the others are not', async () => {
  const { fetch } = await openDialog(deliveredOrder, { [CANCEL]: json(cancelled('admin')) })
  expect(fit('Tişört')).toHaveValue(null)
  await confirm()
  expect(fit('Tişört')).toHaveAccessibleDescription('0 ile 2 arasında bir sayı yaz')
  expect(fit('Kalem')).toHaveAccessibleDescription('0 ile 1 arasında bir sayı yaz')
  expect(fit('Tişört')).toHaveFocus()

  await userEvent.type(fit('Tişört'), '3')
  await userEvent.type(fit('Kalem'), '0')
  expect(why('Tişört')).not.toBeInTheDocument()
  await confirm()
  expect(fit('Tişört')).toHaveAccessibleDescription('0 ile 2 arasında bir sayı yaz')
  expect(why('Kalem')).toHaveAccessibleDescription('Bir neden seç')

  await userEvent.clear(fit('Tişört'))
  await userEvent.type(fit('Tişört'), '1')
  expect([...why('Tişört')!.querySelectorAll('option')].map((option) => option.textContent)).toEqual(['Seç', 'Kırık ya da hasarlı', 'Eksik ya da kayıp', 'Kullanılmış', 'Diğer'])
  await userEvent.selectOptions(why('Tişört')!, 'Kırık ya da hasarlı')
  expect(note('Tişört')).not.toBeInTheDocument()
  await userEvent.selectOptions(why('Kalem')!, 'Diğer')
  await userEvent.type(note('Kalem')!, '  ')
  await confirm()
  expect(note('Kalem')).toHaveAccessibleDescription('Açıklama yaz')
  expect(note('Kalem')).toHaveFocus()
  expect(cancellations(fetch)).toEqual([])

  expect(note('Kalem')).toHaveAttribute('maxlength', '200')
  await userEvent.type(note('Kalem')!, 'Ucu kırık ')
  await confirm()
  await waitFor(() =>
    expect(cancellations(fetch)).toEqual([
      ['/api/admin/orders/12/cancel', { items: [{ product_id: 1, restock: 1, reason: 'damaged' }, { product_id: 12, restock: 0, reason: 'other', note: 'Ucu kırık' }] }],
    ]),
  )
})

test('a reason is not sent when everything turns out to be fit, nor a note with another reason', async () => {
  const { fetch } = await openDialog(shipped, { [CANCEL]: json(cancelled('admin')) })
  await userEvent.type(fit('Tişört'), '0')
  await userEvent.selectOptions(why('Tişört')!, 'Diğer')
  await userEvent.type(note('Tişört')!, 'a')
  await userEvent.selectOptions(why('Tişört')!, 'Kullanılmış')
  await userEvent.type(fit('Kalem'), '0')
  await userEvent.selectOptions(why('Kalem')!, 'Eksik ya da kayıp')
  await userEvent.clear(fit('Kalem'))
  await userEvent.type(fit('Kalem'), '1')
  expect(why('Kalem')).not.toBeInTheDocument()
  await confirm()
  await waitFor(() => expect(cancellations(fetch)[0][1]).toEqual({ items: [{ product_id: 1, restock: 0, reason: 'used' }, { product_id: 12, restock: 1 }] }))
})

test('a cancelled order shows what went back to the stock, and why the rest did not', async () => {
  const items = [
    { ...item(tisort, 3), restocked: 1, restock_reason: 'damaged' as const, restock_note: null },
    { ...item(kalem, 1), restocked: 0, restock_reason: 'other' as const, restock_note: 'Ucu kırık' },
    { ...item({ ...kalem, id: 13, name: 'Silgi' }, 2), restocked: 0, restock_reason: null, restock_note: null },
    { ...item({ ...kalem, id: 14, name: 'Defter' }, 2), restocked: 2, restock_reason: null, restock_note: null },
  ]
  fakeApi({ [LIST + '?status=cancelled']: list([cancelled('admin', { items, shipped_at: '2026-12-24T09:00:00Z' })]), ...CART })
  open(PAGE + '?durum=iptal', fakeAuth(admin))
  const region = within(await details(12))
  expect(region.getByText('1 adet stoka döndü, 2 adet: Kırık ya da hasarlı')).toBeVisible()
  expect(region.getByText('0 adet stoka döndü, 1 adet: Diğer (Ucu kırık)')).toBeVisible()
  expect(region.getByText('Ürün silinmiş, stoka dönmedi')).toBeVisible()
  expect(region.getByText('2 adet stoka döndü')).toBeVisible()
  expect(region.queryByText(/^Nedeni/)).not.toBeInTheDocument()
  expect(screen.getByRole('link', { name: 'İptal edildi' })).toHaveAttribute('aria-current', 'true')
})

test.each([
  ['other', 'Hediye olacaktı', 'Nedeni: Diğer (Hediye olacaktı)'],
  ['wrong_address', null, 'Nedeni: Yanlış adres'],
  [null, null, undefined],
] as const)('shows why the customer cancelled (%s, %s)', async (cancel_reason, cancel_note, shown) => {
  fakeApi({ [LIST]: list([cancelled('customer', { cancel_reason, cancel_note })]), ...CART })
  open(PAGE, fakeAuth(admin))
  const region = within(await details(12))
  expect(region.getByText('Müşteri iptal etti')).toBeVisible()
  if (shown) expect(region.getByText(shown)).toBeVisible()
  else expect(region.queryByText(/^Nedeni/)).not.toBeInTheDocument()
})

test('an order that was cancelled meanwhile says so and is shown as it is, also outside the list', async () => {
  const path = PAGE + '?durum=alindi'
  const ONLY = LIST + '?status=received'
  const received = order(12, 'ayse')
  const now = cancelled('customer')
  const { table } = await openDialog(received, { [ONLY]: list([received, old]), [CANCEL]: text('order is cancelled', 409), 'GET /api/orders/12': json(now) }, path)
  table[ONLY] = list([old])
  await confirm()
  expect(await dialog().findByRole('alert')).toHaveTextContent('Bu sipariş zaten iptal edilmiş')
  await userEvent.click(dialog().getByRole('button', { name: 'Kapat' }))
  await waitFor(async () => expect(await rows()).toHaveLength(1))
  expect(within(await details(12)).getByText('Müşteri iptal etti')).toBeVisible()
  expect(openButton()).not.toBeInTheDocument()
})

test('a status cannot be saved on an order that was cancelled meanwhile, and the page then shows that', async () => {
  const now = cancelled('customer')
  const answers = { [LIST]: list([shipped, old]), [SAVE]: text('order is cancelled', 409), 'GET /api/orders/12': json(now), ...CART }
  fakeApi(answers)
  open(PAGE, fakeAuth(admin))
  await details(12)
  await userEvent.click(radio('Teslim edildi'))
  answers[LIST] = list([now, old])
  await userEvent.click(saveButton())
  expect(await screen.findByText('Müşteri iptal etti')).toBeVisible()
  expect(screen.queryByRole('radio')).not.toBeInTheDocument()
})

test('what was filled in stays after a failure, and a double click cancels once', async () => {
  let answer: (response: Response) => void = () => {}
  const { fetch, table } = await openDialog(shipped, { [CANCEL]: text('internal server error', 500) })
  await userEvent.type(fit('Tişört'), '1')
  await userEvent.selectOptions(why('Tişört')!, 'Diğer')
  await userEvent.type(note('Tişört')!, 'Lekeli')
  await userEvent.type(fit('Kalem'), '1')
  await confirm()
  expect(await dialog().findByRole('alert')).toHaveTextContent('Bir şeyler ters gitti, tekrar dene')
  expect(fit('Tişört')).toHaveValue(1)
  expect(why('Tişört')).toHaveValue('other')
  expect(note('Tişört')).toHaveValue('Lekeli')

  table[CANCEL] = () => new Promise<Response>((resolve) => (answer = resolve))
  await userEvent.dblClick(dialog().getByRole('button', { name: 'Siparişi iptal et' }))
  await waitFor(() => expect(cancellations(fetch)).toHaveLength(2))
  await act(async () => answer(Response.json(cancelled('admin'))))
  await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
  expect(cancellations(fetch)).toHaveLength(2)
})
