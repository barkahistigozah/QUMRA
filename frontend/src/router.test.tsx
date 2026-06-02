import '@testing-library/jest-dom/vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { routes } from './router'

vi.mock('./hooks/usePublicData', () => ({
  useProducts: () => ({ data: [], isError: false, isLoading: false }),
  useStore: () => ({ data: { storeName: 'QUMRA' } }),
}))

vi.mock('./hooks/useCart', () => ({
  useCart: () => ({
    itemCount: 3,
    items: [
      {
        id: 'coffee-1',
        name: 'Midnight Espresso',
        price: 45000,
        quantity: 3,
        sizeLabel: '250g',
        slug: 'midnight-espresso',
        stock: 12,
      },
    ],
    removeItem: vi.fn(),
    subtotal: 135000,
    updateQuantity: vi.fn(),
  }),
}))

vi.mock('./lib/api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('./lib/api')>()

  return {
    ...actual,
    getAdminDashboardSummary: vi.fn(async () => ({
      todayRevenue: 125000,
      weekRevenue: 725000,
      totalOrders: 8,
      waitingPaymentOrders: 2,
    })),
    getAdminProducts: vi.fn(async () => [
      {
        categoryId: 'cat-1',
        categoryName: 'Beans',
        createdAt: '2026-05-01T00:00:00Z',
        description: 'Bold roast',
        id: 'product-1',
        imageAlt: 'Midnight pack',
        imageUrl: 'https://cdn.example/midnight.jpg',
        isActive: true,
        name: 'Midnight Espresso',
        price: 45000,
        sizeLabel: '250g',
        slug: 'midnight-espresso',
        stock: 12,
        tastingNotes: 'cocoa',
        updatedAt: '2026-05-01T00:00:00Z',
      },
    ]),
    getAdminCategories: vi.fn(async () => [
      {
        createdAt: '2026-05-01T00:00:00Z',
        description: '',
        id: 'cat-1',
        isActive: true,
        name: 'Beans',
        slug: 'beans',
        updatedAt: '2026-05-01T00:00:00Z',
      },
    ]),
    getExpenses: vi.fn(async () => [
      {
        amount: 250000,
        createdAt: '2026-05-01T00:00:00Z',
        expenseDate: '2026-05-20T00:00:00Z',
        id: 'expense-1',
        notes: 'Arabica green beans',
        title: 'Beans restock',
        updatedAt: '2026-05-01T00:00:00Z',
      },
    ]),
    getRevenueReport: vi.fn(async () => ({
      averageOrderValue: 45000,
      orderCount: 3,
      paymentStatusSummary: { paid: 3 },
      totalRevenue: 135000,
    })),
    getProductReport: vi.fn(async () => []),
    getAdminOrders: vi.fn(async () => []),
    loginAdmin: vi.fn(async () => ({
      token: 'admin-token',
      user: { id: 1, name: 'Admin QUMRA', email: 'admin@qumra.local', role: 'admin' },
    })),
  }
})

function renderRoute(initialEntry: string) {
  const queryClient = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false },
    },
  })
  const router = createMemoryRouter(routes, { initialEntries: [initialEntry] })

  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  )

  return router
}

describe('router', () => {
  afterEach(() => {
    cleanup()
  })

  beforeEach(() => {
    window.sessionStorage.clear()
  })

  function loginAsAdmin() {
    window.sessionStorage.setItem('qumra-admin-token', 'admin-token')
    window.sessionStorage.setItem(
      'qumra-admin-user',
      JSON.stringify({ id: 1, name: 'Admin QUMRA', email: 'admin@qumra.local', role: 'admin' }),
    )
  }

  it('renders admin login without the dashboard shell', () => {
    renderRoute('/admin/login')

    expect(screen.getByRole('heading', { name: /masuk qumra admin/i })).toBeInTheDocument()
    expect(screen.queryByRole('navigation', { name: /navigasi admin/i })).not.toBeInTheDocument()
  })

  it('redirects unauthenticated admin visitors to the admin login page', async () => {
    const router = renderRoute('/admin')

    await waitFor(() => expect(router.state.location.pathname).toBe('/admin/login'))
    expect(screen.getByRole('heading', { name: /masuk qumra admin/i })).toBeInTheDocument()
  })

  it('redirects to the admin dashboard after a successful login', async () => {
    const user = userEvent.setup()
    const router = renderRoute('/admin/login')

    await user.type(screen.getByLabelText(/password/i), 'secret-password')
    await user.click(screen.getByRole('button', { name: /login/i }))

    await waitFor(() => expect(router.state.location.pathname).toBe('/admin'))
  })

  it('shows a logout button on the authenticated admin dashboard', async () => {
    loginAsAdmin()

    renderRoute('/admin')

    expect(await screen.findByRole('button', { name: /logout/i })).toBeInTheDocument()
  })

  it('shows explicit add, edit, and delete product actions, category selector, and auto-fills slug from name', async () => {
    const user = userEvent.setup()
    loginAsAdmin()

    renderRoute('/admin/products')

    expect(await screen.findByRole('button', { name: /tambah produk/i })).toBeInTheDocument()
    expect(await screen.findByRole('button', { name: /edit midnight espresso/i })).toBeInTheDocument()
    expect(await screen.findByRole('button', { name: /delete midnight espresso/i })).toBeInTheDocument()
    expect(screen.queryByPlaceholderText(/nama produk/i)).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /tambah produk/i }))
    expect(await screen.findByLabelText(/kategori produk/i)).toBeInTheDocument()
    expect(screen.getByRole('option', { name: /beans/i })).toBeInTheDocument()
    await user.type(screen.getByPlaceholderText(/nama produk/i), 'Kopi Susu Gula Aren')

    expect(screen.getByLabelText(/slug otomatis/i)).toHaveValue('kopi-susu-gula-aren')
  })

  it('renders categories on a dedicated admin page with add, edit, and delete actions', async () => {
    const user = userEvent.setup()
    loginAsAdmin()

    renderRoute('/admin/categories')

    expect(await screen.findByRole('button', { name: /tambah kategori/i })).toBeInTheDocument()
    expect(await screen.findByRole('button', { name: /edit beans/i })).toBeInTheDocument()
    expect(await screen.findByRole('button', { name: /delete beans/i })).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /tambah kategori/i }))

    expect(screen.getByPlaceholderText(/nama kategori/i)).toBeInTheDocument()
  })

  it('keeps category management out of the products page', async () => {
    loginAsAdmin()

    renderRoute('/admin/products')

    expect(await screen.findByRole('button', { name: /tambah produk/i })).toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: /kategori/i })).not.toBeInTheDocument()
  })

  it('renders expenses on a dedicated admin page with add, edit, and delete actions', async () => {
    const user = userEvent.setup()
    loginAsAdmin()

    renderRoute('/admin/expenses')

    expect(await screen.findByRole('button', { name: /tambah pengeluaran/i })).toBeInTheDocument()
    expect(await screen.findByRole('button', { name: /edit beans restock/i })).toBeInTheDocument()
    expect(await screen.findByRole('button', { name: /delete beans restock/i })).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /tambah pengeluaran/i }))

    expect(screen.getByPlaceholderText(/judul/i)).toBeInTheDocument()
  })

  it('keeps expense management out of the reports page', async () => {
    loginAsAdmin()

    renderRoute('/admin/reports')

    expect(await screen.findByRole('heading', { name: /laporan/i })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /tambah pengeluaran/i })).not.toBeInTheDocument()
    expect(screen.queryByPlaceholderText(/judul/i)).not.toBeInTheDocument()
  })

  it('keeps Cart as an action button but removes it from the public menu links', () => {
    renderRoute('/')

    expect(screen.queryByRole('link', { name: 'Cart' })).not.toBeInTheDocument()
    expect(screen.getAllByRole('link', { name: /cart 3/i })).toHaveLength(2)
  })

  it('renders cart as a checkout modal instead of a full page section', () => {
    renderRoute('/cart')

    const dialog = screen.getByRole('dialog', { name: /keranjang order/i })

    expect(dialog).toBeInTheDocument()
    expect(within(dialog).getByRole('link', { name: /checkout/i })).toBeInTheDocument()
  })
})
