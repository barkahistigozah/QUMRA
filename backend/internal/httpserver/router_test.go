package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/barkah/qumra/backend/internal/config"
	"github.com/barkah/qumra/backend/internal/handler"
	"github.com/barkah/qumra/backend/internal/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestHealthEndpointReturnsStandardEnvelope(t *testing.T) {
	router := testRouter(t, fakeRepo{})
	res := performRequest(router, http.MethodGet, "/api/health")

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.Code)
	}

	var body map[string]map[string]string
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body["data"]["status"] != "ok" {
		t.Fatalf("expected health status ok, got %q", body["data"]["status"])
	}
}

func TestSecurityHeadersIncludeStrictBrowserProtections(t *testing.T) {
	router := testRouter(t, fakeRepo{})
	res := performRequest(router, http.MethodGet, "/api/health")

	assertHeader(t, res, "X-Content-Type-Options", "nosniff")
	assertHeader(t, res, "X-Frame-Options", "DENY")
	assertHeader(t, res, "Referrer-Policy", "strict-origin-when-cross-origin")
	assertHeader(t, res, "Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	if csp := res.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'self'") || !strings.Contains(csp, "frame-ancestors 'none'") {
		t.Fatalf("expected restrictive content security policy, got %q", csp)
	}
}

func TestCORSRejectsUnconfiguredOrigin(t *testing.T) {
	router := testRouter(t, fakeRepo{})
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	req.Header.Set("Origin", "https://evil.example")
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if got := res.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected unconfigured origin to receive no allow-origin header, got %q", got)
	}
}

func TestPublicStoreDoesNotExposeStaticQRISPayload(t *testing.T) {
	router := testRouter(t, fakeRepo{
		store: handler.PublicStore{
			StoreName:      "QUMRA",
			Tagline:        "Bold coffee",
			SellerWhatsApp: "6281234567890",
			Address:        "Jakarta",
		},
	})
	res := performRequest(router, http.MethodGet, "/api/public/store")

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.Code)
	}
	if body := res.Body.String(); contains(body, "staticQrisPayload") || contains(body, "STATIC-QRIS") {
		t.Fatalf("public store leaked static QRIS payload: %s", body)
	}
}

func TestPublicPagesReturnsActiveSections(t *testing.T) {
	router := testRouter(t, fakeRepo{})
	res := performRequest(router, http.MethodGet, "/api/public/pages")

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d with body %s", res.Code, res.Body.String())
	}
	body := res.Body.String()
	if !strings.Contains(body, "sectionKey") || strings.Contains(body, "staticQrisPayload") {
		t.Fatalf("public pages response invalid or leaked sensitive config: %s", body)
	}
}

func TestMissingProductReturnsSanitizedNotFound(t *testing.T) {
	router := testRouter(t, fakeRepo{productErr: response.ErrNotFound})
	res := performRequest(router, http.MethodGet, "/api/public/products/missing")

	if res.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", res.Code)
	}
	if body := res.Body.String(); !contains(body, "Data tidak ditemukan") {
		t.Fatalf("expected sanitized not found message, got %s", body)
	}
}

func TestAdminRoutesDenyByDefaultBeforeAuthExists(t *testing.T) {
	router := testRouter(t, fakeRepo{})
	res := performRequest(router, http.MethodGet, "/api/admin/settings")

	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d with body %s", res.Code, res.Body.String())
	}
	if body := res.Body.String(); strings.Contains(body, "staticQrisPayload") || strings.Contains(body, "STATIC-QRIS") {
		t.Fatalf("unauthorized admin response leaked settings: %s", body)
	}
}

func TestAdminLoginReturnsBearerTokenAndMeValidatesIt(t *testing.T) {
	repo := fakeRepo{
		adminUser: handler.AuthUser{
			ID:           uuid.New(),
			Name:         "QUMRA Admin",
			Email:        "admin@qumra.local",
			Role:         "admin",
			IsActive:     true,
			PasswordHash: "$2a$10$9NDJDrv1IAYksSXkEpnGeOuuDos1jOHlUa9sqiUaYy2cwnOzI.uw2",
		},
		sessions: make(map[string]handler.AuthUser),
		revoked:  make(map[string]bool),
	}
	router := testRouter(t, repo)

	res := performJSONRequest(router, http.MethodPost, "/api/auth/login", `{"email":"admin@qumra.local","password":"admin12345"}`, "")

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d with body %s", res.Code, res.Body.String())
	}
	var loginBody struct {
		Data struct {
			Token string `json:"token"`
			User  struct {
				Email string `json:"email"`
			} `json:"user"`
		} `json:"data"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &loginBody); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if loginBody.Data.Token == "" {
		t.Fatalf("expected login token, got body %s", res.Body.String())
	}
	if strings.Contains(res.Body.String(), "password") {
		t.Fatalf("login response leaked password material: %s", res.Body.String())
	}

	me := performJSONRequest(router, http.MethodGet, "/api/auth/me", "", "Bearer "+loginBody.Data.Token)
	if me.Code != http.StatusOK {
		t.Fatalf("expected me status 200, got %d with body %s", me.Code, me.Body.String())
	}
}

func TestAdminRoutesAcceptValidAdminToken(t *testing.T) {
	repo := fakeRepo{
		adminUser: handler.AuthUser{
			ID:           uuid.New(),
			Name:         "QUMRA Admin",
			Email:        "admin@qumra.local",
			Role:         "admin",
			IsActive:     true,
			PasswordHash: "$2a$10$9NDJDrv1IAYksSXkEpnGeOuuDos1jOHlUa9sqiUaYy2cwnOzI.uw2",
		},
	}
	router := testRouter(t, repo)
	login := performJSONRequest(router, http.MethodPost, "/api/auth/login", `{"email":"admin@qumra.local","password":"admin12345"}`, "")
	var loginBody struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &loginBody); err != nil {
		t.Fatalf("decode login response: %v", err)
	}

	res := performJSONRequest(router, http.MethodGet, "/api/admin/settings", "", "Bearer "+loginBody.Data.Token)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d with body %s", res.Code, res.Body.String())
	}
}

func TestAdminRoutesRejectStaffToken(t *testing.T) {
	repo := fakeRepo{
		adminUser: handler.AuthUser{
			ID:           uuid.New(),
			Name:         "QUMRA Staff",
			Email:        "staff@qumra.local",
			Role:         "staff",
			IsActive:     true,
			PasswordHash: "$2a$10$9NDJDrv1IAYksSXkEpnGeOuuDos1jOHlUa9sqiUaYy2cwnOzI.uw2",
		},
		sessions: make(map[string]handler.AuthUser),
		revoked:  make(map[string]bool),
	}
	router := testRouter(t, repo)
	login := performJSONRequest(router, http.MethodPost, "/api/auth/login", `{"email":"staff@qumra.local","password":"admin12345"}`, "")
	var loginBody struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &loginBody); err != nil {
		t.Fatalf("decode login response: %v", err)
	}

	res := performJSONRequest(router, http.MethodGet, "/api/admin/settings", "", "Bearer "+loginBody.Data.Token)

	if res.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d with body %s", res.Code, res.Body.String())
	}
}

func TestLogoutRevokesBearerToken(t *testing.T) {
	repo := fakeRepo{
		adminUser: handler.AuthUser{
			ID:           uuid.New(),
			Name:         "QUMRA Admin",
			Email:        "admin@qumra.local",
			Role:         "admin",
			IsActive:     true,
			PasswordHash: "$2a$10$9NDJDrv1IAYksSXkEpnGeOuuDos1jOHlUa9sqiUaYy2cwnOzI.uw2",
		},
		sessions: make(map[string]handler.AuthUser),
		revoked:  make(map[string]bool),
	}
	router := testRouter(t, repo)
	login := performJSONRequest(router, http.MethodPost, "/api/auth/login", `{"email":"admin@qumra.local","password":"admin12345"}`, "")
	var loginBody struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &loginBody); err != nil {
		t.Fatalf("decode login response: %v", err)
	}

	logout := performJSONRequest(router, http.MethodPost, "/api/auth/logout", "", "Bearer "+loginBody.Data.Token)
	if logout.Code != http.StatusOK {
		t.Fatalf("expected logout status 200, got %d with body %s", logout.Code, logout.Body.String())
	}
	me := performJSONRequest(router, http.MethodGet, "/api/auth/me", "", "Bearer "+loginBody.Data.Token)
	if me.Code != http.StatusUnauthorized {
		t.Fatalf("expected revoked token to be unauthorized, got %d with body %s", me.Code, me.Body.String())
	}
}

func TestLoginRateLimitThrottlesRepeatedFailures(t *testing.T) {
	router := testRouter(t, fakeRepo{})

	var res *httptest.ResponseRecorder
	for i := 0; i < 6; i++ {
		res = performJSONRequest(router, http.MethodPost, "/api/auth/login", `{"email":"admin@qumra.local","password":"wrong"}`, "")
	}

	if res.Code != http.StatusTooManyRequests {
		t.Fatalf("expected status 429, got %d with body %s", res.Code, res.Body.String())
	}
}

func TestCreateOrderUsesBackendCalculatedTotalAndReturnsPaymentData(t *testing.T) {
	repo := fakeRepo{createdOrder: handler.CheckoutResult{
		OrderCode:       "QMR-20260527-ABC123",
		TotalAmount:     170000,
		PaymentStatus:   "waiting_payment",
		QRISPayload:     "00020154061700006304ABCD",
		WhatsAppURL:     "https://wa.me/6281234567890?text=Konfirmasi",
		WhatsAppMessage: "Konfirmasi order QMR-20260527-ABC123",
	}}
	router := testRouter(t, repo)

	res := performJSONRequest(router, http.MethodPost, "/api/public/orders", `{
		"customerName":"Barka",
		"customerWhatsapp":"6281234567890",
		"address":"Jakarta",
		"items":[{"productId":"550e8400-e29b-41d4-a716-446655440000","quantity":2}],
		"totalAmount":1
	}`, "")

	if res.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d with body %s", res.Code, res.Body.String())
	}
	body := res.Body.String()
	if !strings.Contains(body, `"totalAmount":170000`) || !strings.Contains(body, "wa.me") {
		t.Fatalf("checkout response did not include backend total and WhatsApp URL: %s", body)
	}
	if strings.Contains(body, `"totalAmount":1,`) {
		t.Fatalf("checkout trusted frontend total: %s", body)
	}
}

func TestAdminOrderManagementReturnsDetailAndUpdatesStatuses(t *testing.T) {
	adminID := uuid.New()
	orderID := uuid.New()
	paymentID := uuid.New()
	repo := fakeRepo{
		adminUser: handler.AuthUser{
			ID:           adminID,
			Name:         "QUMRA Admin",
			Email:        "admin@qumra.local",
			Role:         "admin",
			IsActive:     true,
			PasswordHash: "$2a$10$9NDJDrv1IAYksSXkEpnGeOuuDos1jOHlUa9sqiUaYy2cwnOzI.uw2",
		},
		orderID:   orderID,
		paymentID: paymentID,
	}
	router := testRouter(t, repo)
	login := performJSONRequest(router, http.MethodPost, "/api/auth/login", `{"email":"admin@qumra.local","password":"admin12345"}`, "")
	var loginBody struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &loginBody); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	token := "Bearer " + loginBody.Data.Token

	detail := performJSONRequest(router, http.MethodGet, "/api/admin/orders/"+orderID.String(), "", token)
	if detail.Code != http.StatusOK {
		t.Fatalf("expected detail status 200, got %d with body %s", detail.Code, detail.Body.String())
	}
	if body := detail.Body.String(); !strings.Contains(body, `"payment"`) || !strings.Contains(body, `"items"`) {
		t.Fatalf("expected order detail to include payment and items, got %s", body)
	}

	updatedOrder := performJSONRequest(router, http.MethodPatch, "/api/admin/orders/"+orderID.String()+"/status", `{"status":"processing"}`, token)
	if updatedOrder.Code != http.StatusOK {
		t.Fatalf("expected order status update 200, got %d with body %s", updatedOrder.Code, updatedOrder.Body.String())
	}
	if !strings.Contains(updatedOrder.Body.String(), `"status":"processing"`) {
		t.Fatalf("expected updated order status in response, got %s", updatedOrder.Body.String())
	}

	updatedPayment := performJSONRequest(router, http.MethodPatch, "/api/admin/payments/"+paymentID.String()+"/status", `{"status":"paid"}`, token)
	if updatedPayment.Code != http.StatusOK {
		t.Fatalf("expected payment status update 200, got %d with body %s", updatedPayment.Code, updatedPayment.Body.String())
	}
	if !strings.Contains(updatedPayment.Body.String(), `"status":"paid"`) {
		t.Fatalf("expected updated payment status in response, got %s", updatedPayment.Body.String())
	}
}

func TestAdminPaymentStatusRejectsCancelledAndAcceptsExpired(t *testing.T) {
	repo := fakeRepo{
		adminUser: handler.AuthUser{
			ID:           uuid.New(),
			Name:         "QUMRA Admin",
			Email:        "admin@qumra.local",
			Role:         "admin",
			IsActive:     true,
			PasswordHash: "$2a$10$9NDJDrv1IAYksSXkEpnGeOuuDos1jOHlUa9sqiUaYy2cwnOzI.uw2",
		},
		paymentID: uuid.New(),
	}
	router := testRouter(t, repo)
	login := performJSONRequest(router, http.MethodPost, "/api/auth/login", `{"email":"admin@qumra.local","password":"admin12345"}`, "")
	var loginBody struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &loginBody); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	token := "Bearer " + loginBody.Data.Token

	cancelled := performJSONRequest(router, http.MethodPatch, "/api/admin/payments/"+repo.paymentID.String()+"/status", `{"status":"cancelled"}`, token)
	if cancelled.Code != http.StatusBadRequest {
		t.Fatalf("expected cancelled to be rejected with 400, got %d with body %s", cancelled.Code, cancelled.Body.String())
	}

	expired := performJSONRequest(router, http.MethodPatch, "/api/admin/payments/"+repo.paymentID.String()+"/status", `{"status":"expired"}`, token)
	if expired.Code != http.StatusOK {
		t.Fatalf("expected expired to be accepted with 200, got %d with body %s", expired.Code, expired.Body.String())
	}
	if !strings.Contains(expired.Body.String(), `"status":"expired"`) {
		t.Fatalf("expected expired payment status in response, got %s", expired.Body.String())
	}
}

func TestAdminDashboardSummaryReturnsBasicBusinessMetrics(t *testing.T) {
	repo := fakeRepo{
		adminUser: handler.AuthUser{
			ID:           uuid.New(),
			Name:         "QUMRA Admin",
			Email:        "admin@qumra.local",
			Role:         "admin",
			IsActive:     true,
			PasswordHash: "$2a$10$9NDJDrv1IAYksSXkEpnGeOuuDos1jOHlUa9sqiUaYy2cwnOzI.uw2",
		},
	}
	router := testRouter(t, repo)
	login := performJSONRequest(router, http.MethodPost, "/api/auth/login", `{"email":"admin@qumra.local","password":"admin12345"}`, "")
	var loginBody struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &loginBody); err != nil {
		t.Fatalf("decode login response: %v", err)
	}

	res := performJSONRequest(router, http.MethodGet, "/api/admin/dashboard/summary", "", "Bearer "+loginBody.Data.Token)

	if res.Code != http.StatusOK {
		t.Fatalf("expected dashboard summary 200, got %d with body %s", res.Code, res.Body.String())
	}
	body := res.Body.String()
	for _, expected := range []string{"todayRevenue", "waitingPaymentOrders", "paidOrders", "totalOrders"} {
		if !strings.Contains(body, expected) {
			t.Fatalf("expected dashboard summary to include %q, got %s", expected, body)
		}
	}
}

func TestAdminProductCRUDAndSettingsBatch9(t *testing.T) {
	productID := uuid.New()
	categoryID := uuid.New()
	repo := fakeRepo{
		adminUser: handler.AuthUser{
			ID:           uuid.New(),
			Name:         "QUMRA Admin",
			Email:        "admin@qumra.local",
			Role:         "admin",
			IsActive:     true,
			PasswordHash: "$2a$10$9NDJDrv1IAYksSXkEpnGeOuuDos1jOHlUa9sqiUaYy2cwnOzI.uw2",
		},
	}
	router := testRouter(t, repo)
	login := performJSONRequest(router, http.MethodPost, "/api/auth/login", `{"email":"admin@qumra.local","password":"admin12345"}`, "")
	var loginBody struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &loginBody); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	token := "Bearer " + loginBody.Data.Token

	createdCategory := performJSONRequest(router, http.MethodPost, "/api/admin/categories", `{"name":"Manual Brew","slug":"manual-brew","description":"Slow coffee","isActive":true}`, token)
	if createdCategory.Code != http.StatusCreated {
		t.Fatalf("expected category create 201, got %d with body %s", createdCategory.Code, createdCategory.Body.String())
	}
	if !strings.Contains(createdCategory.Body.String(), `"slug":"manual-brew"`) {
		t.Fatalf("expected created category slug, got %s", createdCategory.Body.String())
	}

	createdProduct := performJSONRequest(router, http.MethodPost, "/api/admin/products", `{"categoryId":"`+categoryID.String()+`","name":"QUMRA Test Roast","slug":"qumra-test-roast","description":"Bold test roast","tastingNotes":"cocoa","sizeLabel":"250g","price":99000,"stock":12,"isActive":false,"imageUrl":"https://cdn.example/test.jpg","imageAlt":"Test roast pack"}`, token)
	if createdProduct.Code != http.StatusCreated {
		t.Fatalf("expected product create 201, got %d with body %s", createdProduct.Code, createdProduct.Body.String())
	}
	if body := createdProduct.Body.String(); !strings.Contains(body, `"isActive":false`) || !strings.Contains(body, `"imageUrl":"https://cdn.example/test.jpg"`) {
		t.Fatalf("expected inactive product with image in response, got %s", body)
	}

	updatedProduct := performJSONRequest(router, http.MethodPut, "/api/admin/products/"+productID.String(), `{"categoryId":"`+categoryID.String()+`","name":"QUMRA Test Roast","slug":"qumra-test-roast","description":"Bold test roast","tastingNotes":"cocoa","sizeLabel":"250g","price":99000,"stock":6,"isActive":true,"imageUrl":"https://cdn.example/test.jpg","imageAlt":"Test roast pack"}`, token)
	if updatedProduct.Code != http.StatusOK {
		t.Fatalf("expected product update 200, got %d with body %s", updatedProduct.Code, updatedProduct.Body.String())
	}
	if !strings.Contains(updatedProduct.Body.String(), `"stock":6`) {
		t.Fatalf("expected updated stock in response, got %s", updatedProduct.Body.String())
	}

	updatedSettings := performJSONRequest(router, http.MethodPut, "/api/admin/settings/store", `{"storeName":"QUMRA Lab","tagline":"Bold test coffee","address":"Bandung","logoUrl":"/logo.svg","faviconUrl":"/favicon.svg"}`, token)
	if updatedSettings.Code != http.StatusOK {
		t.Fatalf("expected store settings update 200, got %d with body %s", updatedSettings.Code, updatedSettings.Body.String())
	}
	qris := performJSONRequest(router, http.MethodPut, "/api/admin/settings/qris", `{"staticQrisPayload":"00020101021126570011ID.QRIS.WWW"}`, token)
	if qris.Code != http.StatusOK {
		t.Fatalf("expected qris settings update 200, got %d with body %s", qris.Code, qris.Body.String())
	}
	whatsapp := performJSONRequest(router, http.MethodPut, "/api/admin/settings/whatsapp", `{"sellerWhatsApp":"0812 3456 7890"}`, token)
	if whatsapp.Code != http.StatusOK {
		t.Fatalf("expected whatsapp settings update 200, got %d with body %s", whatsapp.Code, whatsapp.Body.String())
	}
	pages := performJSONRequest(router, http.MethodPut, "/api/admin/pages", `{"sections":[{"sectionKey":"hero","title":"QUMRA Coffee","body":"Bold page","sortOrder":1,"isActive":true}]}`, token)
	if pages.Code != http.StatusOK {
		t.Fatalf("expected page section update 200, got %d with body %s", pages.Code, pages.Body.String())
	}
}

func TestAdminProductRejectsUnsafeSlugAndImageURL(t *testing.T) {
	repo := fakeRepo{
		adminUser: handler.AuthUser{
			ID:           uuid.New(),
			Name:         "QUMRA Admin",
			Email:        "admin@qumra.local",
			Role:         "admin",
			IsActive:     true,
			PasswordHash: "$2a$10$9NDJDrv1IAYksSXkEpnGeOuuDos1jOHlUa9sqiUaYy2cwnOzI.uw2",
		},
	}
	router := testRouter(t, repo)
	login := performJSONRequest(router, http.MethodPost, "/api/auth/login", `{"email":"admin@qumra.local","password":"admin12345"}`, "")
	var loginBody struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &loginBody); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	token := "Bearer " + loginBody.Data.Token

	res := performJSONRequest(router, http.MethodPost, "/api/admin/products", `{"name":"Unsafe Roast","slug":"../unsafe","description":"x","price":85000,"stock":1,"isActive":true,"imageUrl":"javascript:alert(1)"}`, token)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected invalid product payload to be rejected with 400, got %d with body %s", res.Code, res.Body.String())
	}
}

func TestAdminPagesAndProductDetailPreserveEditableContent(t *testing.T) {
	productID := uuid.New()
	repo := fakeRepo{
		adminUser: handler.AuthUser{
			ID:           uuid.New(),
			Name:         "QUMRA Admin",
			Email:        "admin@qumra.local",
			Role:         "admin",
			IsActive:     true,
			PasswordHash: "$2a$10$9NDJDrv1IAYksSXkEpnGeOuuDos1jOHlUa9sqiUaYy2cwnOzI.uw2",
		},
		adminProducts: []handler.Product{{
			ID:        productID,
			Name:      "QUMRA House Blend",
			Slug:      "qumra-house-blend",
			Price:     85000,
			Stock:     8,
			IsActive:  true,
			ImageURL:  "https://cdn.example/house.jpg",
			ImageAlt:  "House blend pack",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}},
		pageSections: []handler.PageSection{{
			SectionKey: "hero",
			Title:      "Existing Hero",
			Body:       "Do not overwrite this copy.",
			SortOrder:  1,
		}},
	}
	router := testRouter(t, repo)
	login := performJSONRequest(router, http.MethodPost, "/api/auth/login", `{"email":"admin@qumra.local","password":"admin12345"}`, "")
	var loginBody struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &loginBody); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	token := "Bearer " + loginBody.Data.Token

	pages := performJSONRequest(router, http.MethodGet, "/api/admin/pages", "", token)
	if pages.Code != http.StatusOK {
		t.Fatalf("expected admin pages 200, got %d with body %s", pages.Code, pages.Body.String())
	}
	if !strings.Contains(pages.Body.String(), "Existing Hero") {
		t.Fatalf("expected existing page section copy, got %s", pages.Body.String())
	}

	product := performJSONRequest(router, http.MethodGet, "/api/admin/products/"+productID.String(), "", token)
	if product.Code != http.StatusOK {
		t.Fatalf("expected admin product detail 200, got %d with body %s", product.Code, product.Body.String())
	}
	if body := product.Body.String(); !strings.Contains(body, `"imageUrl":"https://cdn.example/house.jpg"`) {
		t.Fatalf("expected product detail to include image URL, got %s", body)
	}
}

func TestAdminReportsExpensesAndCSVBatch10(t *testing.T) {
	var capturedFilter handler.ReportFilter
	repo := fakeRepo{
		adminUser: handler.AuthUser{
			ID:           uuid.New(),
			Name:         "QUMRA Admin",
			Email:        "admin@qumra.local",
			Role:         "admin",
			IsActive:     true,
			PasswordHash: "$2a$10$9NDJDrv1IAYksSXkEpnGeOuuDos1jOHlUa9sqiUaYy2cwnOzI.uw2",
		},
		reportFilter: &capturedFilter,
	}
	router := testRouter(t, repo)
	login := performJSONRequest(router, http.MethodPost, "/api/auth/login", `{"email":"admin@qumra.local","password":"admin12345"}`, "")
	var loginBody struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &loginBody); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	token := "Bearer " + loginBody.Data.Token

	revenue := performJSONRequest(router, http.MethodGet, "/api/admin/reports/revenue?from=2026-05-01&to=2026-05-31", "", token)
	if revenue.Code != http.StatusOK {
		t.Fatalf("expected revenue report 200, got %d with body %s", revenue.Code, revenue.Body.String())
	}
	if capturedFilter.To.Format(time.RFC3339) != "2026-06-01T00:00:00Z" {
		t.Fatalf("expected half-open report end boundary at next day midnight, got %s", capturedFilter.To.Format(time.RFC3339))
	}
	for _, expected := range []string{"totalRevenue", "orderCount", "averageOrderValue", "paymentStatusSummary"} {
		if !strings.Contains(revenue.Body.String(), expected) {
			t.Fatalf("expected revenue report to include %q, got %s", expected, revenue.Body.String())
		}
	}

	products := performJSONRequest(router, http.MethodGet, "/api/admin/reports/products?from=2026-05-01&to=2026-05-31", "", token)
	if products.Code != http.StatusOK {
		t.Fatalf("expected product report 200, got %d with body %s", products.Code, products.Body.String())
	}
	if !strings.Contains(products.Body.String(), "QUMRA House Blend") {
		t.Fatalf("expected best selling product data, got %s", products.Body.String())
	}

	expense := performJSONRequest(router, http.MethodPost, "/api/admin/expenses", `{"title":"Beans restock","amount":250000,"expenseDate":"2026-05-20","notes":"Arabica green beans"}`, token)
	if expense.Code != http.StatusCreated {
		t.Fatalf("expected expense create 201, got %d with body %s", expense.Code, expense.Body.String())
	}
	expenses := performJSONRequest(router, http.MethodGet, "/api/admin/expenses", "", token)
	if expenses.Code != http.StatusOK {
		t.Fatalf("expected expense list 200, got %d with body %s", expenses.Code, expenses.Body.String())
	}
	expenseID := uuid.New()
	updateExpense := performJSONRequest(router, http.MethodPut, "/api/admin/expenses/"+expenseID.String(), `{"title":"Beans restock updated","amount":275000,"expenseDate":"2026-05-21","notes":"Robusta"}`, token)
	if updateExpense.Code != http.StatusOK {
		t.Fatalf("expected expense update 200, got %d with body %s", updateExpense.Code, updateExpense.Body.String())
	}
	deleteExpense := performJSONRequest(router, http.MethodDelete, "/api/admin/expenses/"+expenseID.String(), "", token)
	if deleteExpense.Code != http.StatusOK {
		t.Fatalf("expected expense delete 200, got %d with body %s", deleteExpense.Code, deleteExpense.Body.String())
	}

	export := performJSONRequest(router, http.MethodGet, "/api/admin/reports/export?from=2026-05-01&to=2026-05-31", "", token)
	if export.Code != http.StatusOK {
		t.Fatalf("expected CSV export 200, got %d with body %s", export.Code, export.Body.String())
	}
	if contentType := export.Header().Get("Content-Type"); !strings.Contains(contentType, "text/csv") {
		t.Fatalf("expected CSV content type, got %q", contentType)
	}
	if body := export.Body.String(); !strings.Contains(body, "order_code,total_amount,payment_status") {
		t.Fatalf("expected CSV header, got %s", body)
	}
}

func TestAdminReportExportRequiresBearerToken(t *testing.T) {
	router := testRouter(t, fakeRepo{})

	res := performJSONRequest(router, http.MethodGet, "/api/admin/reports/export?from=2026-05-01&to=2026-05-31", "", "")

	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected CSV export without token to be 401, got %d with body %s", res.Code, res.Body.String())
	}
}

func TestCreateOrderRejectsTooManyItems(t *testing.T) {
	router := testRouter(t, fakeRepo{})
	items := make([]string, 0, 51)
	for i := 0; i < 51; i++ {
		items = append(items, `{"productId":"550e8400-e29b-41d4-a716-446655440000","quantity":1}`)
	}
	body := `{"customerName":"Barka","customerWhatsapp":"6281234567890","items":[` + strings.Join(items, ",") + `]}`

	res := performJSONRequest(router, http.MethodPost, "/api/public/orders", body, "")

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d with body %s", res.Code, res.Body.String())
	}
}

func TestCreateOrderRejectsQuantityAboveLimit(t *testing.T) {
	router := testRouter(t, fakeRepo{})

	res := performJSONRequest(router, http.MethodPost, "/api/public/orders", `{
		"customerName":"Barka",
		"customerWhatsapp":"6281234567890",
		"items":[{"productId":"550e8400-e29b-41d4-a716-446655440000","quantity":100}]
	}`, "")

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d with body %s", res.Code, res.Body.String())
	}
}

func TestPublicOrderStatusHidesCustomerPII(t *testing.T) {
	router := testRouter(t, fakeRepo{})
	res := performRequest(router, http.MethodGet, "/api/public/orders/QMR-20260527-ABCDEF1234567890")

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.Code)
	}
	body := res.Body.String()
	for _, forbidden := range []string{"customerName", "customerWhatsapp", "address", "notes", "Customer", "6281", "Jalan Rahasia"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("public order response leaked %q in body %s", forbidden, body)
		}
	}
	for _, expected := range []string{"orderCode", "totalAmount", "status", "paymentStatus"} {
		if !strings.Contains(body, expected) {
			t.Fatalf("public order response missing %q in body %s", expected, body)
		}
	}
}

func TestPublicOrderStatusRejectsInvalidOrderCodeFormat(t *testing.T) {
	router := testRouter(t, fakeRepo{})
	res := performRequest(router, http.MethodGet, "/api/public/orders/QMR-TEST")

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d with body %s", res.Code, res.Body.String())
	}
	if body := res.Body.String(); !strings.Contains(body, "Format kode order tidak valid") {
		t.Fatalf("expected invalid format message, got %s", body)
	}
}

func TestPublicOrderPaymentRejectsInvalidOrderCodeFormat(t *testing.T) {
	router := testRouter(t, fakeRepo{})
	res := performRequest(router, http.MethodGet, "/api/public/orders/QMR-TEST/payment")

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d with body %s", res.Code, res.Body.String())
	}
}

func TestPublicOrderPaymentHidesQRISPayload(t *testing.T) {
	router := testRouter(t, fakeRepo{})
	res := performRequest(router, http.MethodGet, "/api/public/orders/QMR-20260527-ABCDEF1234567890/payment")

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d with body %s", res.Code, res.Body.String())
	}
	body := res.Body.String()
	if strings.Contains(body, "qrisPayload") || strings.Contains(body, "000201010212") {
		t.Fatalf("public payment response leaked QRIS payload: %s", body)
	}
}

func TestReadyEndpointReportsDatabaseReadiness(t *testing.T) {
	router := testRouter(t, fakeRepo{})
	res := performRequest(router, http.MethodGet, "/api/ready")

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d with body %s", res.Code, res.Body.String())
	}
	if body := res.Body.String(); !strings.Contains(body, `"status":"ready"`) {
		t.Fatalf("expected ready response, got %s", body)
	}
}

func TestReadyEndpointReturnsUnavailableWhenDatabaseFails(t *testing.T) {
	router := testRouter(t, fakeRepo{pingErr: assertErr("database offline")})
	res := performRequest(router, http.MethodGet, "/api/ready")

	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status 503, got %d with body %s", res.Code, res.Body.String())
	}
	if body := res.Body.String(); strings.Contains(body, "database offline") {
		t.Fatalf("ready response leaked internal error: %s", body)
	}
}

func testRouter(t *testing.T, repo handler.Repository) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	return NewRouter(config.Config{
		AppEnv:          "test",
		FrontendOrigin:  "http://localhost:5173",
		AuthTokenSecret: "test-auth-secret",
	}, handler.New(repo, "test-auth-secret"))
}

func performRequest(router *gin.Engine, method string, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

func performJSONRequest(router *gin.Engine, method string, path string, body string, authorization string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

func assertHeader(t *testing.T, res *httptest.ResponseRecorder, key string, expected string) {
	t.Helper()
	if got := res.Header().Get(key); got != expected {
		t.Fatalf("expected %s header %q, got %q", key, expected, got)
	}
}

func contains(value string, needle string) bool {
	return len(needle) == 0 || len(value) >= len(needle) && (value == needle || contains(value[1:], needle) || value[:len(needle)] == needle)
}

type fakeRepo struct {
	store         handler.PublicStore
	productErr    error
	pingErr       error
	adminUser     handler.AuthUser
	createdOrder  handler.CheckoutResult
	orderID       uuid.UUID
	paymentID     uuid.UUID
	sessions      map[string]handler.AuthUser
	revoked       map[string]bool
	adminProducts []handler.Product
	pageSections  []handler.PageSection
	reportFilter  *handler.ReportFilter
}

type assertErr string

func (e assertErr) Error() string {
	return string(e)
}

func (f fakeRepo) Ping(context.Context) error {
	return f.pingErr
}

func (f fakeRepo) GetStore(context.Context) (handler.PublicStore, error) {
	if f.store.StoreName == "" {
		return handler.PublicStore{StoreName: "QUMRA"}, nil
	}
	return f.store, nil
}

func (f fakeRepo) ListProducts(context.Context, handler.ProductFilter) ([]handler.Product, error) {
	return []handler.Product{{ID: uuid.New(), Name: "QUMRA House Blend", Slug: "qumra-house-blend", Price: 85000, IsActive: true, CreatedAt: time.Now(), UpdatedAt: time.Now()}}, nil
}

func (f fakeRepo) GetProductBySlug(context.Context, string) (handler.Product, error) {
	if f.productErr != nil {
		return handler.Product{}, f.productErr
	}
	return handler.Product{ID: uuid.New(), Name: "QUMRA House Blend", Slug: "qumra-house-blend", Price: 85000, IsActive: true, CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
}

func (f fakeRepo) GetOrderByCode(context.Context, string) (handler.Order, error) {
	return handler.Order{ID: uuid.New(), OrderCode: "QMR-TEST", CustomerName: "Customer", CustomerWhatsApp: "6281", Address: "Jalan Rahasia", Notes: "Catatan pribadi", TotalAmount: 85000, Status: "pending", CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
}

func (f fakeRepo) GetPublicOrderStatusByCode(context.Context, string) (handler.PublicOrderStatus, error) {
	return handler.PublicOrderStatus{OrderCode: "QMR-TEST", TotalAmount: 85000, Status: "pending", PaymentStatus: "waiting_payment", CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
}

func (f fakeRepo) GetPaymentByOrderID(context.Context, uuid.UUID) (handler.Payment, error) {
	return handler.Payment{ID: uuid.New(), OrderID: uuid.New(), Method: "qris", Amount: 85000, Status: "waiting_payment", QRISPayload: "000201010212", CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
}

func (f fakeRepo) ListPageSections(context.Context) ([]handler.PageSection, error) {
	if f.pageSections != nil {
		return f.pageSections, nil
	}
	return []handler.PageSection{{SectionKey: "hero", Title: "QUMRA Coffee", Body: "Bold coffee", SortOrder: 1}}, nil
}

func (f fakeRepo) ListCategories(context.Context) ([]handler.Category, error) {
	return []handler.Category{{ID: uuid.New(), Name: "Coffee Beans", Slug: "coffee-beans", IsActive: true, CreatedAt: time.Now(), UpdatedAt: time.Now()}}, nil
}

func (f fakeRepo) CreateCategory(_ context.Context, input handler.CategoryInput, _ uuid.UUID) (handler.Category, error) {
	return handler.Category{ID: uuid.New(), Name: input.Name, Slug: input.Slug, Description: input.Description, IsActive: input.IsActive, CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
}

func (f fakeRepo) UpdateCategory(_ context.Context, id uuid.UUID, input handler.CategoryInput, _ uuid.UUID) (handler.Category, error) {
	return handler.Category{ID: id, Name: input.Name, Slug: input.Slug, Description: input.Description, IsActive: input.IsActive, CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
}

func (f fakeRepo) DeleteCategory(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

func (f fakeRepo) ListAdminProducts(context.Context) ([]handler.Product, error) {
	if f.adminProducts != nil {
		return f.adminProducts, nil
	}
	return f.ListProducts(context.Background(), handler.ProductFilter{})
}

func (f fakeRepo) GetAdminProductByID(_ context.Context, id uuid.UUID) (handler.Product, error) {
	for _, product := range f.adminProducts {
		if product.ID == id {
			return product, nil
		}
	}
	return handler.Product{ID: id, Name: "QUMRA House Blend", Slug: "qumra-house-blend", Price: 85000, IsActive: true, ImageURL: "https://cdn.example/house.jpg", CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
}

func (f fakeRepo) CreateProduct(_ context.Context, input handler.ProductInput, _ uuid.UUID) (handler.Product, error) {
	return handler.Product{ID: uuid.New(), CategoryID: input.CategoryID, Name: input.Name, Slug: input.Slug, Description: input.Description, TastingNotes: input.TastingNotes, SizeLabel: input.SizeLabel, Price: input.Price, Stock: input.Stock, IsActive: input.IsActive, ImageURL: input.ImageURL, ImageAlt: input.ImageAlt, CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
}

func (f fakeRepo) UpdateProduct(_ context.Context, id uuid.UUID, input handler.ProductInput, _ uuid.UUID) (handler.Product, error) {
	return handler.Product{ID: id, CategoryID: input.CategoryID, Name: input.Name, Slug: input.Slug, Description: input.Description, TastingNotes: input.TastingNotes, SizeLabel: input.SizeLabel, Price: input.Price, Stock: input.Stock, IsActive: input.IsActive, ImageURL: input.ImageURL, ImageAlt: input.ImageAlt, CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
}

func (f fakeRepo) DeleteProduct(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

func (f fakeRepo) ListAdminOrders(context.Context) ([]handler.Order, error) {
	order, _ := f.GetOrderByCode(context.Background(), "QMR-TEST")
	return []handler.Order{order}, nil
}

func (f fakeRepo) GetAdminOrderDetail(context.Context, uuid.UUID) (handler.AdminOrderDetail, error) {
	orderID := f.orderID
	if orderID == uuid.Nil {
		orderID = uuid.New()
	}
	paymentID := f.paymentID
	if paymentID == uuid.Nil {
		paymentID = uuid.New()
	}
	order := handler.Order{ID: orderID, OrderCode: "QMR-20260527-ABCDEF1234567890", CustomerName: "Customer", CustomerWhatsApp: "6281", TotalAmount: 85000, Status: "waiting_payment", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	return handler.AdminOrderDetail{
		Order: order,
		Items: []handler.OrderItem{{
			ID:          uuid.New(),
			OrderID:     orderID,
			ProductID:   uuid.New(),
			ProductName: "QUMRA House Blend",
			UnitPrice:   85000,
			Quantity:    1,
			Subtotal:    85000,
			CreatedAt:   time.Now(),
		}},
		Payment: handler.Payment{ID: paymentID, OrderID: orderID, Method: "qris", Amount: 85000, Status: "waiting_payment", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}, nil
}

func (f fakeRepo) UpdateOrderStatus(_ context.Context, orderID uuid.UUID, status string, _ uuid.UUID) (handler.Order, error) {
	return handler.Order{ID: orderID, OrderCode: "QMR-20260527-ABCDEF1234567890", TotalAmount: 85000, Status: status, CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
}

func (f fakeRepo) UpdatePaymentStatus(_ context.Context, paymentID uuid.UUID, status string, _ uuid.UUID) (handler.Payment, error) {
	orderID := f.orderID
	if orderID == uuid.Nil {
		orderID = uuid.New()
	}
	return handler.Payment{ID: paymentID, OrderID: orderID, Method: "qris", Amount: 85000, Status: status, CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
}

func (f fakeRepo) GetDashboardSummary(context.Context) (handler.DashboardSummary, error) {
	return handler.DashboardSummary{
		TodayRevenue:         85000,
		WeekRevenue:          170000,
		MonthRevenue:         255000,
		TotalOrders:          4,
		WaitingPaymentOrders: 1,
		PaidOrders:           2,
		ProcessingOrders:     1,
		CompletedOrders:      1,
	}, nil
}

func (f fakeRepo) GetAdminSettings(context.Context) (handler.AdminStoreSettings, error) {
	return handler.AdminStoreSettings{ID: uuid.New(), StoreName: "QUMRA", StaticQRISPayload: "STATIC-QRIS", CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
}

func (f fakeRepo) UpdateStoreSettings(_ context.Context, input handler.StoreSettingsInput, _ uuid.UUID) (handler.AdminStoreSettings, error) {
	return handler.AdminStoreSettings{ID: uuid.New(), StoreName: input.StoreName, Tagline: input.Tagline, LogoURL: input.LogoURL, FaviconURL: input.FaviconURL, Address: input.Address, SellerWhatsApp: "6281234567890", StaticQRISPayload: "STATIC-QRIS", CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
}

func (f fakeRepo) UpdateStoreQRIS(_ context.Context, payload string, _ uuid.UUID) (handler.AdminStoreSettings, error) {
	return handler.AdminStoreSettings{ID: uuid.New(), StoreName: "QUMRA", StaticQRISPayload: payload, SellerWhatsApp: "6281234567890", CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
}

func (f fakeRepo) UpdateStoreWhatsApp(_ context.Context, whatsapp string, _ uuid.UUID) (handler.AdminStoreSettings, error) {
	return handler.AdminStoreSettings{ID: uuid.New(), StoreName: "QUMRA", StaticQRISPayload: "STATIC-QRIS", SellerWhatsApp: whatsapp, CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
}

func (f fakeRepo) UpdatePageSections(_ context.Context, sections []handler.PageSectionInput, _ uuid.UUID) ([]handler.PageSection, error) {
	result := make([]handler.PageSection, 0, len(sections))
	for _, section := range sections {
		result = append(result, handler.PageSection{SectionKey: section.SectionKey, Title: section.Title, Body: section.Body, SortOrder: section.SortOrder})
	}
	return result, nil
}

func (f fakeRepo) ListAdminPageSections(context.Context) ([]handler.PageSection, error) {
	return f.ListPageSections(context.Background())
}

func (f fakeRepo) GetRevenueReport(_ context.Context, filter handler.ReportFilter) (handler.RevenueReport, error) {
	if f.reportFilter != nil {
		*f.reportFilter = filter
	}
	return handler.RevenueReport{TotalRevenue: 255000, OrderCount: 3, AverageOrderValue: 85000, PaymentStatusSummary: map[string]int64{"paid": 2, "waiting_payment": 1}}, nil
}

func (f fakeRepo) GetProductReport(context.Context, handler.ReportFilter) ([]handler.ProductReportItem, error) {
	return []handler.ProductReportItem{{ProductID: uuid.New(), ProductName: "QUMRA House Blend", QuantitySold: 3, Revenue: 255000}}, nil
}

func (f fakeRepo) CreateExpense(_ context.Context, input handler.ExpenseInput, _ uuid.UUID) (handler.Expense, error) {
	now := time.Now()
	return handler.Expense{ID: uuid.New(), Title: input.Title, Amount: input.Amount, ExpenseDate: input.ExpenseDate, Notes: input.Notes, CreatedAt: now, UpdatedAt: now}, nil
}

func (f fakeRepo) ListExpenses(context.Context) ([]handler.Expense, error) {
	now := time.Now()
	return []handler.Expense{{ID: uuid.New(), Title: "Beans restock", Amount: 250000, ExpenseDate: now, Notes: "Arabica green beans", CreatedAt: now, UpdatedAt: now}}, nil
}

func (f fakeRepo) UpdateExpense(_ context.Context, id uuid.UUID, input handler.ExpenseInput, _ uuid.UUID) (handler.Expense, error) {
	now := time.Now()
	return handler.Expense{ID: id, Title: input.Title, Amount: input.Amount, ExpenseDate: input.ExpenseDate, Notes: input.Notes, CreatedAt: now, UpdatedAt: now}, nil
}

func (f fakeRepo) DeleteExpense(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

func (f fakeRepo) ListReportExportRows(context.Context, handler.ReportFilter) ([]handler.ReportExportRow, error) {
	return []handler.ReportExportRow{{OrderCode: "QMR-20260527-ABCDEF1234567890", CreatedAt: time.Now(), TotalAmount: 85000, OrderStatus: "completed", PaymentStatus: "paid"}}, nil
}

func (f fakeRepo) GetAuthUserByEmail(context.Context, string) (handler.AuthUser, error) {
	if f.adminUser.ID == uuid.Nil {
		return handler.AuthUser{}, response.ErrNotFound
	}
	return f.adminUser, nil
}

func (f fakeRepo) CreateAuthSession(_ context.Context, input handler.AuthSessionInput) error {
	if f.sessions != nil {
		f.sessions[input.ID.String()] = f.adminUser
	}
	return nil
}

func (f fakeRepo) RevokeAuthSession(_ context.Context, tokenID string) error {
	if f.revoked != nil {
		f.revoked[tokenID] = true
	}
	return nil
}

func (f fakeRepo) GetAuthSession(_ context.Context, tokenID string) (handler.AuthUser, error) {
	if f.revoked != nil && f.revoked[tokenID] {
		return handler.AuthUser{}, response.ErrNotFound
	}
	if f.sessions != nil {
		user, ok := f.sessions[tokenID]
		if !ok {
			return handler.AuthUser{}, response.ErrNotFound
		}
		return user, nil
	}
	if f.adminUser.ID == uuid.Nil {
		return handler.AuthUser{}, response.ErrNotFound
	}
	return f.adminUser, nil
}

func (f fakeRepo) CreateAuditLog(context.Context, handler.AuditLogInput) error {
	return nil
}

func (f fakeRepo) CreateCheckoutOrder(context.Context, handler.CreateOrderInput) (handler.CheckoutResult, error) {
	return f.createdOrder, nil
}
