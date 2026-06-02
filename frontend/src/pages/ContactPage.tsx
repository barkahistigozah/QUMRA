import { MessageCircle, MapPin } from 'lucide-react'

import { useStore } from '../hooks/usePublicData'

export function ContactPage() {
  const { data: store } = useStore()
  const waNumber = store?.sellerWhatsApp ?? '6281234567890'
  const waText = encodeURIComponent('Halo QUMRA, saya mau tanya produk kopi.')

  return (
    <section className="page-section">
      <div className="section-header">
        <p className="section-label">Contact</p>
        <h1 className="section-title">Langsung ke seller.</h1>
        <p className="section-copy">
          Untuk pertanyaan stok, pickup, atau pesanan khusus, hubungi seller lewat
          WhatsApp.
        </p>
      </div>
      <div className="split-grid contact-grid">
        <article className="info-panel contact-panel">
          <div>
            <h2>WhatsApp</h2>
            <p className="contact-value">{waNumber}</p>
          </div>
          <a
            className="brutal-button contact-chat-button"
            href={`https://wa.me/${waNumber}?text=${waText}`}
          >
            <MessageCircle data-icon="inline-start" />
            Chat Seller
          </a>
        </article>
        <article className="info-panel contact-panel">
          <MapPin aria-hidden="true" />
          <h2>Alamat</h2>
          <p>{store?.address ?? 'Jakarta, Indonesia'}</p>
        </article>
      </div>
    </section>
  )
}
