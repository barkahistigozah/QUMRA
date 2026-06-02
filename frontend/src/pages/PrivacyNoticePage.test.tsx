import '@testing-library/jest-dom/vitest'
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { describe, expect, it } from 'vitest'

import { PrivacyNoticePage } from './PrivacyNoticePage'

describe('PrivacyNoticePage', () => {
  it('explains minimal customer data and deletion requests', () => {
    render(
      <MemoryRouter>
        <PrivacyNoticePage />
      </MemoryRouter>,
    )

    expect(screen.getByRole('heading', { name: /privacy notice/i })).toBeInTheDocument()
    expect(screen.getByText(/nama, nomor whatsapp, alamat/i)).toBeInTheDocument()
    expect(screen.getByText(/hapus atau anonimkan data pelanggan/i)).toBeInTheDocument()
  })
})
