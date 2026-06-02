import '@testing-library/jest-dom/vitest'
import { render, screen, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { QrisCode } from './QrisCode'

vi.mock('qrcode', () => ({
  default: {
    toDataURL: vi.fn(() => Promise.reject(new Error('invalid payload'))),
  },
}))

describe('QrisCode', () => {
  it('shows a clear error state when QR generation fails', async () => {
    render(<QrisCode payload="INVALID" />)

    await waitFor(() => {
      expect(screen.getByText('QRIS belum bisa dibuat. Hubungi seller untuk bantuan.')).toBeInTheDocument()
    })
  })
})
