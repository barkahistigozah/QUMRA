import { Menu, ShoppingBag, X } from 'lucide-react'
import { useState } from 'react'
import { NavLink } from 'react-router-dom'

import { publicNavItems } from '../../lib/content'

type MobileMenuProps = {
  itemCount?: number
}

export function MobileMenu({ itemCount = 0 }: MobileMenuProps) {
  const [isOpen, setIsOpen] = useState(false)

  return (
    <div className="mobile-menu">
      <button
        aria-expanded={isOpen}
        aria-label={isOpen ? 'Tutup menu' : 'Buka menu'}
        className="icon-button"
        type="button"
        onClick={() => setIsOpen((current) => !current)}
      >
        {isOpen ? <X aria-hidden="true" /> : <Menu aria-hidden="true" />}
      </button>

      {isOpen ? (
        <nav className="mobile-menu-panel" aria-label="Navigasi mobile">
          {publicNavItems.map((item) => (
            <NavLink key={item.to} to={item.to} onClick={() => setIsOpen(false)}>
              {item.label}
            </NavLink>
          ))}
          <NavLink className="mobile-menu-cart" to="/cart" onClick={() => setIsOpen(false)}>
            <ShoppingBag aria-hidden="true" />
            Cart {itemCount}
          </NavLink>
        </nav>
      ) : null}
    </div>
  )
}
