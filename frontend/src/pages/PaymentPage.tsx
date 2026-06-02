import { useMemo } from 'react'
import { useQuery } from '@tanstack/react-query'
import { CheckCircle2, MessageCircle } from 'lucide-react'
import { Link, useParams } from 'react-router-dom'

import { QrisCode } from '../components/payment/QrisCode'
import { getOrderPayment, getOrderStatus } from '../lib/api'
import { formatRupiah } from '../lib/catalog'
import type { CheckoutResult } from '../lib/types'

export function PaymentPage() {
  const { orderCode = '' } = useParams()
  const storedCheckout = useMemo(() => readStoredCheckout(orderCode), [orderCode])
  const payment = useQuery({
    queryKey: ['order-payment', orderCode],
    queryFn: () => getOrderPayment(orderCode),
    retry: false,
  })
  const status = useQuery({
    queryKey: ['order-status', orderCode],
    queryFn: () => getOrderStatus(orderCode),
    retry: false,
  })
  const qrisPayload = storedCheckout?.qrisPayload || ''
  const amount = storedCheckout?.totalAmount || payment.data?.amount || status.data?.totalAmount || 0

  return (
    <section className="page-section">
      <div className="section-header">
        <p className="section-label">Payment</p>
        <h1 className="section-title">Scan QRIS sesuai nominal.</h1>
        <p className="section-copy">
          Setelah transfer, tekan konfirmasi WhatsApp agar seller bisa cek pembayaran manual.
        </p>
      </div>

      {payment.isError && !storedCheckout ? (
        <div className="error-state">Data payment belum bisa dimuat. Cek kode order kembali.</div>
      ) : (
        <div className="payment-layout">
          <article className="qris-panel">
            {qrisPayload ? (
              <QrisCode payload={qrisPayload} />
            ) : (
              <div className="qris-placeholder">QRIS belum tersedia.</div>
            )}
          </article>
          <aside className="checkout-summary">
            <span>{orderCode}</span>
            <strong>{formatRupiah(amount)}</strong>
            <p>Status order: {status.data?.status ?? 'waiting_payment'}</p>
            <p>Status payment: {status.data?.paymentStatus ?? storedCheckout?.paymentStatus ?? 'waiting_payment'}</p>
            {storedCheckout?.whatsAppUrl ? (
              <a className="brutal-button" href={storedCheckout.whatsAppUrl} rel="noreferrer" target="_blank">
                <MessageCircle data-icon="inline-start" />
                Konfirmasi WhatsApp
              </a>
            ) : null}
            <Link className="brutal-button secondary" to={`/order-status?code=${encodeURIComponent(orderCode)}`}>
              <CheckCircle2 data-icon="inline-start" />
              Cek Status
            </Link>
          </aside>
        </div>
      )}
    </section>
  )
}

function readStoredCheckout(orderCode: string): CheckoutResult | undefined {
  try {
    const raw = window.sessionStorage.getItem(`qumra-payment-${orderCode}`)
    return raw ? (JSON.parse(raw) as CheckoutResult) : undefined
  } catch {
    return undefined
  }
}
