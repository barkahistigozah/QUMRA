package httpserver

import (
	"github.com/barkah/qumra/backend/internal/config"
	"github.com/barkah/qumra/backend/internal/handler"
	"github.com/barkah/qumra/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func NewRouter(cfg config.Config, h *handler.Handler) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), middleware.CORS(cfg.FrontendOrigin), middleware.SecurityHeaders())

	api := router.Group("/api")
	api.GET("/health", h.Health)
	api.GET("/ready", h.Ready)

	public := api.Group("/public")
	public.GET("/store", h.GetPublicStore)
	public.GET("/products", h.ListPublicProducts)
	public.GET("/products/:slug", h.GetPublicProductBySlug)
	public.GET("/orders/:orderCode", h.GetPublicOrder)
	public.GET("/orders/:orderCode/payment", h.GetPublicOrderPayment)
	public.GET("/pages", h.ListPublicPageSections)
	public.POST("/orders", h.CreatePublicOrder)

	admin := api.Group("/admin")
	if !cfg.EnableUnauthAdmin {
		admin.Use(h.RequireAdminAuth())
	}
	admin.GET("/categories", h.ListCategories)
	admin.POST("/categories", h.CreateAdminCategory)
	admin.PUT("/categories/:id", h.UpdateAdminCategory)
	admin.DELETE("/categories/:id", h.DeleteAdminCategory)
	admin.GET("/products", h.ListAdminProducts)
	admin.POST("/products", h.CreateAdminProduct)
	admin.GET("/products/:id", h.GetAdminProduct)
	admin.PUT("/products/:id", h.UpdateAdminProduct)
	admin.DELETE("/products/:id", h.DeleteAdminProduct)
	admin.GET("/orders", h.ListAdminOrders)
	admin.GET("/orders/:id", h.GetAdminOrderDetail)
	admin.PATCH("/orders/:id/status", h.UpdateAdminOrderStatus)
	admin.PATCH("/payments/:id/status", h.UpdateAdminPaymentStatus)
	admin.GET("/settings", h.GetAdminSettings)
	admin.PUT("/settings/store", h.UpdateAdminStoreSettings)
	admin.PUT("/settings/qris", h.UpdateAdminStoreQRIS)
	admin.PUT("/settings/whatsapp", h.UpdateAdminStoreWhatsApp)
	admin.GET("/pages", h.ListAdminPageSections)
	admin.PUT("/pages", h.UpdateAdminPageSections)
	admin.GET("/dashboard/summary", h.GetAdminDashboardSummary)
	admin.GET("/reports/revenue", h.GetAdminRevenueReport)
	admin.GET("/reports/products", h.GetAdminProductReport)
	admin.GET("/reports/export", h.ExportAdminReportCSV)
	admin.GET("/expenses", h.ListAdminExpenses)
	admin.POST("/expenses", h.CreateAdminExpense)
	admin.PUT("/expenses/:id", h.UpdateAdminExpense)
	admin.DELETE("/expenses/:id", h.DeleteAdminExpense)

	auth := api.Group("/auth")
	auth.POST("/login", h.Login)
	auth.POST("/logout", h.Logout)
	auth.GET("/me", h.Me)

	return router
}
