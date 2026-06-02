import { z } from 'zod'

import { fallbackProducts, fallbackStore } from './fallbacks'
import {
  adminOrderDetailSchema,
  adminStoreSettingsSchema,
  categorySchema,
  checkoutResultSchema,
  dashboardSummarySchema,
  expenseSchema,
  loginResultSchema,
  orderSchema,
  pageSectionSchema,
  paymentSchema,
  productSchema,
  publicOrderStatusSchema,
  publicPaymentSchema,
  productReportItemSchema,
  revenueReportSchema,
  storeSchema,
} from './schemas'
import type {
  AdminStoreSettings,
  AdminOrderDetail,
  ApiEnvelope,
  CartItem,
  Category,
  CategoryInput,
  CheckoutForm,
  CheckoutResult,
  DashboardSummary,
  ExpenseInput,
  Expense,
  LoginResult,
  Order,
  PageSection,
  PageSectionInput,
  Payment,
  Product,
  ProductInput,
  ProductReportItem,
  PublicOrderStatus,
  PublicPayment,
  ReportFilter,
  RevenueReport,
  Store,
} from './types'

const apiBaseUrl = import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080'
const demoFallbackEnabled = import.meta.env.VITE_ENABLE_DEMO_FALLBACK

export type ProductQuery = {
  category?: string
  limit?: number
  offset?: number
  search?: string
}

export function shouldUseDemoFallback(value: string | undefined) {
  return value === 'true'
}

export function buildProductsPath(query: ProductQuery = {}) {
  const params = new URLSearchParams()
  params.set('limit', String(query.limit ?? 50))
  params.set('offset', String(query.offset ?? 0))
  if (query.search?.trim()) {
    params.set('search', query.search.trim())
  }
  if (query.category?.trim()) {
    params.set('category', query.category.trim())
  }
  return `/api/public/products?${params.toString()}`
}

export function buildAdminReportPath(path: string, filter: ReportFilter) {
  const params = new URLSearchParams()
  if (filter.from) {
    params.set('from', filter.from)
  }
  if (filter.to) {
    params.set('to', filter.to)
  }
  const query = params.toString()
  return query ? `${path}?${query}` : path
}

export function validateOrderCode(value: string) {
  const normalized = value.trim().toUpperCase()
  if (!/^QMR-\d{8}-[A-F0-9]{16}$/.test(normalized)) {
    throw new Error('Format kode order tidak valid.')
  }
  return normalized
}

async function getJson<T>(
  path: string,
  schema: z.ZodType<T>,
  options: { timeoutMs?: number } = {},
): Promise<T> {
  const controller = new AbortController()
  const timeoutId =
    options.timeoutMs === undefined
      ? undefined
      : window.setTimeout(() => controller.abort(), options.timeoutMs)

  try {
    const response = await fetch(`${apiBaseUrl}${path}`, { signal: controller.signal })
    if (!response.ok) {
      throw new Error(`Request failed: ${response.status}`)
    }
    const envelope = (await response.json()) as ApiEnvelope<unknown>
    return schema.parse(envelope.data)
  } finally {
    window.clearTimeout(timeoutId)
  }
}

async function sendJson<T>(
  path: string,
  schema: z.ZodType<T>,
  options: { body?: unknown; method?: string; token?: string } = {},
): Promise<T> {
  const response = await fetch(`${apiBaseUrl}${path}`, {
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
    headers: {
      ...(options.body === undefined ? {} : { 'Content-Type': 'application/json' }),
      ...(options.token ? { Authorization: `Bearer ${options.token}` } : {}),
    },
    method: options.method ?? 'POST',
  })
  const envelope = (await response.json()) as ApiEnvelope<unknown> & {
    error?: { message?: string }
  }
  if (!response.ok) {
    throw new Error(envelope.error?.message ?? `Request failed: ${response.status}`)
  }
  return schema.parse(envelope.data)
}

export async function getStore(): Promise<Store> {
  try {
    return await getJson('/api/public/store', storeSchema, { timeoutMs: 900 })
  } catch {
    if (shouldUseDemoFallback(demoFallbackEnabled)) {
      return fallbackStore
    }
    throw new Error('Store belum bisa dimuat.')
  }
}

export async function getProducts(query: ProductQuery = {}): Promise<Product[]> {
  try {
    return await getJson(buildProductsPath(query), z.array(productSchema), {
      timeoutMs: 900,
    })
  } catch {
    if (shouldUseDemoFallback(demoFallbackEnabled)) {
      return fallbackProducts
    }
    throw new Error('Katalog belum bisa dimuat.')
  }
}

export async function getProduct(slug: string): Promise<Product | undefined> {
  try {
    return await getJson(`/api/public/products/${slug}`, productSchema, { timeoutMs: 900 })
  } catch {
    if (shouldUseDemoFallback(demoFallbackEnabled)) {
      return fallbackProducts.find((product) => product.slug === slug)
    }
    throw new Error('Produk belum bisa dimuat.')
  }
}

export async function getOrderStatus(orderCode: string): Promise<PublicOrderStatus> {
  const normalizedOrderCode = validateOrderCode(orderCode)
  return getJson(
    `/api/public/orders/${encodeURIComponent(normalizedOrderCode)}`,
    publicOrderStatusSchema,
  )
}

export function buildCreateOrderPayload(input: CheckoutForm) {
  return {
    address: input.address.trim(),
    customerName: input.customerName.trim(),
    customerWhatsapp: input.customerWhatsapp.trim(),
    items: input.items.map((item: CartItem) => ({
      productId: item.id,
      quantity: item.quantity,
    })),
    notes: input.notes.trim(),
  }
}

export function buildAdminProductPayload(input: ProductInput): ProductInput {
  return {
    categoryId: input.categoryId?.trim() || undefined,
    description: input.description.trim(),
    imageAlt: input.imageAlt.trim(),
    imageUrl: input.imageUrl.trim(),
    isActive: input.isActive,
    name: input.name.trim(),
    price: Number(input.price),
    sizeLabel: input.sizeLabel.trim(),
    slug: input.slug.trim() || buildSlugFromName(input.name),
    stock: Number(input.stock),
    tastingNotes: input.tastingNotes.trim(),
  }
}

export function buildSlugFromName(name: string) {
  return name
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
}

type ValidationResult<T extends string> = {
  errors: Partial<Record<T, string>>
  ok: boolean
}

export function validateAdminProductInput(input: ProductInput): ValidationResult<keyof ProductInput> {
  const payload = buildAdminProductPayload(input)
  const errors: Partial<Record<keyof ProductInput, string>> = {}
  if (!payload.name) {
    errors.name = 'Nama produk wajib diisi.'
  }
  if (!payload.slug) {
    errors.slug = 'Slug produk wajib diisi.'
  }
  if (!Number.isFinite(payload.price) || payload.price < 0) {
    errors.price = 'Harga tidak valid.'
  }
  if (!Number.isFinite(payload.stock) || payload.stock < 0) {
    errors.stock = 'Stok tidak valid.'
  }
  return { errors, ok: Object.keys(errors).length === 0 }
}

export function validateExpenseInput(input: ExpenseInput): ValidationResult<keyof ExpenseInput> {
  const errors: Partial<Record<keyof ExpenseInput, string>> = {}
  if (!input.title.trim()) {
    errors.title = 'Judul pengeluaran wajib diisi.'
  }
  if (!Number.isFinite(Number(input.amount)) || Number(input.amount) <= 0) {
    errors.amount = 'Nominal pengeluaran harus lebih dari 0.'
  }
  if (!input.expenseDate.trim()) {
    errors.expenseDate = 'Tanggal pengeluaran wajib diisi.'
  }
  if (input.title.trim().length > 160) {
    errors.title = 'Judul maksimal 160 karakter.'
  }
  if (input.notes.trim().length > 500) {
    errors.notes = 'Catatan maksimal 500 karakter.'
  }
  return { errors, ok: Object.keys(errors).length === 0 }
}

export async function createOrder(input: CheckoutForm): Promise<CheckoutResult> {
  return sendJson('/api/public/orders', checkoutResultSchema, {
    body: buildCreateOrderPayload(input),
  })
}

export async function getOrderPayment(orderCode: string): Promise<PublicPayment> {
  const normalizedOrderCode = validateOrderCode(orderCode)
  return getJson(
    `/api/public/orders/${encodeURIComponent(normalizedOrderCode)}/payment`,
    publicPaymentSchema,
  )
}

export async function getPageSections(): Promise<PageSection[]> {
  return getJson('/api/public/pages', z.array(pageSectionSchema), { timeoutMs: 900 })
}

export async function loginAdmin(email: string, password: string): Promise<LoginResult> {
  return sendJson('/api/auth/login', loginResultSchema, {
    body: { email, password },
  })
}

export async function getAdminDashboardSummary(token: string): Promise<DashboardSummary> {
  return sendJson('/api/admin/dashboard/summary', dashboardSummarySchema, {
    method: 'GET',
    token,
  })
}

export async function getAdminCategories(token: string): Promise<Category[]> {
  return sendJson('/api/admin/categories', z.array(categorySchema), {
    method: 'GET',
    token,
  })
}

export async function createAdminCategory(
  token: string,
  input: CategoryInput,
): Promise<Category> {
  return sendJson('/api/admin/categories', categorySchema, {
    body: { ...input, name: input.name.trim(), slug: input.slug.trim(), description: input.description.trim() },
    method: 'POST',
    token,
  })
}

export async function updateAdminCategory(
  token: string,
  categoryID: string,
  input: CategoryInput,
): Promise<Category> {
  return sendJson(`/api/admin/categories/${categoryID}`, categorySchema, {
    body: { ...input, name: input.name.trim(), slug: input.slug.trim(), description: input.description.trim() },
    method: 'PUT',
    token,
  })
}

export async function deleteAdminCategory(token: string, categoryID: string): Promise<unknown> {
  return sendJson(`/api/admin/categories/${categoryID}`, z.unknown(), {
    method: 'DELETE',
    token,
  })
}

export async function getAdminProducts(token: string): Promise<Product[]> {
  return sendJson('/api/admin/products', z.array(productSchema), {
    method: 'GET',
    token,
  })
}

export async function createAdminProduct(token: string, input: ProductInput): Promise<Product> {
  return sendJson('/api/admin/products', productSchema, {
    body: buildAdminProductPayload(input),
    method: 'POST',
    token,
  })
}

export async function updateAdminProduct(
  token: string,
  productID: string,
  input: ProductInput,
): Promise<Product> {
  return sendJson(`/api/admin/products/${productID}`, productSchema, {
    body: buildAdminProductPayload(input),
    method: 'PUT',
    token,
  })
}

export async function deleteAdminProduct(token: string, productID: string): Promise<unknown> {
  return sendJson(`/api/admin/products/${productID}`, z.unknown(), {
    method: 'DELETE',
    token,
  })
}

export async function getAdminSettings(token: string): Promise<AdminStoreSettings> {
  return sendJson('/api/admin/settings', adminStoreSettingsSchema, {
    method: 'GET',
    token,
  })
}

export async function updateAdminStoreSettings(
  token: string,
  input: Pick<AdminStoreSettings, 'storeName' | 'tagline' | 'logoUrl' | 'faviconUrl' | 'address'>,
): Promise<AdminStoreSettings> {
  return sendJson('/api/admin/settings/store', adminStoreSettingsSchema, {
    body: input,
    method: 'PUT',
    token,
  })
}

export async function updateAdminQRIS(
  token: string,
  staticQrisPayload: string,
): Promise<AdminStoreSettings> {
  return sendJson('/api/admin/settings/qris', adminStoreSettingsSchema, {
    body: { staticQrisPayload },
    method: 'PUT',
    token,
  })
}

export async function updateAdminWhatsApp(
  token: string,
  sellerWhatsApp: string,
): Promise<AdminStoreSettings> {
  return sendJson('/api/admin/settings/whatsapp', adminStoreSettingsSchema, {
    body: { sellerWhatsApp },
    method: 'PUT',
    token,
  })
}

export async function getAdminPages(token: string): Promise<PageSectionInput[]> {
  return sendJson('/api/admin/pages', z.array(pageSectionSchema.extend({ isActive: z.boolean() })), {
    method: 'GET',
    token,
  })
}

export async function updateAdminPages(
  token: string,
  sections: PageSectionInput[],
): Promise<PageSection[]> {
  return sendJson('/api/admin/pages', z.array(pageSectionSchema), {
    body: { sections },
    method: 'PUT',
    token,
  })
}

export async function getAdminOrders(token: string): Promise<Order[]> {
  return sendJson('/api/admin/orders', z.array(orderSchema), {
    method: 'GET',
    token,
  })
}

export async function getRevenueReport(
  token: string,
  filter: ReportFilter,
): Promise<RevenueReport> {
  return sendJson(buildAdminReportPath('/api/admin/reports/revenue', filter), revenueReportSchema, {
    method: 'GET',
    token,
  })
}

export async function getProductReport(
  token: string,
  filter: ReportFilter,
): Promise<ProductReportItem[]> {
  return sendJson(
    buildAdminReportPath('/api/admin/reports/products', filter),
    z.array(productReportItemSchema),
    {
      method: 'GET',
      token,
    },
  )
}

export async function createExpense(token: string, input: ExpenseInput): Promise<unknown> {
  return sendJson('/api/admin/expenses', expenseSchema, {
    body: {
      amount: Number(input.amount),
      expenseDate: input.expenseDate,
      notes: input.notes.trim(),
      title: input.title.trim(),
    },
    method: 'POST',
    token,
  })
}

export async function getExpenses(token: string): Promise<Expense[]> {
  return sendJson('/api/admin/expenses', z.array(expenseSchema), {
    method: 'GET',
    token,
  })
}

export async function updateExpense(
  token: string,
  expenseID: string,
  input: ExpenseInput,
): Promise<Expense> {
  return sendJson(`/api/admin/expenses/${expenseID}`, expenseSchema, {
    body: {
      amount: Number(input.amount),
      expenseDate: input.expenseDate,
      notes: input.notes.trim(),
      title: input.title.trim(),
    },
    method: 'PUT',
    token,
  })
}

export async function deleteExpense(token: string, expenseID: string): Promise<unknown> {
  return sendJson(`/api/admin/expenses/${expenseID}`, z.unknown(), {
    method: 'DELETE',
    token,
  })
}

export function buildReportExportUrl(filter: ReportFilter) {
  return `${apiBaseUrl}${buildAdminReportPath('/api/admin/reports/export', filter)}`
}

export async function downloadAdminReportCSV(token: string, filter: ReportFilter): Promise<string> {
  const response = await fetch(buildReportExportUrl(filter), {
    headers: { Authorization: `Bearer ${token}` },
  })
  if (!response.ok) {
    throw new Error(`Request failed: ${response.status}`)
  }
  return response.text()
}

export async function getAdminOrderDetail(token: string, orderID: string): Promise<AdminOrderDetail> {
  return sendJson(`/api/admin/orders/${orderID}`, adminOrderDetailSchema, {
    method: 'GET',
    token,
  })
}

export async function updateAdminOrderStatus(
  token: string,
  orderID: string,
  status: string,
): Promise<Order> {
  return sendJson(`/api/admin/orders/${orderID}/status`, orderSchema, {
    body: { status },
    method: 'PATCH',
    token,
  })
}

export async function updateAdminPaymentStatus(
  token: string,
  paymentID: string,
  status: string,
): Promise<Payment> {
  return sendJson(`/api/admin/payments/${paymentID}/status`, paymentSchema, {
    body: { status },
    method: 'PATCH',
    token,
  })
}
