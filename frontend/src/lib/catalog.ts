import type { Product } from './types'

const rupiahFormatter = new Intl.NumberFormat('id-ID', {
  currency: 'IDR',
  maximumFractionDigits: 0,
  style: 'currency',
})

export function formatRupiah(value: number) {
  return rupiahFormatter.format(value).replace(/\s/g, '')
}

export function getPrimaryCategory(product: Product) {
  return product.categoryName?.trim() || 'Uncategorized'
}

export function filterProducts(
  products: Product[],
  filter: { search?: string; category?: string },
) {
  const search = filter.search?.trim().toLowerCase() ?? ''
  const category = filter.category?.trim().toLowerCase() ?? ''

  return products.filter((product) => {
    const matchesSearch =
      search === '' ||
      product.name.toLowerCase().includes(search) ||
      product.description.toLowerCase().includes(search) ||
      product.tastingNotes.toLowerCase().includes(search)
    const matchesCategory =
      category === '' || getPrimaryCategory(product).toLowerCase() === category
    return matchesSearch && matchesCategory
  })
}

export function uniqueCategories(products: Product[]) {
  return Array.from(new Set(products.map(getPrimaryCategory))).sort((a, b) =>
    a.localeCompare(b),
  )
}
