import { act, fireEvent, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test } from 'vitest'
import { ayse, fakeApi, fakeAuth, json, open, page, tisort } from '@/test/helpers'

const products = { 'GET /api/products': json(page(tisort)) }
const loginFrame = () => screen.findByTitle<HTMLIFrameElement>('Giriş formu')

/** What silent-check-sso.html does when Keycloak comes back to it. */
const finishLogin = (source: Window | null, origin = location.origin) =>
  act(async () => {
    fireEvent(window, new MessageEvent('message', { source, origin, data: location.origin + '/silent-check-sso.html#code=1' }))
  })

test('the menu opens the login form over the page', async () => {
  fakeApi(products)
  open('/', fakeAuth())
  await userEvent.click(screen.getByRole('button', { name: 'Giriş yap' }))
  expect((await loginFrame()).getAttribute('src')).toBe('/auth/login-form')
  expect(screen.getByText('Yeni sezon ürünleri')).toBeInTheDocument()

  await finishLogin((await loginFrame()).contentWindow)
  expect(await screen.findByText('ayse')).toBeVisible()
  await waitFor(() => expect(screen.queryByTitle('Giriş formu')).not.toBeInTheDocument())
})

test('a page that needs login asks for it, and opens after it', async () => {
  open('/siparisler', fakeAuth())
  await finishLogin((await loginFrame()).contentWindow)
  expect(await screen.findByRole('heading', { name: 'Siparişlerim' })).toBeVisible()
})

test('closing the form leaves a way to open it again', async () => {
  open('/sepet', fakeAuth())
  await loginFrame()
  await userEvent.keyboard('{Escape}')
  await waitFor(() => expect(screen.queryByTitle('Giriş formu')).not.toBeInTheDocument())
  expect(screen.getByText('Bu sayfayı görmek için giriş yap')).toBeVisible()
  await userEvent.click(pageButton('Giriş yap'))
  expect(await loginFrame()).toBeInTheDocument()
})

const pageButton = (name: string) =>
  screen.getAllByRole('button', { name }).find((button) => button.closest('main')) as HTMLElement

test('the form is ready to type in, and Escape inside it closes it', async () => {
  const auth = fakeAuth()
  auth.loginUrl.mockResolvedValue('about:blank') // jsdom loads no other address
  open('/sepet', auth)
  const frame = await loginFrame()
  await waitFor(() => expect(frame.contentDocument?.body).toBeTruthy())
  const form = frame.contentDocument!
  form.body.innerHTML = '<input id="username" />'
  fireEvent.load(frame)
  expect(form.activeElement).toHaveAttribute('id', 'username')
  fireEvent.keyDown(form.activeElement!, { key: 'Escape' })
  await waitFor(() => expect(screen.queryByTitle('Giriş formu')).not.toBeInTheDocument())
})

test('messages from anywhere else do not end the login', async () => {
  const auth = fakeAuth()
  open('/sepet', auth)
  const frame = await loginFrame()
  await finishLogin(window)
  await finishLogin(frame.contentWindow, 'https://kotu.example')
  expect(auth.refresh).not.toHaveBeenCalled()
  expect(frame).toBeInTheDocument()
})

test('says so when Keycloak stops answering before the form opens', async () => {
  const auth = fakeAuth()
  auth.loginUrl.mockRejectedValueOnce(new Error('Keycloak is down'))
  open('/sepet', auth)
  expect(await screen.findByRole('alert')).toHaveTextContent('Giriş şu an yapılamıyor')
  await userEvent.click(screen.getByRole('button', { name: 'Tekrar dene' }))
  expect(await loginFrame()).toBeInTheDocument()
})

test('someone logged in sees the page', () => {
  open('/siparisler', fakeAuth(ayse))
  expect(screen.getByRole('heading', { name: 'Siparişlerim' })).toBeVisible()
  expect(screen.queryByTitle('Giriş formu')).not.toBeInTheDocument()
})

test('while the session is being looked up nothing is decided yet', () => {
  const auth = fakeAuth({ status: 'loading' })
  open('/sepet', auth)
  expect(screen.getByRole('status', { name: 'Yükleniyor' })).toBeInTheDocument()
  expect(auth.loginUrl).not.toHaveBeenCalled()
})

test('the menu shows who is logged in and logs them out', async () => {
  fakeApi(products)
  const auth = fakeAuth(ayse)
  open('/', auth)
  expect(screen.getByText('ayse')).toBeVisible()
  expect(screen.queryByRole('button', { name: 'Giriş yap' })).not.toBeInTheDocument()
  await userEvent.click(screen.getByRole('button', { name: 'Çıkış yap' }))
  expect(auth.logout).toHaveBeenCalled()
})

test('without Keycloak products are shown and only login fails', async () => {
  fakeApi(products)
  const page = open('/', fakeAuth({ status: 'unavailable' }))
  expect(await screen.findByRole('heading', { name: 'Tişört' })).toBeVisible()
  expect(screen.getByRole('button', { name: 'Giriş yap' })).toBeDisabled()
  page.unmount()

  const auth = fakeAuth({ status: 'unavailable' })
  open('/sepet', auth)
  expect(screen.getByRole('alert')).toHaveTextContent('Giriş şu an yapılamıyor')
  await userEvent.click(screen.getByRole('button', { name: 'Tekrar dene' }))
  expect(await screen.findByRole('heading', { name: 'Sepetim' })).toBeVisible()
})
