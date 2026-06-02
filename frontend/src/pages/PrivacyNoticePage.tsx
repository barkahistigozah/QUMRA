import { Link } from 'react-router-dom'

export function PrivacyNoticePage() {
  return (
    <section className="page-section">
      <div className="section-header">
        <p className="section-label">Privacy Notice</p>
        <h1 className="section-title">Privacy Notice</h1>
        <p className="section-copy">
          Data pelanggan dibuat minimal, jelas, dan bisa diminta hapus. QUMRA hanya memakai data yang
          dibutuhkan untuk memproses order kopi, membuat QRIS dinamis, dan membantu seller
          menghubungi pelanggan lewat WhatsApp.
        </p>
      </div>

      <div className="faq-list">
        <article className="info-panel">
          <h2>Data yang dikumpulkan</h2>
          <p>
            Saat checkout, kami menyimpan nama, nomor WhatsApp, alamat atau catatan pengiriman jika
            diisi, item order, nominal, status order, dan status pembayaran.
          </p>
        </article>

        <article className="info-panel">
          <h2>Tujuan pemakaian</h2>
          <p>
            Data dipakai untuk membuat order code, menampilkan status order, membuat pesan konfirmasi
            WhatsApp, dan membantu admin melakukan verifikasi pembayaran manual.
          </p>
        </article>

        <article className="info-panel">
          <h2>Penghapusan data</h2>
          <p>
            Pelanggan dapat meminta admin QUMRA untuk hapus atau anonimkan data pelanggan jika data
            tidak lagi diperlukan untuk pemenuhan order, pembukuan dasar, atau kewajiban operasional.
          </p>
        </article>

        <article className="info-panel">
          <h2>Data sensitif toko</h2>
          <p>
            Payload QRIS statis, token admin, dan konfigurasi internal tidak ditampilkan di halaman
            publik. Validasi pembayaran tetap dilakukan manual oleh seller.
          </p>
        </article>
      </div>

      <Link className="brutal-button privacy-cta" to="/contact">
        Hubungi QUMRA
      </Link>
    </section>
  )
}
