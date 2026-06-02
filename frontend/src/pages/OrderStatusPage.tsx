import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useSearchParams } from 'react-router-dom'

import { Button } from '../components/ui/button'
import { Input } from '../components/ui/input'
import { getOrderStatus } from '../lib/api'
import { formatRupiah } from '../lib/catalog'

export function OrderStatusPage() {
  const [searchParams] = useSearchParams()
  const initialCode = searchParams.get('code') ?? ''
  const [draftCode, setDraftCode] = useState(initialCode)
  const [validationError, setValidationError] = useState('')
  const [orderCode, setOrderCode] = useState(initialCode)
  const { data, error, isFetching } = useQuery({
    queryKey: ['order-status', orderCode],
    queryFn: () => getOrderStatus(orderCode),
    enabled: orderCode.length > 0,
    retry: false,
  })

  return (
    <section className="page-section">
      <div className="section-header">
        <p className="section-label">Order status</p>
        <h1 className="section-title">Cek kode order.</h1>
        <p className="section-copy">
          Masukkan kode order dari checkout untuk melihat status pembayaran dan
          proses order.
        </p>
      </div>
      <form
        className="toolbar"
        onSubmit={(event) => {
          event.preventDefault()
          setValidationError('')
          setOrderCode(draftCode.trim().toUpperCase())
        }}
      >
        <div className="field">
          <label htmlFor="orderCode">Order code</label>
          <Input
            id="orderCode"
            placeholder="QMR-20260527-0001"
            value={draftCode}
            onChange={(event) => setDraftCode(event.target.value)}
          />
        </div>
        <div className="field" style={{ alignSelf: 'end' }}>
          <Button disabled={isFetching || draftCode.trim().length === 0}>
            {isFetching ? 'Mengecek...' : 'Cek Status'}
          </Button>
        </div>
      </form>

      {validationError ? <div className="error-state">{validationError}</div> : null}
      {error ? (
        <div className="error-state">
          {error instanceof Error ? error.message : 'Order belum ditemukan.'}
        </div>
      ) : null}
      {data ? (
        <div className="status-card">
          <strong>{data.orderCode}</strong>
          <span>{formatRupiah(data.totalAmount)}</span>
          <p>Status order: {data.status}</p>
          <p>Status payment: {data.paymentStatus}</p>
        </div>
      ) : null}
    </section>
  )
}
