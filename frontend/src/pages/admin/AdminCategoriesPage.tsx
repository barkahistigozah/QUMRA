import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Pencil, Plus, Trash2, X } from 'lucide-react'
import { Link } from 'react-router-dom'

import { useAdminAuth } from '../../hooks/useAdminAuth'
import {
  buildSlugFromName,
  createAdminCategory,
  deleteAdminCategory,
  getAdminCategories,
  updateAdminCategory,
} from '../../lib/api'
import type { Category, CategoryInput } from '../../lib/types'

const blankCategory: CategoryInput = {
  description: '',
  isActive: true,
  name: '',
  slug: '',
}

export function AdminCategoriesPage() {
  const auth = useAdminAuth()
  const queryClient = useQueryClient()
  const [selected, setSelected] = useState<Category | undefined>()
  const [form, setForm] = useState<CategoryInput>(blankCategory)
  const [isFormOpen, setIsFormOpen] = useState(false)
  const [message, setMessage] = useState('')
  const [search, setSearch] = useState('')

  const categories = useQuery({
    queryKey: ['admin-categories', auth.token],
    queryFn: () => getAdminCategories(auth.token),
    enabled: auth.isAuthenticated,
  })

  const saveCategory = useMutation({
    mutationFn: () =>
      selected
        ? updateAdminCategory(auth.token, selected.id, form)
        : createAdminCategory(auth.token, form),
    onSuccess: async () => {
      setMessage('Kategori tersimpan.')
      closeForm()
      await queryClient.invalidateQueries({ queryKey: ['admin-categories', auth.token] })
    },
  })

  const removeCategory = useMutation({
    mutationFn: (categoryID: string) => deleteAdminCategory(auth.token, categoryID),
    onSuccess: async () => {
      setMessage('Kategori dihapus.')
      closeForm()
      await queryClient.invalidateQueries({ queryKey: ['admin-categories', auth.token] })
    },
  })
  const filteredCategories = (categories.data ?? []).filter((category) => {
    const query = search.trim().toLowerCase()
    if (!query) {
      return true
    }
    return [category.name, category.slug].some((value) => value.toLowerCase().includes(query))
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

  const openNewForm = () => {
    setSelected(undefined)
    setForm(blankCategory)
    setIsFormOpen(true)
  }

  const closeForm = () => {
    setSelected(undefined)
    setForm(blankCategory)
    setIsFormOpen(false)
  }

  return (
    <section className="admin-stack">
      <div className="admin-page-header">
        <h1>Kategori</h1>
        <button className="brutal-button" type="button" onClick={openNewForm}>
          <Plus data-icon="inline-start" />
          Tambah Kategori
        </button>
      </div>

      {message ? <div className="admin-success">{message}</div> : null}
      {saveCategory.isError || removeCategory.isError ? (
        <div className="admin-error">Kategori belum tersimpan. Cek field lalu coba lagi.</div>
      ) : null}

      <article className="admin-card admin-wide">
        <div className="admin-card-header">
          <h2>Daftar Kategori</h2>
          <span>{filteredCategories.length} kategori</span>
        </div>
        <input
          aria-label="Cari kategori"
          className="input admin-search-input"
          placeholder="Cari kategori"
          value={search}
          onChange={(event) => setSearch(event.target.value)}
        />
        <div className="admin-table">
          {categories.isLoading ? <div className="admin-muted-copy">Memuat kategori...</div> : null}
          {!categories.isLoading && filteredCategories.length === 0 ? (
            <div className="admin-muted-copy">Belum ada kategori yang cocok.</div>
          ) : null}
          {filteredCategories.map((category) => (
            <div className="admin-row admin-category-row" key={category.id}>
              <span>{category.name}</span>
              <span>{category.slug}</span>
              <span className="status-pill">{category.isActive ? 'active' : 'inactive'}</span>
              <span className="admin-row-actions">
                <button
                  aria-label={`Edit ${category.name}`}
                  className="admin-action-button"
                  type="button"
                  onClick={() => {
                    setSelected(category)
                    setForm({
                      description: category.description,
                      isActive: category.isActive,
                      name: category.name,
                      slug: category.slug || buildSlugFromName(category.name),
                    })
                    setIsFormOpen(true)
                  }}
                >
                  <Pencil aria-hidden="true" />
                  Edit
                </button>
                <button
                  aria-label={`Delete ${category.name}`}
                  className="admin-action-button danger"
                  disabled={removeCategory.isPending}
                  type="button"
                  onClick={() => {
                    if (window.confirm(`Hapus kategori ${category.name}?`)) {
                      removeCategory.mutate(category.id)
                    }
                  }}
                >
                  <Trash2 aria-hidden="true" />
                  Delete
                </button>
              </span>
            </div>
          ))}
        </div>
      </article>

      {isFormOpen ? (
        <article className="admin-card">
          <div className="admin-card-header">
            <h2>{selected ? 'Edit Kategori' : 'Kategori Baru'}</h2>
            <button className="icon-button small" type="button" aria-label="Tutup form kategori" onClick={closeForm}>
              <X />
            </button>
          </div>
          <div className="admin-form">
            <input
              className="input"
              placeholder="Nama kategori"
              value={form.name}
              onChange={(event) => {
                const name = event.target.value
                setForm({ ...form, name, slug: buildSlugFromName(name) })
              }}
            />
            <label className="field">
              <span>Slug otomatis</span>
              <input aria-label="Slug otomatis" className="input admin-input" readOnly value={form.slug} />
            </label>
            <textarea
              className="input"
              placeholder="Deskripsi"
              value={form.description}
              onChange={(event) => setForm({ ...form, description: event.target.value })}
            />
            <label className="admin-check">
              <input
                checked={form.isActive}
                type="checkbox"
                onChange={(event) => setForm({ ...form, isActive: event.target.checked })}
              />
              Active
            </label>
            <button
              className="brutal-button"
              disabled={saveCategory.isPending || !form.name.trim()}
              type="button"
              onClick={() => saveCategory.mutate()}
            >
              {saveCategory.isPending ? 'Menyimpan...' : 'Simpan Kategori'}
            </button>
          </div>
        </article>
      ) : null}
    </section>
  )
}
