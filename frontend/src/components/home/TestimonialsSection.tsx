import { Quote } from 'lucide-react'

import { testimonials } from '../../lib/content'

export function TestimonialsSection() {
  return (
    <section className="page-section testimonials-section">
      <div className="section-header">
        <p className="section-label">Testimoni</p>
        <h2 className="section-title">Dipakai pelanggan yang butuh kopi tanpa drama.</h2>
        <p className="section-copy">
          QUMRA dibuat agar pengalaman beli kopi online tetap terasa personal,
          rapi, dan cepat dikonfirmasi.
        </p>
      </div>
      <div className="testimonial-grid">
        {testimonials.map((testimonial) => (
          <article className="testimonial-card" key={testimonial.name}>
            <Quote aria-hidden="true" />
            <p>{testimonial.quote}</p>
            <div>
              <strong>{testimonial.name}</strong>
              <span>{testimonial.context}</span>
            </div>
          </article>
        ))}
      </div>
    </section>
  )
}
