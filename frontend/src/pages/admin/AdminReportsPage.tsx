import { useMemo, useState } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'

import { useAdminAuth } from '../../hooks/useAdminAuth'
import { downloadAdminReportCSV, getProductReport, getRevenueReport } from '../../lib/api'
import { formatRupiah } from '../../lib/catalog'

export function AdminReportsPage() {
  const auth = useAdminAuth()
  const today = new Date().toISOString().slice(0, 10)
  const firstDay = useMemo(() => today.slice(0, 8) + '01', [today])
  const [filter, setFilter] = useState({ from: firstDay, to: today })
  const [exportError, setExportError] = useState('')

  const revenue = useQuery({
    queryKey: ['admin-revenue-report', auth.token, filter],
    queryFn: () => getRevenueReport(auth.token, filter),
    enabled: auth.isAuthenticated,
  })
  const products = useQuery({
    queryKey: ['admin-product-report', auth.token, filter],
    queryFn: () => getProductReport(auth.token, filter),
    enabled: auth.isAuthenticated,
  })
  const exportReport = useMutation({
    mutationFn: () => downloadAdminReportCSV(auth.token, filter),
    onSuccess: (csv) => {
      setExportError('')
      const url = window.URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }))
      const link = document.createElement('a')
      link.href = url
      link.download = `qumra-report-${filter.from}-${filter.to}.csv`
      link.click()
      window.URL.revokeObjectURL(url)
    },
    onError: (error) => setExportError(error instanceof Error ? error.message : 'Export gagal.'),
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

  const report = revenue.data

  return (
    <section className="admin-stack">
      <div className="admin-page-header">
        <h1>Laporan</h1>
        <button className="brutal-button secondary" disabled={exportReport.isPending} onClick={() => exportReport.mutate()} type="button">
          {exportReport.isPending ? 'Exporting...' : 'Export CSV'}
        </button>
      </div>
      {revenue.isError || products.isError ? (
        <div className="admin-error">Laporan belum bisa dimuat.</div>
      ) : null}
      {exportError ? <div className="admin-error">Export CSV gagal: {exportError}</div> : null}

      <div className="admin-card filter-bar">
        <label>
          Dari
          <input className="input" type="date" value={filter.from} onChange={(event) => setFilter({ ...filter, from: event.target.value })} />
        </label>
        <label>
          Sampai
          <input className="input" type="date" value={filter.to} onChange={(event) => setFilter({ ...filter, to: event.target.value })} />
        </label>
      </div>

      <div className="metric-grid">
        <div className="admin-card">
          <span>Omzet valid</span>
          <strong>{formatRupiah(report?.totalRevenue ?? 0)}</strong>
        </div>
        <div className="admin-card">
          <span>Order paid</span>
          <strong>{report?.orderCount ?? 0}</strong>
        </div>
        <div className="admin-card">
          <span>Average order</span>
          <strong>{formatRupiah(report?.averageOrderValue ?? 0)}</strong>
        </div>
      </div>

      <div className="admin-detail-grid">
        <article className="admin-card">
          <h2>Payment Status</h2>
          <div className="status-list">
            {Object.entries(report?.paymentStatusSummary ?? {}).map(([status, count]) => (
              <span className="status-pill" key={status}>
                {status}: {count}
              </span>
            ))}
          </div>
        </article>
        <article className="admin-card">
          <h2>Produk Terlaris</h2>
          <div className="admin-table">
            {(products.data ?? []).map((product) => (
              <div className="admin-row" key={product.productId}>
                <span>{product.productName}</span>
                <span>{product.quantitySold} sold</span>
                <strong>{formatRupiah(product.revenue)}</strong>
              </div>
            ))}
          </div>
        </article>
      </div>
    </section>
  )
}
