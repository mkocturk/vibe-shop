import { expect, test } from 'vitest'
import { checkDelivery, phoneText } from '@/lib/delivery'

const good = { name: 'Ayşe Yılmaz', phone: '05550000000', city: 'İstanbul', district: 'Kadıköy', address: 'Örnek Sokak No: 1' }

test('takes away the spaces around the texts, and every space in the phone', () => {
  const typed = { name: ' Ayşe Yılmaz ', phone: ' 0555 000 00 00 ', city: ' İstanbul', district: 'Kadıköy ', address: '\nÖrnek Sokak No: 1\n' }
  expect(checkDelivery(typed)).toEqual({ delivery: good, problems: {} })
  expect(checkDelivery({ ...good, address: 'Örnek Sokak\nNo: 1' }).delivery.address).toBe('Örnek Sokak\nNo: 1')
})

test('each empty field has its own message', () => {
  expect(checkDelivery({ name: ' ', phone: '', city: '', district: '', address: '\n' }).problems).toEqual({
    name: 'Ad soyadı yaz',
    phone: 'Telefonu yaz',
    city: 'İli yaz',
    district: 'İlçeyi yaz',
    address: 'Açık adresi yaz',
  })
})

test.each([
  ['name', 100],
  ['city', 50],
  ['district', 50],
  ['address', 300],
] as const)('%s can have %i characters and no more', (field, max) => {
  expect(checkDelivery({ ...good, [field]: '😀'.repeat(max) }).problems).toEqual({}) // counted as the API counts them
  expect(checkDelivery({ ...good, [field]: 'ş'.repeat(max + 1) }).problems).toEqual({ [field]: `En fazla ${max} karakter olabilir` })
})

test.each(['0555000000', '+905550000000', '123456789012345', '+1 234 567 890'])('%s is a phone number', (phone) => {
  expect(checkDelivery({ ...good, phone }).problems).toEqual({})
})

test.each(['055500000', '1234567890123456', '0555-000-00-00', '90+5550000000', '++905550000000', 'telefon yok'])('%s is not a phone number', (phone) => {
  expect(checkDelivery({ ...good, phone }).problems).toEqual({ phone: 'Telefon 10-15 rakam olmalı, örneğin 0555 000 00 00' })
})

test('a Turkish phone number is shown in groups, others as they are', () => {
  expect(phoneText('05550000000')).toBe('0555 000 00 00')
  expect(phoneText('+905550000000')).toBe('+905550000000')
  expect(phoneText('5550000000')).toBe('5550000000')
  expect(phoneText('055500000001')).toBe('055500000001')
})
