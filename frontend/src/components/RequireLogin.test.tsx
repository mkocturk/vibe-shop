import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test } from 'vitest'
import { ayse, fakeApi, fakeAuth, json, open, tisort } from '@/test/helpers'

const products = { 'GET /api/products': json([tisort]) }

test('a page that needs login goes straight to Keycloak and is returned to', () => {
  fakeApi(products)
  const auth = fakeAuth()
  open('/siparisler?sayfa=2', auth)
  expect(auth.login).toHaveBeenCalledWith('/siparisler?sayfa=2')
  // The browser's back button must not lead back to a page that sends to Keycloak again.
  expect(screen.getByRole('heading', { name: 'Yeni sezon ürünleri' })).toBeVisible()
})

test('someone logged in sees the page', () => {
  const auth = fakeAuth(ayse)
  open('/siparisler', auth)
  expect(screen.getByRole('heading', { name: 'Siparişlerim' })).toBeVisible()
  expect(auth.login).not.toHaveBeenCalled()
})

test('while the session is being looked up nothing is decided yet', () => {
  const auth = fakeAuth({ status: 'loading' })
  open('/sepet', auth)
  expect(screen.getByRole('status', { name: 'Yükleniyor' })).toBeInTheDocument()
  expect(auth.login).not.toHaveBeenCalled()
})

test('the menu leads to Keycloak and back to the same page', async () => {
  const auth = fakeAuth()
  open('/yok', auth)
  await userEvent.click(screen.getByRole('button', { name: 'Giriş yap' }))
  expect(auth.login).toHaveBeenCalledWith('/yok')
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
  expect(screen.getByRole('button', { name: 'Tekrar dene' })).toBeVisible()
  expect(auth.login).not.toHaveBeenCalled()
})
