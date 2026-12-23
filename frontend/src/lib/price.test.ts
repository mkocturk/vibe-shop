import { expect, test } from 'vitest'
import { parsePrice, priceInput } from '@/lib/price'

test.each([
  ['1999,90', 199990],
  ['1.999,90', 199990],
  ['1999', 199900],
  [' 45 ', 4500],
  ['19,5', 1950],
  ['0,01', 1],
  ['0,29', 29],
  ['1,15', 115],
  ['4,35', 435],
  ['8,20', 820],
  ['1.000.000', 100000000],
])('%s is %i kuruş', (text, price) => {
  expect(parsePrice(text)).toEqual({ price })
})

test.each([
  ['', 'Fiyatı yaz'],
  ['  ', 'Fiyatı yaz'],
  ['19.99', 'Kuruşu virgülle yaz: 19,99'],
  ['5.5', 'Kuruşu virgülle yaz: 5,5'],
  ['1,999.90', 'Fiyatı 1999,90 gibi yaz'],
  ['19,999', 'Fiyatı 1999,90 gibi yaz'],
  ['1.99.999', 'Fiyatı 1999,90 gibi yaz'],
  ['1999.900', 'Fiyatı 1999,90 gibi yaz'],
  ['-5', 'Fiyatı 1999,90 gibi yaz'],
  ['1e3', 'Fiyatı 1999,90 gibi yaz'],
  ['elli', 'Fiyatı 1999,90 gibi yaz'],
  ['0', 'Fiyat 0,01 ile 1.000.000 TL arasında olmalı'],
  ['0,00', 'Fiyat 0,01 ile 1.000.000 TL arasında olmalı'],
  ['1.000.000,01', 'Fiyat 0,01 ile 1.000.000 TL arasında olmalı'],
  ['9'.repeat(400), 'Fiyat 0,01 ile 1.000.000 TL arasında olmalı'],
])('"%s" is refused', (text, problem) => {
  expect(parsePrice(text)).toEqual({ problem })
})

test('the text of the API goes into the box and comes back as the same price', () => {
  expect(priceInput('1.999,90 TL')).toBe('1.999,90')
  expect(parsePrice(priceInput('1.000.000,00 TL'))).toEqual({ price: 100000000 })
})
