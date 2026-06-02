import { z } from 'zod'

export const storeSchema = z.object({
  storeName: z.string().catch('QUMRA'),
  tagline: z.string().catch('Bold coffee for daily voltage.'),
  sellerWhatsApp: z.string().catch('6281234567890'),
  logoUrl: z.string().catch(''),
  faviconUrl: z.string().catch(''),
  address: z.string().catch('Jakarta, Indonesia'),
})

export const productSchema = z.object({
  id: z.string(),
  categoryId: z.string().optional().nullable().transform((value) => value ?? undefined),
  categoryName: z.string().optional().catch(''),
  imageUrl: z.string().optional().nullable().transform((value) => value ?? undefined),
  imageAlt: z.string().optional().nullable().transform((value) => value ?? undefined),
  name: z.string(),
  slug: z.string(),
  description: z.string().catch(''),
  tastingNotes: z.string().catch(''),
  sizeLabel: z.string().catch(''),
  price: z.number(),
  stock: z.number(),
  isActive: z.boolean(),
  createdAt: z.string(),
  updatedAt: z.string(),
})

export const categorySchema = z.object({
  id: z.string(),
  name: z.string(),
  slug: z.string(),
  description: z.string().catch(''),
  isActive: z.boolean(),
  createdAt: z.string(),
  updatedAt: z.string(),
})

export const adminStoreSettingsSchema = storeSchema.extend({
  id: z.string(),
  staticQrisPayload: z.string().catch(''),
  createdAt: z.string(),
  updatedAt: z.string(),
})

export const publicOrderStatusSchema = z.object({
  orderCode: z.string(),
  totalAmount: z.number(),
  status: z.string(),
  paymentStatus: z.string(),
  createdAt: z.string(),
  updatedAt: z.string(),
})

export const pageSectionSchema = z.object({
  sectionKey: z.string(),
  title: z.string(),
  body: z.string(),
  sortOrder: z.number(),
})

export const checkoutResultSchema = z.object({
  orderCode: z.string(),
  totalAmount: z.number(),
  paymentStatus: z.string(),
  qrisPayload: z.string(),
  whatsAppUrl: z.string(),
  whatsAppMessage: z.string(),
})

export const publicPaymentSchema = z.object({
  orderCode: z.string(),
  amount: z.number(),
  status: z.string(),
})

export const authUserSchema = z.object({
  id: z.string(),
  name: z.string(),
  email: z.string(),
  role: z.string(),
})

export const loginResultSchema = z.object({
  token: z.string(),
  user: authUserSchema,
})

export const orderSchema = z.object({
  id: z.string(),
  orderCode: z.string(),
  customerName: z.string(),
  customerWhatsapp: z.string(),
  address: z.string().catch(''),
  notes: z.string().catch(''),
  totalAmount: z.number(),
  status: z.string(),
  createdAt: z.string(),
  updatedAt: z.string(),
})

export const paymentSchema = z.object({
  id: z.string(),
  orderId: z.string(),
  method: z.string(),
  amount: z.number(),
  status: z.string(),
  qrisPayload: z.string().catch(''),
  createdAt: z.string(),
  updatedAt: z.string(),
})

export const orderItemSchema = z.object({
  id: z.string(),
  orderId: z.string(),
  productId: z.string(),
  productName: z.string(),
  unitPrice: z.number(),
  quantity: z.number(),
  subtotal: z.number(),
  createdAt: z.string(),
})

export const adminOrderDetailSchema = z.object({
  order: orderSchema,
  items: z.array(orderItemSchema),
  payment: paymentSchema,
})

export const dashboardSummarySchema = z.object({
  todayRevenue: z.number(),
  weekRevenue: z.number(),
  monthRevenue: z.number(),
  totalOrders: z.number(),
  waitingPaymentOrders: z.number(),
  paidOrders: z.number(),
  processingOrders: z.number(),
  completedOrders: z.number(),
})

export const revenueReportSchema = z.object({
  totalRevenue: z.number(),
  orderCount: z.number(),
  averageOrderValue: z.number(),
  paymentStatusSummary: z.record(z.string(), z.number()),
})

export const productReportItemSchema = z.object({
  productId: z.string(),
  productName: z.string(),
  quantitySold: z.number(),
  revenue: z.number(),
})

export const expenseSchema = z.object({
  id: z.string(),
  title: z.string(),
  amount: z.number(),
  expenseDate: z.string(),
  notes: z.string().catch(''),
  createdAt: z.string(),
  updatedAt: z.string().catch(''),
})
