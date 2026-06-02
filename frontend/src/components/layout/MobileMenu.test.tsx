import '@testing-library/jest-dom/vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import { describe, expect, it } from 'vitest'

import { MobileMenu } from './MobileMenu'

describe('MobileMenu', () => {
  it('toggles navigation links and closes after selecting a link', async () => {
    const user = userEvent.setup()
    render(
      <MemoryRouter>
        <MobileMenu />
      </MemoryRouter>,
    )

    const button = screen.getByRole('button', { name: /buka menu/i })
    expect(screen.queryByRole('link', { name: 'Katalog' })).not.toBeInTheDocument()

    await user.click(button)
    expect(screen.getByRole('link', { name: 'Katalog' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Cart 0' })).toBeInTheDocument()
    expect(screen.queryByRole('link', { name: 'Beli Sekarang' })).not.toBeInTheDocument()

    await user.click(screen.getByRole('link', { name: 'Katalog' }))
    expect(screen.queryByRole('link', { name: 'Katalog' })).not.toBeInTheDocument()
  })
})
