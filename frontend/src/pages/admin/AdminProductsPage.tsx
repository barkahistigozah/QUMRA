import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Pencil, Plus, Trash2, X } from 'lucide-react'
import { Link } from 'react-router-dom'

import { useAdminAuth } from '../../hooks/useAdminAuth'
import {
  createAdminProduct,
  buildSlugFromName,
  deleteAdminProduct,
  getAdminCategories,
  getAdminProducts,
  updateAdminProduct,
  validateAdminProductInput,
} from '../../lib/api'
import { formatRupiah } from '../../lib/catalog'
import type { Product, ProductInput } from '../../lib/types'

const blankProduct: ProductInput = {
  categoryId: undefined,
  description: '',
  imageAlt: '',
  imageUrl: '',
  isActive: true,
  name: '',
  price: 0,
  sizeLabel: '',
  slug: '',
  stock: 0,
  tastingNotes: '',
}

export function AdminProductsPage() {
  const auth = useAdminAuth()
  const queryClient = useQueryClient()
  const [selected, setSelected] = useState<Product | undefined>()
  const [form, setForm] = useState<ProductInput>(blankProduct)
  const [isProductFormOpen, setIsProductFormOpen] = useState(false)
  const [message, setMessage] = useState('')
  const [search, setSearch] = useState('')

  const products = useQuery({
    queryKey: ['admin-products', auth.token],
    queryFn: () => getAdminProducts(auth.token),
    enabled: auth.isAuthenticated,
  })
  const categories = useQuery({
    queryKey: ['admin-categories', auth.token],
    queryFn: () => getAdminCategories(auth.token),
    enabled: auth.isAuthenticated,
  })
  const saveProduct = useMutation({
    mutationFn: () => {
      const validation = validateAdminProductInput(form)
      if (!validation.ok) {
        throw new Error(Object.values(validation.errors)[0] ?? 'Data produk tidak valid.')
      }
      return selected
        ? updateAdminProduct(auth.token, selected.id, form)
        : createAdminProduct(auth.token, form)
    },
    onSuccess: async () => {
      setMessage('Produk tersimpan.')
      setSelected(undefined)
      setForm(blankProduct)
      setIsProductFormOpen(false)
      await queryClient.invalidateQueries({ queryKey: ['admin-products', auth.token] })
    },
  })
  const deleteProduct = useMutation({
    mutationFn: (productID: string) => deleteAdminProduct(auth.token, productID),
    onSuccess: async () => {
      setMessage('Produk dihapus.')
      setSelected(undefined)
      setForm(blankProduct)
      setIsProductFormOpen(false)
      await queryClient.invalidateQueries({ queryKey: ['admin-products', auth.token] })
    },
  })
  const productValidation = validateAdminProductInput(form)
  const filteredProducts = (products.data ?? []).filter((product) => {
    const query = search.trim().toLowerCase()
    if (!query) {
      return true
    }
    return [product.name, product.categoryName ?? '', product.slug].some((value) =>
      value.toLowerCase().includes(query),
    )
  })

  if (!auth.isAuthenticated) {
    return (
      <div className="admin-card">
        <h1>Login dibutuhkan</h1>
        <Link className="brutal-button" to="/admin/login">
          Login Admin
        </Link>
      </div>
    )
  }

  return (
    <section className="admin-stack">
      <div className="admin-page-header">
        <h1>Produk</h1>
        <span>{filteredProducts.length} produk</span>
      </div>
      {message ? <div className="admin-success">{message}</div> : null}
      {saveProduct.isError || deleteProduct.isError ? (
        <div className="admin-error">Data belum tersimpan. Cek field lalu coba lagi.</div>
      ) : null}

      <div className="admin-detail-grid">
        <article className="admin-card admin-wide">
          <div className="admin-card-header">
            <h2>Daftar Produk</h2>
            <button
              className="brutal-button"
              type="button"
              onClick={() => {
                setSelected(undefined)
                setForm(blankProduct)
                setIsProductFormOpen(true)
              }}
            >
              <Plus data-icon="inline-start" />
              Tambah Produk
            </button>
          </div>
          <input
            aria-label="Cari produk"
            className="input admin-search-input"
            placeholder="Cari produk"
            value={search}
            onChange={(event) => setSearch(event.target.value)}
          />
          <div className="admin-table">
            {products.isLoading ? <div className="admin-muted-copy">Memuat produk...</div> : null}
            {!products.isLoading && filteredProducts.length === 0 ? (
              <div className="admin-muted-copy">Belum ada produk yang cocok.</div>
            ) : null}
            {filteredProducts.map((product) => (
              <div className="admin-row admin-product-row" key={product.id}>
                <span>{product.name}</span>
                <span>{formatRupiah(product.price)}</span>
                <span>{product.stock} stok</span>
                <span className="status-pill">{product.isActive ? 'active' : 'inactive'}</span>
                <span className="admin-row-actions">
                  <button
                    aria-label={`Edit ${product.name}`}
                    className="admin-action-button"
                    onClick={() => {
                      setSelected(product)
                      setForm({
                        categoryId: product.categoryId,
                        description: product.description,
                        imageAlt: product.imageAlt ?? '',
                        imageUrl: product.imageUrl ?? '',
                        isActive: product.isActive,
                        name: product.name,
                        price: product.price,
                        sizeLabel: product.sizeLabel,
                        slug: product.slug || buildSlugFromName(product.name),
                        stock: product.stock,
                        tastingNotes: product.tastingNotes,
                      })
                      setIsProductFormOpen(true)
                    }}
                    type="button"
                  >
                    <Pencil aria-hidden="true" />
                    Edit
                  </button>
                  <button
                    aria-label={`Delete ${product.name}`}
                    className="admin-action-button danger"
                    disabled={deleteProduct.isPending}
                    onClick={() => {
                      if (window.confirm(`Hapus produk ${product.name}?`)) {
                        deleteProduct.mutate(product.id)
                      }
                    }}
                    type="button"
                  >
                    <Trash2 aria-hidden="true" />
                    Delete
                  </button>
                </span>
              </div>
            ))}
          </div>
        </article>

        {isProductFormOpen ? (
        <article className="admin-card">
          <div className="admin-card-header">
            <h2>{selected ? 'Edit Produk' : 'Produk Baru'}</h2>
            <button className="icon-button small" type="button" aria-label="Tutup form produk" onClick={() => setIsProductFormOpen(false)}>
              <X />
            </button>
          </div>
          <div className="admin-form">
            <input
              className="input"
              placeholder="Nama produk"
              value={form.name}
              onChange={(event) => {
                const name = event.target.value
                setForm({ ...form, name, slug: buildSlugFromName(name) })
              }}
            />
            {productValidation.errors.name ? <span className="field-error">{productValidation.errors.name}</span> : null}
            <label className="field">
              <span>Slug otomatis</span>
              <input aria-label="Slug otomatis" className="input admin-input" readOnly value={form.slug} />
            </label>
            {productValidation.errors.slug ? <span className="field-error">{productValidation.errors.slug}</span> : null}
            <label className="field">
              <span>Kategori Produk</span>
              <select
                aria-label="Kategori produk"
                className="input admin-input"
                value={form.categoryId ?? ''}
                onChange={(event) => setForm({ ...form, categoryId: event.target.value || undefined })}
              >
                <option value="">Tanpa kategori</option>
                {(categories.data ?? [])
                  .filter((category) => category.isActive)
                  .map((category) => (
                    <option key={category.id} value={category.id}>
                      {category.name}
                    </option>
                  ))}
              </select>
            </label>
            {categories.isLoading ? <span className="admin-muted-copy">Memuat kategori...</span> : null}
            <textarea className="input" placeholder="Deskripsi" value={form.description} onChange={(event) => setForm({ ...form, description: event.target.value })} />
            <input className="input" placeholder="Tasting notes" value={form.tastingNotes} onChange={(event) => setForm({ ...form, tastingNotes: event.target.value })} />
            <input className="input" placeholder="Ukuran" value={form.sizeLabel} onChange={(event) => setForm({ ...form, sizeLabel: event.target.value })} />
            <input className="input" min={0} placeholder="Harga" type="number" value={form.price} onChange={(event) => setForm({ ...form, price: Number(event.target.value) })} />
            {productValidation.errors.price ? <span className="field-error">{productValidation.errors.price}</span> : null}
            <input className="input" min={0} placeholder="Stok" type="number" value={form.stock} onChange={(event) => setForm({ ...form, stock: Number(event.target.value) })} />
            {productValidation.errors.stock ? <span className="field-error">{productValidation.errors.stock}</span> : null}
            <input className="input" placeholder="Image URL" value={form.imageUrl} onChange={(event) => setForm({ ...form, imageUrl: event.target.value })} />
            <input className="input" placeholder="Image alt" value={form.imageAlt} onChange={(event) => setForm({ ...form, imageAlt: event.target.value })} />
            <label className="admin-check">
              <input checked={form.isActive} type="checkbox" onChange={(event) => setForm({ ...form, isActive: event.target.checked })} />
              Active
            </label>
            <button className="brutal-button" disabled={saveProduct.isPending || !productValidation.ok} onClick={() => saveProduct.mutate()} type="button">
              {saveProduct.isPending ? 'Menyimpan...' : 'Simpan Produk'}
            </button>
          </div>
        </article>
        ) : null}
      </div>
    </section>
  )
}
