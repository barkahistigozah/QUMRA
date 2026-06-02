import { z } from 'zod'

import type { CheckoutForm } from './types'

const checkoutSchema = z.object({
  address: z.string().max(500, 'Alamat/pickup note maksimal 500 karakter.'),
  customerName: z.string().trim().min(1, 'Nama wajib diisi.').max(120, 'Nama maksimal 120 karakter.'),
  customerWhatsapp: z
    .string()
    .trim()
    .min(1, 'WhatsApp wajib diisi.')
    .max(20, 'WhatsApp maksimal 20 karakter.')
    .regex(/^(\+?62|0)8[1-9][0-9]{6,12}$/, 'Nomor WhatsApp tidak valid.'),
  items: z.array(z.object({ id: z.string(), quantity: z.number().int().min(1).max(99) })).min(1, 'Keranjang wajib berisi minimal satu produk.'),
  notes: z.string().max(500, 'Catatan maksimal 500 karakter.'),
})

export type CheckoutFieldErrors = Partial<Record<keyof CheckoutForm, string[]>>

export function validateCheckoutForm(input: CheckoutForm): {
  fieldErrors: CheckoutFieldErrors
  success: boolean
} {
  const result = checkoutSchema.safeParse(input)
  if (result.success) {
    return { fieldErrors: {}, success: true }
  }
  return {
    fieldErrors: result.error.flatten().fieldErrors as CheckoutFieldErrors,
    success: false,
  }
}
