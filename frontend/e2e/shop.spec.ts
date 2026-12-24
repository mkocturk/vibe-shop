import { fileURLToPath } from 'node:url'
import { expect, test, type Locator } from '@playwright/test'
import { logs } from './compose.ts'

const file = (path: string) => fileURLToPath(new URL(path, import.meta.url))
const mugPhoto = file('../src/assets/kupa.webp')
const notebookPhoto = file('../../backend/internal/store/photos/defter.webp')

/** The address of a photo that comes from the API and could be opened. */
async function photoIn(place: Locator) {
  const photo = place.locator('img[src^="/api/products/"]')
  await expect.poll(() => photo.evaluate((img: HTMLImageElement) => img.complete && img.naturalWidth > 0)).toBe(true)
  return photo.getAttribute('src')
}

test('a new customer shops, and an admin sends the order and changes the products', async ({ page, browser }) => {
  const username = 'musteri-1'
  const password = 'e2e-parolasi-1'
  const menu = page.getByRole('banner')
  const context = await browser.newContext() // of the admin
  const admin = await context.newPage()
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

  await test.step('an admin sees who ordered and where it goes, and marks it as shipped', async () => {
    const adminLogin = admin.frameLocator('iframe[title="Giriş formu"]')
    await admin.goto('/')
    await admin.getByRole('button', { name: 'Giriş yap' }).click()
    await adminLogin.getByLabel('Kullanıcı adı').fill('admin') // the account in .env.example
    await adminLogin.locator('#password').fill('admin1234')
    await adminLogin.getByRole('button', { name: 'Giriş yap' }).click()
    await admin.getByRole('link', { name: 'Yönetim' }).click()
    await expect(admin.getByRole('row', { name: /#1 / })).toContainText(username)
    const order = admin.getByRole('region', { name: 'Sipariş #1' })
    for (const text of [username, 'Ayşe Yılmaz', '0555 000 00 00', 'Örnek Sokak No: 1 Daire: 2', 'Kadıköy / İstanbul']) {
      await expect(order).toContainText(text)
    }
    await order.getByRole('radio', { name: 'Kargoya verildi' }).check()
    await order.getByRole('button', { name: 'Kaydet' }).click()
    await expect(admin.getByRole('row', { name: /#1 / })).toContainText('Kargoya verildi')
  })

  await test.step('the customer sees it after a reload, and no way to the admin page', async () => {
    const current = page.getByRole('region', { name: 'Sipariş #1' }).locator('[aria-current="step"]')
    await expect(current).toContainText('Sipariş alındı')
    await page.reload()
    await expect(current).toContainText('Kargoya verildi')
    await expect(menu.getByRole('link', { name: 'Yönetim' })).toHaveCount(0)
  })

  await test.step('the admin adds a category and a product in it', async () => {
    await admin.getByRole('link', { name: 'Kategoriler' }).click()
    await admin.getByRole('button', { name: 'Yeni kategori' }).click()
    await admin.getByRole('textbox', { name: 'Ad' }).fill('Oyuncak')
    await admin.getByRole('button', { name: 'Kaydet' }).click()
    await expect(admin.getByRole('row', { name: /^Oyuncak 0/ })).toBeVisible()

    await admin.getByRole('link', { name: 'Ürünler' }).click()
    await admin.getByRole('button', { name: 'Yeni ürün' }).click()
    await admin.getByRole('textbox', { name: 'Ad' }).fill('Araba')
    await admin.getByRole('combobox', { name: 'Kategori' }).selectOption('Oyuncak')
    await admin.getByRole('textbox', { name: 'Fiyat (TL)' }).fill('1.249,90')
    await admin.getByRole('textbox', { name: 'Stok' }).fill('3')
    await admin.locator('input[type=file]').setInputFiles(mugPhoto)
    await expect(admin.getByRole('button', { name: 'Değiştir' })).toBeVisible()
    await admin.getByRole('button', { name: 'Kaydet' }).click()
    await expect(admin.getByText('Kaydedildi')).toBeVisible()
    await expect(admin.getByRole('row', { name: /Araba Oyuncak 1\.249,90 TL 3 Stokta/ })).toBeVisible()
  })

  let firstPhoto: string | null

  await test.step('the customer finds it with its photo in the new category and buys two', async () => {
    await page.goto('/')
    await page.getByRole('link', { name: 'Oyuncak' }).click()
    firstPhoto = await photoIn(page.getByRole('listitem').filter({ hasText: 'Araba' }))
    await page.getByRole('link', { name: 'Araba' }).click()
    await page.getByRole('button', { name: 'Artır' }).click()
    await page.getByRole('main').getByRole('button', { name: 'Sepete ekle' }).click()
    await expect(page.getByText('Sepete eklendi')).toBeVisible()
    await menu.getByRole('link', { name: 'Sepet, 2 ürün' }).click()
    expect(await photoIn(page.getByRole('row', { name: /Araba/ }))).toBe(firstPhoto)
    await page.getByRole('button', { name: 'Siparişi ver' }).click() // the delivery details are those of the last order
    await expect(page.getByRole('region', { name: 'Sipariş #2' })).toContainText('2.499,80 TL')
    expect(await photoIn(page.getByRole('region', { name: 'Sipariş #2' }))).toBe(firstPhoto)
  })

  await test.step('the admin, whose form was open meanwhile, is told so before the stock changes', async () => {
    await admin.getByRole('textbox', { name: 'Stok' }).fill('10')
    await admin.getByRole('button', { name: 'Kaydet' }).click()
    await expect(admin.getByText('Stok bu arada 1 oldu. Kontrol edip yeniden kaydet.')).toBeVisible()
    await expect(admin.getByRole('row', { name: /Araba .* 1 Stokta/ })).toBeVisible()
    await admin.getByRole('button', { name: 'Kaydet' }).click()
    await expect(admin.getByRole('row', { name: /Araba .* 10 Stokta/ })).toBeVisible()
  })

  await test.step('the admin changes the photo and then removes it, and the customer sees that after a reload', async () => {
    const order = page.getByRole('region', { name: 'Sipariş #2' })
    await admin.locator('input[type=file]').setInputFiles(notebookPhoto)
    await expect(admin.getByRole('group', { name: 'Fotoğraf' }).locator('img[src^="blob:"]')).toBeVisible()
    await admin.getByRole('button', { name: 'Kaydet' }).click()
    await expect(admin.getByText('Kaydedildi')).toBeVisible()
    await page.reload()
    expect(await photoIn(order)).not.toBe(firstPhoto)

    await admin.getByRole('button', { name: 'Kaldır' }).click()
    await admin.getByRole('button', { name: 'Kaydet' }).click()
    await expect(admin.getByText('Kaydedildi')).toBeVisible()
    await page.reload()
    await expect(order).toContainText('Araba')
    await expect(order.locator('img')).toHaveCount(0)
  })

  await test.step('the customer cancels that order, and both products are back in stock', async () => {
    const order = page.getByRole('region', { name: 'Sipariş #2' })
    await order.getByRole('button', { name: 'Siparişi iptal et' }).click()
    const dialog = page.getByRole('dialog', { name: 'Sipariş #2 iptal edilsin mi?' })
    await dialog.getByRole('radio', { name: 'Diğer' }).check()
    await dialog.getByRole('textbox').fill('Hediye olacaktı')
    await dialog.getByRole('button', { name: 'Siparişi iptal et' }).click()
    await expect(order).toContainText('Sen iptal ettin')
    await expect(order.getByRole('button', { name: 'Siparişi iptal et' })).toHaveCount(0)
    await admin.reload()
    await expect(admin.getByRole('row', { name: /Araba .* 12 Stokta/ })).toBeVisible()
    await expect(admin.getByRole('row', { name: /Tişört .* 98 Stokta/ })).toBeVisible()
  })

  await test.step('the admin cancels the delivered order, and only the shirt that is not broken is back in stock', async () => {
    await admin.getByRole('link', { name: 'Siparişler' }).click()
    await expect(admin.getByRole('region', { name: 'Sipariş #2' })).toContainText('Nedeni: Diğer (Hediye olacaktı)')
    await admin.getByRole('button', { name: 'Sipariş #1' }).click()
    const order = admin.getByRole('region', { name: 'Sipariş #1' })
    await order.getByRole('radio', { name: 'Teslim edildi' }).check()
    await order.getByRole('button', { name: 'Kaydet' }).click()
    await expect(admin.getByRole('row', { name: /#1 / })).toContainText('Teslim edildi')
    await order.getByRole('button', { name: 'Siparişi iptal et' }).click()
    const dialog = admin.getByRole('dialog', { name: 'Sipariş #1 iptal edilsin mi?' })
    await dialog.getByRole('spinbutton', { name: 'Stoka uygun' }).fill('1')
    await dialog.getByRole('button', { name: 'Siparişi iptal et' }).click()
    await expect(dialog.getByText('Bir neden seç')).toBeVisible()
    await dialog.getByRole('combobox', { name: 'Neden uygun değil?' }).selectOption('Kırık ya da hasarlı')
    await dialog.getByRole('button', { name: 'Siparişi iptal et' }).click()
    await expect(order).toContainText('1 adet stoka döndü, 1 adet: Kırık ya da hasarlı')
    await expect(admin.getByRole('row', { name: /#1 / })).toContainText('İptal edildi')
    await admin.getByRole('link', { name: 'Ürünler' }).click()
    await expect(admin.getByRole('row', { name: /Tişört .* 99 Stokta/ })).toBeVisible()
  })

  await test.step('the customer sees that the shop cancelled it, but not what was broken', async () => {
    await page.reload()
    await page.getByRole('button', { name: /^Sipariş #1/ }).click()
    await expect(page.getByRole('region', { name: 'Sipariş #1' })).toContainText('Mağaza iptal etti')
    await expect(page.getByText('Kırık')).toHaveCount(0)
  })

  await test.step('the admin deletes the product, and the customer still has the order', async () => {
    await admin.getByRole('button', { name: 'Sil: Araba' }).click()
    await admin.getByRole('dialog', { name: 'Araba silinsin mi?' }).getByRole('button', { name: 'Sil' }).click()
    await expect(admin.getByRole('row', { name: /Araba/ })).toHaveCount(0)
    await page.reload()
    await expect(page.getByRole('region', { name: 'Sipariş #2' })).toContainText('2.499,80 TL')
    await page.goto('/?ara=araba')
    await expect(page.getByText('"araba" için ürün bulunamadı')).toBeVisible()
    await context.close()
  })

  await test.step('no token is stored in the browser or written to a log', async () => {
    const stored = await page.evaluate(() => JSON.stringify([{ ...localStorage }, { ...sessionStorage }]))
    expect(stored).not.toContain('eyJ') // every token begins with this
    const written = logs()
    expect(written).toContain('listening on :8080')
    expect(written.includes('eyJ'), 'a token is in the logs').toBe(false)
    expect(written.includes(password), 'the password is in the logs').toBe(false)
    for (const text of ['Yılmaz', '05550000000', '0555 000', 'Kadıköy', 'Örnek Sokak', 'Hediye olacaktı']) {
      expect(written.includes(text), `${text} is in the logs`).toBe(false)
    }
  })

  await test.step('logs out, also from Keycloak', async () => {
    await menu.getByRole('button', { name: 'Çıkış yap' }).click()
    await expect(menu.getByRole('button', { name: 'Giriş yap' })).toBeVisible()
    await page.goto('/siparisler')
    await expect(loginForm.getByLabel('Kullanıcı adı')).toBeVisible()
  })
})
