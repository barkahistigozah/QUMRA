import { useEffect } from 'react'
import { Minus, Plus, ShoppingBag, Trash2, X } from 'lucide-react'
import { Link, useNavigate } from 'react-router-dom'

import { useCart } from '../hooks/useCart'
import { formatRupiah } from '../lib/catalog'

export function CartPage() {
  const { itemCount, items, removeItem, subtotal, updateQuantity } = useCart()
  const navigate = useNavigate()

  useEffect(() => {
    const previousOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'

    return () => {
      document.body.style.overflow = previousOverflow
    }
  }, [])

  const closeCart = () => {
    if (window.history.length > 1) {
      navigate(-1)
      return
    }
    navigate('/')
  }

  return (
    <section className="cart-modal-backdrop" aria-label="Keranjang order" role="dialog" aria-modal="true">
      <div className="cart-modal">
        <div className="cart-modal-header">
          <div>
            <p className="section-label">Cart</p>
            <h1>Keranjang order.</h1>
            <p>Review kopi pilihanmu sebelum checkout QRIS tanpa login.</p>
          </div>
          <button className="icon-button small" type="button" aria-label="Tutup cart" onClick={closeCart}>
            <X />
          </button>
        </div>

        {items.length === 0 ? (
          <div className="empty-state">
            Keranjang masih kosong.{' '}
            <Link className="text-link" to="/catalog">
              Pilih kopi dulu
            </Link>
            .
          </div>
        ) : (
          <div className="cart-modal-body">
            <div className="cart-list">
              {items.map((item) => (
                <article className="cart-item" key={item.id}>
                  <div>
                    <strong>{item.name}</strong>
                    <span>{item.sizeLabel || 'QUMRA pack'}</span>
                    <span>Stok {item.stock}</span>
                  </div>
                  <div className="quantity-control">
                    <button
                      aria-label={`Kurangi ${item.name}`}
                      className="icon-button small"
                      onClick={() => updateQuantity(item.id, item.quantity - 1)}
                      type="button"
                    >
                      <Minus />
                    </button>
                    <span>{item.quantity}</span>
                    <button
                      aria-label={`Tambah ${item.name}`}
                      className="icon-button small"
                      onClick={() => updateQuantity(item.id, item.quantity + 1)}
                      type="button"
                    >
                      <Plus />
                    </button>
                  </div>
                  <strong>{formatRupiah(item.price * item.quantity)}</strong>
                  <button
                    aria-label={`Hapus ${item.name}`}
                    className="icon-button small danger"
                    onClick={() => removeItem(item.id)}
                    type="button"
                  >
                    <Trash2 />
                  </button>
                </article>
              ))}
            </div>
            <aside className="checkout-summary">
              <span>{itemCount} item</span>
              <strong>{formatRupiah(subtotal)}</strong>
              <Link className="brutal-button" to="/checkout">
                <ShoppingBag data-icon="inline-start" />
                Checkout
              </Link>
            </aside>
          </div>
        )}
      </div>
    </section>
  )
}
