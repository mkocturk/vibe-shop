import { act, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test } from 'vitest'
import { ayse, cart, defter, fakeApi, fakeAuth, finishLogin, item, json, kalem, open, page, text, tisort } from '@/test/helpers'

const GET = 'GET /api/products/1'
const ADD = 'POST /api/cart/items'
const CART = 'GET /api/cart'

/** The bodies of the requests that add to the cart. */
const added = (fetch: ReturnType<typeof fakeApi>) =>
  fetch.mock.calls.filter(([url, init]) => init?.method === 'POST' && url === '/api/cart/items').map(([, init]) => JSON.parse(String(init?.body)))

const addButton = () => screen.findByRole('button', { name: 'Sepete ekle' })
const quantity = () => screen.getByRole<HTMLInputElement>('textbox', { name: 'Adet' })

test('shows the product, and is opened from the list', async () => {
  fakeApi({ 'GET /api/products': json(page(tisort)), [GET]: json(tisort) })
  open('/')
  await userEvent.click(await screen.findByRole('link', { name: 'Tişört' }))
  expect(await screen.findByRole('heading', { level: 1, name: 'Tişört' })).toBeVisible()
  expect(screen.getByText('199,99 TL')).toBeVisible()
  expect(screen.getByText('Stokta')).toBeVisible()
  expect(screen.getByRole('img', { name: 'Tişört' })).toHaveAttribute('src', tisort.photo_url)
})

test('a sold out product cannot be added', async () => {
  fakeApi({ 'GET /api/products/3': json(defter) })
  open('/urunler/3')
  expect(await screen.findByRole('button', { name: 'Stokta yok' })).toBeDisabled()
  expect(screen.getByText('Tükendi')).toBeVisible()
  expect(screen.queryByRole('textbox', { name: 'Adet' })).not.toBeInTheDocument()
})

test.each([
  ['/urunler/1', text('product not found', 404)],
  ['/urunler/abc', () => Promise.reject(new Error('must not be asked'))],
  ['/urunler/99999999999999999999', text('invalid id in URL', 400)],
])('%s says that there is no such product', async (path, answer) => {
  fakeApi({ [`GET /api${path.replace('urunler', 'products')}`]: answer })
  open(path)
  expect(await screen.findByRole('heading', { name: 'Ürün bulunamadı' })).toBeVisible()
})

test('says that it is loading, and offers to try again after a failure', async () => {
  const answers = { [GET]: text('internal server error', 500) }
  fakeApi(answers)
  open('/urunler/1')
  expect(screen.getByRole('status', { name: 'Yükleniyor' })).toBeInTheDocument()
  await screen.findByRole('alert')
  answers[GET] = json(tisort)
  await userEvent.click(screen.getByRole('button', { name: 'Tekrar dene' }))
  expect(await screen.findByRole('heading', { name: 'Tişört' })).toBeVisible()
})

test('the quantity stays between 1 and 100', async () => {
  fakeApi({ [GET]: json(tisort) })
  open('/urunler/1')
  await addButton()
  const less = screen.getByRole('button', { name: 'Azalt' })
  const more = screen.getByRole('button', { name: 'Artır' })
  expect(quantity()).toHaveValue('1')
  expect(less).toBeDisabled()
  await userEvent.click(more)
  expect(quantity()).toHaveValue('2')

  for (const [typed, want] of [['250', '100'], ['0', '1'], ['12', '12'], ['abc', '12'], ['', '12'], ['1.5', '12']]) {
    await userEvent.clear(quantity())
    if (typed) await userEvent.type(quantity(), typed)
    await userEvent.tab()
    expect(quantity(), typed).toHaveValue(want)
  }
  await userEvent.clear(quantity())
  await userEvent.type(quantity(), '100{Enter}')
  expect(more).toBeDisabled()
})

test('adds the chosen quantity and shows the new count in the menu', async () => {
  const fetch = fakeApi({ [GET]: json(tisort), [CART]: json(cart(item(kalem, 2))), [ADD]: json(cart(item(tisort, 5), item(kalem, 2))) })
  open('/urunler/1', fakeAuth(ayse))
  expect(await screen.findByRole('link', { name: 'Sepet, 2 ürün' })).toBeVisible()

  await userEvent.clear(quantity())
  await userEvent.type(quantity(), '5') // without leaving the field first
  await userEvent.click(await addButton())
  expect(await screen.findByText('Sepete eklendi')).toBeVisible()
  expect(screen.getByRole('link', { name: 'Sepet, 7 ürün' })).toBeVisible()
  expect(added(fetch)).toEqual([{ product_id: 1, quantity: 5 }])
  const init = fetch.mock.calls.find(([, init]) => init?.method === 'POST')![1]!
  expect(new Headers(init.headers).get('Authorization')).toBe('Bearer test-token')
})

test('the button in the list adds one', async () => {
  const fetch = fakeApi({ 'GET /api/products': json(page(tisort)), [CART]: json(cart()), [ADD]: json(cart(item(tisort, 1))) })
  open('/', fakeAuth(ayse))
  await userEvent.click(await addButton())
  expect(await screen.findByText('Sepete eklendi')).toBeVisible()
  expect(added(fetch)).toEqual([{ product_id: 1, quantity: 1 }])
})

test.each([
  [text('not enough stock: Tişört', 409), 'Stok yetersiz: Tişört'],
  [text('a cart can hold at most 100 of one product', 400), 'Bir üründen sepette en fazla 100 adet olabilir'],
  [text('product not found', 404), 'Bu ürün artık satılmıyor'],
  [text('internal server error', 500), 'Bir şeyler ters gitti, tekrar dene'],
  [text('log in first: the token is missing, invalid or expired', 401), 'Bir şeyler ters gitti, tekrar dene'],
  [() => Promise.reject(new TypeError('Failed to fetch')), 'Bir şeyler ters gitti, tekrar dene'],
])('says in Turkish why nothing was added (%#)', async (answer, message) => {
  fakeApi({ [GET]: json(tisort), [CART]: json(cart()), [ADD]: answer })
  open('/urunler/1', fakeAuth(ayse))
  await userEvent.click(await addButton())
  expect(await screen.findByRole('alert')).toHaveTextContent(message)
  expect(await addButton()).toBeEnabled()
  expect(screen.queryByTitle('Giriş formu')).not.toBeInTheDocument()
})

test('a double click adds once', async () => {
  let answer: (response: Response) => void = () => {}
  const fetch = fakeApi({ [GET]: json(tisort), [CART]: json(cart()), [ADD]: () => new Promise((resolve) => (answer = resolve)) })
  open('/urunler/1', fakeAuth(ayse))
  await userEvent.dblClick(await addButton())
  await waitFor(() => expect(added(fetch)).toHaveLength(1))
  await act(async () => answer(Response.json(cart(item(tisort, 1)))))
  expect(await screen.findByText('Sepete eklendi')).toBeVisible()
  expect(added(fetch)).toHaveLength(1)
})

test('without login it asks for it, and then adds once', async () => {
  const fetch = fakeApi({ [GET]: json(tisort), [CART]: json(cart()), [ADD]: json(cart(item(tisort, 2))) })
  open('/urunler/1', fakeAuth())
  await addButton()
  await userEvent.click(screen.getByRole('button', { name: 'Artır' }))
  await userEvent.click(await addButton())
  expect(added(fetch)).toEqual([])
  await finishLogin()
  expect(await screen.findByText('Sepete eklendi')).toBeVisible()
  expect(added(fetch)).toEqual([{ product_id: 1, quantity: 2 }])
})

test('asks for login again when the session has ended meanwhile, and then adds', async () => {
  const fetch = fakeApi({ [GET]: json(tisort), [CART]: json(cart()), [ADD]: json(cart(item(tisort, 1))) })
  const auth = fakeAuth(ayse)
  open('/urunler/1', auth)
  await addButton()
  auth.token.mockImplementationOnce(async () => {
    auth.endSession()
    return undefined
  })
  await userEvent.click(await addButton())
  await finishLogin()
  expect(await screen.findByText('Sepete eklendi')).toBeVisible()
  expect(added(fetch)).toHaveLength(1)
})

test('closing the login form gives the product up', async () => {
  const fetch = fakeApi({ [GET]: json(tisort), [CART]: json(cart()), [ADD]: json(cart(item(tisort, 1))) })
  open('/urunler/1', fakeAuth())
  await userEvent.click(await addButton())
  await screen.findByTitle('Giriş formu')
  await userEvent.keyboard('{Escape}')
  await waitFor(() => expect(screen.queryByTitle('Giriş formu')).not.toBeInTheDocument())

  await userEvent.click(screen.getByRole('button', { name: 'Giriş yap' }))
  await finishLogin()
  expect(await screen.findByText('ayse')).toBeVisible()
  expect(added(fetch)).toEqual([])
})
