import { ShoppingBag } from 'lucide-react'
import { NavLink, Outlet } from 'react-router-dom'

import { useCart } from '../../hooks/useCart'
import { useStore } from '../../hooks/usePublicData'
import { publicNavItems } from '../../lib/content'
import { MobileMenu } from './MobileMenu'
import { PublicFooter } from './PublicFooter'

export function PublicLayout() {
  const { data: store } = useStore()
  const { itemCount } = useCart()

  return (
    <div className="public-shell">
      <header className="topbar">
        <NavLink className="brand-lockup" to="/">
          <span className="brand-text">
            <span className="brand-name">{store?.storeName ?? 'QUMRA'}</span>
            <span className="brand-tagline">Coffee / QRIS / Checkout</span>
          </span>
        </NavLink>

        <nav className="nav-links" aria-label="Navigasi publik">
          {publicNavItems.slice(0, 5).map((item) => (
            <NavLink key={item.to} to={item.to}>
              {item.label}
            </NavLink>
          ))}
        </nav>

        <div className="topbar-actions">
          <NavLink className="brutal-button secondary" to="/order-status">
            Status
          </NavLink>
          <NavLink className="brutal-button" to="/cart">
            <ShoppingBag data-icon="inline-start" />
            Cart {itemCount}
          </NavLink>
        </div>
        <NavLink className="mobile-cart-link" to="/cart">
          <ShoppingBag aria-hidden="true" />
          Cart {itemCount}
        </NavLink>
        <MobileMenu itemCount={itemCount} />
      </header>

      <main>
        <Outlet />
      </main>

      <PublicFooter store={store} />
    </div>
  )
}
