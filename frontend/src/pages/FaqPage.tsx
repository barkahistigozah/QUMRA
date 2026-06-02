const faqs = [
  {
    question: 'Apakah pelanggan harus login?',
    answer: 'Tidak. Checkout MVP dibuat sebagai guest checkout.',
  },
  {
    question: 'Apakah pembayaran otomatis terverifikasi?',
    answer: 'Belum. QRIS dinamis hanya membuat nominal, verifikasi tetap manual oleh seller.',
  },
  {
    question: 'Kenapa diarahkan ke WhatsApp?',
    answer: 'WhatsApp menjadi kanal konfirmasi cepat untuk UMKM dan pelanggan.',
  },
]

export function FaqPage() {
  return (
    <section className="page-section">
      <div className="section-header">
        <p className="section-label">FAQ</p>
        <h1 className="section-title">Pertanyaan yang sering muncul.</h1>
      </div>
      <div className="faq-list">
        {faqs.map((faq) => (
          <article className="info-panel" key={faq.question}>
            <h2>{faq.question}</h2>
            <p>{faq.answer}</p>
          </article>
        ))}
      </div>
    </section>
  )
}
