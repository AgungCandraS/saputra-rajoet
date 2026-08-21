package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/saputra-rajut/backend/internal/config"
	"github.com/saputra-rajut/backend/internal/middleware"
	"github.com/saputra-rajut/backend/internal/store"
)

// SetupRoutes registers all public storefront, admin management, and webhook endpoints.
func SetupRoutes(router fiber.Router, s store.Store) {
	api := NewAPI(s)
	cfg := config.Load()

	// Rate limiter for authentication and spam-prone endpoints
	authLimiter := limiter.New(limiter.Config{
		Max:        15,
		Expiration: 1 * time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Terlalu banyak percobaan masuk. Silakan tunggu 1 menit lagi.",
			})
		},
	})

	orderLimiter := limiter.New(limiter.Config{
		Max:        30,
		Expiration: 1 * time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Terlalu banyak permintaan pembuatan pesanan. Silakan tunggu sejenak.",
			})
		},
	})

	// Health Check
	router.Get("/health", api.Health)

	// ─── 1. Public Storefront Routes ───────────────────────────────────────────
	router.Get("/products", api.ListProducts)
	router.Get("/products/featured", api.FeaturedProducts)
	router.Get("/products/:slug", api.GetProductBySlug)
	router.Get("/categories", api.ListCategories)
	router.Get("/wholesale", api.ListWholesale)
	router.Get("/wholesale/tiers", api.ListWholesale)
	router.Post("/wholesale/calculate-price", api.CalculateWholesalePrice)
	router.Post("/discounts/validate", api.ValidateDiscount)
	router.Get("/shipping/rates", api.GetShippingRates)
	router.Get("/shipping/track/:waybill", api.PublicTrackShipment)
	router.Get("/orders/track", api.TrackOrder)
	router.Post("/orders/track", api.TrackOrder)
	router.Post("/orders", orderLimiter, api.CreateOrder)
	router.Post("/contact", orderLimiter, api.SubmitContact)
	router.Get("/settings", api.GetSettings)

	// ─── 2. Public Admin Authentication (Login Only) ───────────────────────────
	router.Post("/admin/auth/login", authLimiter, api.AdminLogin)

	// ─── 3. Protected Admin Routes (Requires Valid JWT Bearer Token) ───────────
	admin := router.Group("/admin", middleware.AdminAuthFiber(cfg.JWTSecret))

	// Auth Identity Verification
	admin.Get("/auth/me", api.AdminMe)

	// File Upload (Products, Logos, Banners)
	admin.Post("/upload", api.UploadFile)

	// Analytics & Reporting
	admin.Get("/stats", api.GetAdminStats)
	admin.Get("/analytics/overview", api.GetAdminAnalyticsOverview)
	admin.Get("/analytics/sales-timeseries", api.GetAdminAnalyticsSalesTimeSeries)
	admin.Get("/analytics/top-products", api.GetAdminAnalyticsTopProducts)
	admin.Get("/reports/export-csv", api.ExportOrdersCSV)
	admin.Get("/orders/export-csv", api.ExportOrdersCSV)

	// Orders Management
	admin.Get("/orders", api.ListAdminOrders)
	admin.Get("/orders/:id", api.GetAdminOrder)
	admin.Get("/orders/:id/biteship", api.GetBiteshipOrderLive)
	admin.Post("/orders/:id/biteship/cancel", api.CancelBiteshipShipment)
	admin.Put("/orders/:id/status", api.UpdateOrderStatus)
	admin.Post("/orders/:id/mark-paid", api.MarkOrderPaid)
	admin.Post("/orders/:id/retry-shipment", api.RetryOrderShipment)
	admin.Post("/orders/:id/attach-resi", api.AttachOrderResi)

	// Products Management
	admin.Get("/products", api.ListAdminProducts)
	admin.Post("/products", api.SaveProduct)
	admin.Put("/products/:id", api.UpdateProduct)
	admin.Delete("/products/:id", api.DeleteProduct)
	admin.Post("/products/bulk-stock", api.BulkStockProduct)
	admin.Post("/products/bulk-status", api.BulkStatusProduct)
	admin.Post("/products/bulk-delete", api.BulkDeleteProduct)

	// Categories Management
	admin.Get("/categories", api.ListCategories)
	admin.Post("/categories", api.CreateCategory)
	admin.Put("/categories/:id", api.UpdateCategory)
	admin.Delete("/categories/:id", api.DeleteCategory)

	// Customers & Resellers
	admin.Get("/customers", api.ListCustomers)
	admin.Get("/customers/:id", api.GetCustomer)
	admin.Post("/customers", api.SaveCustomer)
	admin.Put("/customers/:id", api.UpdateCustomer)
	admin.Get("/resellers", api.ListResellers)
	admin.Put("/resellers/:id/status", api.UpdateResellerStatus)

	// Discounts & Promotions
	admin.Get("/discounts", api.ListDiscounts)
	admin.Post("/discounts", api.SaveDiscount)
	admin.Put("/discounts/:id", api.UpdateDiscount)
	admin.Delete("/discounts/:id", api.DeleteDiscount)

	// Wholesale Packages & Wholesale Orders
	admin.Put("/wholesale/tiers/:id", api.UpdateWholesaleTier)
	admin.Get("/wholesale/eligible-products", api.GetWholesaleEligibleProducts)
	admin.Put("/wholesale/eligible-products", api.UpdateWholesaleEligibleProducts)
	admin.Get("/wholesale/orders", api.ListAdminWholesaleOrders)
	admin.Get("/wholesale/orders/:id", api.GetAdminWholesaleOrder)
	admin.Put("/wholesale/orders/:id/status", api.UpdateWholesaleOrderStatus)
	admin.Get("/resellers/orders", api.ListAdminWholesaleOrders)
	admin.Get("/resellers/orders/:id", api.GetAdminWholesaleOrder)
	admin.Put("/resellers/orders/:id/status", api.UpdateWholesaleOrderStatus)

	// Settings & Gateway Status
	admin.Get("/gateway-status", api.GetGatewayStatus)
	admin.Put("/settings", api.UpdateSettings)

	// ─── 4. External Webhooks ──────────────────────────────────────────────────
	router.Get("/webhooks/midtrans", api.MidtransWebhookHealth)
	router.Post("/webhooks/midtrans", api.MidtransWebhook)
	router.Get("/webhooks/biteship", api.BiteshipWebhookHealth)
	router.Post("/webhooks/biteship", api.BiteshipWebhook)
}
