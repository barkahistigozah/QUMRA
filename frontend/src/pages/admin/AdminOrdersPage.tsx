import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'

import { useAdminAuth } from '../../hooks/useAdminAuth'
import { getAdminOrders } from '../../lib/api'
import { formatRupiah } from '../../lib/catalog'

export function AdminOrdersPage() {
  const auth = useAdminAuth()
  const orders = useQuery({
    queryKey: ['admin-orders', auth.token],
    queryFn: () => getAdminOrders(auth.token),
    enabled: auth.isAuthenticated,
  })

  if (!auth.isAuthenticated) {
    return (
      <div className="admin-card">
        <h1>Login dibutuhkan</h1>
        <Link className="brutal-button" to="/admin/login">
          Login Admin
        </Link>
      </div>
    )
  }

  return (
    <section className="admin-stack">
      <div className="admin-page-header">
        <h1>Orders</h1>
        <span>{orders.data?.length ?? 0} order</span>
      </div>
      {orders.isError ? <div className="admin-error">Order belum bisa dimuat.</div> : null}
      <div className="admin-card">
        <div className="admin-table">
          {(orders.data ?? []).map((order) => (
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
