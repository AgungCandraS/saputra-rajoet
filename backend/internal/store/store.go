package store

import "github.com/saputra-rajut/backend/internal/domain"

// Store is the data-access interface used by HTTP handlers.
type Store interface {
	// Products
	GetProducts(filters domain.ProductFilters) (*domain.PaginatedResponse[domain.Product], error)
	GetProductBySlugOrID(slugOrID string) (*domain.Product, error)
	GetProductBySlug(slug string) (*domain.Product, error)
	GetFeaturedProducts() ([]domain.Product, error)
	GetCategories() ([]domain.Category, error)
	SaveCategory(category *domain.Category) error
	UpdateCategory(id string, category *domain.Category) error
	DeleteCategory(id string) error
	GetAdminProducts(search string, category string, page, limit int) ([]domain.Product, int, error)
	SaveProduct(product *domain.Product) error
	UpdateProduct(id string, product *domain.Product) error
	DeleteProduct(id string) error
	BulkUpdateStock(ids []string, delta int) error
	BulkUpdateStatus(ids []string, status string) error
	BulkDeleteProducts(ids []string) error

	// Wholesale
	GetWholesaleTiers() ([]domain.WholesaleTier, error)
	UpdateWholesaleTier(id string, tier *domain.WholesaleTier) error
	GetWholesaleEligibleProducts() ([]domain.WholesaleEligibleProduct, error)
	UpdateWholesaleEligibleProducts(productIDs []string, tierID string) error
	CalculateWholesalePrice(productID string, qty int) (*domain.WholesalePriceCalculationResponse, error)

	// Discounts / Vouchers
	GetDiscounts(page, limit int) ([]domain.Discount, int, error)
	GetDiscountByID(id string) (*domain.Discount, error)
	GetDiscountByCode(code string) (*domain.Discount, error)
	CreateDiscount(discount *domain.Discount) error
	UpdateDiscount(id string, discount *domain.Discount) error
	DeleteDiscount(id string) error
	ValidateVoucher(code string, subtotal int) (*domain.ValidateVoucherResponse, error)

	// Orders & Tracking
	CreateOrder(order *domain.Order) (*domain.Order, error)
	GetAdminOrders(status string, search string, page, limit int) ([]domain.Order, int, error)
	GetAdminOrder(id string) (*domain.Order, error)
	GetOrderByNumber(orderNumber string) (*domain.Order, error)
	UpdateOrder(id string, order *domain.Order) error
	UpdateOrderStatus(id string, status string) error
	MarkOrderAsPaid(id string, biteshipAPIKey string) (*domain.Order, error)
	RetryShipmentBooking(id string, biteshipAPIKey string) (*domain.Order, error)
	UpdateShipmentTrackingStatus(orderNumber, biteshipStatus, waybillID, note string) (*domain.Order, error)
	AttachCourierResi(id string, courier string, resiNumber string) (*domain.Order, error)
	TrackOrder(orderNumber, emailOrWa string) (*domain.Order, error)

	// Shipping
	GetShippingRates(origin, destination string, weight int) ([]domain.ShippingRate, error)
	CacheShippingRates(rates []domain.ShippingRate) error

	// Customers
	GetCustomers(search string, customerType string, page, limit int) ([]domain.Customer, int, error)
	GetCustomerByID(id string) (*domain.Customer, error)
	CreateCustomer(customer *domain.Customer) error
	UpdateCustomer(id string, customer *domain.Customer) error

	// Settings
	GetStoreSettings() (*domain.StoreSettings, error)
	UpdateStoreSettings(settings *domain.StoreSettings) error

	// Admin Users & Auth
	GetAdminByEmail(email string) (*domain.AdminUser, error)
	CreateAdminUser(admin *domain.AdminUser) error

	// Analytics & Reports
	GetAdminStats() (*domain.AdminStats, error)
	GetAnalyticsOverview() (*domain.AnalyticsOverview, error)
	GetSalesTimeSeries() ([]domain.SalesTimeSeriesPoint, error)
	GetTopProductsRanked() ([]domain.TopProductRanked, error)
	GenerateOrdersCSV() ([]byte, error)

	// Seed / Utility
	SeedIfEmpty() error
	ResetAndSeed() error

	// Legacy compatibility methods
	CreateWholesaleOrder(order *domain.WholesaleOrder) (*domain.WholesaleOrder, error)
	GetWholesaleOrders(status string, page, limit int) ([]domain.WholesaleOrder, int, error)
	GetWholesaleOrder(id string) (*domain.WholesaleOrder, error)
	UpdateWholesaleOrderStatus(id string, status string) error
	CreateContactMessage(message *domain.ContactMessage) (*domain.ContactMessage, error)
	GetResellers(search string, page, limit int) ([]domain.Reseller, int, error)
	GetPendingResellers() ([]domain.Reseller, error)
	UpdateResellerStatus(id string, status string) error
	GetPromotions() ([]domain.DiscountEvent, error)
	CreatePromotion(event *domain.DiscountEvent) error
	UpdatePromotion(id string, event *domain.DiscountEvent) error
	DeletePromotion(id string) error
	GetActivePromotions() ([]domain.DiscountEvent, error)
}
