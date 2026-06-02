import { ArrowLeft, MessageCircle, ShoppingBag, ShoppingCart } from 'lucide-react'
import { Link, useParams } from 'react-router-dom'

import { useCart } from '../hooks/useCart'
import { productToCartItem } from '../lib/cart'
import { useProduct, useStore } from '../hooks/usePublicData'
import { formatRupiah, getPrimaryCategory } from '../lib/catalog'

export function ProductDetailPage() {
  const { slug } = useParams()
  const { data: product, isError, isLoading } = useProduct(slug)
  const { data: store } = useStore()
  const { addItem } = useCart()

  if (isLoading) {
    return <section className="page-section">Memuat detail produk...</section>
  }

  if (isError || !product) {
    return (
      <section className="page-section">
        <div className="error-state">Produk tidak ditemukan atau belum bisa dimuat.</div>
      </section>
    )
  }

  const waText = encodeURIComponent(
    `Halo QUMRA, saya mau pesan ${product.name} (${product.sizeLabel}).`,
  )
  const waUrl = `https://wa.me/${store?.sellerWhatsApp ?? '6281234567890'}?text=${waText}`

  return (
    <section className="page-section">
      <Link className="brutal-button secondary" to="/catalog">
        <ArrowLeft data-icon="inline-start" />
        Kembali
      </Link>
      <div className="split-grid" style={{ marginTop: 28 }}>
        {product.imageUrl ? (
          <div className="product-detail-image">
            <img src={product.imageUrl} alt={product.imageAlt || product.name} />
          </div>
        ) : (
          <div className="coffee-poster" aria-hidden="true">
            <span className="poster-type">{product.name}</span>
          </div>
        )}
        <article className="info-panel">
          <p className="section-label">{getPrimaryCategory(product)}</p>
          <h1 className="section-title" style={{ marginTop: 18 }}>
            {product.name}
          </h1>
          <p className="section-copy">{product.description}</p>
          <div className="product-meta" style={{ marginTop: 24 }}>
            <span className="tag">{product.sizeLabel || 'QUMRA pack'}</span>
            <span className="tag">Stok {product.stock}</span>
            <span className="tag">{product.tastingNotes || 'signature notes'}</span>
          </div>
          <div className="price-row" style={{ marginTop: 28 }}>
            <span className="price">{formatRupiah(product.price)}</span>
          </div>
          <div className="hero-actions">
            <button
              className="brutal-button"
              disabled={product.stock <= 0}
              onClick={() => addItem(productToCartItem(product))}
              type="button"
            >
              <ShoppingCart data-icon="inline-start" />
              Tambah Cart
            </button>
            <Link className="brutal-button secondary" to="/cart">
              <ShoppingBag data-icon="inline-start" />
              Lihat Cart
            </Link>
            <a className="brutal-button secondary" href={waUrl}>
              <MessageCircle data-icon="inline-start" />
              Tanya Seller
            </a>
          </div>
        </article>
      </div>
    </section>
  )
}
