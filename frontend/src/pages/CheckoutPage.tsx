import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { ArrowLeft, CreditCard } from 'lucide-react'
import { Link, useNavigate } from 'react-router-dom'

import { Button } from '../components/ui/button'
import { Input } from '../components/ui/input'
import { useCart } from '../hooks/useCart'
import { createOrder } from '../lib/api'
import { formatRupiah } from '../lib/catalog'
import { validateCheckoutForm, type CheckoutFieldErrors } from '../lib/checkoutValidation'

export function CheckoutPage() {
  const navigate = useNavigate()
  const { clearCart, items, subtotal } = useCart()
  const [customerName, setCustomerName] = useState('')
  const [customerWhatsapp, setCustomerWhatsapp] = useState('')
  const [address, setAddress] = useState('')
  const [notes, setNotes] = useState('')
  const [fieldErrors, setFieldErrors] = useState<CheckoutFieldErrors>({})
  const mutation = useMutation({
    mutationFn: createOrder,
    onSuccess: (result) => {
      window.sessionStorage.setItem(`qumra-payment-${result.orderCode}`, JSON.stringify(result))
      clearCart()
      navigate(`/payment/${result.orderCode}`)
    },
  })

  return (
    <section className="page-section">
      <Link className="brutal-button secondary" to="/cart">
        <ArrowLeft data-icon="inline-start" />
        Keranjang
      </Link>
      <div className="section-header" style={{ marginTop: 28 }}>
        <p className="section-label">Checkout</p>
        <h1 className="section-title">Data singkat, QRIS cepat.</h1>
        <p className="section-copy">Total final tetap dihitung backend dari harga produk terbaru.</p>
      </div>

      {items.length === 0 ? (
        <div className="empty-state">
          Keranjang kosong.{' '}
          <Link className="text-link" to="/catalog">
            Kembali ke katalog
          </Link>
          .
        </div>
      ) : (
        <form
          className="checkout-grid"
          onSubmit={(event) => {
            event.preventDefault()
            const input = { address, customerName, customerWhatsapp, items, notes }
            const validation = validateCheckoutForm(input)
            setFieldErrors(validation.fieldErrors)
            if (!validation.success) {
              return
            }
            mutation.mutate(input)
          }}
        >
          <div className="info-panel checkout-form">
            <div className="field">
              <label htmlFor="customerName">Nama</label>
              <Input
                id="customerName"
                required
                value={customerName}
                onChange={(event) => setCustomerName(event.target.value)}
              />
              {fieldErrors.customerName?.[0] ? (
                <p className="field-error">{fieldErrors.customerName[0]}</p>
              ) : null}
            </div>
            <div className="field">
              <label htmlFor="customerWhatsapp">WhatsApp</label>
              <Input
                id="customerWhatsapp"
                placeholder="08123456789"
                required
                value={customerWhatsapp}
                onChange={(event) => setCustomerWhatsapp(event.target.value)}
              />
              {fieldErrors.customerWhatsapp?.[0] ? (
                <p className="field-error">{fieldErrors.customerWhatsapp[0]}</p>
              ) : null}
            </div>
            <div className="field">
              <label htmlFor="address">Alamat / pickup note</label>
              <textarea
                className="input"
                id="address"
                rows={4}
                value={address}
                onChange={(event) => setAddress(event.target.value)}
              />
              {fieldErrors.address?.[0] ? (
                <p className="field-error">{fieldErrors.address[0]}</p>
              ) : null}
            </div>
            <div className="field">
              <label htmlFor="notes">Catatan</label>
              <textarea
                className="input"
                id="notes"
                rows={3}
                value={notes}
                onChange={(event) => setNotes(event.target.value)}
              />
              {fieldErrors.notes?.[0] ? <p className="field-error">{fieldErrors.notes[0]}</p> : null}
            </div>
            {fieldErrors.items?.[0] ? <div className="error-state">{fieldErrors.items[0]}</div> : null}
            {mutation.error ? (
              <div className="error-state">
                {mutation.error instanceof Error
                  ? mutation.error.message
                  : 'Order gagal dibuat. Coba lagi.'}
              </div>
            ) : null}
          </div>
          <aside className="checkout-summary">
            <span>{items.length} produk</span>
            <strong>{formatRupiah(subtotal)}</strong>
            <ul>
              {items.map((item) => (
                <li key={item.id}>
                  {item.quantity}x {item.name}
                </li>
              ))}
            </ul>
            <Button disabled={mutation.isPending || items.length === 0}>
              <CreditCard data-icon="inline-start" />
              {mutation.isPending ? 'Membuat Order...' : 'Buat QRIS'}
            </Button>
          </aside>
        </form>
      )}
    </section>
  )
}
