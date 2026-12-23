import { expect, test } from '@playwright/test'
import { logs } from './compose.ts'

test('a new customer shops from the first visit to logging out', async ({ page }) => {
  const username = 'musteri-1'
  const password = 'e2e-parolasi-1'
  const menu = page.getByRole('banner')
  const loginForm = page.frameLocator('iframe[title="Giriş formu"]')

  await test.step('chooses a category, searches, adds two shirts without being logged in, and registers', async () => {
    await page.goto('/')
    await page.getByRole('link', { name: 'Giyim' }).click()
    await expect(page).toHaveURL('/?kategori=1')
    await expect(page.getByRole('heading', { level: 3 })).toHaveText(['Tişört'])
    await page.getByRole('link', { name: 'Tümü' }).click()
    await expect(page.getByRole('heading', { level: 3 })).toHaveText(['Defter', 'Kupa', 'Tişört'])
    await page.getByRole('searchbox', { name: 'Ürün ara' }).fill('tisort')
    await expect(page).toHaveURL('/?ara=tisort')
    await expect(page.getByRole('heading', { level: 3 })).toHaveText(['Tişört'])
    await page.getByRole('link', { name: 'Tişört' }).click()
    await page.getByRole('button', { name: 'Artır' }).click()
    await page.getByRole('main').getByRole('button', { name: 'Sepete ekle' }).click()
    await loginForm.getByRole('link', { name: 'Hesap oluştur' }).click()
    await expect(loginForm.locator('#password-confirm')).toBeVisible() // the login form has the other fields too
    await loginForm.getByLabel('Kullanıcı adı').fill(username)
    await loginForm.locator('#password').fill(password)
    await loginForm.locator('#password-confirm').fill(password)
    await loginForm.getByRole('button', { name: 'Hesap oluştur' }).click()
  })

  await test.step('the shirts are in the cart once, also after a reload', async () => {
    await expect(page.getByText('Sepete eklendi')).toBeVisible()
    await expect(menu.getByText(username)).toBeVisible()
    await page.reload()
    await menu.getByRole('link', { name: 'Sepet, 2 ürün' }).click()
    const shirt = page.getByRole('row', { name: /Tişört/ })
    await expect(shirt.getByLabel('Adet')).toHaveValue('2')
    await expect(shirt.getByText('399,98 TL')).toBeVisible()
  })

  await test.step('fills in the delivery details and orders them', async () => {
    await page.getByRole('button', { name: 'Siparişi ver' }).click()
    await expect(page.getByRole('textbox', { name: 'Ad soyad' })).toBeFocused()
    await expect(page.getByText('Ad soyadı yaz')).toBeVisible()
    await page.getByRole('textbox', { name: 'Ad soyad' }).fill('Ayşe Yılmaz')
    await page.getByRole('textbox', { name: 'Telefon' }).fill('0555 000 00 00')
    await page.getByRole('textbox', { name: 'İl', exact: true }).fill('İstanbul')
    await page.getByRole('textbox', { name: 'İlçe' }).fill('Kadıköy')
    await page.getByRole('textbox', { name: 'Açık adres' }).fill('Örnek Sokak No: 1 Daire: 2')
    await page.getByRole('button', { name: 'Siparişi ver' }).click()
    await expect(page).toHaveURL('/siparisler')
    await expect(page.getByRole('region', { name: 'Sipariş #1' })).toContainText('2 adet')
    await expect(menu.getByRole('link', { name: 'Sepet', exact: true })).toBeVisible()
  })

  await test.step('is still logged in after a reload', async () => {
    await page.reload()
    await expect(menu.getByText(username)).toBeVisible()
    await expect(page.getByRole('region', { name: 'Sipariş #1' })).toContainText('399,98 TL')
  })

  await test.step('no token is stored in the browser or written to a log', async () => {
    const stored = await page.evaluate(() => JSON.stringify([{ ...localStorage }, { ...sessionStorage }]))
    expect(stored).not.toContain('eyJ') // every token begins with this
    const written = logs()
    expect(written).toContain('listening on :8080')
    expect(written.includes('eyJ'), 'a token is in the logs').toBe(false)
    expect(written.includes(password), 'the password is in the logs').toBe(false)
  })

  await test.step('logs out, also from Keycloak', async () => {
    await menu.getByRole('button', { name: 'Çıkış yap' }).click()
    await expect(menu.getByRole('button', { name: 'Giriş yap' })).toBeVisible()
    await page.goto('/siparisler')
    await expect(loginForm.getByLabel('Kullanıcı adı')).toBeVisible()
  })
})
