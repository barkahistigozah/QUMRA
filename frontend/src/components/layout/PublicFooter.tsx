import { Camera, Mail, MapPin, MessageCircle, Music2 } from 'lucide-react'
import { Link } from 'react-router-dom'

import { footerLinks } from '../../lib/content'
import type { Store } from '../../lib/types'

type PublicFooterProps = {
  store?: Store
}

const socialIcons = {
  Instagram: Camera,
  TikTok: Music2,
  WhatsApp: MessageCircle,
  Maps: MapPin,
}

export function PublicFooter({ store }: PublicFooterProps) {
  const whatsapp = store?.sellerWhatsApp ?? '6281234567890'
  const address = store?.address || footerLinks.location.address
  const socialLinks = footerLinks.social.map((link) =>
    link.label === 'WhatsApp' ? { ...link, href: `https://wa.me/${whatsapp}` } : link,
  )

  return (
    <footer className="site-footer">
      <div className="footer-brand">
        <div>
          <p className="footer-kicker">QUMRA Coffee</p>
          <h2>Kopi tegas. Checkout jelas. Seller dekat.</h2>
          <p>{store?.tagline ?? 'Bold coffee for daily voltage.'}</p>
        </div>
      </div>

      <div className="footer-grid">
        <section className="footer-block" aria-labelledby="footer-store">
          <MapPin aria-hidden="true" />
          <h3 id="footer-store">Offline Store</h3>
          <p>{address}</p>
          <a href={footerLinks.location.mapsUrl}>Buka Google Maps</a>
        </section>

        <section className="footer-block" aria-labelledby="footer-contact">
          <MessageCircle aria-hidden="true" />
          <h3 id="footer-contact">Contact</h3>
          <a href={`https://wa.me/${whatsapp}`}>{footerLinks.contact.whatsappLabel}</a>
          <a href={`mailto:${footerLinks.contact.email}`}>
            <Mail aria-hidden="true" />
            {footerLinks.contact.email}
          </a>
          <Link to="/privacy">Privacy Notice</Link>
        </section>

        <section className="footer-block" aria-labelledby="footer-social">
          <Camera aria-hidden="true" />
          <h3 id="footer-social">Social</h3>
          <div className="social-links">
            {socialLinks.map((link) => {
              const Icon = socialIcons[link.label as keyof typeof socialIcons]
              return (
                <a key={link.label} href={link.href}>
                  {Icon ? <Icon aria-hidden="true" /> : null}
                  {link.label}
                </a>
              )
            })}
          </div>
        </section>
      </div>
    </footer>
  )
}
