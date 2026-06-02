package handler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	queries "github.com/barkah/qumra/backend/internal/database/db"
	"github.com/barkah/qumra/backend/internal/qris"
	"github.com/barkah/qumra/backend/internal/response"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool    *pgxpool.Pool
	queries *queries.Queries
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{
		pool:    pool,
		queries: queries.New(pool),
	}
}

func (r *PostgresRepository) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

func (r *PostgresRepository) GetAuthUserByEmail(ctx context.Context, email string) (AuthUser, error) {
	row, err := r.queries.GetAuthUserByEmail(ctx, email)
	if err != nil {
		return AuthUser{}, mapDBError(err)
	}
	return AuthUser{
		ID:           uuidValue(row.ID),
		Name:         row.Name,
		Email:        row.Email,
		Role:         row.Role,
		IsActive:     row.IsActive,
		PasswordHash: row.PasswordHash,
	}, nil
}

func (r *PostgresRepository) CreateAuthSession(ctx context.Context, input AuthSessionInput) error {
	return r.queries.CreateAuthSession(ctx, queries.CreateAuthSessionParams{
		ID:        uuidParam(input.ID),
		UserID:    uuidParam(input.UserID),
		ExpiresAt: timeParam(input.ExpiresAt),
	})
}

func (r *PostgresRepository) RevokeAuthSession(ctx context.Context, tokenID string) error {
	id, err := uuid.Parse(tokenID)
	if err != nil {
		return response.ErrNotFound
	}
	return r.queries.RevokeAuthSession(ctx, uuidParam(id))
}

func (r *PostgresRepository) GetAuthSession(ctx context.Context, tokenID string) (AuthUser, error) {
	id, err := uuid.Parse(tokenID)
	if err != nil {
		return AuthUser{}, response.ErrNotFound
	}
	row, err := r.queries.GetActiveAuthSession(ctx, uuidParam(id))
	if err != nil {
		return AuthUser{}, mapDBError(err)
	}
	return AuthUser{
		ID:       uuidValue(row.UserID),
		Name:     row.Name,
		Email:    row.Email,
		Role:     row.Role,
		IsActive: row.IsActive,
	}, nil
}

func (r *PostgresRepository) CreateAuditLog(ctx context.Context, input AuditLogInput) error {
	metadata := input.Metadata
	if metadata == "" {
		metadata = "{}"
	}
	return r.queries.CreateAuditLog(ctx, queries.CreateAuditLogParams{
		UserID:     uuidPtrParam(input.UserID),
		OrderID:    uuidPtrParam(input.OrderID),
		Action:     input.Action,
		EntityType: input.EntityType,
		EntityID:   uuidPtrParam(input.EntityID),
		Metadata:   []byte(metadata),
	})
}

func (r *PostgresRepository) GetStore(ctx context.Context) (PublicStore, error) {
	row, err := r.queries.GetPublicStore(ctx)
	if err != nil {
		return PublicStore{}, mapDBError(err)
	}
	return PublicStore{
		StoreName:      row.StoreName,
		Tagline:        row.Tagline,
		SellerWhatsApp: row.SellerWhatsapp,
		LogoURL:        row.LogoUrl,
		FaviconURL:     row.FaviconUrl,
		Address:        row.Address,
	}, nil
}

func (r *PostgresRepository) ListProducts(ctx context.Context, filter ProductFilter) ([]Product, error) {
	rows, err := r.queries.ListPublicProducts(ctx, queries.ListPublicProductsParams{
		Limit:        filter.Limit,
		Offset:       filter.Offset,
		Search:       textParam(filter.Search),
		CategorySlug: textParam(filter.CategorySlug),
	})
	if err != nil {
		return nil, err
	}

	products := make([]Product, 0, len(rows))
	for _, row := range rows {
		product, err := publicProductRow(row)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	return products, nil
}

func (r *PostgresRepository) GetProductBySlug(ctx context.Context, slug string) (Product, error) {
	row, err := r.queries.GetPublicProductBySlug(ctx, slug)
	if err != nil {
		return Product{}, mapDBError(err)
	}
	return publicProductDetailRow(row)
}

func (r *PostgresRepository) GetOrderByCode(ctx context.Context, orderCode string) (Order, error) {
	row, err := r.queries.GetPublicOrderByCode(ctx, orderCode)
	if err != nil {
		return Order{}, mapDBError(err)
	}
	return orderRow(row)
}

func (r *PostgresRepository) GetPublicOrderStatusByCode(ctx context.Context, orderCode string) (PublicOrderStatus, error) {
	row, err := r.queries.GetPublicOrderStatusByCode(ctx, orderCode)
	if err != nil {
		return PublicOrderStatus{}, mapDBError(err)
	}
	return PublicOrderStatus{
		OrderCode:     row.OrderCode,
		TotalAmount:   row.TotalAmount,
		Status:        row.Status,
		PaymentStatus: row.PaymentStatus,
		CreatedAt:     timeValue(row.CreatedAt),
		UpdatedAt:     timeValue(row.UpdatedAt),
	}, nil
}

func (r *PostgresRepository) GetPaymentByOrderID(ctx context.Context, orderID uuid.UUID) (Payment, error) {
	row, err := r.queries.GetPaymentByOrderID(ctx, uuidParam(orderID))
	if err != nil {
		return Payment{}, mapDBError(err)
	}
	return paymentRow(row)
}

func (r *PostgresRepository) ListPageSections(ctx context.Context) ([]PageSection, error) {
	rows, err := r.queries.ListPublicPageSections(ctx)
	if err != nil {
		return nil, err
	}
	sections := make([]PageSection, 0, len(rows))
	for _, row := range rows {
		sections = append(sections, PageSection{
			SectionKey: row.SectionKey,
			Title:      row.Title,
			Body:       row.Body,
			SortOrder:  row.SortOrder,
			IsActive:   true,
		})
	}
	return sections, nil
}

func (r *PostgresRepository) ListCategories(ctx context.Context) ([]Category, error) {
	rows, err := r.queries.ListCategories(ctx)
	if err != nil {
		return nil, err
	}

	categories := make([]Category, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, categoryRow(row))
	}
	return categories, nil
}

func (r *PostgresRepository) CreateCategory(ctx context.Context, input CategoryInput, userID uuid.UUID) (Category, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Category{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qtx := r.queries.WithTx(tx)
	row, err := qtx.CreateCategory(ctx, queries.CreateCategoryParams{
		Name:        input.Name,
		Slug:        input.Slug,
		Description: input.Description,
		IsActive:    input.IsActive,
	})
	if err != nil {
		return Category{}, err
	}
	category := categoryRow(row)
	if err := qtx.CreateAuditLog(ctx, auditLogParams(&userID, nil, "create_category", "categories", &category.ID, "{}")); err != nil {
		return Category{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Category{}, err
	}
	return category, nil
}

func (r *PostgresRepository) UpdateCategory(ctx context.Context, id uuid.UUID, input CategoryInput, userID uuid.UUID) (Category, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Category{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qtx := r.queries.WithTx(tx)
	row, err := qtx.UpdateCategory(ctx, queries.UpdateCategoryParams{
		ID:          uuidParam(id),
		Name:        input.Name,
		Slug:        input.Slug,
		Description: input.Description,
		IsActive:    input.IsActive,
	})
	if err != nil {
		return Category{}, mapDBError(err)
	}
	category := categoryRow(row)
	if err := qtx.CreateAuditLog(ctx, auditLogParams(&userID, nil, "update_category", "categories", &category.ID, "{}")); err != nil {
		return Category{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Category{}, err
	}
	return category, nil
}

func (r *PostgresRepository) DeleteCategory(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qtx := r.queries.WithTx(tx)
	if err := qtx.DeleteCategory(ctx, uuidParam(id)); err != nil {
		return mapDBError(err)
	}
	if err := qtx.CreateAuditLog(ctx, auditLogParams(&userID, nil, "deactivate_category", "categories", &id, "{}")); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PostgresRepository) ListAdminProducts(ctx context.Context) ([]Product, error) {
	rows, err := r.queries.ListAdminProducts(ctx)
	if err != nil {
		return nil, err
	}

	products := make([]Product, 0, len(rows))
	for _, row := range rows {
		product, err := adminProductListRow(row)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	return products, nil
}

func (r *PostgresRepository) GetAdminProductByID(ctx context.Context, id uuid.UUID) (Product, error) {
	row, err := r.queries.GetAdminProductByID(ctx, uuidParam(id))
	if err != nil {
		return Product{}, mapDBError(err)
	}
	return adminProductDetailRow(row)
}

func (r *PostgresRepository) CreateProduct(ctx context.Context, input ProductInput, userID uuid.UUID) (Product, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Product{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qtx := r.queries.WithTx(tx)

	row, err := qtx.CreateProduct(ctx, queries.CreateProductParams{
		CategoryID:   uuidPtrParam(input.CategoryID),
		Name:         input.Name,
		Slug:         input.Slug,
		Description:  input.Description,
		TastingNotes: input.TastingNotes,
		SizeLabel:    input.SizeLabel,
		Price:        input.Price,
		Stock:        input.Stock,
		IsActive:     input.IsActive,
	})
	if err != nil {
		return Product{}, err
	}
	product, err := adminProductRow(row)
	if err != nil {
		return Product{}, err
	}
	if strings.TrimSpace(input.ImageURL) != "" {
		image, err := qtx.UpsertPrimaryProductImage(ctx, queries.UpsertPrimaryProductImageParams{
			ProductID: uuidParam(product.ID),
			ImageUrl:  input.ImageURL,
			AltText:   input.ImageAlt,
		})
		if err != nil {
			return Product{}, err
		}
		product.ImageURL = image.ImageUrl
		product.ImageAlt = image.AltText
	}
	if err := qtx.CreateAuditLog(ctx, queries.CreateAuditLogParams{
		UserID:     uuidPtrParam(&userID),
		Action:     "create_product",
		EntityType: "products",
		EntityID:   uuidParam(product.ID),
		Metadata:   []byte("{}"),
	}); err != nil {
		return Product{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Product{}, err
	}
	return product, nil
}

func (r *PostgresRepository) UpdateProduct(ctx context.Context, id uuid.UUID, input ProductInput, userID uuid.UUID) (Product, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Product{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qtx := r.queries.WithTx(tx)

	row, err := qtx.UpdateProduct(ctx, queries.UpdateProductParams{
		ID:           uuidParam(id),
		CategoryID:   uuidPtrParam(input.CategoryID),
		Name:         input.Name,
		Slug:         input.Slug,
		Description:  input.Description,
		TastingNotes: input.TastingNotes,
		SizeLabel:    input.SizeLabel,
		Price:        input.Price,
		Stock:        input.Stock,
		IsActive:     input.IsActive,
	})
	if err != nil {
		return Product{}, mapDBError(err)
	}
	product, err := adminProductRow(row)
	if err != nil {
		return Product{}, err
	}
	if strings.TrimSpace(input.ImageURL) == "" {
		if err := qtx.DeleteProductImages(ctx, uuidParam(id)); err != nil {
			return Product{}, err
		}
	} else {
		image, err := qtx.UpsertPrimaryProductImage(ctx, queries.UpsertPrimaryProductImageParams{
			ProductID: uuidParam(id),
			ImageUrl:  input.ImageURL,
			AltText:   input.ImageAlt,
		})
		if err != nil {
			return Product{}, err
		}
		product.ImageURL = image.ImageUrl
		product.ImageAlt = image.AltText
	}
	if err := qtx.CreateAuditLog(ctx, queries.CreateAuditLogParams{
		UserID:     uuidPtrParam(&userID),
		Action:     "update_product",
		EntityType: "products",
		EntityID:   uuidParam(id),
		Metadata:   []byte("{}"),
	}); err != nil {
		return Product{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Product{}, err
	}
	return product, nil
}

func (r *PostgresRepository) DeleteProduct(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qtx := r.queries.WithTx(tx)
	if err := qtx.DeleteProduct(ctx, uuidParam(id)); err != nil {
		return mapDBError(err)
	}
	if err := qtx.CreateAuditLog(ctx, auditLogParams(&userID, nil, "deactivate_product", "products", &id, "{}")); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PostgresRepository) ListAdminOrders(ctx context.Context) ([]Order, error) {
	rows, err := r.queries.ListAdminOrders(ctx)
	if err != nil {
		return nil, err
	}

	orders := make([]Order, 0, len(rows))
	for _, row := range rows {
		order, err := orderRow(row)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return orders, nil
}

func (r *PostgresRepository) GetAdminOrderDetail(ctx context.Context, orderID uuid.UUID) (AdminOrderDetail, error) {
	orderModel, err := r.queries.GetOrderByID(ctx, uuidParam(orderID))
	if err != nil {
		return AdminOrderDetail{}, mapDBError(err)
	}
	order, err := orderRow(orderModel)
	if err != nil {
		return AdminOrderDetail{}, err
	}

	itemRows, err := r.queries.ListOrderItemsByOrderID(ctx, uuidParam(orderID))
	if err != nil {
		return AdminOrderDetail{}, err
	}
	items := make([]OrderItem, 0, len(itemRows))
	for _, item := range itemRows {
		items = append(items, orderItemRow(item))
	}

	payment, err := r.GetPaymentByOrderID(ctx, orderID)
	if err != nil {
		return AdminOrderDetail{}, err
	}
	return AdminOrderDetail{Order: order, Items: items, Payment: payment}, nil
}

func (r *PostgresRepository) UpdateOrderStatus(ctx context.Context, orderID uuid.UUID, status string, userID uuid.UUID) (Order, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Order{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qtx := r.queries.WithTx(tx)

	before, err := qtx.GetOrderByID(ctx, uuidParam(orderID))
	if err != nil {
		return Order{}, mapDBError(err)
	}
	row, err := qtx.UpdateOrderStatus(ctx, queries.UpdateOrderStatusParams{
		ID:     uuidParam(orderID),
		Status: status,
	})
	if err != nil {
		return Order{}, mapDBError(err)
	}
	order, err := orderRow(row)
	if err != nil {
		return Order{}, err
	}
	if err := qtx.CreateAuditLog(ctx, queries.CreateAuditLogParams{
		UserID:     uuidPtrParam(&userID),
		OrderID:    uuidParam(orderID),
		Action:     "update_order_status",
		EntityType: "orders",
		EntityID:   uuidParam(orderID),
		Metadata:   []byte(fmt.Sprintf(`{"from":%q,"to":%q}`, before.Status, status)),
	}); err != nil {
		return Order{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Order{}, err
	}
	return order, nil
}

func (r *PostgresRepository) UpdatePaymentStatus(ctx context.Context, paymentID uuid.UUID, status string, userID uuid.UUID) (Payment, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Payment{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qtx := r.queries.WithTx(tx)

	before, err := qtx.GetPaymentByID(ctx, uuidParam(paymentID))
	if err != nil {
		return Payment{}, mapDBError(err)
	}
	row, err := qtx.UpdatePaymentStatus(ctx, queries.UpdatePaymentStatusParams{
		ID:     uuidParam(paymentID),
		Status: status,
	})
	if err != nil {
		return Payment{}, mapDBError(err)
	}
	payment, err := paymentRow(row)
	if err != nil {
		return Payment{}, err
	}
	if err := qtx.CreateAuditLog(ctx, queries.CreateAuditLogParams{
		UserID:     uuidPtrParam(&userID),
		OrderID:    uuidParam(payment.OrderID),
		Action:     "update_payment_status",
		EntityType: "payments",
		EntityID:   uuidParam(paymentID),
		Metadata:   []byte(fmt.Sprintf(`{"from":%q,"to":%q}`, before.Status, status)),
	}); err != nil {
		return Payment{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Payment{}, err
	}
	return payment, nil
}

func (r *PostgresRepository) GetDashboardSummary(ctx context.Context) (DashboardSummary, error) {
	row, err := r.queries.GetDashboardSummary(ctx)
	if err != nil {
		return DashboardSummary{}, err
	}
	return DashboardSummary{
		TodayRevenue:         row.TodayRevenue,
		WeekRevenue:          row.WeekRevenue,
		MonthRevenue:         row.MonthRevenue,
		TotalOrders:          row.TotalOrders,
		WaitingPaymentOrders: row.WaitingPaymentOrders,
		PaidOrders:           row.PaidOrders,
		ProcessingOrders:     row.ProcessingOrders,
		CompletedOrders:      row.CompletedOrders,
	}, nil
}

func (r *PostgresRepository) GetAdminSettings(ctx context.Context) (AdminStoreSettings, error) {
	row, err := r.queries.GetAdminStoreSettings(ctx)
	if err != nil {
		return AdminStoreSettings{}, mapDBError(err)
	}
	return storeSettingsRow(row), nil
}

func (r *PostgresRepository) UpdateStoreSettings(ctx context.Context, input StoreSettingsInput, userID uuid.UUID) (AdminStoreSettings, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return AdminStoreSettings{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qtx := r.queries.WithTx(tx)
	row, err := qtx.UpdateStoreSettings(ctx, queries.UpdateStoreSettingsParams{
		StoreName:  input.StoreName,
		Tagline:    input.Tagline,
		LogoUrl:    input.LogoURL,
		FaviconUrl: input.FaviconURL,
		Address:    input.Address,
	})
	if err != nil {
		return AdminStoreSettings{}, mapDBError(err)
	}
	settings := storeSettingsRow(row)
	if err := qtx.CreateAuditLog(ctx, auditLogParams(&userID, nil, "update_store_settings", "store_settings", &settings.ID, "{}")); err != nil {
		return AdminStoreSettings{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return AdminStoreSettings{}, err
	}
	return settings, nil
}

func (r *PostgresRepository) UpdateStoreQRIS(ctx context.Context, staticPayload string, userID uuid.UUID) (AdminStoreSettings, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return AdminStoreSettings{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qtx := r.queries.WithTx(tx)
	row, err := qtx.UpdateStoreQRIS(ctx, staticPayload)
	if err != nil {
		return AdminStoreSettings{}, mapDBError(err)
	}
	settings := storeSettingsRow(row)
	metadata := fmt.Sprintf(`{"payloadLength":%d}`, len(staticPayload))
	if err := qtx.CreateAuditLog(ctx, auditLogParams(&userID, nil, "update_store_qris", "store_settings", &settings.ID, metadata)); err != nil {
		return AdminStoreSettings{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return AdminStoreSettings{}, err
	}
	return settings, nil
}

func (r *PostgresRepository) UpdateStoreWhatsApp(ctx context.Context, sellerWhatsApp string, userID uuid.UUID) (AdminStoreSettings, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return AdminStoreSettings{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qtx := r.queries.WithTx(tx)
	row, err := qtx.UpdateStoreWhatsApp(ctx, sellerWhatsApp)
	if err != nil {
		return AdminStoreSettings{}, mapDBError(err)
	}
	settings := storeSettingsRow(row)
	if err := qtx.CreateAuditLog(ctx, auditLogParams(&userID, nil, "update_store_whatsapp", "store_settings", &settings.ID, "{}")); err != nil {
		return AdminStoreSettings{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return AdminStoreSettings{}, err
	}
	return settings, nil
}

func (r *PostgresRepository) ListAdminPageSections(ctx context.Context) ([]PageSection, error) {
	rows, err := r.queries.ListAdminPageSections(ctx)
	if err != nil {
		return nil, err
	}
	sections := make([]PageSection, 0, len(rows))
	for _, row := range rows {
		sections = append(sections, PageSection{
			SectionKey: row.SectionKey,
			Title:      row.Title,
			Body:       row.Body,
			SortOrder:  row.SortOrder,
			IsActive:   row.IsActive,
		})
	}
	return sections, nil
}

func (r *PostgresRepository) UpdatePageSections(ctx context.Context, sections []PageSectionInput, userID uuid.UUID) ([]PageSection, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qtx := r.queries.WithTx(tx)

	result := make([]PageSection, 0, len(sections))
	for _, section := range sections {
		row, err := qtx.UpsertPageSection(ctx, queries.UpsertPageSectionParams{
			SectionKey: section.SectionKey,
			Title:      section.Title,
			Body:       section.Body,
			SortOrder:  section.SortOrder,
			IsActive:   section.IsActive,
		})
		if err != nil {
			return nil, err
		}
		result = append(result, PageSection{
			SectionKey: row.SectionKey,
			Title:      row.Title,
			Body:       row.Body,
			SortOrder:  row.SortOrder,
			IsActive:   row.IsActive,
		})
	}
	if err := qtx.CreateAuditLog(ctx, queries.CreateAuditLogParams{
		UserID:     uuidPtrParam(&userID),
		Action:     "update_page_sections",
		EntityType: "page_sections",
		Metadata:   []byte(fmt.Sprintf(`{"count":%d}`, len(sections))),
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *PostgresRepository) GetRevenueReport(ctx context.Context, filter ReportFilter) (RevenueReport, error) {
	params := queries.GetRevenueReportParams{CreatedAt: timeParam(filter.From), CreatedAt_2: timeParam(filter.To)}
	row, err := r.queries.GetRevenueReport(ctx, params)
	if err != nil {
		return RevenueReport{}, err
	}
	statusRows, err := r.queries.GetPaymentStatusSummary(ctx, queries.GetPaymentStatusSummaryParams(params))
	if err != nil {
		return RevenueReport{}, err
	}
	statusSummary := make(map[string]int64, len(statusRows))
	for _, status := range statusRows {
		statusSummary[status.Status] = status.Count
	}
	return RevenueReport{
		TotalRevenue:         row.TotalRevenue,
		OrderCount:           row.OrderCount,
		AverageOrderValue:    row.AverageOrderValue,
		PaymentStatusSummary: statusSummary,
	}, nil
}

func (r *PostgresRepository) GetProductReport(ctx context.Context, filter ReportFilter) ([]ProductReportItem, error) {
	rows, err := r.queries.GetTopProductsReport(ctx, queries.GetTopProductsReportParams{
		CreatedAt:   timeParam(filter.From),
		CreatedAt_2: timeParam(filter.To),
	})
	if err != nil {
		return nil, err
	}
	items := make([]ProductReportItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, ProductReportItem{
			ProductID:    uuidValue(row.ProductID),
			ProductName:  row.ProductName,
			QuantitySold: row.QuantitySold,
			Revenue:      row.Revenue,
		})
	}
	return items, nil
}

func (r *PostgresRepository) CreateExpense(ctx context.Context, input ExpenseInput, userID uuid.UUID) (Expense, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Expense{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qtx := r.queries.WithTx(tx)
	row, err := qtx.CreateExpense(ctx, queries.CreateExpenseParams{
		Title:       input.Title,
		Amount:      input.Amount,
		ExpenseDate: dateParam(input.ExpenseDate),
		Notes:       input.Notes,
	})
	if err != nil {
		return Expense{}, err
	}
	expense := Expense{
		ID:          uuidValue(row.ID),
		Title:       row.Title,
		Amount:      row.Amount,
		ExpenseDate: dateValue(row.ExpenseDate),
		Notes:       row.Notes,
		CreatedAt:   timeValue(row.CreatedAt),
		UpdatedAt:   timeValue(row.UpdatedAt),
	}
	if err := qtx.CreateAuditLog(ctx, auditLogParams(&userID, nil, "create_expense", "expenses", &expense.ID, "{}")); err != nil {
		return Expense{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Expense{}, err
	}
	return expense, nil
}

func (r *PostgresRepository) ListExpenses(ctx context.Context) ([]Expense, error) {
	rows, err := r.queries.ListExpenses(ctx)
	if err != nil {
		return nil, err
	}
	expenses := make([]Expense, 0, len(rows))
	for _, row := range rows {
		expenses = append(expenses, expenseListRow(row))
	}
	return expenses, nil
}

func (r *PostgresRepository) UpdateExpense(ctx context.Context, id uuid.UUID, input ExpenseInput, userID uuid.UUID) (Expense, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Expense{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qtx := r.queries.WithTx(tx)
	row, err := qtx.UpdateExpense(ctx, queries.UpdateExpenseParams{
		ID:          uuidParam(id),
		Title:       input.Title,
		Amount:      input.Amount,
		ExpenseDate: dateParam(input.ExpenseDate),
		Notes:       input.Notes,
	})
	if err != nil {
		return Expense{}, mapDBError(err)
	}
	expense := expenseUpdateRow(row)
	if err := qtx.CreateAuditLog(ctx, auditLogParams(&userID, nil, "update_expense", "expenses", &expense.ID, "{}")); err != nil {
		return Expense{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Expense{}, err
	}
	return expense, nil
}

func (r *PostgresRepository) DeleteExpense(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qtx := r.queries.WithTx(tx)
	row, err := qtx.DeleteExpense(ctx, uuidParam(id))
	if err != nil {
		return mapDBError(err)
	}
	expense := Expense{
		ID:          uuidValue(row.ID),
		Title:       row.Title,
		Amount:      row.Amount,
		ExpenseDate: dateValue(row.ExpenseDate),
		Notes:       row.Notes,
		CreatedAt:   timeValue(row.CreatedAt),
		UpdatedAt:   timeValue(row.UpdatedAt),
	}
	metadata, err := json.Marshal(map[string]any{
		"amount":      expense.Amount,
		"expenseDate": expense.ExpenseDate.Format("2006-01-02"),
		"title":       expense.Title,
	})
	if err != nil {
		return err
	}
	if err := qtx.CreateAuditLog(ctx, auditLogParams(&userID, nil, "delete_expense", "expenses", &id, string(metadata))); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PostgresRepository) ListReportExportRows(ctx context.Context, filter ReportFilter) ([]ReportExportRow, error) {
	rows, err := r.queries.ListReportExportRows(ctx, queries.ListReportExportRowsParams{
		CreatedAt:   timeParam(filter.From),
		CreatedAt_2: timeParam(filter.To),
	})
	if err != nil {
		return nil, err
	}
	result := make([]ReportExportRow, 0, len(rows))
	for _, row := range rows {
		result = append(result, ReportExportRow{
			OrderCode:     row.OrderCode,
			CreatedAt:     timeValue(row.CreatedAt),
			TotalAmount:   row.TotalAmount,
			OrderStatus:   row.OrderStatus,
			PaymentStatus: row.PaymentStatus,
		})
	}
	return result, nil
}

func (r *PostgresRepository) CreateCheckoutOrder(ctx context.Context, input CreateOrderInput) (CheckoutResult, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return CheckoutResult{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qtx := r.queries.WithTx(tx)

	type resolvedItem struct {
		productID   uuid.UUID
		productName string
		unitPrice   int64
		quantity    int32
		subtotal    int64
	}

	quantities := aggregateItems(input.Items)
	items := make([]resolvedItem, 0, len(quantities))
	var total int64
	for productID, quantity := range quantities {
		row, err := qtx.GetCheckoutProductForUpdate(ctx, uuidParam(productID))
		if err != nil {
			return CheckoutResult{}, mapDBError(err)
		}
		if quantity > row.Stock {
			return CheckoutResult{}, response.NewError(409, "out_of_stock", "Stok produk tidak mencukupi.")
		}
		subtotal := row.Price * int64(quantity)
		if subtotal <= 0 || subtotal > 100_000_000 {
			return CheckoutResult{}, response.NewError(400, "invalid_total", "Nominal order tidak valid.")
		}
		total += subtotal
		if total > 100_000_000 {
			return CheckoutResult{}, response.NewError(400, "invalid_total", "Nominal order tidak valid.")
		}
		items = append(items, resolvedItem{
			productID:   productID,
			productName: row.Name,
			unitPrice:   row.Price,
			quantity:    quantity,
			subtotal:    subtotal,
		})
	}
	if total <= 0 {
		return CheckoutResult{}, response.NewError(400, "invalid_total", "Nominal order tidak valid.")
	}

	store, err := qtx.GetCheckoutStoreSettings(ctx)
	if err != nil {
		return CheckoutResult{}, mapDBError(err)
	}
	dynamicPayload, err := qris.GenerateDynamicPayload(store.StaticQrisPayload, total)
	if err != nil {
		return CheckoutResult{}, err
	}

	orderCode := newOrderCode()
	order, err := qtx.CreateOrder(ctx, queries.CreateOrderParams{
		OrderCode:        orderCode,
		CustomerName:     input.CustomerName,
		CustomerWhatsapp: input.CustomerWhatsApp,
		Address:          input.Address,
		Notes:            input.Notes,
		TotalAmount:      total,
	})
	if err != nil {
		return CheckoutResult{}, err
	}
	orderID := uuidValue(order.ID)
	for _, item := range items {
		if err := qtx.CreateOrderItem(ctx, queries.CreateOrderItemParams{
			OrderID:     uuidParam(orderID),
			ProductID:   uuidParam(item.productID),
			ProductName: item.productName,
			UnitPrice:   item.unitPrice,
			Quantity:    item.quantity,
			Subtotal:    item.subtotal,
		}); err != nil {
			return CheckoutResult{}, err
		}
		if err := qtx.DecrementProductStock(ctx, queries.DecrementProductStockParams{
			ID:    uuidParam(item.productID),
			Stock: item.quantity,
		}); err != nil {
			return CheckoutResult{}, err
		}
	}
	if _, err := qtx.CreatePayment(ctx, queries.CreatePaymentParams{
		OrderID:     uuidParam(orderID),
		Amount:      total,
		QrisPayload: dynamicPayload,
	}); err != nil {
		return CheckoutResult{}, err
	}
	_ = qtx.CreateAuditLog(ctx, queries.CreateAuditLogParams{
		OrderID:    uuidParam(orderID),
		Action:     "create_order",
		EntityType: "orders",
		EntityID:   uuidParam(orderID),
		Metadata:   []byte("{}"),
	})

	if err := tx.Commit(ctx); err != nil {
		return CheckoutResult{}, err
	}

	message := fmt.Sprintf("Halo QUMRA, saya sudah membuat order %s dengan total Rp%d. Mohon dibantu konfirmasi pembayarannya.", orderCode, total)
	return CheckoutResult{
		OrderCode:       orderCode,
		TotalAmount:     total,
		PaymentStatus:   "waiting_payment",
		QRISPayload:     dynamicPayload,
		WhatsAppURL:     whatsappURL(store.SellerWhatsapp, message),
		WhatsAppMessage: message,
	}, nil
}

func publicProductRow(row queries.ListPublicProductsRow) (Product, error) {
	return Product{
		ID:           uuidValue(row.ID),
		CategoryID:   uuidPointer(row.CategoryID),
		CategoryName: textValue(row.CategoryName),
		ImageURL:     row.ImageUrl,
		ImageAlt:     row.ImageAlt,
		Name:         row.Name,
		Slug:         row.Slug,
		Description:  row.Description,
		TastingNotes: row.TastingNotes,
		SizeLabel:    row.SizeLabel,
		Price:        row.Price,
		Stock:        row.Stock,
		IsActive:     row.IsActive,
		CreatedAt:    timeValue(row.CreatedAt),
		UpdatedAt:    timeValue(row.UpdatedAt),
	}, nil
}

func publicProductDetailRow(row queries.GetPublicProductBySlugRow) (Product, error) {
	return Product{
		ID:           uuidValue(row.ID),
		CategoryID:   uuidPointer(row.CategoryID),
		CategoryName: textValue(row.CategoryName),
		ImageURL:     row.ImageUrl,
		ImageAlt:     row.ImageAlt,
		Name:         row.Name,
		Slug:         row.Slug,
		Description:  row.Description,
		TastingNotes: row.TastingNotes,
		SizeLabel:    row.SizeLabel,
		Price:        row.Price,
		Stock:        row.Stock,
		IsActive:     row.IsActive,
		CreatedAt:    timeValue(row.CreatedAt),
		UpdatedAt:    timeValue(row.UpdatedAt),
	}, nil
}

func categoryRow(row queries.Category) Category {
	return Category{
		ID:          uuidValue(row.ID),
		Name:        row.Name,
		Slug:        row.Slug,
		Description: row.Description,
		IsActive:    row.IsActive,
		CreatedAt:   timeValue(row.CreatedAt),
		UpdatedAt:   timeValue(row.UpdatedAt),
	}
}

func expenseRow(row queries.Expense) Expense {
	return Expense{
		ID:          uuidValue(row.ID),
		Title:       row.Title,
		Amount:      row.Amount,
		ExpenseDate: dateValue(row.ExpenseDate),
		Notes:       row.Notes,
		CreatedAt:   timeValue(row.CreatedAt),
		UpdatedAt:   timeValue(row.UpdatedAt),
	}
}

func expenseListRow(row queries.ListExpensesRow) Expense {
	return Expense{
		ID:          uuidValue(row.ID),
		Title:       row.Title,
		Amount:      row.Amount,
		ExpenseDate: dateValue(row.ExpenseDate),
		Notes:       row.Notes,
		CreatedAt:   timeValue(row.CreatedAt),
		UpdatedAt:   timeValue(row.UpdatedAt),
	}
}

func expenseUpdateRow(row queries.UpdateExpenseRow) Expense {
	return Expense{
		ID:          uuidValue(row.ID),
		Title:       row.Title,
		Amount:      row.Amount,
		ExpenseDate: dateValue(row.ExpenseDate),
		Notes:       row.Notes,
		CreatedAt:   timeValue(row.CreatedAt),
		UpdatedAt:   timeValue(row.UpdatedAt),
	}
}

func adminProductRow(row queries.Product) (Product, error) {
	return Product{
		ID:           uuidValue(row.ID),
		CategoryID:   uuidPointer(row.CategoryID),
		Name:         row.Name,
		Slug:         row.Slug,
		Description:  row.Description,
		TastingNotes: row.TastingNotes,
		SizeLabel:    row.SizeLabel,
		Price:        row.Price,
		Stock:        row.Stock,
		IsActive:     row.IsActive,
		CreatedAt:    timeValue(row.CreatedAt),
		UpdatedAt:    timeValue(row.UpdatedAt),
	}, nil
}

func adminProductListRow(row queries.ListAdminProductsRow) (Product, error) {
	return Product{
		ID:           uuidValue(row.ID),
		CategoryID:   uuidPointer(row.CategoryID),
		CategoryName: textValue(row.CategoryName),
		ImageURL:     row.ImageUrl,
		ImageAlt:     row.ImageAlt,
		Name:         row.Name,
		Slug:         row.Slug,
		Description:  row.Description,
		TastingNotes: row.TastingNotes,
		SizeLabel:    row.SizeLabel,
		Price:        row.Price,
		Stock:        row.Stock,
		IsActive:     row.IsActive,
		CreatedAt:    timeValue(row.CreatedAt),
		UpdatedAt:    timeValue(row.UpdatedAt),
	}, nil
}

func adminProductDetailRow(row queries.GetAdminProductByIDRow) (Product, error) {
	return Product{
		ID:           uuidValue(row.ID),
		CategoryID:   uuidPointer(row.CategoryID),
		CategoryName: textValue(row.CategoryName),
		ImageURL:     row.ImageUrl,
		ImageAlt:     row.ImageAlt,
		Name:         row.Name,
		Slug:         row.Slug,
		Description:  row.Description,
		TastingNotes: row.TastingNotes,
		SizeLabel:    row.SizeLabel,
		Price:        row.Price,
		Stock:        row.Stock,
		IsActive:     row.IsActive,
		CreatedAt:    timeValue(row.CreatedAt),
		UpdatedAt:    timeValue(row.UpdatedAt),
	}, nil
}

func storeSettingsRow(row queries.StoreSetting) AdminStoreSettings {
	return AdminStoreSettings{
		ID:                uuidValue(row.ID),
		StoreName:         row.StoreName,
		Tagline:           row.Tagline,
		SellerWhatsApp:    row.SellerWhatsapp,
		StaticQRISPayload: row.StaticQrisPayload,
		LogoURL:           row.LogoUrl,
		FaviconURL:        row.FaviconUrl,
		Address:           row.Address,
		CreatedAt:         timeValue(row.CreatedAt),
		UpdatedAt:         timeValue(row.UpdatedAt),
	}
}

func orderRow(row queries.Order) (Order, error) {
	return Order{
		ID:               uuidValue(row.ID),
		OrderCode:        row.OrderCode,
		CustomerName:     row.CustomerName,
		CustomerWhatsApp: row.CustomerWhatsapp,
		Address:          row.Address,
		Notes:            row.Notes,
		TotalAmount:      row.TotalAmount,
		Status:           row.Status,
		CreatedAt:        timeValue(row.CreatedAt),
		UpdatedAt:        timeValue(row.UpdatedAt),
	}, nil
}

func paymentRow(row queries.Payment) (Payment, error) {
	return Payment{
		ID:          uuidValue(row.ID),
		OrderID:     uuidValue(row.OrderID),
		Method:      row.Method,
		Amount:      row.Amount,
		Status:      row.Status,
		QRISPayload: row.QrisPayload,
		CreatedAt:   timeValue(row.CreatedAt),
		UpdatedAt:   timeValue(row.UpdatedAt),
	}, nil
}

func orderItemRow(row queries.OrderItem) OrderItem {
	return OrderItem{
		ID:          uuidValue(row.ID),
		OrderID:     uuidValue(row.OrderID),
		ProductID:   uuidValue(row.ProductID),
		ProductName: row.ProductName,
		UnitPrice:   row.UnitPrice,
		Quantity:    row.Quantity,
		Subtotal:    row.Subtotal,
		CreatedAt:   timeValue(row.CreatedAt),
	}
}

func textParam(value string) pgtype.Text {
	if value == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: value, Valid: true}
}

func textValue(value pgtype.Text) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func uuidParam(value uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: value, Valid: true}
}

func uuidValue(value pgtype.UUID) uuid.UUID {
	if !value.Valid {
		return uuid.Nil
	}
	return uuid.UUID(value.Bytes)
}

func uuidPointer(value pgtype.UUID) *uuid.UUID {
	if !value.Valid {
		return nil
	}
	id := uuid.UUID(value.Bytes)
	return &id
}

func timeValue(value pgtype.Timestamptz) time.Time {
	if !value.Valid {
		return time.Time{}
	}
	return value.Time
}

func mapDBError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return response.ErrNotFound
	}
	return err
}

func newOrderCode() string {
	randomBytes := make([]byte, 8)
	if _, err := rand.Read(randomBytes); err != nil {
		return fmt.Sprintf("QMR-%s", time.Now().Format("20060102150405"))
	}
	return fmt.Sprintf("QMR-%s-%s", time.Now().Format("20060102"), strings.ToUpper(hex.EncodeToString(randomBytes)))
}

func uuidPtrParam(id *uuid.UUID) pgtype.UUID {
	if id == nil || *id == uuid.Nil {
		return pgtype.UUID{}
	}
	return uuidParam(*id)
}

func timeParam(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}

func auditLogParams(userID *uuid.UUID, orderID *uuid.UUID, action string, entityType string, entityID *uuid.UUID, metadata string) queries.CreateAuditLogParams {
	if metadata == "" {
		metadata = "{}"
	}
	return queries.CreateAuditLogParams{
		UserID:     uuidPtrParam(userID),
		OrderID:    uuidPtrParam(orderID),
		Action:     action,
		EntityType: entityType,
		EntityID:   uuidPtrParam(entityID),
		Metadata:   []byte(metadata),
	}
}

func dateParam(value time.Time) pgtype.Date {
	return pgtype.Date{Time: value, Valid: true}
}

func dateValue(value pgtype.Date) time.Time {
	if !value.Valid {
		return time.Time{}
	}
	return value.Time
}

func aggregateItems(items []OrderItemInput) map[uuid.UUID]int32 {
	quantities := make(map[uuid.UUID]int32)
	for _, item := range items {
		quantities[item.ProductID] += item.Quantity
	}
	return quantities
}

func whatsappURL(phone string, message string) string {
	cleanPhone := strings.TrimLeft(strings.TrimSpace(phone), "+")
	return "https://wa.me/" + cleanPhone + "?text=" + url.QueryEscape(message)
}
