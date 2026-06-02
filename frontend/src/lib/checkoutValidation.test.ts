import { describe, expect, it } from 'vitest'

import { validateCheckoutForm } from './checkoutValidation'
import type { CartItem } from './types'

const item: CartItem = {
  id: '550e8400-e29b-41d4-a716-446655440000',
  name: 'QUMRA House Blend',
  price: 85000,
  quantity: 1,
  slug: 'qumra-house-blend',
  stock: 3,
}

describe('checkout validation', () => {
  it('validates checkout fields before submitting to backend', () => {
    const result = validateCheckoutForm({
      address: 'Jakarta',
      customerName: 'Barka',
      customerWhatsapp: '08123456789',
      items: [item],
      notes: 'Medium grind',
    })

    expect(result.success).toBe(true)
  })

  it('returns field errors for invalid WhatsApp and overlong notes', () => {
    const result = validateCheckoutForm({
      address: '',
      customerName: '',
      customerWhatsapp: 'abc',
      items: [],
      notes: 'x'.repeat(501),
    })

    expect(result.success).toBe(false)
    expect(result.fieldErrors.customerName).toContain('Nama wajib diisi.')
    expect(result.fieldErrors.customerWhatsapp).toContain('Nomor WhatsApp tidak valid.')
    expect(result.fieldErrors.items).toContain('Keranjang wajib berisi minimal satu produk.')
    expect(result.fieldErrors.notes).toContain('Catatan maksimal 500 karakter.')
  })
})
