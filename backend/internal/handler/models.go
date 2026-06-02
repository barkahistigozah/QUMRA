package handler

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Repository interface {
	Ping(ctx context.Context) error
	GetAuthUserByEmail(ctx context.Context, email string) (AuthUser, error)
	CreateAuthSession(ctx context.Context, input AuthSessionInput) error
	RevokeAuthSession(ctx context.Context, tokenID string) error
	GetAuthSession(ctx context.Context, tokenID string) (AuthUser, error)
	CreateAuditLog(ctx context.Context, input AuditLogInput) error
	GetStore(ctx context.Context) (PublicStore, error)
	ListProducts(ctx context.Context, filter ProductFilter) ([]Product, error)
	GetProductBySlug(ctx context.Context, slug string) (Product, error)
	GetOrderByCode(ctx context.Context, orderCode string) (Order, error)
	GetPublicOrderStatusByCode(ctx context.Context, orderCode string) (PublicOrderStatus, error)
	GetPaymentByOrderID(ctx context.Context, orderID uuid.UUID) (Payment, error)
	ListPageSections(ctx context.Context) ([]PageSection, error)
	ListCategories(ctx context.Context) ([]Category, error)
	CreateCategory(ctx context.Context, input CategoryInput, userID uuid.UUID) (Category, error)
	UpdateCategory(ctx context.Context, id uuid.UUID, input CategoryInput, userID uuid.UUID) (Category, error)
	DeleteCategory(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	ListAdminProducts(ctx context.Context) ([]Product, error)
	GetAdminProductByID(ctx context.Context, id uuid.UUID) (Product, error)
	CreateProduct(ctx context.Context, input ProductInput, userID uuid.UUID) (Product, error)
	UpdateProduct(ctx context.Context, id uuid.UUID, input ProductInput, userID uuid.UUID) (Product, error)
	DeleteProduct(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	ListAdminOrders(ctx context.Context) ([]Order, error)
	GetAdminOrderDetail(ctx context.Context, orderID uuid.UUID) (AdminOrderDetail, error)
	UpdateOrderStatus(ctx context.Context, orderID uuid.UUID, status string, userID uuid.UUID) (Order, error)
	UpdatePaymentStatus(ctx context.Context, paymentID uuid.UUID, status string, userID uuid.UUID) (Payment, error)
	GetDashboardSummary(ctx context.Context) (DashboardSummary, error)
	GetAdminSettings(ctx context.Context) (AdminStoreSettings, error)
	UpdateStoreSettings(ctx context.Context, input StoreSettingsInput, userID uuid.UUID) (AdminStoreSettings, error)
	UpdateStoreQRIS(ctx context.Context, staticPayload string, userID uuid.UUID) (AdminStoreSettings, error)
	UpdateStoreWhatsApp(ctx context.Context, sellerWhatsApp string, userID uuid.UUID) (AdminStoreSettings, error)
	ListAdminPageSections(ctx context.Context) ([]PageSection, error)
	UpdatePageSections(ctx context.Context, sections []PageSectionInput, userID uuid.UUID) ([]PageSection, error)
	GetRevenueReport(ctx context.Context, filter ReportFilter) (RevenueReport, error)
	GetProductReport(ctx context.Context, filter ReportFilter) ([]ProductReportItem, error)
	CreateExpense(ctx context.Context, input ExpenseInput, userID uuid.UUID) (Expense, error)
	ListExpenses(ctx context.Context) ([]Expense, error)
	UpdateExpense(ctx context.Context, id uuid.UUID, input ExpenseInput, userID uuid.UUID) (Expense, error)
	DeleteExpense(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	ListReportExportRows(ctx context.Context, filter ReportFilter) ([]ReportExportRow, error)
	CreateCheckoutOrder(ctx context.Context, input CreateOrderInput) (CheckoutResult, error)
}

type ProductFilter struct {
	Search       string
	CategorySlug string
	Limit        int32
	Offset       int32
}

type PublicStore struct {
	StoreName      string `json:"storeName"`
	Tagline        string `json:"tagline"`
	SellerWhatsApp string `json:"sellerWhatsApp"`
	LogoURL        string `json:"logoUrl"`
	FaviconURL     string `json:"faviconUrl"`
	Address        string `json:"address"`
}

type AdminStoreSettings struct {
	ID                uuid.UUID `json:"id"`
	StoreName         string    `json:"storeName"`
	Tagline           string    `json:"tagline"`
	SellerWhatsApp    string    `json:"sellerWhatsApp"`
	StaticQRISPayload string    `json:"staticQrisPayload"`
	LogoURL           string    `json:"logoUrl"`
	FaviconURL        string    `json:"faviconUrl"`
	Address           string    `json:"address"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

type AuthUser struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Role         string    `json:"role"`
	IsActive     bool      `json:"isActive"`
	PasswordHash string    `json:"-"`
}

type AuthSessionInput struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	ExpiresAt time.Time
}

type AuditLogInput struct {
	UserID     *uuid.UUID
	OrderID    *uuid.UUID
	Action     string
	EntityType string
	EntityID   *uuid.UUID
	Metadata   string
}

type Product struct {
	ID           uuid.UUID  `json:"id"`
	CategoryID   *uuid.UUID `json:"categoryId,omitempty"`
	CategoryName string     `json:"categoryName,omitempty"`
	ImageURL     string     `json:"imageUrl,omitempty"`
	ImageAlt     string     `json:"imageAlt,omitempty"`
	Name         string     `json:"name"`
	Slug         string     `json:"slug"`
	Description  string     `json:"description"`
	TastingNotes string     `json:"tastingNotes"`
	SizeLabel    string     `json:"sizeLabel"`
	Price        int64      `json:"price"`
	Stock        int32      `json:"stock"`
	IsActive     bool       `json:"isActive"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

type ProductInput struct {
	CategoryID   *uuid.UUID `json:"categoryId"`
	Name         string     `json:"name"`
	Slug         string     `json:"slug"`
	Description  string     `json:"description"`
	TastingNotes string     `json:"tastingNotes"`
	SizeLabel    string     `json:"sizeLabel"`
	Price        int64      `json:"price"`
	Stock        int32      `json:"stock"`
	IsActive     bool       `json:"isActive"`
	ImageURL     string     `json:"imageUrl"`
	ImageAlt     string     `json:"imageAlt"`
}

type Category struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	IsActive    bool      `json:"isActive"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type CategoryInput struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	IsActive    bool   `json:"isActive"`
}

type Order struct {
	ID               uuid.UUID `json:"id"`
	OrderCode        string    `json:"orderCode"`
	CustomerName     string    `json:"customerName"`
	CustomerWhatsApp string    `json:"customerWhatsApp"`
	Address          string    `json:"address"`
	Notes            string    `json:"notes"`
	TotalAmount      int64     `json:"totalAmount"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

type PublicOrderStatus struct {
	OrderCode     string    `json:"orderCode"`
	TotalAmount   int64     `json:"totalAmount"`
	Status        string    `json:"status"`
	PaymentStatus string    `json:"paymentStatus"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type Payment struct {
	ID          uuid.UUID `json:"id"`
	OrderID     uuid.UUID `json:"orderId"`
	Method      string    `json:"method"`
	Amount      int64     `json:"amount"`
	Status      string    `json:"status"`
	QRISPayload string    `json:"qrisPayload"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type OrderItem struct {
	ID          uuid.UUID `json:"id"`
	OrderID     uuid.UUID `json:"orderId"`
	ProductID   uuid.UUID `json:"productId"`
	ProductName string    `json:"productName"`
	UnitPrice   int64     `json:"unitPrice"`
	Quantity    int32     `json:"quantity"`
	Subtotal    int64     `json:"subtotal"`
	CreatedAt   time.Time `json:"createdAt"`
}

type AdminOrderDetail struct {
	Order   Order       `json:"order"`
	Items   []OrderItem `json:"items"`
	Payment Payment     `json:"payment"`
}

type DashboardSummary struct {
	TodayRevenue         int64 `json:"todayRevenue"`
	WeekRevenue          int64 `json:"weekRevenue"`
	MonthRevenue         int64 `json:"monthRevenue"`
	TotalOrders          int64 `json:"totalOrders"`
	WaitingPaymentOrders int64 `json:"waitingPaymentOrders"`
	PaidOrders           int64 `json:"paidOrders"`
	ProcessingOrders     int64 `json:"processingOrders"`
	CompletedOrders      int64 `json:"completedOrders"`
}

type StoreSettingsInput struct {
	StoreName  string `json:"storeName"`
	Tagline    string `json:"tagline"`
	LogoURL    string `json:"logoUrl"`
	FaviconURL string `json:"faviconUrl"`
	Address    string `json:"address"`
}

type PageSectionInput struct {
	SectionKey string `json:"sectionKey"`
	Title      string `json:"title"`
	Body       string `json:"body"`
	SortOrder  int32  `json:"sortOrder"`
	IsActive   bool   `json:"isActive"`
}

type ReportFilter struct {
	From time.Time
	To   time.Time
}

type RevenueReport struct {
	TotalRevenue         int64            `json:"totalRevenue"`
	OrderCount           int64            `json:"orderCount"`
	AverageOrderValue    int64            `json:"averageOrderValue"`
	PaymentStatusSummary map[string]int64 `json:"paymentStatusSummary"`
}

type ProductReportItem struct {
	ProductID    uuid.UUID `json:"productId"`
	ProductName  string    `json:"productName"`
	QuantitySold int64     `json:"quantitySold"`
	Revenue      int64     `json:"revenue"`
}

type ExpenseInput struct {
	Title       string    `json:"title"`
	Amount      int64     `json:"amount"`
	ExpenseDate time.Time `json:"expenseDate"`
	Notes       string    `json:"notes"`
}

type Expense struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Amount      int64     `json:"amount"`
	ExpenseDate time.Time `json:"expenseDate"`
	Notes       string    `json:"notes"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type ReportExportRow struct {
	OrderCode     string    `json:"orderCode"`
	CreatedAt     time.Time `json:"createdAt"`
	TotalAmount   int64     `json:"totalAmount"`
	OrderStatus   string    `json:"orderStatus"`
	PaymentStatus string    `json:"paymentStatus"`
}

type CreateOrderInput struct {
	CustomerName     string           `json:"customerName"`
	CustomerWhatsApp string           `json:"customerWhatsapp"`
	Address          string           `json:"address"`
	Notes            string           `json:"notes"`
	Items            []OrderItemInput `json:"items"`
}

type OrderItemInput struct {
	ProductID uuid.UUID `json:"productId"`
	Quantity  int32     `json:"quantity"`
}

type CheckoutResult struct {
	OrderCode       string `json:"orderCode"`
	TotalAmount     int64  `json:"totalAmount"`
	PaymentStatus   string `json:"paymentStatus"`
	QRISPayload     string `json:"qrisPayload"`
	WhatsAppURL     string `json:"whatsAppUrl"`
	WhatsAppMessage string `json:"whatsAppMessage"`
}

type PublicPayment struct {
	OrderCode string `json:"orderCode"`
	Amount    int64  `json:"amount"`
	Status    string `json:"status"`
}

type PageSection struct {
	SectionKey string `json:"sectionKey"`
	Title      string `json:"title"`
	Body       string `json:"body"`
	SortOrder  int32  `json:"sortOrder"`
	IsActive   bool   `json:"isActive"`
}
