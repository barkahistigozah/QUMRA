import { describe, expect, it } from 'vitest'

import { paymentStatuses } from './status'

describe('status constants', () => {
  it('keeps payment statuses aligned with database constraint', () => {
    expect(paymentStatuses).toEqual(['waiting_payment', 'paid', 'failed', 'expired', 'refunded'])
    expect(paymentStatuses).not.toContain('cancelled')
  })
})
