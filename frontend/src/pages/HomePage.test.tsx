import '@testing-library/jest-dom/vitest'
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { describe, expect, it, vi } from 'vitest'

import { HomePage } from './HomePage'

vi.mock('../hooks/usePublicData', () => ({
  useProducts: () => ({ data: [], isError: false, isLoading: false }),
  useStore: () => ({ data: { storeName: 'QUMRA' } }),
}))

describe('HomePage', () => {
  it('does not render the old two-step explainer section', () => {
    render(
      <MemoryRouter>
        <HomePage />
      </MemoryRouter>,
    )

    expect(screen.queryByText('1. Pilih Kopi')).not.toBeInTheDocument()
    expect(screen.queryByText('2. Checkout QRIS')).not.toBeInTheDocument()
  })
})
