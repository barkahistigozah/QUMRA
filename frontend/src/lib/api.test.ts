import { afterEach, describe, expect, it, vi } from 'vitest'

import {
  buildCreateOrderPayload,
  buildAdminReportPath,
  buildAdminProductPayload,
  buildSlugFromName,
  deleteAdminProduct,
  deleteAdminCategory,
  deleteExpense,
  downloadAdminReportCSV,
  updateAdminCategory,
  updateExpense,
  buildProductsPath,
  validateAdminProductInput,
  validateExpenseInput,
  shouldUseDemoFallback,
  validateOrderCode,
} from './api'

describe('api helpers', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })
  it('builds backend-driven product query params', () => {
    expect(
      buildProductsPath({
        category: 'coffee-beans',
        limit: 12,
        offset: 24,
        search: 'citrus cacao',
      }),
    ).toBe('/api/public/products?limit=12&offset=24&search=citrus+cacao&category=coffee-beans')
  })

  it('keeps demo fallback disabled unless explicitly enabled', () => {
    expect(shouldUseDemoFallback(undefined)).toBe(false)
    expect(shouldUseDemoFallback('false')).toBe(false)
    expect(shouldUseDemoFallback('true')).toBe(true)
  })

  it('validates public order code format before lookup', () => {
    expect(validateOrderCode('QMR-20260527-ABCDEF1234567890')).toBe(
      'QMR-20260527-ABCDEF1234567890',
    )
    expect(() => validateOrderCode('QMR-TEST')).toThrow('Format kode order tidak valid.')
  })

  it('builds checkout payload without trusting frontend totals', () => {
    expect(
      buildCreateOrderPayload({
        address: 'Jakarta',
        customerName: 'Barka',
        customerWhatsapp: '08123456789',
        items: [
          {
            id: '550e8400-e29b-41d4-a716-446655440000',
            name: 'QUMRA House Blend',
            price: 85000,
            quantity: 2,
            slug: 'qumra-house-blend',
            stock: 8,
          },
        ],
        notes: 'Grind medium',
      }),
    ).toEqual({
      address: 'Jakarta',
      customerName: 'Barka',
      customerWhatsapp: '08123456789',
      items: [{ productId: '550e8400-e29b-41d4-a716-446655440000', quantity: 2 }],
      notes: 'Grind medium',
    })
  })

  it('builds admin report date filters', () => {
    expect(buildAdminReportPath('/api/admin/reports/revenue', { from: '2026-05-01', to: '2026-05-31' })).toBe(
      '/api/admin/reports/revenue?from=2026-05-01&to=2026-05-31',
    )
  })

  it('normalizes admin product payload', () => {
    expect(
      buildAdminProductPayload({
        categoryId: '',
        description: ' Bold ',
        imageAlt: 'Pack',
        imageUrl: ' https://cdn.example/pack.jpg ',
        isActive: false,
        name: ' Test Roast ',
        price: 99000,
        sizeLabel: '250g',
        slug: ' test-roast ',
        stock: 12,
        tastingNotes: 'cocoa',
      }),
    ).toEqual({
      categoryId: undefined,
      description: 'Bold',
      imageAlt: 'Pack',
      imageUrl: 'https://cdn.example/pack.jpg',
      isActive: false,
      name: 'Test Roast',
      price: 99000,
      sizeLabel: '250g',
      slug: 'test-roast',
      stock: 12,
      tastingNotes: 'cocoa',
    })
  })

  it('builds product slug from product name for non-SEO users', () => {
    expect(buildSlugFromName('  Kopi Susu Gula Aren 250g!  ')).toBe('kopi-susu-gula-aren-250g')
    expect(buildSlugFromName('Espresso -- House Blend')).toBe('espresso-house-blend')
  })

  it('validates admin product fields before submit', () => {
    const invalid = validateAdminProductInput({
      categoryId: undefined,
      description: '',
      imageAlt: '',
      imageUrl: '',
      isActive: true,
      name: '',
      price: -1,
      sizeLabel: '',
      slug: '',
      stock: -1,
      tastingNotes: '',
    })

    expect(invalid.ok).toBe(false)
    expect(invalid.errors.name).toBeTruthy()
    expect(invalid.errors.slug).toBeTruthy()
    expect(invalid.errors.price).toBeTruthy()
    expect(invalid.errors.stock).toBeTruthy()
  })

  it('validates expense fields before submit', () => {
    const invalid = validateExpenseInput({
      amount: 0,
      expenseDate: '',
      notes: '',
      title: '',
    })

    expect(invalid.ok).toBe(false)
    expect(invalid.errors.title).toBeTruthy()
    expect(invalid.errors.amount).toBeTruthy()
    expect(invalid.errors.expenseDate).toBeTruthy()
  })

  it('validates expense length limits before submit', () => {
    const invalid = validateExpenseInput({
      amount: 250000,
      expenseDate: '2026-05-20',
      notes: 'n'.repeat(501),
      title: 't'.repeat(161),
    })

    expect(invalid.ok).toBe(false)
    expect(invalid.errors.title).toBe('Judul maksimal 160 karakter.')
    expect(invalid.errors.notes).toBe('Catatan maksimal 500 karakter.')
  })

  it('downloads CSV export with bearer token', async () => {
    const fetchMock = vi.spyOn(globalThis, 'fetch').mockResolvedValue({
      ok: true,
      text: async () => 'order_code,total_amount\nQMR-1,85000\n',
    } as Response)

    const csv = await downloadAdminReportCSV('admin-token', {
      from: '2026-05-01',
      to: '2026-05-31',
    })

    expect(csv).toContain('order_code,total_amount')
    expect(fetchMock).toHaveBeenCalledWith(
      'http://localhost:8080/api/admin/reports/export?from=2026-05-01&to=2026-05-31',
      expect.objectContaining({
        headers: expect.objectContaining({ Authorization: 'Bearer admin-token' }),
      }),
    )
  })

  it('deletes admin products with bearer token', async () => {
    const fetchMock = vi.spyOn(globalThis, 'fetch').mockResolvedValue({
      ok: true,
      json: async () => ({ data: {} }),
    } as Response)

    await deleteAdminProduct('admin-token', 'product-1')

    expect(fetchMock).toHaveBeenCalledWith(
      'http://localhost:8080/api/admin/products/product-1',
      expect.objectContaining({
        headers: expect.objectContaining({ Authorization: 'Bearer admin-token' }),
        method: 'DELETE',
      }),
    )
  })

  it('updates and deletes admin categories with bearer token', async () => {
    const fetchMock = vi.spyOn(globalThis, 'fetch').mockResolvedValue({
      ok: true,
      json: async () => ({
        data: {
          createdAt: '2026-05-01T00:00:00Z',
          description: '',
          id: 'category-1',
          isActive: true,
          name: 'Beans',
          slug: 'beans',
          updatedAt: '2026-05-01T00:00:00Z',
        },
      }),
    } as Response)

    await updateAdminCategory('admin-token', 'category-1', {
      description: '',
      isActive: true,
      name: 'Beans',
      slug: 'beans',
    })
    await deleteAdminCategory('admin-token', 'category-1')

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      'http://localhost:8080/api/admin/categories/category-1',
      expect.objectContaining({ method: 'PUT' }),
    )
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      'http://localhost:8080/api/admin/categories/category-1',
      expect.objectContaining({ method: 'DELETE' }),
    )
  })

  it('updates and deletes expenses with bearer token', async () => {
    const fetchMock = vi.spyOn(globalThis, 'fetch').mockResolvedValue({
      ok: true,
      json: async () => ({
        data: {
          amount: 250000,
          createdAt: '2026-05-01T00:00:00Z',
          expenseDate: '2026-05-20T00:00:00Z',
          id: 'expense-1',
          notes: '',
          title: 'Beans restock',
          updatedAt: '2026-05-01T00:00:00Z',
        },
      }),
    } as Response)

    await updateExpense('admin-token', 'expense-1', {
      amount: 250000,
      expenseDate: '2026-05-20',
      notes: '',
      title: 'Beans restock',
    })
    await deleteExpense('admin-token', 'expense-1')

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      'http://localhost:8080/api/admin/expenses/expense-1',
      expect.objectContaining({ method: 'PUT' }),
    )
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      'http://localhost:8080/api/admin/expenses/expense-1',
      expect.objectContaining({ method: 'DELETE' }),
    )
  })
})
