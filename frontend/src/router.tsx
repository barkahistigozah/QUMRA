import { createBrowserRouter, type RouteObject } from 'react-router-dom'

import { AdminLayout } from './components/layout/AdminLayout'
import { PublicLayout } from './components/layout/PublicLayout'
import { AboutPage } from './pages/AboutPage'
import { AdminDashboardPage } from './pages/admin/AdminDashboardPage'
import { AdminCategoriesPage } from './pages/admin/AdminCategoriesPage'
import { AdminExpensesPage } from './pages/admin/AdminExpensesPage'
import { AdminLoginPage } from './pages/admin/AdminLoginPage'
import { AdminOrderDetailPage } from './pages/admin/AdminOrderDetailPage'
import { AdminOrdersPage } from './pages/admin/AdminOrdersPage'
import { AdminProductsPage } from './pages/admin/AdminProductsPage'
import { AdminReportsPage } from './pages/admin/AdminReportsPage'
import { AdminSettingsPage } from './pages/admin/AdminSettingsPage'
import { CartPage } from './pages/CartPage'
import { CatalogPage } from './pages/CatalogPage'
import { CheckoutPage } from './pages/CheckoutPage'
import { ContactPage } from './pages/ContactPage'
import { FaqPage } from './pages/FaqPage'
import { HomePage } from './pages/HomePage'
import { NotFoundPage } from './pages/NotFoundPage'
import { OrderStatusPage } from './pages/OrderStatusPage'
import { PaymentPage } from './pages/PaymentPage'
import { PrivacyNoticePage } from './pages/PrivacyNoticePage'
import { ProductDetailPage } from './pages/ProductDetailPage'

export const routes: RouteObject[] = [
  {
    path: '/',
    element: <PublicLayout />,
    errorElement: <NotFoundPage />,
    children: [
      { index: true, element: <HomePage /> },
      { path: 'catalog', element: <CatalogPage /> },
      { path: 'products/:slug', element: <ProductDetailPage /> },
      { path: 'cart', element: <CartPage /> },
      { path: 'checkout', element: <CheckoutPage /> },
      { path: 'payment/:orderCode', element: <PaymentPage /> },
      { path: 'about', element: <AboutPage /> },
      { path: 'contact', element: <ContactPage /> },
      { path: 'faq', element: <FaqPage /> },
      { path: 'privacy', element: <PrivacyNoticePage /> },
      { path: 'order-status', element: <OrderStatusPage /> },
    ],
  },
  { path: '/admin/login', element: <AdminLoginPage /> },
  {
    path: '/admin',
    element: <AdminLayout />,
    children: [
      { index: true, element: <AdminDashboardPage /> },
      { path: 'orders', element: <AdminOrdersPage /> },
      { path: 'orders/:id', element: <AdminOrderDetailPage /> },
      { path: 'products', element: <AdminProductsPage /> },
      { path: 'categories', element: <AdminCategoriesPage /> },
      { path: 'settings', element: <AdminSettingsPage /> },
      { path: 'reports', element: <AdminReportsPage /> },
      { path: 'expenses', element: <AdminExpensesPage /> },
    ],
  },
]

export const router = createBrowserRouter(routes)
