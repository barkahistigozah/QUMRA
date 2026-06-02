export type ApiEnvelope<T> = {
  data: T
}

export type Store = {
  storeName: string
  tagline: string
  sellerWhatsApp: string
  logoUrl: string
  faviconUrl: string
  address: string
}

export type Product = {
  id: string
  categoryId?: string
  categoryName?: string
  imageUrl?: string
  imageAlt?: string
  name: string
  slug: string
  description: string
  tastingNotes: string
  sizeLabel: string
  price: number
  stock: number
  isActive: boolean
  createdAt: string
  updatedAt: string
}

export type ProductInput = {
  categoryId?: string
  name: string
  slug: string
  description: string
  tastingNotes: string
  sizeLabel: string
  price: number
  stock: number
  isActive: boolean
  imageUrl: string
  imageAlt: string
}

export type Category = {
  id: string
  name: string
  slug: string
  description: string
  isActive: boolean
  createdAt: string
  updatedAt: string
}

export type CategoryInput = {
  name: string
  slug: string
  description: string
  isActive: boolean
}

export type PublicOrderStatus = {
  orderCode: string
  totalAmount: number
  status: string
  paymentStatus: string
  createdAt: string
  updatedAt: string
}

export type PageSection = {
  sectionKey: string
  title: string
  body: string
  sortOrder: number
}

export type CartItem = {
  id: string
  name: string
  slug: string
  price: number
  quantity: number
  stock: number
  imageUrl?: string
  sizeLabel?: string
}

export type CheckoutForm = {
  customerName: string
  customerWhatsapp: string
  address: string
  notes: string
  items: CartItem[]
}

export type CheckoutResult = {
  orderCode: string
  totalAmount: number
  paymentStatus: string
  qrisPayload: string
  whatsAppUrl: string
  whatsAppMessage: string
}

export type PublicPayment = {
  orderCode: string
  amount: number
  status: string
}

export type AuthUser = {
  id: string
  name: string
  email: string
  role: string
}

export type LoginResult = {
  token: string
  user: AuthUser
}

export type Payment = {
  id: string
  orderId: string
  method: string
  amount: number
  status: string
  qrisPayload: string
  createdAt: string
  updatedAt: string
}

export type Order = {
  id: string
  orderCode: string
  customerName: string
  customerWhatsapp: string
  address: string
  notes: string
  totalAmount: number
  status: string
  createdAt: string
  updatedAt: string
}

export type OrderItem = {
  id: string
  orderId: string
  productId: string
  productName: string
  unitPrice: number
  quantity: number
  subtotal: number
  createdAt: string
}

export type AdminOrderDetail = {
  order: Order
  items: OrderItem[]
  payment: Payment
}

export type DashboardSummary = {
  todayRevenue: number
  weekRevenue: number
  monthRevenue: number
  totalOrders: number
  waitingPaymentOrders: number
  paidOrders: number
  processingOrders: number
  completedOrders: number
}

export type AdminStoreSettings = Store & {
  id: string
  staticQrisPayload: string
  createdAt: string
  updatedAt: string
}

export type PageSectionInput = PageSection & {
  isActive: boolean
}

export type ReportFilter = {
  from: string
  to: string
}

export type RevenueReport = {
  totalRevenue: number
  orderCount: number
  averageOrderValue: number
  paymentStatusSummary: Record<string, number>
}

export type ProductReportItem = {
  productId: string
  productName: string
  quantitySold: number
  revenue: number
}

export type ExpenseInput = {
  title: string
  amount: number
  expenseDate: string
  notes: string
}

export type Expense = ExpenseInput & {
  id: string
  createdAt: string
  updatedAt: string
}
