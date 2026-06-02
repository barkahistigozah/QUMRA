import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useParams } from 'react-router-dom'

import { useAdminAuth } from '../../hooks/useAdminAuth'
import {
  getAdminOrderDetail,
  updateAdminOrderStatus,
  updateAdminPaymentStatus,
} from '../../lib/api'
import { formatRupiah } from '../../lib/catalog'
import {
  isFinalOrderStatus,
  isFinalPaymentStatus,
  orderStatuses,
  paymentStatuses,
} from '../../lib/status'

export function AdminOrderDetailPage() {
  const { id = '' } = useParams()
  const auth = useAdminAuth()
  const queryClient = useQueryClient()
  const [selectedOrderStatus, setSelectedOrderStatus] = useState('')
  const [selectedPaymentStatus, setSelectedPaymentStatus] = useState('')
  const [orderDirty, setOrderDirty] = useState(false)
  const [paymentDirty, setPaymentDirty] = useState(false)
  const [statusMessage, setStatusMessage] = useState('')
  const detail = useQuery({
    queryKey: ['admin-order-detail', auth.token, id],
    queryFn: () => getAdminOrderDetail(auth.token, id),
    enabled: auth.isAuthenticated && id.length > 0,
  })
  const orderMutation = useMutation({
    mutationFn: (status: string) => updateAdminOrderStatus(auth.token, id, status),
    onSuccess: async () => {
      setStatusMessage('Status order tersimpan.')
      setOrderDirty(false)
      await queryClient.invalidateQueries({ queryKey: ['admin-order-detail', auth.token, id] })
    },
  })
  const paymentMutation = useMutation({
    mutationFn: (status: string) =>
      updateAdminPaymentStatus(auth.token, detail.data?.payment.id ?? '', status),
    onSuccess: async () => {
      setStatusMessage('Status payment tersimpan.')
      setPaymentDirty(false)
      await queryClient.invalidateQueries({ queryKey: ['admin-order-detail', auth.token, id] })
    },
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

  const data = detail.data
  const isSaving = orderMutation.isPending || paymentMutation.isPending
  const effectiveOrderStatus = orderDirty ? selectedOrderStatus : data?.order.status ?? ''
  const effectivePaymentStatus = paymentDirty ? selectedPaymentStatus : data?.payment.status ?? ''
  const orderChanged = Boolean(data && effectiveOrderStatus !== data.order.status)
  const paymentChanged = Boolean(data && effectivePaymentStatus !== data.payment.status)

  return (
    <section className="admin-stack">
      <div className="admin-page-header">
        <h1>{data?.order.orderCode ?? 'Order detail'}</h1>
        <Link className="brutal-button secondary" to="/admin/orders">
          Kembali
        </Link>
      </div>
      {detail.isError ? <div className="admin-error">Detail order belum bisa dimuat.</div> : null}
      {statusMessage ? <div className="admin-success">{statusMessage}</div> : null}
      {orderMutation.error || paymentMutation.error ? (
        <div className="admin-error">Status belum tersimpan. Coba lagi.</div>
      ) : null}
      {data ? (
        <div className="admin-detail-grid">
          <article className="admin-card">
            <h2>Customer</h2>
            <p>{data.order.customerName}</p>
            <p>{data.order.customerWhatsapp}</p>
            <p>{data.order.address || 'Tanpa alamat'}</p>
            <p>{data.order.notes || 'Tanpa catatan'}</p>
          </article>
          <article className="admin-card">
            <h2>Status</h2>
            <div className="field">
              <label htmlFor="order-status">Order</label>
              <select
                className="input admin-input"
                disabled={isSaving}
                id="order-status"
                value={effectiveOrderStatus}
                onChange={(event) => {
                  setSelectedOrderStatus(event.target.value)
                  setOrderDirty(true)
                }}
              >
                {orderStatuses.map((status) => (
                  <option key={status} value={status}>
                    {status}
                  </option>
                ))}
              </select>
              <button
                className="brutal-button secondary"
                disabled={!orderChanged || isSaving}
                onClick={() => {
                  if (
                    isFinalOrderStatus(effectiveOrderStatus) &&
                    !window.confirm(`Simpan status order menjadi ${effectiveOrderStatus}?`)
                  ) {
                    return
                  }
                  setStatusMessage('')
                  orderMutation.mutate(effectiveOrderStatus)
                }}
                type="button"
              >
                {orderMutation.isPending ? 'Menyimpan...' : 'Simpan Order'}
              </button>
            </div>
            <div className="field">
              <label htmlFor="payment-status">Payment</label>
              <select
                className="input admin-input"
                disabled={isSaving}
                id="payment-status"
                value={effectivePaymentStatus}
                onChange={(event) => {
                  setSelectedPaymentStatus(event.target.value)
                  setPaymentDirty(true)
                }}
              >
                {paymentStatuses.map((status) => (
                  <option key={status} value={status}>
                    {status}
                  </option>
                ))}
              </select>
              <button
                className="brutal-button secondary"
                disabled={!paymentChanged || isSaving}
                onClick={() => {
                  if (
                    isFinalPaymentStatus(effectivePaymentStatus) &&
                    !window.confirm(`Simpan status payment menjadi ${effectivePaymentStatus}?`)
                  ) {
                    return
                  }
                  setStatusMessage('')
                  paymentMutation.mutate(effectivePaymentStatus)
                }}
                type="button"
              >
                {paymentMutation.isPending ? 'Menyimpan...' : 'Simpan Payment'}
              </button>
            </div>
          </article>
          <article className="admin-card admin-wide">
            <h2>Items</h2>
            <div className="admin-table">
              {data.items.map((item) => (
                <div className="admin-row" key={item.id}>
                  <span>{item.productName}</span>
                  <span>{item.quantity}x</span>
                  <span>{formatRupiah(item.unitPrice)}</span>
                  <strong>{formatRupiah(item.subtotal)}</strong>
                </div>
              ))}
            </div>
            <div className="admin-total">
              <span>Total</span>
              <strong>{formatRupiah(data.order.totalAmount)}</strong>
            </div>
          </article>
        </div>
      ) : null}
    </section>
  )
}
