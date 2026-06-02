import { useDeferredValue, useMemo, useState } from 'react'

import { ProductGrid } from '../components/product/ProductGrid'
import { Input } from '../components/ui/input'
import { useProducts } from '../hooks/usePublicData'
import { uniqueCategories } from '../lib/catalog'

export function CatalogPage() {
  const [search, setSearch] = useState('')
  const [category, setCategory] = useState('')
  const deferredSearch = useDeferredValue(search)
  const { data: categoryProducts = [] } = useProducts({ limit: 50 })
  const {
    data: products = [],
    isError,
    isLoading,
  } = useProducts({
    category,
    limit: 50,
    search: deferredSearch,
  })
  const categories = useMemo(() => uniqueCategories(categoryProducts), [categoryProducts])

  return (
    <section className="page-section">
      <div className="section-header">
        <p className="section-label">Katalog</p>
        <h1 className="section-title">Coffee menu tanpa basa-basi.</h1>
        <p className="section-copy">
          Cari berdasarkan nama, notes rasa, atau kategori. Produk publik tidak
          membutuhkan login.
        </p>
      </div>

      <div className="toolbar">
        <div className="field">
          <label htmlFor="search">Search</label>
          <Input
            id="search"
            placeholder="Cari cold brew, espresso, cacao..."
            value={search}
            onChange={(event) => setSearch(event.target.value)}
          />
        </div>
        <div className="field">
          <label htmlFor="category">Kategori</label>
          <select
            className="input"
            id="category"
            value={category}
            onChange={(event) => setCategory(event.target.value)}
          >
            <option value="">Semua kategori</option>
            {categories.map((item) => (
              <option key={item} value={item}>
                {item}
              </option>
            ))}
          </select>
        </div>
      </div>

      {isError ? (
        <div className="error-state">Katalog belum bisa dimuat. Coba lagi sebentar lagi.</div>
      ) : isLoading && products.length === 0 ? (
        <div className="empty-state">Memuat katalog...</div>
      ) : (
        <ProductGrid products={products} />
      )}
    </section>
  )
}
