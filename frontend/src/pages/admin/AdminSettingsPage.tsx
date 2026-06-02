import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router-dom'

import { useAdminAuth } from '../../hooks/useAdminAuth'
import {
  getAdminPages,
  getAdminSettings,
  updateAdminPages,
  updateAdminQRIS,
  updateAdminStoreSettings,
  updateAdminWhatsApp,
} from '../../lib/api'
import type { PageSectionInput } from '../../lib/types'

export function AdminSettingsPage() {
  const auth = useAdminAuth()
  const queryClient = useQueryClient()
  const settings = useQuery({
    queryKey: ['admin-settings', auth.token],
    queryFn: () => getAdminSettings(auth.token),
    enabled: auth.isAuthenticated,
  })
  const pages = useQuery({
    queryKey: ['admin-pages', auth.token],
    queryFn: () => getAdminPages(auth.token),
    enabled: auth.isAuthenticated,
  })
  const [storeForm, setStoreForm] = useState({
    address: undefined as string | undefined,
    faviconUrl: undefined as string | undefined,
    logoUrl: undefined as string | undefined,
    storeName: undefined as string | undefined,
    tagline: undefined as string | undefined,
  })
  const [qrisPayload, setQrisPayload] = useState<string | undefined>()
  const [sellerWhatsApp, setSellerWhatsApp] = useState<string | undefined>()
  const [message, setMessage] = useState('')

  const effectiveStoreForm = {
    address: storeForm.address ?? settings.data?.address ?? '',
    faviconUrl: storeForm.faviconUrl ?? settings.data?.faviconUrl ?? '',
    logoUrl: storeForm.logoUrl ?? settings.data?.logoUrl ?? '',
    storeName: storeForm.storeName ?? settings.data?.storeName ?? '',
    tagline: storeForm.tagline ?? settings.data?.tagline ?? '',
  }
  const effectiveQRISPayload = qrisPayload ?? settings.data?.staticQrisPayload ?? ''
  const effectiveSellerWhatsApp = sellerWhatsApp ?? settings.data?.sellerWhatsApp ?? ''

  const onSaved = async (nextMessage: string) => {
    setMessage(nextMessage)
    await queryClient.invalidateQueries({ queryKey: ['admin-settings', auth.token] })
  }
  const saveStore = useMutation({
    mutationFn: () => updateAdminStoreSettings(auth.token, effectiveStoreForm),
    onSuccess: () => onSaved('Setting toko tersimpan.'),
  })
  const saveQRIS = useMutation({
    mutationFn: () => updateAdminQRIS(auth.token, effectiveQRISPayload),
    onSuccess: () => onSaved('Payload QRIS tersimpan.'),
  })
  const saveWhatsApp = useMutation({
    mutationFn: () => updateAdminWhatsApp(auth.token, effectiveSellerWhatsApp),
    onSuccess: () => onSaved('WhatsApp seller tersimpan.'),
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
        <h1>Store Settings</h1>
        <span>Data sensitif hanya untuk admin</span>
      </div>
      {message ? <div className="admin-success">{message}</div> : null}
      {saveStore.isError || saveQRIS.isError || saveWhatsApp.isError || pages.isError ? (
        <div className="admin-error">Setting belum tersimpan. Coba cek inputnya.</div>
      ) : null}

      <div className="admin-detail-grid">
        <article className="admin-card">
          <h2>Profil Toko</h2>
          <div className="admin-form">
            <input className="input" placeholder="Nama toko" value={effectiveStoreForm.storeName} onChange={(event) => setStoreForm({ ...storeForm, storeName: event.target.value })} />
            <input className="input" placeholder="Tagline" value={effectiveStoreForm.tagline} onChange={(event) => setStoreForm({ ...storeForm, tagline: event.target.value })} />
            <textarea className="input" placeholder="Alamat" value={effectiveStoreForm.address} onChange={(event) => setStoreForm({ ...storeForm, address: event.target.value })} />
            <input className="input" placeholder="Logo URL" value={effectiveStoreForm.logoUrl} onChange={(event) => setStoreForm({ ...storeForm, logoUrl: event.target.value })} />
            <input className="input" placeholder="Favicon URL" value={effectiveStoreForm.faviconUrl} onChange={(event) => setStoreForm({ ...storeForm, faviconUrl: event.target.value })} />
            <button className="brutal-button" disabled={saveStore.isPending} onClick={() => saveStore.mutate()} type="button">
              Simpan Profil
            </button>
          </div>
        </article>

        <article className="admin-card">
          <h2>QRIS & WhatsApp</h2>
          <div className="admin-form">
            <textarea className="input qris-textarea" placeholder="Payload QRIS statis" value={effectiveQRISPayload} onChange={(event) => setQrisPayload(event.target.value)} />
            <button className="brutal-button secondary" disabled={saveQRIS.isPending} onClick={() => saveQRIS.mutate()} type="button">
              Simpan QRIS
            </button>
            <input className="input" placeholder="WhatsApp seller" value={effectiveSellerWhatsApp} onChange={(event) => setSellerWhatsApp(event.target.value)} />
            <button className="brutal-button secondary" disabled={saveWhatsApp.isPending} onClick={() => saveWhatsApp.mutate()} type="button">
              Simpan WhatsApp
            </button>
          </div>
        </article>

        <article className="admin-card admin-wide">
          <h2>Landing Page Sections</h2>
          {pages.isLoading ? <p>Memuat sections...</p> : null}
          {pages.data ? (
            <SectionsEditor
              initialSections={pages.data}
              token={auth.token}
              onSaved={() => onSaved('Section landing page tersimpan.')}
            />
          ) : null}
        </article>
      </div>
    </section>
  )
}

function SectionsEditor({
  initialSections,
  onSaved,
  token,
}: {
  initialSections: PageSectionInput[]
  onSaved: () => Promise<void>
  token: string
}) {
  const [sections, setSections] = useState<PageSectionInput[]>(initialSections)
  const [dirty, setDirty] = useState(false)
  const savePages = useMutation({
    mutationFn: () => updateAdminPages(token, sections),
    onSuccess: async () => {
      setDirty(false)
      await onSaved()
    },
  })

  return (
    <div className="admin-form">
      {sections.map((section, index) => (
        <div className="section-editor" key={section.sectionKey}>
          <input
            className="input"
            value={section.sectionKey}
            onChange={(event) => {
              setDirty(true)
              setSections(sections.map((item, itemIndex) => itemIndex === index ? { ...item, sectionKey: event.target.value } : item))
            }}
          />
          <input
            className="input"
            placeholder="Title"
            value={section.title}
            onChange={(event) => {
              setDirty(true)
              setSections(sections.map((item, itemIndex) => itemIndex === index ? { ...item, title: event.target.value } : item))
            }}
          />
          <textarea
            className="input"
            placeholder="Body"
            value={section.body}
            onChange={(event) => {
              setDirty(true)
              setSections(sections.map((item, itemIndex) => itemIndex === index ? { ...item, body: event.target.value } : item))
            }}
          />
          <label className="admin-check">
            <input
              checked={section.isActive}
              type="checkbox"
              onChange={(event) => {
                setDirty(true)
                setSections(sections.map((item, itemIndex) => itemIndex === index ? { ...item, isActive: event.target.checked } : item))
              }}
            />
            Active
          </label>
        </div>
      ))}
      {savePages.isError ? <div className="admin-error">Section belum tersimpan.</div> : null}
      <button className="brutal-button" disabled={!dirty || savePages.isPending} onClick={() => savePages.mutate()} type="button">
        {savePages.isPending ? 'Menyimpan...' : 'Simpan Sections'}
      </button>
    </div>
  )
}
