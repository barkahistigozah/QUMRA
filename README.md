# QUMRA

QUMRA adalah web app UMKM kopi untuk menampilkan landing page, katalog produk, checkout tanpa akun, pembayaran QRIS dinamis, konfirmasi order via WhatsApp, dan panel admin untuk operasional toko.

Project ini dibuat sebagai monorepo full-stack dengan frontend React, backend Go, database PostgreSQL, migration versioning, dan Docker Compose agar mudah dijalankan secara lokal maupun disiapkan untuk deployment.

## Table of Contents

- [Overview](#overview)
- [Key Features](#key-features)
- [Tech Stack](#tech-stack)
- [Project Structure](#project-structure)
- [Architecture](#architecture)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Environment Variables](#environment-variables)
- [Running the App](#running-the-app)
- [Default Development Account](#default-development-account)
- [User Flow](#user-flow)
- [Admin Flow](#admin-flow)
- [Database Schema](#database-schema)
- [Sequence Diagram](#sequence-diagram)
- [API Overview](#api-overview)
- [Testing and Development Commands](#testing-and-development-commands)
- [Security Notes](#security-notes)
- [Production Checklist](#production-checklist)

## Overview

QUMRA membantu UMKM kopi menjual produk secara online tanpa membangun payment gateway penuh. Customer dapat melihat katalog, memasukkan produk ke cart, checkout sebagai guest, lalu mendapatkan QRIS dinamis sesuai nominal order. Setelah membayar, customer diarahkan ke WhatsApp seller untuk konfirmasi.

Validasi pembayaran masih dilakukan manual oleh admin atau seller berdasarkan mutasi QRIS/notifikasi merchant. Jadi, aplikasi ini berperan sebagai katalog, order management, QRIS amount generator, dan admin dashboard.

Target utama:

- Customer dapat membeli produk kopi dengan flow yang cepat dan jelas.
- Seller dapat mengelola produk, kategori, order, status pembayaran, setting toko, konten landing page, expense, dan laporan.
- Developer dapat menjalankan seluruh stack dengan Docker Compose.

## Key Features

### Public Website

- Landing page QUMRA.
- Katalog produk dengan search, filter kategori, pagination limit/offset.
- Detail produk berdasarkan slug.
- Cart di frontend.
- Guest checkout tanpa login.
- Payment page QRIS.
- Order status lookup menggunakan order code.
- About, contact, FAQ, dan privacy notice.
- WhatsApp confirmation link otomatis setelah checkout.

### Admin Panel

- Login admin dengan token auth.
- Session backend tersimpan di database.
- Dashboard ringkasan revenue dan order.
- CRUD kategori.
- CRUD produk dan gambar utama produk.
- Manajemen order.
- Update status order.
- Update status payment.
- Store settings: nama toko, tagline, logo, favicon, alamat.
- QRIS settings: static QRIS payload seller.
- WhatsApp settings: nomor seller.
- Page sections management untuk konten landing page.
- Revenue report.
- Product report.
- Export laporan CSV.
- Expense CRUD.
- Audit log untuk aktivitas penting.

### Backend and Data

- REST API dengan Go Gin.
- PostgreSQL sebagai database utama.
- sqlc untuk typed query generation.
- goose untuk database migration.
- QRIS dynamic payload generator internal.
- CORS dan security headers middleware.
- Rate limiting sederhana untuk login dan public order lookup.
- Consistent response envelope.

## Tech Stack

| Layer | Technology |
| --- | --- |
| Frontend | React 19, TypeScript, Vite |
| Routing | React Router |
| Data fetching | TanStack Query |
| Styling | Tailwind CSS, shadcn/ui style components |
| Validation | Zod |
| Backend | Go 1.26, Gin |
| Database | PostgreSQL |
| DB queries | sqlc |
| Migration | goose |
| Auth | Bearer token/JWT-style token with persisted auth sessions |
| Payment helper | QRIS dynamic payload generator |
| Runtime/dev | Docker Compose, Bun |

## Project Structure

```text
.
├── backend/
│   ├── cmd/api/                    # Backend entrypoint
│   └── internal/
│       ├── auth/                   # Token issue/validation
│       ├── config/                 # Environment config
│       ├── database/               # PostgreSQL connection and sqlc generated code
│       ├── handler/                # HTTP handlers and repository implementation
│       ├── httpserver/             # Gin router
│       ├── middleware/             # CORS, security headers
│       ├── qris/                   # QRIS dynamic payload generator
│       └── response/               # API response envelope
├── db/
│   ├── migrations/                 # goose migrations
│   └── queries/                    # sqlc query definitions
├── docs/
│   ├── api/                        # HTTP request examples
│   ├── qa/                         # Regression checklist
│   └── security/                   # Backup and incident response notes
├── frontend/
│   ├── public/                     # Public assets
│   └── src/
│       ├── components/             # Shared UI components
│       ├── hooks/                  # React hooks
│       ├── lib/                    # API client, schemas, types, helpers
│       └── pages/                  # Public and admin pages
├── docker-compose.yml
├── Makefile
├── sqlc.yaml
└── README.md
```

## Architecture

```mermaid
flowchart LR
  Customer["Customer Browser"] --> FE["React + TypeScript Frontend"]
  Admin["Admin Browser"] --> FE

  FE --> API["Go Gin REST API"]
  API --> DB["PostgreSQL"]
  API --> QRIS["Internal QRIS Generator"]
  API --> WA["WhatsApp Redirect URL"]

  SQLC["sqlc"] --> API
  Goose["goose migrations"] --> DB
  Compose["Docker Compose"] --> FE
  Compose --> API
  Compose --> DB
```

Frontend hanya mengirim item checkout berupa `productId` dan `quantity`. Backend mengambil harga dan stok dari database, menghitung total order, membuat order code, membuat payment record, menghasilkan QRIS payload dengan nominal final, lalu mengembalikan link WhatsApp.

## Prerequisites

Untuk development lokal:

- WSL Ubuntu atau Linux shell.
- Docker dan Docker Compose.
- Bun 1.3+.
- Go 1.26+.
- PostgreSQL client optional.
- goose dan sqlc optional jika ingin menjalankan migration/generate secara manual.

Jika menggunakan Docker Compose, Go dan Bun lokal tidak wajib untuk menjalankan service karena runtime sudah disediakan oleh container.

## Installation

Masuk ke folder project setelah repository di-clone:

```bash
cd QUMRA
```

Copy environment sample:

```bash
cp .env.example .env
```

Install dependency frontend:

```bash
cd frontend
bun install
cd ..
```

Download dependency backend:

```bash
cd backend
go mod download
cd ..
```

## Environment Variables

Contoh konfigurasi tersedia di `.env.example`.

| Variable | Description | Default development |
| --- | --- | --- |
| `APP_ENV` | Environment aplikasi | `development` |
| `API_PORT` | Port backend API | `8080` |
| `FRONTEND_ORIGIN` | Origin frontend untuk CORS | `http://localhost:5173` |
| `AUTH_TOKEN_SECRET` | Secret untuk token auth | wajib diganti untuk production |
| `POSTGRES_DB` | Nama database | `qumra` |
| `POSTGRES_USER` | User database | `qumra` |
| `POSTGRES_PASSWORD` | Password database | `qumra_dev_password` |
| `DATABASE_URL` | Connection string PostgreSQL | `postgres://qumra:qumra_dev_password@localhost:5432/qumra?sslmode=disable` |
| `VITE_API_BASE_URL` | Base URL API dari frontend | `http://localhost:8080` |
| `ENABLE_UNAUTH_ADMIN` | Bypass auth admin untuk development/debug tertentu | `false` |

Catatan: `ENABLE_UNAUTH_ADMIN=true` tidak boleh dipakai di production. Backend menolak konfigurasi production jika flag ini aktif.

## Running the App

### Run with Docker Compose

```bash
docker compose up --build
```

Compose akan menjalankan:

- PostgreSQL di `localhost:5432`.
- Migration service menggunakan goose.
- Backend API di `http://localhost:8080`.
- Frontend Vite dev server di `http://localhost:5173`.

Health check:

```bash
curl http://localhost:8080/api/health
curl http://localhost:8080/api/ready
```

### Run Manually

Jalankan PostgreSQL:

```bash
docker compose up -d postgres
```

Export database URL:

```bash
export DATABASE_URL="postgres://qumra:qumra_dev_password@localhost:5432/qumra?sslmode=disable"
```

Run migration:

```bash
go run github.com/pressly/goose/v3/cmd/goose@latest -dir db/migrations postgres "$DATABASE_URL" up
```

Run backend:

```bash
cd backend
go run ./cmd/api
```

Run frontend di terminal lain:

```bash
cd frontend
bun run dev
```

## Default Development Account

Migration membuat akun admin development:

| Field | Value |
| --- | --- |
| Email | `admin@qumra.local` |
| Password | `admin12345` |

Ganti password admin, `AUTH_TOKEN_SECRET`, dan static QRIS payload sebelum digunakan di production.

## User Flow

```mermaid
flowchart TD
  A["Customer membuka website"] --> B["Melihat landing page"]
  B --> C["Membuka katalog produk"]
  C --> D["Mencari/filter produk"]
  D --> E["Melihat detail produk"]
  E --> F["Menambahkan produk ke cart"]
  F --> G["Checkout sebagai guest"]
  G --> H["Mengisi nama, WhatsApp, alamat, catatan"]
  H --> I["Backend membuat order dan payment"]
  I --> J["Customer melihat QRIS payment page"]
  J --> K["Customer scan QRIS sesuai nominal"]
  K --> L["Customer klik konfirmasi WhatsApp"]
  L --> M["Seller/admin verifikasi manual"]
```

Halaman public utama:

- `/`
- `/catalog`
- `/products/:slug`
- `/cart`
- `/checkout`
- `/payment/:orderCode`
- `/order-status`
- `/about`
- `/contact`
- `/faq`
- `/privacy`

## Admin Flow

```mermaid
flowchart TD
  A["Admin membuka /admin/login"] --> B["Login dengan email dan password"]
  B --> C["Backend membuat auth session dan token"]
  C --> D["Admin masuk dashboard"]
  D --> E["Kelola produk dan kategori"]
  D --> F["Kelola order dan payment"]
  D --> G["Kelola setting toko, WhatsApp, QRIS"]
  D --> H["Kelola page sections"]
  D --> I["Input expense"]
  D --> J["Lihat laporan dan export CSV"]
  F --> K["Update status order/payment"]
  K --> L["Audit log disimpan"]
```

Halaman admin utama:

- `/admin/login`
- `/admin`
- `/admin/orders`
- `/admin/orders/:id`
- `/admin/products`
- `/admin/categories`
- `/admin/settings`
- `/admin/reports`
- `/admin/expenses`

## Database Schema

Database dikelola dengan goose migrations di `db/migrations`.

### Main ERD

```mermaid
erDiagram
  roles ||--o{ users : assigns
  users ||--o{ auth_sessions : owns
  users ||--o{ audit_logs : creates
  categories ||--o{ products : contains
  products ||--o{ product_images : has
  products ||--o{ order_items : ordered_as
  orders ||--o{ order_items : contains
  orders ||--|| payments : has
  orders ||--o{ audit_logs : tracked_by

  roles {
    uuid id PK
    text name UK
    timestamptz created_at
  }

  users {
    uuid id PK
    uuid role_id FK
    text name
    text email UK
    text password_hash
    boolean is_active
    timestamptz created_at
    timestamptz updated_at
  }

  auth_sessions {
    uuid id PK
    uuid user_id FK
    timestamptz expires_at
    timestamptz revoked_at
    timestamptz created_at
  }

  categories {
    uuid id PK
    text name
    text slug UK
    text description
    boolean is_active
    timestamptz created_at
    timestamptz updated_at
  }

  products {
    uuid id PK
    uuid category_id FK
    text name
    text slug UK
    text description
    text tasting_notes
    text size_label
    bigint price
    integer stock
    boolean is_active
    timestamptz created_at
    timestamptz updated_at
  }

  product_images {
    uuid id PK
    uuid product_id FK
    text image_url
    text alt_text
    integer sort_order
    timestamptz created_at
  }

  orders {
    uuid id PK
    text order_code UK
    text customer_name
    text customer_whatsapp
    text address
    text notes
    bigint total_amount
    text status
    timestamptz created_at
    timestamptz updated_at
  }

  order_items {
    uuid id PK
    uuid order_id FK
    uuid product_id FK
    text product_name
    bigint unit_price
    integer quantity
    bigint subtotal
    timestamptz created_at
  }

  payments {
    uuid id PK
    uuid order_id FK
    text method
    bigint amount
    text status
    text qris_payload
    timestamptz created_at
    timestamptz updated_at
  }

  audit_logs {
    uuid id PK
    uuid user_id FK
    uuid order_id FK
    text action
    text entity_type
    uuid entity_id
    jsonb metadata
    timestamptz created_at
  }
```

### Supporting Tables

```mermaid
erDiagram
  store_settings {
    uuid id PK
    text store_name
    text tagline
    text seller_whatsapp
    text static_qris_payload
    text logo_url
    text favicon_url
    text address
    timestamptz created_at
    timestamptz updated_at
  }

  page_sections {
    uuid id PK
    text section_key UK
    text title
    text body
    integer sort_order
    boolean is_active
    timestamptz created_at
    timestamptz updated_at
  }

  expenses {
    uuid id PK
    text title
    bigint amount
    date expense_date
    text notes
    timestamptz created_at
    timestamptz updated_at
    timestamptz deleted_at
  }
```

### Status Values

Order status:

- `pending`
- `waiting_payment`
- `paid`
- `processing`
- `completed`
- `cancelled`

Payment status:

- `waiting_payment`
- `paid`
- `failed`
- `expired`
- `refunded`

Payment method:

- `qris`

## Sequence Diagram

### Checkout and QRIS Dynamic Payment

```mermaid
sequenceDiagram
  participant C as Customer
  participant FE as Frontend
  participant API as Backend API
  participant DB as PostgreSQL
  participant QR as QRIS Generator
  participant WA as WhatsApp

  C->>FE: Browse catalog and add items to cart
  C->>FE: Submit checkout form
  FE->>API: POST /api/public/orders
  API->>DB: Fetch product prices and validate items
  DB-->>API: Product data
  API->>API: Calculate total amount and order code
  API->>QR: Generate dynamic QRIS payload from static QRIS + amount
  QR-->>API: Dynamic QRIS payload
  API->>DB: Insert order, order_items, payment
  DB-->>API: Saved order and payment
  API-->>FE: orderCode, totalAmount, qrisPayload, WhatsApp URL
  FE-->>C: Show payment page
  C->>WA: Confirm order/payment via WhatsApp
```

### Admin Login and Order Handling

```mermaid
sequenceDiagram
  participant A as Admin
  participant FE as Admin Frontend
  participant API as Backend API
  participant DB as PostgreSQL

  A->>FE: Submit login form
  FE->>API: POST /api/auth/login
  API->>DB: Find user and create auth_session
  DB-->>API: User/session data
  API-->>FE: Token and user profile
  A->>FE: Open order detail
  FE->>API: GET /api/admin/orders/:id with Bearer token
  API->>DB: Validate session and fetch order detail
  DB-->>API: Order, items, payment
  API-->>FE: Admin order detail
  A->>FE: Update order/payment status
  FE->>API: PATCH status endpoint
  API->>DB: Update status and write audit log
  DB-->>API: Updated data
  API-->>FE: Updated order/payment
```

## API Overview

Base URL development:

```text
http://localhost:8080
```

### Health

| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/api/health` | Service health check |
| `GET` | `/api/ready` | Database readiness check |

### Public API

| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/api/public/store` | Get public store profile |
| `GET` | `/api/public/products` | List public products with `search`, `category`, `limit`, `offset` |
| `GET` | `/api/public/products/:slug` | Get product detail |
| `GET` | `/api/public/orders/:orderCode` | Get public order status |
| `GET` | `/api/public/orders/:orderCode/payment` | Get public payment info |
| `GET` | `/api/public/pages` | List active public page sections |
| `POST` | `/api/public/orders` | Create guest checkout order |

Example checkout payload:

```json
{
  "customerName": "Budi",
  "customerWhatsapp": "081234567890",
  "address": "Jakarta",
  "notes": "Tolong kirim sore",
  "items": [
    {
      "productId": "00000000-0000-0000-0000-000000000000",
      "quantity": 2
    }
  ]
}
```

### Auth API

| Method | Endpoint | Description |
| --- | --- | --- |
| `POST` | `/api/auth/login` | Login admin |
| `POST` | `/api/auth/logout` | Logout/revoke session |
| `GET` | `/api/auth/me` | Get current authenticated user |

### Admin API

Admin endpoints membutuhkan header:

```text
Authorization: Bearer <token>
```

| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/api/admin/categories` | List categories |
| `POST` | `/api/admin/categories` | Create category |
| `PUT` | `/api/admin/categories/:id` | Update category |
| `DELETE` | `/api/admin/categories/:id` | Delete category |
| `GET` | `/api/admin/products` | List products |
| `POST` | `/api/admin/products` | Create product |
| `GET` | `/api/admin/products/:id` | Get product detail |
| `PUT` | `/api/admin/products/:id` | Update product |
| `DELETE` | `/api/admin/products/:id` | Delete product |
| `GET` | `/api/admin/orders` | List orders |
| `GET` | `/api/admin/orders/:id` | Get order detail |
| `PATCH` | `/api/admin/orders/:id/status` | Update order status |
| `PATCH` | `/api/admin/payments/:id/status` | Update payment status |
| `GET` | `/api/admin/settings` | Get store settings |
| `PUT` | `/api/admin/settings/store` | Update store profile settings |
| `PUT` | `/api/admin/settings/qris` | Update static QRIS payload |
| `PUT` | `/api/admin/settings/whatsapp` | Update seller WhatsApp |
| `GET` | `/api/admin/pages` | List admin page sections |
| `PUT` | `/api/admin/pages` | Update page sections |
| `GET` | `/api/admin/dashboard/summary` | Get dashboard summary |
| `GET` | `/api/admin/reports/revenue` | Get revenue report |
| `GET` | `/api/admin/reports/products` | Get product report |
| `GET` | `/api/admin/reports/export` | Export CSV report |
| `GET` | `/api/admin/expenses` | List expenses |
| `POST` | `/api/admin/expenses` | Create expense |
| `PUT` | `/api/admin/expenses/:id` | Update expense |
| `DELETE` | `/api/admin/expenses/:id` | Soft delete expense |

HTTP request examples tersedia di:

- `docs/api/batch-0-2.http`
- `docs/api/batch-3-4.http`

## Testing and Development Commands

Run all project checks defined in Makefile:

```bash
make test
```

Backend tests:

```bash
cd backend
go test ./...
```

Frontend tests:

```bash
cd frontend
bun run test
```

Frontend build:

```bash
cd frontend
bun run build
```

Frontend lint:

```bash
cd frontend
bun run lint
```

Run migration up:

```bash
make migrate-up
```

Rollback one migration:

```bash
make migrate-down
```

Generate sqlc code:

```bash
make sqlc
```

Stop Docker services:

```bash
docker compose down
```

Stop Docker services and remove database volume:

```bash
docker compose down -v
```

## Security Notes

- Jangan gunakan `AUTH_TOKEN_SECRET` development di production.
- Jangan aktifkan `ENABLE_UNAUTH_ADMIN` di production.
- Ganti credential admin seed sebelum production.
- Ganti static QRIS payload dummy dengan QRIS merchant asli.
- QRIS dinamis hanya membentuk payload dengan nominal order; validasi pembayaran tetap manual.
- Password admin disimpan sebagai bcrypt hash.
- Admin session disimpan di tabel `auth_sessions` dan dapat direvoke saat logout.
- Public order lookup divalidasi menggunakan format order code.
- Backend melakukan kalkulasi total order berdasarkan harga di database, bukan total dari frontend.
- Audit log ditulis untuk aktivitas penting admin.
- Dokumen tambahan tersedia di `docs/security/backup-and-incident-response.md`.

## Production Checklist

Sebelum deploy production:

- Set `APP_ENV=production`.
- Gunakan `AUTH_TOKEN_SECRET` acak minimal 32 karakter.
- Set `FRONTEND_ORIGIN` sesuai domain frontend.
- Gunakan PostgreSQL production dengan backup terjadwal.
- Jalankan semua migration.
- Ganti password admin default.
- Ganti nomor WhatsApp seller.
- Ganti static QRIS payload dummy dengan QRIS merchant asli.
- Pastikan HTTPS aktif.
- Pastikan CORS hanya mengizinkan origin yang benar.
- Pastikan image URL produk/logo/favicon menggunakan storage yang stabil.
- Jalankan backend test dan frontend build.

## Current Development URLs

| Service | URL |
| --- | --- |
| Frontend | `http://localhost:5173` |
| Backend health | `http://localhost:8080/api/health` |
| Backend ready | `http://localhost:8080/api/ready` |
| PostgreSQL | `localhost:5432` |

## Notes for Contributors

- Ikuti pola folder yang sudah ada.
- Tambahkan migration baru untuk perubahan schema, jangan mengubah migration lama yang sudah dipakai environment lain.
- Setelah mengubah query SQL, jalankan `make sqlc`.
- Untuk perubahan frontend, validasi schema API tetap berada di `frontend/src/lib/schemas.ts`.
- Untuk flow admin baru, pastikan endpoint admin tetap diproteksi auth middleware.
- Untuk perubahan order/payment, pastikan audit log tetap ditulis ketika status berubah.
