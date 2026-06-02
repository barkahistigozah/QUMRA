package handler

import (
	"encoding/csv"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/barkah/qumra/backend/internal/auth"
	"github.com/barkah/qumra/backend/internal/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	repo          Repository
	authSecret    string
	loginAttempts map[string]loginAttempt
	orderLookups  map[string]loginAttempt
	loginMu       sync.Mutex
	orderLookupMu sync.Mutex
	tokenTTL      time.Duration
}

type loginAttempt struct {
	Count     int
	ResetTime time.Time
}

func New(repo Repository, authSecret ...string) *Handler {
	secret := "development-auth-secret-change-me"
	if len(authSecret) > 0 && authSecret[0] != "" {
		secret = authSecret[0]
	}
	return &Handler{
		repo:          repo,
		authSecret:    secret,
		loginAttempts: make(map[string]loginAttempt),
		orderLookups:  make(map[string]loginAttempt),
		tokenTTL:      4 * time.Hour,
	}
}

func (h *Handler) Health(c *gin.Context) {
	response.OK(c, gin.H{
		"service": "qumra-api",
		"status":  "ok",
	})
}

func (h *Handler) Ready(c *gin.Context) {
	if err := h.repo.Ping(c.Request.Context()); err != nil {
		response.Fail(c, http.StatusServiceUnavailable, "service_unavailable", "Database belum siap.")
		return
	}

	response.OK(c, gin.H{
		"service": "qumra-api",
		"status":  "ready",
	})
}

func (h *Handler) GetPublicStore(c *gin.Context) {
	store, err := h.repo.GetStore(c.Request.Context())
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, store)
}

func (h *Handler) ListPublicProducts(c *gin.Context) {
	products, err := h.repo.ListProducts(c.Request.Context(), ProductFilter{
		Search:       c.Query("search"),
		CategorySlug: c.Query("category"),
		Limit:        boundedInt32(c.Query("limit"), 20, 1, 50),
		Offset:       boundedInt32(c.Query("offset"), 0, 0, 10_000),
	})
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, products)
}

func (h *Handler) GetPublicProductBySlug(c *gin.Context) {
	product, err := h.repo.GetProductBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, product)
}

func (h *Handler) GetPublicOrder(c *gin.Context) {
	orderCode, ok := h.validPublicOrderCode(c)
	if !ok {
		return
	}
	order, err := h.repo.GetPublicOrderStatusByCode(c.Request.Context(), orderCode)
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, order)
}

func (h *Handler) GetPublicOrderPayment(c *gin.Context) {
	orderCode, ok := h.validPublicOrderCode(c)
	if !ok {
		return
	}
	order, err := h.repo.GetOrderByCode(c.Request.Context(), orderCode)
	if err != nil {
		response.FromError(c, err)
		return
	}

	payment, err := h.repo.GetPaymentByOrderID(c.Request.Context(), order.ID)
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, PublicPayment{
		OrderCode: order.OrderCode,
		Amount:    payment.Amount,
		Status:    payment.Status,
	})
}

func (h *Handler) ListPublicPageSections(c *gin.Context) {
	sections, err := h.repo.ListPageSections(c.Request.Context())
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, sections)
}

func (h *Handler) CreatePublicOrder(c *gin.Context) {
	var input CreateOrderInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Data checkout tidak valid.")
		return
	}
	input.CustomerName = strings.TrimSpace(input.CustomerName)
	input.CustomerWhatsApp = normalizeWhatsApp(input.CustomerWhatsApp)
	input.Address = strings.TrimSpace(input.Address)
	input.Notes = strings.TrimSpace(input.Notes)
	if input.CustomerName == "" || input.CustomerWhatsApp == "" || len(input.Items) == 0 {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Nama, WhatsApp, dan item order wajib diisi.")
		return
	}
	if len(input.CustomerName) > 120 || len(input.CustomerWhatsApp) > 20 || len(input.Address) > 500 || len(input.Notes) > 500 {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Data checkout terlalu panjang.")
		return
	}
	if len(input.Items) > 50 {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Item order terlalu banyak.")
		return
	}
	for _, item := range input.Items {
		if item.ProductID.String() == "00000000-0000-0000-0000-000000000000" || item.Quantity <= 0 || item.Quantity > 99 {
			response.Fail(c, http.StatusBadRequest, "invalid_request", "Item order tidak valid.")
			return
		}
	}

	result, err := h.repo.CreateCheckoutOrder(c.Request.Context(), input)
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.Created(c, result)
}

func (h *Handler) Login(c *gin.Context) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Email dan password wajib diisi.")
		return
	}
	user, err := h.repo.GetAuthUserByEmail(c.Request.Context(), strings.TrimSpace(strings.ToLower(input.Email)))
	key := h.loginRateLimitKey(c, input.Email)
	if h.isLoginRateLimited(key) {
		response.Fail(c, http.StatusTooManyRequests, "rate_limited", "Terlalu banyak percobaan login. Coba lagi nanti.")
		return
	}
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)) != nil {
		h.recordLoginFailure(key)
		response.Fail(c, http.StatusUnauthorized, "invalid_credentials", "Email atau password salah.")
		return
	}
	if !user.IsActive {
		h.recordLoginFailure(key)
		response.Fail(c, http.StatusUnauthorized, "invalid_credentials", "Email atau password salah.")
		return
	}
	h.clearLoginFailures(key)
	tokenID := uuid.New()
	expiresAt := time.Now().Add(h.tokenTTL)
	if err := h.repo.CreateAuthSession(c.Request.Context(), AuthSessionInput{
		ID:        tokenID,
		UserID:    user.ID,
		ExpiresAt: expiresAt,
	}); err != nil {
		response.FromError(c, err)
		return
	}
	token, err := auth.IssueToken(h.authSecret, auth.Claims{
		UserID:  user.ID,
		TokenID: tokenID,
		Email:   user.Email,
		Name:    user.Name,
		Role:    user.Role,
	}, h.tokenTTL)
	if err != nil {
		response.FromError(c, err)
		return
	}
	_ = h.repo.CreateAuditLog(c.Request.Context(), AuditLogInput{
		UserID:     &user.ID,
		Action:     "login",
		EntityType: "users",
		EntityID:   &user.ID,
		Metadata:   "{}",
	})

	response.OK(c, gin.H{
		"token": token,
		"user": AuthUser{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Role:  user.Role,
		},
	})
}

func (h *Handler) Logout(c *gin.Context) {
	claims, err := auth.ParseBearer(c.GetHeader("Authorization"), h.authSecret)
	if err != nil {
		response.Fail(c, http.StatusUnauthorized, "unauthorized", "Sesi tidak valid.")
		return
	}
	if err := h.repo.RevokeAuthSession(c.Request.Context(), claims.TokenID.String()); err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, gin.H{"status": "logged_out"})
}

func (h *Handler) Me(c *gin.Context) {
	claims, err := auth.ParseBearer(c.GetHeader("Authorization"), h.authSecret)
	if err != nil {
		response.Fail(c, http.StatusUnauthorized, "unauthorized", "Sesi tidak valid.")
		return
	}
	user, err := h.repo.GetAuthSession(c.Request.Context(), claims.TokenID.String())
	if err != nil || !user.IsActive {
		response.Fail(c, http.StatusUnauthorized, "unauthorized", "Sesi tidak valid.")
		return
	}
	response.OK(c, gin.H{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
		"role":  user.Role,
	})
}

func (h *Handler) RequireAdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, err := auth.ParseBearer(c.GetHeader("Authorization"), h.authSecret)
		if err != nil {
			response.Fail(c, http.StatusUnauthorized, "unauthorized", "Akses admin membutuhkan autentikasi.")
			c.Abort()
			return
		}
		user, err := h.repo.GetAuthSession(c.Request.Context(), claims.TokenID.String())
		if err != nil || !user.IsActive {
			response.Fail(c, http.StatusUnauthorized, "unauthorized", "Akses admin membutuhkan autentikasi.")
			c.Abort()
			return
		}
		if user.Role != "admin" {
			response.Fail(c, http.StatusForbidden, "forbidden", "Akses admin membutuhkan role admin.")
			c.Abort()
			return
		}
		c.Set(auth.UserContextKey(), user)
		c.Next()
	}
}

func (h *Handler) ListCategories(c *gin.Context) {
	categories, err := h.repo.ListCategories(c.Request.Context())
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, categories)
}

func (h *Handler) loginRateLimitKey(c *gin.Context, email string) string {
	return c.ClientIP() + "|" + strings.ToLower(strings.TrimSpace(email))
}

var publicOrderCodePattern = regexp.MustCompile(`^QMR-\d{8}-[A-F0-9]{16}$`)

func (h *Handler) validPublicOrderCode(c *gin.Context) (string, bool) {
	orderCode := strings.ToUpper(strings.TrimSpace(c.Param("orderCode")))
	if !publicOrderCodePattern.MatchString(orderCode) {
		response.Fail(c, http.StatusBadRequest, "invalid_order_code", "Format kode order tidak valid.")
		return "", false
	}
	if h.isPublicOrderLookupRateLimited(c.ClientIP()) {
		response.Fail(c, http.StatusTooManyRequests, "rate_limited", "Terlalu banyak percobaan cek order. Coba lagi nanti.")
		return "", false
	}
	return orderCode, true
}

func (h *Handler) isPublicOrderLookupRateLimited(key string) bool {
	h.orderLookupMu.Lock()
	defer h.orderLookupMu.Unlock()
	attempt := h.orderLookups[key]
	if time.Now().After(attempt.ResetTime) {
		attempt = loginAttempt{ResetTime: time.Now().Add(1 * time.Minute)}
	}
	attempt.Count++
	h.orderLookups[key] = attempt
	return attempt.Count > 30
}

func (h *Handler) isLoginRateLimited(key string) bool {
	h.loginMu.Lock()
	defer h.loginMu.Unlock()
	attempt := h.loginAttempts[key]
	if time.Now().After(attempt.ResetTime) {
		delete(h.loginAttempts, key)
		return false
	}
	return attempt.Count >= 5
}

func (h *Handler) recordLoginFailure(key string) {
	h.loginMu.Lock()
	defer h.loginMu.Unlock()
	attempt := h.loginAttempts[key]
	if time.Now().After(attempt.ResetTime) {
		attempt = loginAttempt{ResetTime: time.Now().Add(15 * time.Minute)}
	}
	attempt.Count++
	h.loginAttempts[key] = attempt
}

func (h *Handler) clearLoginFailures(key string) {
	h.loginMu.Lock()
	defer h.loginMu.Unlock()
	delete(h.loginAttempts, key)
}

func normalizeWhatsApp(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "+")
	value = strings.ReplaceAll(value, " ", "")
	value = strings.ReplaceAll(value, "-", "")
	if strings.HasPrefix(value, "0") {
		return "62" + strings.TrimPrefix(value, "0")
	}
	return value
}

func (h *Handler) ListAdminProducts(c *gin.Context) {
	products, err := h.repo.ListAdminProducts(c.Request.Context())
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, products)
}

func (h *Handler) CreateAdminProduct(c *gin.Context) {
	var input ProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Data produk tidak valid.")
		return
	}
	if !validProductInput(c, &input) {
		return
	}
	product, err := h.repo.CreateProduct(c.Request.Context(), input, currentAdminID(c))
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.Created(c, product)
}

func (h *Handler) GetAdminProduct(c *gin.Context) {
	productID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	product, err := h.repo.GetAdminProductByID(c.Request.Context(), productID)
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, product)
}

func (h *Handler) UpdateAdminProduct(c *gin.Context) {
	productID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	var input ProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Data produk tidak valid.")
		return
	}
	if !validProductInput(c, &input) {
		return
	}
	product, err := h.repo.UpdateProduct(c.Request.Context(), productID, input, currentAdminID(c))
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, product)
}

func (h *Handler) DeleteAdminProduct(c *gin.Context) {
	productID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.repo.DeleteProduct(c.Request.Context(), productID, currentAdminID(c)); err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

func (h *Handler) CreateAdminCategory(c *gin.Context) {
	var input CategoryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Data kategori tidak valid.")
		return
	}
	if !validCategoryInput(c, &input) {
		return
	}
	category, err := h.repo.CreateCategory(c.Request.Context(), input, currentAdminID(c))
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.Created(c, category)
}

func (h *Handler) UpdateAdminCategory(c *gin.Context) {
	categoryID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	var input CategoryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Data kategori tidak valid.")
		return
	}
	if !validCategoryInput(c, &input) {
		return
	}
	category, err := h.repo.UpdateCategory(c.Request.Context(), categoryID, input, currentAdminID(c))
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, category)
}

func (h *Handler) DeleteAdminCategory(c *gin.Context) {
	categoryID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.repo.DeleteCategory(c.Request.Context(), categoryID, currentAdminID(c)); err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

func (h *Handler) ListAdminOrders(c *gin.Context) {
	orders, err := h.repo.ListAdminOrders(c.Request.Context())
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, orders)
}

func (h *Handler) GetAdminOrderDetail(c *gin.Context) {
	orderID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	detail, err := h.repo.GetAdminOrderDetail(c.Request.Context(), orderID)
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, detail)
}

func (h *Handler) UpdateAdminOrderStatus(c *gin.Context) {
	orderID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	var input struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Status order wajib diisi.")
		return
	}
	status := strings.TrimSpace(input.Status)
	if !validOrderStatus(status) {
		response.Fail(c, http.StatusBadRequest, "invalid_status", "Status order tidak valid.")
		return
	}
	user, _ := c.Get(auth.UserContextKey())
	authUser, _ := user.(AuthUser)
	order, err := h.repo.UpdateOrderStatus(c.Request.Context(), orderID, status, authUser.ID)
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, order)
}

func (h *Handler) UpdateAdminPaymentStatus(c *gin.Context) {
	paymentID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	var input struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Status payment wajib diisi.")
		return
	}
	status := strings.TrimSpace(input.Status)
	if !validPaymentStatus(status) {
		response.Fail(c, http.StatusBadRequest, "invalid_status", "Status payment tidak valid.")
		return
	}
	user, _ := c.Get(auth.UserContextKey())
	authUser, _ := user.(AuthUser)
	payment, err := h.repo.UpdatePaymentStatus(c.Request.Context(), paymentID, status, authUser.ID)
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, payment)
}

func (h *Handler) GetAdminDashboardSummary(c *gin.Context) {
	summary, err := h.repo.GetDashboardSummary(c.Request.Context())
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, summary)
}

func (h *Handler) GetAdminSettings(c *gin.Context) {
	settings, err := h.repo.GetAdminSettings(c.Request.Context())
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, settings)
}

func (h *Handler) UpdateAdminStoreSettings(c *gin.Context) {
	var input StoreSettingsInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Data setting toko tidak valid.")
		return
	}
	input.StoreName = strings.TrimSpace(input.StoreName)
	input.Tagline = strings.TrimSpace(input.Tagline)
	input.LogoURL = strings.TrimSpace(input.LogoURL)
	input.FaviconURL = strings.TrimSpace(input.FaviconURL)
	input.Address = strings.TrimSpace(input.Address)
	if input.StoreName == "" || len(input.StoreName) > 120 || len(input.Tagline) > 180 || len(input.Address) > 500 {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Data setting toko tidak valid.")
		return
	}
	settings, err := h.repo.UpdateStoreSettings(c.Request.Context(), input, currentAdminID(c))
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, settings)
}

func (h *Handler) UpdateAdminStoreQRIS(c *gin.Context) {
	var input struct {
		StaticQRISPayload string `json:"staticQrisPayload"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Payload QRIS wajib diisi.")
		return
	}
	payload := strings.TrimSpace(input.StaticQRISPayload)
	if len(payload) < 10 || len(payload) > 4096 {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Payload QRIS tidak valid.")
		return
	}
	settings, err := h.repo.UpdateStoreQRIS(c.Request.Context(), payload, currentAdminID(c))
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, settings)
}

func (h *Handler) UpdateAdminStoreWhatsApp(c *gin.Context) {
	var input struct {
		SellerWhatsApp string `json:"sellerWhatsApp"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Nomor WhatsApp wajib diisi.")
		return
	}
	whatsapp := normalizeWhatsApp(input.SellerWhatsApp)
	if len(whatsapp) < 10 || len(whatsapp) > 20 {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Nomor WhatsApp tidak valid.")
		return
	}
	settings, err := h.repo.UpdateStoreWhatsApp(c.Request.Context(), whatsapp, currentAdminID(c))
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, settings)
}

func (h *Handler) UpdateAdminPageSections(c *gin.Context) {
	var input struct {
		Sections []PageSectionInput `json:"sections"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Data section tidak valid.")
		return
	}
	if len(input.Sections) == 0 || len(input.Sections) > 20 {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Section halaman tidak valid.")
		return
	}
	for idx := range input.Sections {
		input.Sections[idx].SectionKey = strings.TrimSpace(input.Sections[idx].SectionKey)
		input.Sections[idx].Title = strings.TrimSpace(input.Sections[idx].Title)
		input.Sections[idx].Body = strings.TrimSpace(input.Sections[idx].Body)
		if input.Sections[idx].SectionKey == "" || input.Sections[idx].Title == "" || len(input.Sections[idx].Body) > 2000 {
			response.Fail(c, http.StatusBadRequest, "invalid_request", "Section halaman tidak valid.")
			return
		}
	}
	sections, err := h.repo.UpdatePageSections(c.Request.Context(), input.Sections, currentAdminID(c))
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, sections)
}

func (h *Handler) ListAdminPageSections(c *gin.Context) {
	sections, err := h.repo.ListAdminPageSections(c.Request.Context())
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, sections)
}

func (h *Handler) GetAdminRevenueReport(c *gin.Context) {
	filter, ok := parseReportFilter(c)
	if !ok {
		return
	}
	report, err := h.repo.GetRevenueReport(c.Request.Context(), filter)
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, report)
}

func (h *Handler) GetAdminProductReport(c *gin.Context) {
	filter, ok := parseReportFilter(c)
	if !ok {
		return
	}
	report, err := h.repo.GetProductReport(c.Request.Context(), filter)
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, report)
}

func (h *Handler) ListAdminExpenses(c *gin.Context) {
	expenses, err := h.repo.ListExpenses(c.Request.Context())
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, expenses)
}

func (h *Handler) CreateAdminExpense(c *gin.Context) {
	input, ok := parseExpenseInput(c)
	if !ok {
		return
	}
	expense, err := h.repo.CreateExpense(c.Request.Context(), input, currentAdminID(c))
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.Created(c, expense)
}

func (h *Handler) UpdateAdminExpense(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	input, ok := parseExpenseInput(c)
	if !ok {
		return
	}
	expense, err := h.repo.UpdateExpense(c.Request.Context(), id, input, currentAdminID(c))
	if err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, expense)
}

func (h *Handler) DeleteAdminExpense(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.repo.DeleteExpense(c.Request.Context(), id, currentAdminID(c)); err != nil {
		response.FromError(c, err)
		return
	}
	response.OK(c, gin.H{"status": "deleted"})
}

func parseExpenseInput(c *gin.Context) (ExpenseInput, bool) {
	var raw struct {
		Title       string `json:"title"`
		Amount      int64  `json:"amount"`
		ExpenseDate string `json:"expenseDate"`
		Notes       string `json:"notes"`
	}
	if err := c.ShouldBindJSON(&raw); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Data pengeluaran tidak valid.")
		return ExpenseInput{}, false
	}
	expenseDate, err := time.Parse("2006-01-02", strings.TrimSpace(raw.ExpenseDate))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Tanggal pengeluaran tidak valid.")
		return ExpenseInput{}, false
	}
	input := ExpenseInput{
		Title:       strings.TrimSpace(raw.Title),
		Amount:      raw.Amount,
		ExpenseDate: expenseDate,
		Notes:       strings.TrimSpace(raw.Notes),
	}
	if input.Title == "" || input.Amount <= 0 || len(input.Title) > 160 || len(input.Notes) > 500 {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Data pengeluaran tidak valid.")
		return ExpenseInput{}, false
	}
	return input, true
}

func (h *Handler) ExportAdminReportCSV(c *gin.Context) {
	filter, ok := parseReportFilter(c)
	if !ok {
		return
	}
	rows, err := h.repo.ListReportExportRows(c.Request.Context(), filter)
	if err != nil {
		response.FromError(c, err)
		return
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="qumra-report.csv"`)
	writer := csv.NewWriter(c.Writer)
	if err := writer.Write([]string{"order_code", "total_amount", "payment_status", "order_status", "created_at"}); err != nil {
		response.FromError(c, err)
		return
	}
	for _, row := range rows {
		if err := writer.Write([]string{
			row.OrderCode,
			strconv.FormatInt(row.TotalAmount, 10),
			row.PaymentStatus,
			row.OrderStatus,
			row.CreatedAt.Format(time.RFC3339),
		}); err != nil {
			response.FromError(c, err)
			return
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		response.FromError(c, err)
	}
}

func (h *Handler) NotImplemented(c *gin.Context) {
	response.Fail(c, http.StatusNotImplemented, "not_implemented", "Endpoint ini disiapkan untuk batch berikutnya.")
}

func boundedInt32(raw string, fallback int32, min int32, max int32) int32 {
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return fallback
	}
	if value < int64(min) {
		return min
	}
	if value > int64(max) {
		return max
	}
	return int32(value)
}

func parseUUIDParam(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param(name)))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_id", "ID tidak valid.")
		return uuid.Nil, false
	}
	return id, true
}

func currentAdminID(c *gin.Context) uuid.UUID {
	user, _ := c.Get(auth.UserContextKey())
	authUser, _ := user.(AuthUser)
	return authUser.ID
}

func validProductInput(c *gin.Context, input *ProductInput) bool {
	input.Name = strings.TrimSpace(input.Name)
	input.Slug = strings.TrimSpace(input.Slug)
	input.Description = strings.TrimSpace(input.Description)
	input.TastingNotes = strings.TrimSpace(input.TastingNotes)
	input.SizeLabel = strings.TrimSpace(input.SizeLabel)
	input.ImageURL = strings.TrimSpace(input.ImageURL)
	input.ImageAlt = strings.TrimSpace(input.ImageAlt)
	if input.Name == "" || input.Slug == "" || input.Price < 0 || input.Stock < 0 {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Nama, slug, harga, dan stok produk tidak valid.")
		return false
	}
	if !safeSlug(input.Slug) || !safeOptionalURL(input.ImageURL) {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Slug atau URL gambar produk tidak valid.")
		return false
	}
	if len(input.Name) > 160 || len(input.Slug) > 180 || len(input.Description) > 2000 || len(input.TastingNotes) > 500 || len(input.SizeLabel) > 80 || len(input.ImageURL) > 1000 || len(input.ImageAlt) > 200 {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Data produk terlalu panjang.")
		return false
	}
	return true
}

func validCategoryInput(c *gin.Context, input *CategoryInput) bool {
	input.Name = strings.TrimSpace(input.Name)
	input.Slug = strings.TrimSpace(input.Slug)
	input.Description = strings.TrimSpace(input.Description)
	if input.Name == "" || input.Slug == "" || len(input.Name) > 120 || len(input.Slug) > 160 || len(input.Description) > 500 {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Data kategori tidak valid.")
		return false
	}
	if !safeSlug(input.Slug) {
		response.Fail(c, http.StatusBadRequest, "invalid_request", "Slug kategori tidak valid.")
		return false
	}
	return true
}

func parseReportFilter(c *gin.Context) (ReportFilter, bool) {
	now := time.Now()
	fromRaw := strings.TrimSpace(c.Query("from"))
	toRaw := strings.TrimSpace(c.Query("to"))
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	to := now
	var err error
	if fromRaw != "" {
		from, err = time.Parse("2006-01-02", fromRaw)
		if err != nil {
			response.Fail(c, http.StatusBadRequest, "invalid_date", "Tanggal awal tidak valid.")
			return ReportFilter{}, false
		}
	}
	if toRaw != "" {
		to, err = time.Parse("2006-01-02", toRaw)
		if err != nil {
			response.Fail(c, http.StatusBadRequest, "invalid_date", "Tanggal akhir tidak valid.")
			return ReportFilter{}, false
		}
	}
	if to.Before(from) {
		response.Fail(c, http.StatusBadRequest, "invalid_date", "Tanggal akhir harus setelah tanggal awal.")
		return ReportFilter{}, false
	}
	return ReportFilter{From: from, To: to.Add(24 * time.Hour)}, true
}

func validOrderStatus(status string) bool {
	switch status {
	case "pending", "waiting_payment", "paid", "processing", "completed", "cancelled":
		return true
	default:
		return false
	}
}

func validPaymentStatus(status string) bool {
	switch status {
	case "waiting_payment", "paid", "failed", "expired", "refunded":
		return true
	default:
		return false
	}
}

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func safeSlug(value string) bool {
	return slugPattern.MatchString(value)
}

func safeOptionalURL(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" || strings.HasPrefix(value, "/") {
		return true
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}
	return parsed.Scheme == "https" && parsed.Host != ""
}
