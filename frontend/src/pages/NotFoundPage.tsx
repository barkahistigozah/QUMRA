import { Link } from 'react-router-dom'

export function NotFoundPage() {
  return (
    <section className="page-section">
      <div className="error-state">
        <h1>Halaman tidak ditemukan.</h1>
        <Link className="brutal-button" to="/">
          Kembali ke Home
        </Link>
      </div>
    </section>
  )
}
