const MAX = 100_000_000 // kuruş, the API's limit

/** Reads a price that is written the Turkish way, 1.999,90. The digits are put together as kuruş, so there is never a fraction. */
export function parsePrice(typed: string): { price: number } | { problem: string } {
  const text = typed.trim()
  if (!text) return { problem: 'Fiyatı yaz' }
  if (/^\d+\.\d{1,2}$/.test(text)) return { problem: `Kuruşu virgülle yaz: ${text.replace('.', ',')}` }
  const [, lira, kurus = ''] = /^(\d+|\d{1,3}(?:\.\d{3})+)(?:,(\d{1,2}))?$/.exec(text) ?? []
  if (!lira) return { problem: 'Fiyatı 1999,90 gibi yaz' }
  const price = Number(lira.replaceAll('.', '') + kurus.padEnd(2, '0'))
  return price >= 1 && price <= MAX ? { price } : { problem: 'Fiyat 0,01 ile 1.000.000 TL arasında olmalı' }
}

/** The price_text of the API as it is put into a box. */
export const priceInput = (priceText: string) => priceText.replace(/ TL$/, '')
