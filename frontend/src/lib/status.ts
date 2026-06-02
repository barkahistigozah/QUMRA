export const orderStatuses = [
  'pending',
  'waiting_payment',
  'paid',
  'processing',
  'completed',
  'cancelled',
] as const

export const paymentStatuses = ['waiting_payment', 'paid', 'failed', 'expired', 'refunded'] as const

export type OrderStatus = (typeof orderStatuses)[number]
export type PaymentStatus = (typeof paymentStatuses)[number]

export function isFinalOrderStatus(status: string) {
  return status === 'completed' || status === 'cancelled'
}

export function isFinalPaymentStatus(status: string) {
  return status === 'refunded' || status === 'expired' || status === 'failed'
}
