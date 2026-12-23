import type { Delivery } from '@/lib/api'

export type DeliveryField = keyof Delivery

export const emptyDelivery: Delivery = { name: '', phone: '', city: '', district: '', address: '' }

const missing: Delivery = {
  name: 'Ad soyadı yaz',
  phone: 'Telefonu yaz',
  city: 'İli yaz',
  district: 'İlçeyi yaz',
  address: 'Açık adresi yaz',
}

// The API's limits, in characters.
const longest = { name: 100, city: 50, district: 50, address: 300 }

/** The details as they are sent, and what is wrong with them, by field. */
export function checkDelivery(typed: Delivery) {
  const delivery = { ...emptyDelivery }
  const problems: Partial<Delivery> = {}
  for (const field of Object.keys(delivery) as DeliveryField[]) {
    const text = typed[field].replaceAll('\0', '').trim()
    delivery[field] = field === 'phone' ? text.replace(/\s/g, '') : text
    if (!text) problems[field] = missing[field]
    else if (field === 'phone') {
      if (!/^\+?\d{10,15}$/.test(delivery.phone)) problems.phone = 'Telefon 10-15 rakam olmalı, örneğin 0555 000 00 00'
    } else if ([...text].length > longest[field]) problems[field] = `En fazla ${longest[field]} karakter olabilir`
  }
  return { delivery, problems }
}

/** A Turkish number in groups, 0555 000 00 00. Others are shown as they are stored. */
export const phoneText = (phone: string) => phone.replace(/^(0\d{3})(\d{3})(\d{2})(\d{2})$/, '$1 $2 $3 $4')
