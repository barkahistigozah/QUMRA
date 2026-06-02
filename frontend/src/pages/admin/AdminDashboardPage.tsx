import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'

import { useAdminAuth } from '../../hooks/useAdminAuth'
import { getAdminDashboardSummary, getAdminOrders } from '../../lib/api'
import { formatRupiah } from '../../lib/catalog'

export function AdminDashboardPage() {
  const auth = useAdminAuth()
  const summary = useQuery({
    queryKey: ['admin-dashboard-summary', auth.token],
    queryFn: () => getAdminDashboardSummary(auth.token),
    enabled: auth.isAuthenticated,
  })
  const orders = useQuery({
    queryKey: ['admin-orders-preview', auth.token],
    queryFn: () => getAdminOrders(auth.token),
    enabled: auth.isAuthenticated,
  })

  if (!auth.isAuthenticated) {
    return (
      <section className="admin-card">
        <p className="section-label">Admin</p>
        <h1>Login dibutuhkan</h1>
        <p>Masuk untuk melihat dashboard order dan pembayaran QUMRA.</p>
        <Link className="brutal-button" to="/admin/login">
          Login Admin
        </Link>
      </section>
    )
  }

  const data = summary.data

  return (
    <section className="admin-stack">
      <div className="admin-page-header">
        <h1>Dashboard QUMRA</h1>
        <Link className="brutal-button secondary" to="/admin/orders">
          Kelola Orders
        </Link>
      </div>

      {summary.isError ? <div className="admin-error">Summary belum bisa dimuat.</div> : null}
      <div className="metric-grid">
        <div className="admin-card">
          <span>Omzet hari ini</span>
          <strong>{formatRupiah(data?.todayRevenue ?? 0)}</strong>
        </div>
        <div className="admin-card">
          <span>Omzet minggu ini</span>
          <strong>{formatRupiah(data?.weekRevenue ?? 0)}</strong>
        </div>
        <div className="admin-card">
          <span>Order total</span>
          <strong>{data?.totalOrders ?? 0}</strong>
        </div>
        <div className="admin-card">
          <span>Menunggu payment</span>
          <strong>{data?.waitingPaymentOrders ?? 0}</strong>
        </div>
      </div>

      <div className="admin-card">
        <h2>Order terbaru</h2>
        <div className="admin-table">
          {(orders.data ?? []).slice(0, 6).map((order) => (
            <Link className="admin-row" key={order.id} to={`/admin/orders/${order.id}`}>
              <span>{order.orderCode}</span>
              <span>{order.customerName}</span>
              <span>{formatRupiah(order.totalAmount)}</span>
              <span className="status-pill">{order.status}</span>
            </Link>
          ))}
        </div>
      </div>
    </section>
  )
}
