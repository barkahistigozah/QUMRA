export function AboutPage() {
  return (
    <section className="page-section">
      <div className="section-header">
        <p className="section-label">About</p>
        <h1 className="section-title">QUMRA adalah kopi dengan sikap.</h1>
        <p className="section-copy">
          Brand kopi UMKM yang menjual produk secara langsung, cepat, dan mudah
          dibayar lewat QRIS dinamis.
        </p>
      </div>
      <div className="split-grid">
        <article className="info-panel">
          <h2>Raw, bold, modern</h2>
          <p>
            Website publik memakai neo-brutalism agar brand terasa tegas dan
            tidak jatuh ke visual coffee shop generik.
          </p>
        </article>
        <article className="info-panel">
          <h2>Checkout ringan</h2>
          <p>
            Pelanggan tidak perlu akun. Data yang diminta hanya yang dibutuhkan
            untuk order dan konfirmasi.
          </p>
        </article>
      </div>
    </section>
  )
}
