import { BarChart3, ClipboardList, LayoutDashboard, LogOut, Package, Settings, Tags, WalletCards } from 'lucide-react'
import { Navigate, NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom'

import { useAdminAuth } from '../../hooks/useAdminAuth'

const adminItems = [
  { label: 'Dashboard', to: '/admin', icon: LayoutDashboard },
  { label: 'Orders', to: '/admin/orders', icon: ClipboardList },
  { label: 'Produk', to: '/admin/products', icon: Package },
  { label: 'Kategori', to: '/admin/categories', icon: Tags },
  { label: 'Laporan', to: '/admin/reports', icon: BarChart3 },
  { label: 'Pengeluaran', to: '/admin/expenses', icon: WalletCards },
  { label: 'Settings', to: '/admin/settings', icon: Settings },
]

export function AdminLayout() {
  const auth = useAdminAuth()
  const location = useLocation()
  const navigate = useNavigate()

  if (!auth.isAuthenticated) {
    return <Navigate replace state={{ from: location.pathname }} to="/admin/login" />
  }

  return (
    <div className="admin-shell">
      <aside className="admin-sidebar">
        <NavLink className="brand-lockup" to="/admin">
          <span className="brand-mark">Q</span>
          <span className="brand-text">
            <span className="brand-name">QUMRA</span>
            <span className="brand-tagline">Admin</span>
          </span>
        </NavLink>
        <nav aria-label="Navigasi admin">
          {adminItems.map((item) => (
            <NavLink key={item.to} to={item.to} end={item.to === '/admin'}>
              <item.icon aria-hidden="true" />
              {item.label}
            </NavLink>
          ))}
        </nav>
        <div className="admin-sidebar-footer">
          {auth.user ? (
            <div className="admin-user">
              <strong>{auth.user.name}</strong>
              <span>{auth.user.email}</span>
            </div>
          ) : null}
          {auth.isAuthenticated ? (
            <button
              className="admin-logout-button"
              type="button"
              onClick={() => {
                auth.logout()
                navigate('/admin/login')
              }}
            >
              <LogOut aria-hidden="true" />
              Logout
            </button>
          ) : null}
        </div>
      </aside>
      <main className="admin-main">
        <Outlet />
      </main>
    </div>
  )
}
