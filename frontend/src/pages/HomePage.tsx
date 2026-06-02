import { ArrowRight, Search } from 'lucide-react'
import { Link } from 'react-router-dom'

import { TestimonialsSection } from '../components/home/TestimonialsSection'
import { ProductGrid } from '../components/product/ProductGrid'
import { useProducts, useStore } from '../hooks/usePublicData'

export function HomePage() {
  const { data: store } = useStore()
  const { data: products = [] } = useProducts()
  const featuredProducts = products.slice(0, 3)

  return (
    <>
      <section className="hero page-section">
        <div>
          <h1>{store?.storeName ?? 'QUMRA'} coffee hits different.</h1>
          <p className="hero-copy">
            Katalog kopi UMKM dengan checkout guest, QRIS dinamis, dan konfirmasi
            WhatsApp yang dibuat pendek, jelas, dan berani.
          </p>
          <div className="hero-actions">
            <Link className="brutal-button" to="/catalog">
              Beli Sekarang
              <ArrowRight data-icon="inline-end" />
            </Link>
            <Link className="brutal-button secondary" to="/order-status">
              Cek Order
              <Search data-icon="inline-end" />
            </Link>
          </div>
        </div>
        <div className="coffee-poster" aria-label="Poster kopi QUMRA">
          <span className="poster-type">House Blend / QRIS Ready</span>
        </div>
      </section>

      <div className="marquee" aria-hidden="true">
        <span>Fresh brew / dynamic QRIS / WhatsApp confirmation / QUMRA street coffee / </span>
      </div>

      <section className="page-section">
        <div className="section-header">
          <p className="section-label">Produk unggulan</p>
          <h2 className="section-title">Menu yang langsung bicara.</h2>
          <p className="section-copy">
            Pilih kopi, masuk checkout, bayar dengan QRIS sesuai nominal, lalu
            konfirmasi ke seller lewat WhatsApp.
          </p>
        </div>
        <ProductGrid products={featuredProducts} />
      </section>

      <TestimonialsSection />
    </>
  )
}
