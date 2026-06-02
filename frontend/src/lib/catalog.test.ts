import { describe, expect, it } from 'vitest'

import { filterProducts, formatRupiah, getPrimaryCategory } from './catalog'
import type { Product } from './types'

const products: Product[] = [
  {
    id: '1',
    name: 'Neon Cold Brew',
    slug: 'neon-cold-brew',
    description: 'Cold brew clean dan bright.',
    tastingNotes: 'citrus, cacao',
    sizeLabel: '250 ml',
    categoryName: 'Cold Brew',
    price: 28000,
    stock: 12,
    isActive: true,
    createdAt: '2026-05-27T00:00:00Z',
    updatedAt: '2026-05-27T00:00:00Z',
  },
  {
    id: '2',
    name: 'Midnight Espresso',
    slug: 'midnight-espresso',
    description: 'Espresso roast untuk manual brew.',
    tastingNotes: 'dark chocolate',
    sizeLabel: '200 g',
    categoryName: 'Beans',
    price: 72000,
    stock: 0,
    isActive: true,
    createdAt: '2026-05-27T00:00:00Z',
    updatedAt: '2026-05-27T00:00:00Z',
  },
]

describe('catalog helpers', () => {
  it('formats IDR prices without decimal noise', () => {
    expect(formatRupiah(28000)).toBe('Rp28.000')
  })

  it('filters products by search text and category', () => {
    expect(filterProducts(products, { search: 'espresso', category: 'Beans' })).toEqual([
      products[1],
    ])
  })

  it('uses Uncategorized when product has no category name', () => {
    expect(getPrimaryCategory({ ...products[0], categoryName: '' })).toBe('Uncategorized')
  })
})
