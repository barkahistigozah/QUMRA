import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Pencil, Plus, Trash2, X } from 'lucide-react'
import { Link } from 'react-router-dom'

import { useAdminAuth } from '../../hooks/useAdminAuth'
import { createExpense, deleteExpense, getExpenses, updateExpense, validateExpenseInput } from '../../lib/api'
import { formatRupiah } from '../../lib/catalog'
import type { Expense, ExpenseInput } from '../../lib/types'

function todayDate() {
  return new Date().toISOString().slice(0, 10)
}

function normalizeExpenseDate(value: string) {
  return value.slice(0, 10)
}

const blankExpense = (): ExpenseInput => ({
  amount: 0,
  expenseDate: todayDate(),
  notes: '',
  title: '',
})

export function AdminExpensesPage() {
  const auth = useAdminAuth()
  const queryClient = useQueryClient()
  const [selected, setSelected] = useState<Expense | undefined>()
  const [form, setForm] = useState<ExpenseInput>(() => blankExpense())
  const [isFormOpen, setIsFormOpen] = useState(false)
  const [message, setMessage] = useState('')
  const [search, setSearch] = useState('')

  const expenses = useQuery({
    queryKey: ['admin-expenses', auth.token],
    queryFn: () => getExpenses(auth.token),
    enabled: auth.isAuthenticated,
  })

  const saveExpense = useMutation({
    mutationFn: () => {
      const validation = validateExpenseInput(form)
      if (!validation.ok) {
        throw new Error(Object.values(validation.errors)[0] ?? 'Data pengeluaran tidak valid.')
      }
      return selected
        ? updateExpense(auth.token, selected.id, form)
        : createExpense(auth.token, form)
    },
    onSuccess: async () => {
      setMessage('Pengeluaran tersimpan.')
      closeForm()
      await queryClient.invalidateQueries({ queryKey: ['admin-expenses', auth.token] })
      await queryClient.invalidateQueries({ queryKey: ['admin-revenue-report', auth.token] })
    },
  })

  const removeExpense = useMutation({
    mutationFn: (expenseID: string) => deleteExpense(auth.token, expenseID),
    onSuccess: async () => {
      setMessage('Pengeluaran dihapus.')
      closeForm()
      await queryClient.invalidateQueries({ queryKey: ['admin-expenses', auth.token] })
      await queryClient.invalidateQueries({ queryKey: ['admin-revenue-report', auth.token] })
    },
  })
  const filteredExpenses = (expenses.data ?? []).filter((expense) => {
    const query = search.trim().toLowerCase()
    if (!query) {
      return true
    }
    return [expense.title, expense.notes, normalizeExpenseDate(expense.expenseDate)].some((value) =>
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

  const openNewForm = () => {
    setSelected(undefined)
    setForm(blankExpense())
    setIsFormOpen(true)
  }

  const closeForm = () => {
    setSelected(undefined)
    setForm(blankExpense())
    setIsFormOpen(false)
  }

  const validation = validateExpenseInput(form)

  return (
    <section className="admin-stack">
      <div className="admin-page-header">
        <h1>Pengeluaran</h1>
        <button className="brutal-button" type="button" onClick={openNewForm}>
          <Plus data-icon="inline-start" />
          Tambah Pengeluaran
        </button>
      </div>

      {message ? <div className="admin-success">{message}</div> : null}
      {saveExpense.isError || removeExpense.isError ? (
        <div className="admin-error">Pengeluaran belum tersimpan. Cek field lalu coba lagi.</div>
      ) : null}

      <article className="admin-card admin-wide">
        <div className="admin-card-header">
          <h2>Daftar Pengeluaran</h2>
          <span>{filteredExpenses.length} pengeluaran</span>
        </div>
        <input
          aria-label="Cari pengeluaran"
          className="input admin-search-input"
          placeholder="Cari pengeluaran"
          value={search}
          onChange={(event) => setSearch(event.target.value)}
        />
        <div className="admin-table">
          {expenses.isLoading ? <div className="admin-muted-copy">Memuat pengeluaran...</div> : null}
          {!expenses.isLoading && filteredExpenses.length === 0 ? (
            <div className="admin-muted-copy">Belum ada pengeluaran yang cocok.</div>
          ) : null}
          {filteredExpenses.map((expense) => (
            <div className="admin-row admin-expense-row" key={expense.id}>
              <span>{expense.title}</span>
              <strong>{formatRupiah(expense.amount)}</strong>
              <span>{normalizeExpenseDate(expense.expenseDate)}</span>
              <span className="admin-row-actions">
                <button
                  aria-label={`Edit ${expense.title}`}
                  className="admin-action-button"
                  type="button"
                  onClick={() => {
                    setSelected(expense)
                    setForm({
                      amount: expense.amount,
                      expenseDate: normalizeExpenseDate(expense.expenseDate),
                      notes: expense.notes,
                      title: expense.title,
                    })
                    setIsFormOpen(true)
                  }}
                >
                  <Pencil aria-hidden="true" />
                  Edit
                </button>
                <button
                  aria-label={`Delete ${expense.title}`}
                  className="admin-action-button danger"
                  disabled={removeExpense.isPending}
                  type="button"
                  onClick={() => {
                    if (window.confirm(`Hapus expense ${expense.title}?`)) {
                      removeExpense.mutate(expense.id)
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
            <h2>{selected ? 'Edit Pengeluaran' : 'Pengeluaran Baru'}</h2>
            <button className="icon-button small" type="button" aria-label="Tutup form expense" onClick={closeForm}>
              <X />
            </button>
          </div>
          <div className="admin-form">
            <input className="input" placeholder="Judul" value={form.title} onChange={(event) => setForm({ ...form, title: event.target.value })} />
            {validation.errors.title ? <span className="field-error">{validation.errors.title}</span> : null}
            <input className="input" min={0} type="number" value={form.amount} onChange={(event) => setForm({ ...form, amount: Number(event.target.value) })} />
            {validation.errors.amount ? <span className="field-error">{validation.errors.amount}</span> : null}
            <input className="input" type="date" value={form.expenseDate} onChange={(event) => setForm({ ...form, expenseDate: event.target.value })} />
            {validation.errors.expenseDate ? <span className="field-error">{validation.errors.expenseDate}</span> : null}
            <textarea className="input" placeholder="Catatan" value={form.notes} onChange={(event) => setForm({ ...form, notes: event.target.value })} />
            {validation.errors.notes ? <span className="field-error">{validation.errors.notes}</span> : null}
            <button className="brutal-button" disabled={saveExpense.isPending || !validation.ok} onClick={() => saveExpense.mutate()} type="button">
              {saveExpense.isPending ? 'Menyimpan...' : 'Simpan Pengeluaran'}
            </button>
          </div>
        </article>
      ) : null}
    </section>
  )
}
