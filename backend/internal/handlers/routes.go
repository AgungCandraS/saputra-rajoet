package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/saputra-rajut/backend/internal/store"
)

// SetupRoutes registers all public storefront, admin management, and webhook endpoints.
func SetupRoutes(router fiber.Router, s store.Store) {
	api := NewAPI(s)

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
	router.Post("/orders", api.CreateOrder)
	router.Post("/contact", api.SubmitContact)
	router.Get("/settings", api.GetSettings)

	// ─── 2. Admin Authentication Routes ─────────────────────────────────────────
	router.Post("/admin/auth/login", api.AdminLogin)
	router.Get("/admin/auth/me", api.AdminMe)

	// ─── 3. Admin Analytics & Reporting ────────────────────────────────────────
	router.Get("/admin/stats", api.GetAdminStats)
	router.Get("/admin/analytics/overview", api.GetAdminAnalyticsOverview)
	router.Get("/admin/analytics/sales-timeseries", api.GetAdminAnalyticsSalesTimeSeries)
	router.Get("/admin/analytics/top-products", api.GetAdminAnalyticsTopProducts)
	router.Get("/admin/reports/export-csv", api.ExportOrdersCSV)
	router.Get("/admin/orders/export-csv", api.ExportOrdersCSV)

	// ─── 4. Admin Orders Management ───────────────────────────────────────────
	router.Get("/admin/orders", api.ListAdminOrders)
	router.Get("/admin/orders/:id", api.GetAdminOrder)
	router.Get("/admin/orders/:id/biteship", api.GetBiteshipOrderLive)
	router.Post("/admin/orders/:id/biteship/cancel", api.CancelBiteshipShipment)
	router.Put("/admin/orders/:id/status", api.UpdateOrderStatus)
	router.Post("/admin/orders/:id/mark-paid", api.MarkOrderPaid)
	router.Post("/admin/orders/:id/retry-shipment", api.RetryOrderShipment)
	router.Post("/admin/orders/:id/attach-resi", api.AttachOrderResi)

	// ─── 5. Admin Products Management ─────────────────────────────────────────
	router.Get("/admin/products", api.ListAdminProducts)
	router.Post("/admin/products", api.SaveProduct)
	router.Put("/admin/products/:id", api.UpdateProduct)
	router.Delete("/admin/products/:id", api.DeleteProduct)
	router.Post("/admin/products/bulk-stock", api.BulkStockProduct)
	router.Post("/admin/products/bulk-status", api.BulkStatusProduct)
	router.Post("/admin/products/bulk-delete", api.BulkDeleteProduct)

	// ─── 6. Admin Customers & Resellers ───────────────────────────────────────
	router.Get("/admin/customers", api.ListCustomers)
	router.Get("/admin/customers/:id", api.GetCustomer)
	router.Post("/admin/customers", api.SaveCustomer)
	router.Put("/admin/customers/:id", api.UpdateCustomer)
	router.Get("/admin/resellers", api.ListResellers)
	router.Put("/admin/resellers/:id/status", api.UpdateResellerStatus)

	// ─── 7. Admin Discounts & Promotions ──────────────────────────────────────
	router.Get("/admin/discounts", api.ListDiscounts)
	router.Post("/admin/discounts", api.SaveDiscount)
	router.Put("/admin/discounts/:id", api.UpdateDiscount)
	router.Delete("/admin/discounts/:id", api.DeleteDiscount)

	// ─── 8. Admin Wholesale Packages & Wholesale Orders ────────────────────────
	router.Put("/admin/wholesale/tiers/:id", api.UpdateWholesaleTier)
	router.Get("/admin/wholesale/eligible-products", api.GetWholesaleEligibleProducts)
	router.Put("/admin/wholesale/eligible-products", api.UpdateWholesaleEligibleProducts)
	router.Get("/admin/wholesale/orders", api.ListAdminWholesaleOrders)
	router.Get("/admin/wholesale/orders/:id", api.GetAdminWholesaleOrder)
	router.Put("/admin/wholesale/orders/:id/status", api.UpdateWholesaleOrderStatus)
	router.Get("/admin/resellers/orders", api.ListAdminWholesaleOrders)
	router.Get("/admin/resellers/orders/:id", api.GetAdminWholesaleOrder)
	router.Put("/admin/resellers/orders/:id/status", api.UpdateWholesaleOrderStatus)

	// ─── 9. Admin Settings & Integrations Gateway Status ───────────────────────
	router.Get("/admin/gateway-status", api.GetGatewayStatus)
	router.Put("/admin/settings", api.UpdateSettings)

	// ─── 10. External Webhooks ────────────────────────────────────────────────
	router.Get("/webhooks/midtrans", api.MidtransWebhookHealth)
	router.Post("/webhooks/midtrans", api.MidtransWebhook)
	router.Get("/webhooks/biteship", api.BiteshipWebhookHealth)
	router.Post("/webhooks/biteship", api.BiteshipWebhook)
}
