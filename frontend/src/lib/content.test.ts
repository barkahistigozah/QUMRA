import { describe, expect, it } from 'vitest'

import { footerLinks, testimonials } from './content'

describe('public content', () => {
  it('provides social, contact, and location footer links', () => {
    expect(footerLinks.social.map((link) => link.label)).toEqual([
      'Instagram',
      'TikTok',
      'WhatsApp',
      'Maps',
    ])
    expect(footerLinks.contact.email).toBe('hello@qumra.coffee')
    expect(footerLinks.location.address).toContain('Jl.')
  })

  it('provides three testimonials with customer context', () => {
    expect(testimonials).toHaveLength(3)
    expect(testimonials.every((item) => item.name && item.context && item.quote)).toBe(true)
  })
})
