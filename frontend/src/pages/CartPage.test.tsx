import { act, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test } from 'vitest'
import { ayse, cart, defter, fakeApi, fakeAuth, finishLogin, item, json, kalem, open, page, text, tisort } from '@/test/helpers'

const CART = 'GET /api/cart'
const ORDER = 'POST /api/orders'
const SET = 'PUT /api/cart/items/1'
const full = cart(item(tisort, 2), item(kalem, 1))
const order = { id: 7, created_at: '2026-12-22T10:00:00Z', items: full.items, total: 1, total_text: 'toplam' }

const sent = (fetch: ReturnType<typeof fakeApi>, request: string) =>
  fetch.mock.calls.filter(([url, init]) => `${init?.method} ${url}` === request).map(([, init]) => init?.body && JSON.parse(String(init.body)))

const row = async (name: string) => within((await screen.findByText(name)).closest('tr')!)
const orderButton = () => screen.findByRole('button', { name: 'Siparişi ver' })

async function setQuantity(name: string, quantity: string) {
  const field = (await row(name)).getByRole('textbox', { name: 'Adet' })
  await userEvent.clear(field)
  await userEvent.type(field, quantity)
}

test('shows what is in the cart, with the amounts of the API', async () => {
  fakeApi({ [CART]: json(full) })
  open('/sepet', fakeAuth(ayse))
  const shirt = await row('Tişört')
  expect(shirt.getByText('199,99 TL')).toBeVisible()
  expect(shirt.getByText('2 x 199,99 TL')).toBeVisible()
  expect(shirt.getByRole('textbox', { name: 'Adet' })).toHaveValue('2')
  expect((await row('Kalem')).getByText('1 x 15,00 TL')).toBeVisible()
  expect(screen.getByText('Ara toplam (3 ürün)')).toBeVisible()
  expect(screen.getAllByText('toplam')).toHaveLength(2)
})

test('an empty cart says so', async () => {
  fakeApi({ [CART]: json(cart()) })
  open('/sepet', fakeAuth(ayse))
  expect(await screen.findByText('Sepetin boş')).toBeVisible()
  expect(screen.getByRole('link', { name: 'Ürünlere bak' })).toHaveAttribute('href', '/')
  expect(screen.queryByRole('button', { name: 'Siparişi ver' })).not.toBeInTheDocument()
})

test('says that it is loading, and offers to try again after a failure', async () => {
  const answers = { [CART]: text('internal server error', 500) }
  fakeApi(answers)
  open('/sepet', fakeAuth(ayse))
  expect(screen.getByRole('status', { name: 'Yükleniyor' })).toBeInTheDocument()
  expect(await screen.findByRole('alert')).toHaveTextContent('Bir şeyler ters gitti, tekrar dene')
  answers[CART] = json(full)
  await userEvent.click(screen.getByRole('button', { name: 'Tekrar dene' }))
  expect(await row('Tişört')).toBeTruthy()
})

test('is read again each time the page opens', async () => {
  const answers = { 'GET /api/products': json(page(tisort)), [CART]: json(full) }
  fakeApi(answers)
  open('/', fakeAuth(ayse))
  const link = await screen.findByRole('link', { name: 'Sepet, 3 ürün' })
  answers[CART] = json(cart(item(tisort, 9)))
  await userEvent.click(link)
  expect(await screen.findByRole('link', { name: 'Sepet, 9 ürün' })).toBeVisible()
})

test('changes a quantity', async () => {
  const fetch = fakeApi({ [CART]: json(full), [SET]: json(cart(item(tisort, 3), item(kalem, 1))) })
  open('/sepet', fakeAuth(ayse))
  await userEvent.click((await row('Tişört')).getByRole('button', { name: 'Artır' }))
  expect(await screen.findByText('3 x 199,99 TL')).toBeVisible()
  expect(screen.getByRole('link', { name: 'Sepet, 4 ürün' })).toBeVisible()
  expect(sent(fetch, SET)).toEqual([{ quantity: 3 }])
})

test('quick clicks are all counted', async () => {
  const answers: ((response: Response) => void)[] = []
  const fetch = fakeApi({ [CART]: json(full), [SET]: () => new Promise((resolve) => answers.push(resolve)) })
  open('/sepet', fakeAuth(ayse))
  const more = (await row('Tişört')).getByRole('button', { name: 'Artır' })
  await userEvent.click(more)
  await userEvent.click(more)
  expect((await row('Tişört')).getByRole('textbox', { name: 'Adet' })).toHaveValue('4')
  await waitFor(() => expect(answers).toHaveLength(1)) // the second waits for the first
  await act(async () => answers[0](Response.json(cart(item(tisort, 3), item(kalem, 1)))))
  await waitFor(() => expect(answers).toHaveLength(2))
  await act(async () => answers[1](Response.json(cart(item(tisort, 4), item(kalem, 1)))))
  expect(await screen.findByText('4 x 199,99 TL')).toBeVisible()
  expect(sent(fetch, SET)).toEqual([{ quantity: 3 }, { quantity: 4 }])
})

test('takes a product out', async () => {
  fakeApi({ [CART]: json(full), 'DELETE /api/cart/items/1': json(cart(item(kalem, 1))) })
  open('/sepet', fakeAuth(ayse))
  await userEvent.click(await screen.findByRole('button', { name: 'Tişört ürününü çıkar' }))
  await waitFor(() => expect(screen.queryByText('Tişört')).not.toBeInTheDocument())
  expect(screen.getByRole('link', { name: 'Sepet, 1 ürün' })).toBeVisible()
})

test('a quantity over the stock is refused, and the row is marked', async () => {
  fakeApi({ [CART]: json(full), [SET]: text('not enough stock: Tişört', 409) })
  open('/sepet', fakeAuth(ayse))
  await setQuantity('Tişört', '50{Enter}')
  expect(await screen.findByRole('alert')).toHaveTextContent('Stok yetersiz: Tişört')
  const shirt = await row('Tişört')
  expect(shirt.getByText('Stok yetersiz')).toBeVisible()
  expect(shirt.getByRole('textbox', { name: 'Adet' })).toHaveValue('2')
  expect(shirt.getByRole('textbox', { name: 'Adet' })).toBeInvalid()
  expect((await row('Kalem')).queryByText('Stok yetersiz')).not.toBeInTheDocument()
})

test('an order without enough stock changes nothing, and passes after the quantity is lowered', async () => {
  const answers = { [CART]: json(full), [ORDER]: text('not enough stock: Tişört', 409), [SET]: json(cart(item(tisort, 1), item(kalem, 1))), 'GET /api/orders': json([order]) }
  fakeApi(answers)
  open('/sepet', fakeAuth(ayse))
  await userEvent.click(await orderButton())
  expect(await screen.findByRole('alert')).toHaveTextContent('Stok yetersiz: Tişört')
  expect((await row('Tişört')).getByText('Stok yetersiz')).toBeVisible()
  expect(screen.getByText('2 x 199,99 TL')).toBeVisible()

  await userEvent.click((await row('Tişört')).getByRole('button', { name: 'Azalt' }))
  await waitFor(() => expect(screen.queryByRole('alert')).not.toBeInTheDocument())
  answers[ORDER] = json(order, 201)
  await userEvent.click(await orderButton())
  expect(await screen.findByRole('heading', { name: 'Siparişlerim' })).toBeVisible()
})

test('ordering empties the cart, and a double click orders once', async () => {
  let answer: (response: Response) => void = () => {}
  const fetch = fakeApi({ [CART]: json(full), [ORDER]: () => new Promise((resolve) => (answer = resolve)), 'GET /api/orders': json([order]) })
  open('/sepet', fakeAuth(ayse))
  await userEvent.dblClick(await orderButton())
  await waitFor(() => expect(sent(fetch, ORDER)).toHaveLength(1))
  await act(async () => answer(Response.json(order, { status: 201 })))
  expect(await screen.findByRole('heading', { name: 'Siparişlerim' })).toBeVisible()
  expect(screen.getByRole('link', { name: 'Sepet' })).toBeVisible()
  expect(sent(fetch, ORDER)).toHaveLength(1)
})

test.each([
  ['refused', text('not enough stock: Tişört', 409)],
  ['accepted', json(cart(item(tisort, 50), item(kalem, 1)))],
])('pressing the order button while a typed quantity is %s orders nothing yet', async (_, answer) => {
  const fetch = fakeApi({ [CART]: json(full), [SET]: answer, [ORDER]: json(order, 201), 'GET /api/orders': json([order]) })
  open('/sepet', fakeAuth(ayse))
  await setQuantity('Tişört', '50')
  await userEvent.click(await orderButton()) // leaves the field first, which sends the quantity
  await waitFor(() => expect(sent(fetch, SET)).toEqual([{ quantity: 50 }]))
  await waitFor(async () => expect(await orderButton()).toBeEnabled())
  expect(sent(fetch, ORDER)).toEqual([])
  await userEvent.click(await orderButton())
  await waitFor(() => expect(sent(fetch, ORDER)).toHaveLength(1))
})

test('shows the cart as it is now when it was changed elsewhere', async () => {
  const answers = { [CART]: json(full), 'DELETE /api/cart/items/1': text('product is not in the cart', 404) }
  fakeApi(answers)
  open('/sepet', fakeAuth(ayse))
  const remove = await screen.findByRole('button', { name: 'Tişört ürününü çıkar' })
  answers[CART] = json(cart(item(defter, 1)))
  await userEvent.click(remove)
  expect(await screen.findByRole('alert')).toHaveTextContent('Bu ürün artık sepetinde değil')
  expect(await row('Defter')).toBeTruthy()
  expect(screen.queryByText('Tişört')).not.toBeInTheDocument()
})

test('an order whose answer was lost is not hidden from the customer', async () => {
  const answers = { [CART]: json(full), [ORDER]: text('cart is empty', 400) }
  fakeApi(answers)
  open('/sepet', fakeAuth(ayse))
  const button = await orderButton()
  answers[CART] = json(cart())
  await userEvent.click(button)
  expect(await screen.findByRole('alert')).toHaveTextContent('Az önce sipariş verdiysen Siparişlerim sayfasındadır')
  expect(await screen.findByText('Sepetin boş')).toBeVisible()
})

test('asks for login when the session has ended', async () => {
  fakeApi({ [CART]: json(full), [ORDER]: json(order, 201) })
  const auth = fakeAuth(ayse)
  open('/sepet', auth)
  const button = await orderButton()
  auth.token.mockImplementationOnce(async () => {
    auth.endSession()
    return undefined
  })
  await userEvent.click(button)
  await finishLogin()
  expect(await row('Tişört')).toBeTruthy()
  expect(screen.queryByRole('alert')).not.toBeInTheDocument()
})
