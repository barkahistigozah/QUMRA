import type { Category, Product, Store } from './types'

export const fallbackStore: Store = {
  storeName: 'QUMRA',
  tagline: 'Bold coffee for daily voltage.',
  sellerWhatsApp: '6281234567890',
  logoUrl: '',
  faviconUrl: '',
  address: 'Jakarta, Indonesia',
}

export const fallbackCategories: Category[] = [
  {
    id: 'cold-brew',
    name: 'Cold Brew',
    slug: 'cold-brew',
    description: 'Kopi dingin siap minum.',
    isActive: true,
    createdAt: '2026-05-27T00:00:00Z',
    updatedAt: '2026-05-27T00:00:00Z',
  },
  {
    id: 'beans',
    name: 'Beans',
    slug: 'beans',
    description: 'Roasted beans untuk seduh di rumah.',
    isActive: true,
    createdAt: '2026-05-27T00:00:00Z',
    updatedAt: '2026-05-27T00:00:00Z',
  },
]

export const fallbackProducts: Product[] = [
  {
    id: 'neon-cold-brew',
    categoryName: 'Cold Brew',
    imageAlt: 'Neon Cold Brew QUMRA',
    name: 'Neon Cold Brew',
    slug: 'neon-cold-brew',
    description: 'Cold brew bright, clean, dan siap jadi bahan bakar hari panjang.',
    tastingNotes: 'citrus, cacao, brown sugar',
    sizeLabel: '250 ml',
    price: 28000,
    stock: 18,
    isActive: true,
    createdAt: '2026-05-27T00:00:00Z',
    updatedAt: '2026-05-27T00:00:00Z',
  },
  {
    id: 'midnight-espresso',
    categoryName: 'Beans',
    imageAlt: 'Midnight Espresso beans QUMRA',
    name: 'Midnight Espresso',
    slug: 'midnight-espresso',
    description: 'Blend tegas untuk espresso, moka pot, atau iced latte rumahan.',
    tastingNotes: 'dark chocolate, molasses, toasted nut',
    sizeLabel: '200 g',
    price: 72000,
    stock: 9,
    isActive: true,
    createdAt: '2026-05-27T00:00:00Z',
    updatedAt: '2026-05-27T00:00:00Z',
  },
  {
    id: 'pink-noise-latte',
    categoryName: 'Ready to Drink',
    imageAlt: 'Pink Noise Latte QUMRA',
    name: 'Pink Noise Latte',
    slug: 'pink-noise-latte',
    description: 'Latte botolan creamy dengan karakter kopi yang tetap maju.',
    tastingNotes: 'milk caramel, vanilla, espresso',
    sizeLabel: '250 ml',
    price: 32000,
    stock: 14,
    isActive: true,
    createdAt: '2026-05-27T00:00:00Z',
    updatedAt: '2026-05-27T00:00:00Z',
  },
]
