import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test } from 'vitest'
import { ayse, fakeApi, fakeAuth, json, open, tisort } from '@/test/helpers'

const products = { 'GET /api/products': json([tisort]) }

test('a page that needs login asks for it and is returned to', async () => {
  const auth = fakeAuth()
  open('/siparisler', auth)
  expect(screen.getByRole('heading', { name: 'Hoş geldin' })).toBeVisible()
  await userEvent.click(screen.getByRole('button', { name: 'Giriş yap' }))
  expect(auth.login).toHaveBeenCalledWith('/siparisler')
  await userEvent.click(screen.getByRole('button', { name: 'Hesap oluştur' }))
  expect(auth.register).toHaveBeenCalledWith('/siparisler')
})

test('the login page returns to the start by default, and never to another site', async () => {
  for (const address of [
    '/giris',
    '/giris?donus=https://kotu.example',
    '/giris?donus=//kotu.example/x',
    '/giris?donus=/%5Ckotu.example',
    '/giris?donus=/.//kotu.example',
    '/giris?donus=javascript:alert(1)',
    '/giris?donus=/giris',
  ]) {
    const auth = fakeAuth()
    const page = open(address, auth)
    await userEvent.click(screen.getByRole('button', { name: 'Giriş yap' }))
    expect(auth.login, address).toHaveBeenCalledWith('/')
    page.unmount()
  }
})

test('products can be seen without login', async () => {
  fakeApi(products)
  open('/giris')
  await userEvent.click(screen.getByRole('link', { name: 'Giriş yapmadan ürünlere göz at' }))
  expect(await screen.findByRole('heading', { name: 'Tişört' })).toBeVisible()
})

test('someone logged in goes past the login page', () => {
  fakeApi(products)
  open('/giris?donus=/siparisler', fakeAuth(ayse))
  expect(screen.getByRole('heading', { name: 'Siparişlerim' })).toBeVisible()
})

test('the menu shows who is logged in and logs them out', async () => {
  fakeApi(products)
  const auth = fakeAuth(ayse)
  open('/', auth)
  expect(screen.getByText('ayse')).toBeVisible()
  expect(screen.queryByRole('link', { name: 'Giriş yap' })).not.toBeInTheDocument()
  await userEvent.click(screen.getByRole('button', { name: 'Çıkış yap' }))
  expect(auth.logout).toHaveBeenCalled()
})

test('the menu leads to login and back to the same page', async () => {
  fakeApi(products)
  const auth = fakeAuth()
  open('/yok', auth)
  await userEvent.click(screen.getByRole('link', { name: 'Giriş yap' }))
  await userEvent.click(screen.getByRole('button', { name: 'Giriş yap' }))
  expect(auth.login).toHaveBeenCalledWith('/yok')
})

test('while the session is being looked up nothing is decided yet', () => {
  open('/sepet', fakeAuth({ status: 'loading' }))
  expect(screen.getByRole('status', { name: 'Yükleniyor' })).toBeInTheDocument()
  expect(screen.queryByText('Hoş geldin')).not.toBeInTheDocument()
})

test('without Keycloak products are shown and only login fails', async () => {
  fakeApi(products)
  const page = open('/', fakeAuth({ status: 'unavailable' }))
  expect(await screen.findByRole('heading', { name: 'Tişört' })).toBeVisible()
  page.unmount()

  open('/sepet', fakeAuth({ status: 'unavailable' }))
  expect(screen.getByRole('alert')).toHaveTextContent('Giriş şu an yapılamıyor')
  expect(screen.queryByRole('button', { name: 'Giriş yap' })).not.toBeInTheDocument()
  expect(screen.getByRole('button', { name: 'Tekrar dene' })).toBeVisible()
})
