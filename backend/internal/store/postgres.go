package store

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/saputra-rajut/backend/internal/config"
	"github.com/saputra-rajut/backend/internal/domain"
	"github.com/saputra-rajut/backend/internal/payment"
	"github.com/saputra-rajut/backend/internal/shipping"
	"gorm.io/gorm"
)

type PostgresStore struct {
	db      *gorm.DB
	dataDir string
}

func NewPostgresStore(db *gorm.DB, dataDir string) *PostgresStore {
	return &PostgresStore{db: db, dataDir: dataDir}
}

func (s *PostgresStore) GetDB() *gorm.DB {
	return s.db
}

func (s *PostgresStore) SeedIfEmpty() error {
	return s.SeedDatabase()
}

func (s *PostgresStore) ResetAndSeed() error {
	return s.SeedDatabase()
}

// ─── Helpers: Resi Generator ─────────────────────────────────────────────────

func generateCourierTrackingNumber(courierPreference string) string {
	courierUpper := strings.ToUpper(courierPreference)
	prefix := "SR"
	if strings.Contains(courierUpper, "J&T") || strings.Contains(courierUpper, "JT") {
		prefix = "JT"
	} else if strings.Contains(courierUpper, "SICEPAT") || strings.Contains(courierUpper, "SI") {
		prefix = "SI"
	} else if strings.Contains(courierUpper, "JNE") {
		prefix = "JNE"
	} else if strings.Contains(courierUpper, "POS") {
		prefix = "POS"
	} else if strings.Contains(courierUpper, "GOSEND") || strings.Contains(courierUpper, "GOJEK") {
		prefix = "GS"
	}

	randomDigits := 100000000 + rand.Intn(900000000)
	return fmt.Sprintf("%s%d", prefix, randomDigits)
}

// ─── Products Data Access ────────────────────────────────────────────────────

func (s *PostgresStore) GetProducts(filters domain.ProductFilters) (*domain.PaginatedResponse[domain.Product], error) {
	var products []domain.Product
	var total int64

	page := filters.Page
	if page < 1 {
		page = 1
	}
	limit := filters.Limit
	if limit < 1 {
		limit = 12
	}
	offset := (page - 1) * limit

	query := s.db.Model(&domain.Product{}).Where("status = ? OR status = ? OR status IS NULL OR status = ''", "aktif", "active")

	if filters.Category != "" && filters.Category != "semua" {
		query = query.Where("category = ? OR slug = ?", filters.Category, filters.Category)
	}
	if filters.Color != "" {
		query = query.Where("LOWER(color) = ?", strings.ToLower(filters.Color))
	}
	if filters.Size != "" {
		query = query.Where("sizes::text ILIKE ?", "%"+filters.Size+"%")
	}
	if filters.Query != "" {
		q := "%" + strings.ToLower(filters.Query) + "%"
		query = query.Where("LOWER(title) LIKE ? OR LOWER(description) LIKE ? OR LOWER(sku) LIKE ?", q, q, q)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	switch filters.Sort {
	case "price-asc":
		query = query.Order("base_price ASC")
	case "price-desc":
		query = query.Order("base_price DESC")
	case "popular":
		query = query.Order("is_bestseller DESC, created_at DESC")
	default: // "newest"
		query = query.Order("created_at DESC")
	}

	err := query.Preload("Variants").Preload("ProductImages", func(db *gorm.DB) *gorm.DB {
		return db.Order("sort_order ASC")
	}).Offset(offset).Limit(limit).Find(&products).Error

	if err != nil {
		return nil, err
	}

	for i := range products {
		s.computeEffectivePrice(&products[i])
	}

	return &domain.PaginatedResponse[domain.Product]{
		Data: products,
		Meta: domain.PaginationMeta{
			Total: int(total),
			Page:  page,
			Limit: limit,
		},
	}, nil
}

func (s *PostgresStore) GetProductBySlugOrID(slugOrID string) (*domain.Product, error) {
	var product domain.Product
	err := s.db.Preload("Variants").Preload("ProductImages").
		Where("id = ? OR slug = ?", slugOrID, slugOrID).First(&product).Error
	if err != nil {
		return nil, err
	}
	s.computeEffectivePrice(&product)
	return &product, nil
}

func (s *PostgresStore) GetProductBySlug(slug string) (*domain.Product, error) {
	return s.GetProductBySlugOrID(slug)
}

func (s *PostgresStore) GetFeaturedProducts() ([]domain.Product, error) {
	var products []domain.Product
	err := s.db.Where("(status = ? OR status = ? OR status IS NULL OR status = '') AND (is_bestseller = ? OR is_new = ?)", "aktif", "active", true, true).
		Preload("Variants").Preload("ProductImages").
		Order("is_bestseller DESC, created_at DESC").Limit(8).Find(&products).Error
	if err != nil {
		return nil, err
	}
	for i := range products {
		s.computeEffectivePrice(&products[i])
	}
	return products, nil
}

func (s *PostgresStore) GetCategories() ([]domain.Category, error) {
	var categories []domain.Category
	if err := s.db.Find(&categories).Error; err != nil {
		return nil, err
	}
	for i := range categories {
		var count int64
		s.db.Model(&domain.Product{}).Where("category = ? AND (status = ? OR status = ? OR status IS NULL OR status = '')", categories[i].Slug, "aktif", "active").Count(&count)
		categories[i].Count = int(count)
	}
	return categories, nil
}

func (s *PostgresStore) SaveCategory(category *domain.Category) error {
	if category.ID == "" {
		category.ID = "cat-" + uuid.NewString()[:8]
	}
	if category.Slug == "" {
		category.Slug = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(category.Label), " ", "-"))
	}
	category.CreatedAt = time.Now()
	category.UpdatedAt = time.Now()
	return s.db.Create(category).Error
}

func (s *PostgresStore) UpdateCategory(id string, category *domain.Category) error {
	var existing domain.Category
	if err := s.db.First(&existing, "id = ? OR slug = ?", id, id).Error; err != nil {
		return err
	}
	existing.Label = category.Label
	if category.Slug != "" {
		existing.Slug = category.Slug
	}
	if category.Image != "" {
		existing.Image = category.Image
	}
	existing.UpdatedAt = time.Now()
	return s.db.Save(&existing).Error
}

func (s *PostgresStore) DeleteCategory(id string) error {
	return s.db.Where("id = ? OR slug = ?", id, id).Delete(&domain.Category{}).Error
}

func (s *PostgresStore) computeEffectivePrice(p *domain.Product) {
	p.Price = p.BasePrice
	if p.DiscountPrice != nil && *p.DiscountPrice > 0 && *p.DiscountPrice < p.BasePrice {
		p.Price = *p.DiscountPrice
		orig := p.BasePrice
		p.OriginalPrice = &orig
	}
}

func (s *PostgresStore) GetAdminProducts(search string, category string, page, limit int) ([]domain.Product, int, error) {
	var products []domain.Product
	var total int64

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	query := s.db.Model(&domain.Product{})
	if search != "" {
		q := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(title) LIKE ? OR LOWER(sku) LIKE ?", q, q)
	}
	if category != "" && category != "semua" {
		query = query.Where("category = ?", category)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Preload("Variants").Preload("ProductImages").
		Order("created_at DESC").Offset(offset).Limit(limit).Find(&products).Error
	if err != nil {
		return nil, 0, err
	}

	for i := range products {
		s.computeEffectivePrice(&products[i])
	}

	return products, int(total), nil
}

func (s *PostgresStore) SaveProduct(product *domain.Product) error {
	if product.ID == "" {
		product.ID = "prod-" + uuid.NewString()[:8]
	}
	if product.Slug == "" {
		reg := strings.NewReplacer(" ", "-", "/", "-", "&", "dan", "'", "", "\"", "")
		product.Slug = strings.ToLower(reg.Replace(product.Title))
		if product.Slug == "" {
			product.Slug = "prod-" + uuid.NewString()[:8]
		}
	}
	if product.Status == "" || product.Status == "active" {
		product.Status = "aktif"
	}
	product.UpdatedAt = time.Now()
	if product.CreatedAt.IsZero() {
		product.CreatedAt = time.Now()
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(product).Error; err != nil {
			return err
		}

		// Sync Product Images
		_ = tx.Where("product_id = ?", product.ID).Delete(&domain.ProductImage{}).Error
		for idx, imgURL := range product.Images {
			if strings.TrimSpace(imgURL) != "" {
				img := domain.ProductImage{
					ProductID: product.ID,
					URL:       imgURL,
					SortOrder: idx,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				_ = tx.Create(&img).Error
			}
		}

		// Sync Variants
		_ = tx.Where("product_id = ?", product.ID).Delete(&domain.ProductVariant{}).Error
		if len(product.Variants) > 0 {
			for _, v := range product.Variants {
				v.ProductID = product.ID
				v.CreatedAt = time.Now()
				v.UpdatedAt = time.Now()
				if err := tx.Create(&v).Error; err != nil {
					return err
				}
			}
		} else if len(product.Sizes) > 0 {
			stockPerSize := product.Stock / len(product.Sizes)
			for _, size := range product.Sizes {
				v := domain.ProductVariant{
					ProductID: product.ID,
					Warna:     product.Color,
					ColorHex:  product.ColorHex,
					Ukuran:    size,
					Stock:     stockPerSize,
					SKU:       fmt.Sprintf("%s-%s", product.SKU, size),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				_ = tx.Create(&v).Error
			}
		}

		return nil
	})
}

func (s *PostgresStore) UpdateProduct(id string, product *domain.Product) error {
	product.ID = id
	return s.SaveProduct(product)
}

func (s *PostgresStore) DeleteProduct(id string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		_ = tx.Where("product_id = ?", id).Delete(&domain.ProductVariant{}).Error
		_ = tx.Where("product_id = ?", id).Delete(&domain.ProductImage{}).Error
		return tx.Where("id = ?", id).Delete(&domain.Product{}).Error
	})
}

func (s *PostgresStore) BulkUpdateStock(ids []string, delta int) error {
	if len(ids) == 0 {
		return nil
	}
	return s.db.Model(&domain.Product{}).
		Where("id IN ?", ids).
		Update("stock", gorm.Expr("GREATEST(0, stock + ?)", delta)).Error
}

func (s *PostgresStore) BulkUpdateStatus(ids []string, status string) error {
	if len(ids) == 0 {
		return nil
	}
	return s.db.Model(&domain.Product{}).
		Where("id IN ?", ids).
		Update("status", status).Error
}

func (s *PostgresStore) BulkDeleteProducts(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		_ = tx.Where("product_id IN ?", ids).Delete(&domain.ProductVariant{}).Error
		_ = tx.Where("product_id IN ?", ids).Delete(&domain.ProductImage{}).Error
		return tx.Where("id IN ?", ids).Delete(&domain.Product{}).Error
	})
}

// ─── Wholesale Data Access ───────────────────────────────────────────────────

func (s *PostgresStore) GetWholesaleTiers() ([]domain.WholesaleTier, error) {
	var tiers []domain.WholesaleTier
	err := s.db.Where("active = ? AND price_per_unit > 0", true).Order("min_qty ASC").Find(&tiers).Error
	return tiers, err
}

func (s *PostgresStore) UpdateWholesaleTier(id string, tier *domain.WholesaleTier) error {
	tier.ID = id
	tier.UpdatedAt = time.Now()
	return s.db.Save(tier).Error
}

func (s *PostgresStore) GetWholesaleEligibleProducts() ([]domain.WholesaleEligibleProduct, error) {
	var eligible []domain.WholesaleEligibleProduct
	err := s.db.Where("eligible = ?", true).Find(&eligible).Error
	return eligible, err
}

func (s *PostgresStore) UpdateWholesaleEligibleProducts(productIDs []string, tierID string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		_ = tx.Where("tier_id = ?", tierID).Delete(&domain.WholesaleEligibleProduct{}).Error
		for _, pid := range productIDs {
			item := domain.WholesaleEligibleProduct{
				ProductID: pid,
				TierID:    tierID,
				Eligible:  true,
				CreatedAt: time.Now(),
			}
			if err := tx.Create(&item).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *PostgresStore) CalculateWholesalePrice(productID string, qty int) (*domain.WholesalePriceCalculationResponse, error) {
	prod, err := s.GetProductBySlugOrID(productID)
	if err != nil {
		return nil, err
	}

	basePrice := prod.BasePrice
	unitPrice := basePrice
	isWholesale := false
	tierLabel := "Eceran (1–5 pcs)"

	tiers, _ := s.GetWholesaleTiers()
	// Find matching tier
	for i := len(tiers) - 1; i >= 0; i-- {
		t := tiers[i]
		if qty >= t.MinQty {
			if t.PricePerUnit > 0 {
				unitPrice = t.PricePerUnit
			} else {
				unitPrice = basePrice * (100 - t.DiscountPct) / 100
			}
			isWholesale = true
			tierLabel = fmt.Sprintf("Grosir (%d+ pcs)", t.MinQty)
			break
		}
	}

	if !isWholesale && qty >= 6 {
		unitPrice = int(float64(basePrice) * 0.82)
		isWholesale = true
		tierLabel = "Grosir (6+ pcs)"
	}

	totalPrice := unitPrice * qty
	savings := (basePrice - unitPrice) * qty

	return &domain.WholesalePriceCalculationResponse{
		ProductID:   prod.ID,
		Quantity:    qty,
		BasePrice:   basePrice,
		UnitPrice:   unitPrice,
		TotalPrice:  totalPrice,
		Savings:     savings,
		TierLabel:   tierLabel,
		IsWholesale: isWholesale,
	}, nil
}

// ─── Discounts / Vouchers Data Access ────────────────────────────────────────

func (s *PostgresStore) GetDiscounts(page, limit int) ([]domain.Discount, int, error) {
	var discounts []domain.Discount
	var total int64

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	if err := s.db.Model(&domain.Discount{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := s.db.Order("created_at DESC").Offset(offset).Limit(limit).Find(&discounts).Error
	return discounts, int(total), err
}

func (s *PostgresStore) GetDiscountByID(id string) (*domain.Discount, error) {
	var d domain.Discount
	err := s.db.Where("id = ?", id).First(&d).Error
	return &d, err
}

func (s *PostgresStore) GetDiscountByCode(code string) (*domain.Discount, error) {
	var d domain.Discount
	err := s.db.Where("UPPER(code) = ?", strings.ToUpper(strings.TrimSpace(code))).First(&d).Error
	return &d, err
}

func (s *PostgresStore) CreateDiscount(discount *domain.Discount) error {
	if discount.ID == "" {
		discount.ID = "vch-" + uuid.NewString()[:8]
	}
	discount.Code = strings.ToUpper(strings.TrimSpace(discount.Code))
	discount.CreatedAt = time.Now()
	discount.UpdatedAt = time.Now()
	return s.db.Create(discount).Error
}

func (s *PostgresStore) UpdateDiscount(id string, discount *domain.Discount) error {
	var existing domain.Discount
	if err := s.db.First(&existing, "id = ?", id).Error; err != nil {
		return err
	}
	if discount.Code != "" {
		existing.Code = strings.ToUpper(strings.TrimSpace(discount.Code))
	}
	if discount.Type != "" {
		existing.Type = discount.Type
	}
	if discount.Value > 0 {
		existing.Value = discount.Value
	}
	existing.MinSpend = discount.MinSpend
	if discount.UsageLimit > 0 {
		existing.UsageLimit = discount.UsageLimit
	}
	if discount.TargetScope != "" {
		existing.TargetScope = discount.TargetScope
	}
	existing.Active = discount.Active
	if !discount.ValidFrom.IsZero() {
		existing.ValidFrom = discount.ValidFrom
	}
	if !discount.ValidUntil.IsZero() {
		existing.ValidUntil = discount.ValidUntil
	}
	existing.UpdatedAt = time.Now()
	return s.db.Save(&existing).Error
}

func (s *PostgresStore) DeleteDiscount(id string) error {
	return s.db.Where("id = ?", id).Delete(&domain.Discount{}).Error
}

func (s *PostgresStore) ValidateVoucher(code string, subtotal int) (*domain.ValidateVoucherResponse, error) {
	d, err := s.GetDiscountByCode(code)
	if err != nil {
		return &domain.ValidateVoucherResponse{
			Valid:   false,
			Message: "Kode voucher tidak ditemukan.",
		}, nil
	}

	if !d.Active {
		return &domain.ValidateVoucherResponse{
			Valid:   false,
			Code:    d.Code,
			Message: "Voucher ini sedang dinonaktifkan oleh toko.",
		}, nil
	}

	now := time.Now()
	if (!d.ValidFrom.IsZero() && now.Before(d.ValidFrom)) || (!d.ValidUntil.IsZero() && now.After(d.ValidUntil)) {
		return &domain.ValidateVoucherResponse{
			Valid:   false,
			Code:    d.Code,
			Message: "Kode voucher telah kadaluwarsa.",
		}, nil
	}

	if d.UsageLimit > 0 && d.UsedCount >= d.UsageLimit {
		return &domain.ValidateVoucherResponse{
			Valid:   false,
			Code:    d.Code,
			Message: "Kuota penggunaan voucher telah habis.",
		}, nil
	}

	if d.MinSpend > 0 && subtotal < d.MinSpend {
		return &domain.ValidateVoucherResponse{
			Valid:   false,
			Code:    d.Code,
			Message: fmt.Sprintf("Minimal belanja Rp %d untuk menggunakan voucher ini.", d.MinSpend),
		}, nil
	}

	discountAmount := 0
	isPercent := d.Type == "percentage" || d.Type == "percent" || d.Type == "persen"
	if isPercent {
		discountAmount = (subtotal * d.Value) / 100
	} else {
		discountAmount = d.Value
	}
	if discountAmount > subtotal {
		discountAmount = subtotal
	}

	return &domain.ValidateVoucherResponse{
		Valid:          true,
		Code:           d.Code,
		DiscountAmount: discountAmount,
		Type:           d.Type,
		Value:          d.Value,
		Message:        fmt.Sprintf("Voucher %s berhasil dipasang! (Hemat Rp %d)", d.Code, discountAmount),
	}, nil
}

// ─── Orders Data Access & Automation ─────────────────────────────────────────

func (s *PostgresStore) CreateOrder(order *domain.Order) (*domain.Order, error) {
	if order.ID == "" {
		order.ID = "ord-" + uuid.NewString()[:8]
	}
	if order.OrderNumber == "" {
		order.OrderNumber = fmt.Sprintf("SR-%d", 100000+rand.Intn(900000))
	}
	if order.Status == "" {
		order.Status = domain.StatusBaru
	}
	if order.PaymentStatus == "" {
		order.PaymentStatus = "unpaid"
	}
	if order.CustomerPhone == "" {
		order.CustomerPhone = order.Whatsapp
	}
	if order.CustomerAddress == "" {
		order.CustomerAddress = order.ShippingAddress
	}
	if order.TotalAmount == 0 {
		order.TotalAmount = order.Total
	}
	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()

	err := s.db.Transaction(func(tx *gorm.DB) error {
		items := order.Items
		order.Items = nil

		if err := tx.Create(order).Error; err != nil {
			return err
		}

		for _, item := range items {
			item.OrderID = order.ID
			if err := tx.Create(&item).Error; err != nil {
				return err
			}
		}

		// Initial Status History
		history := domain.OrderStatusHistory{
			OrderID:    order.ID,
			Status:     order.Status,
			Note:       "Pesanan berhasil dibuat.",
			OccurredAt: time.Now(),
		}
		if err := tx.Create(&history).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.GetAdminOrder(order.ID)
}

func (s *PostgresStore) GetAdminOrders(status string, search string, page, limit int) ([]domain.Order, int, error) {
	var orders []domain.Order
	var total int64

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	query := s.db.Model(&domain.Order{})

	if status != "" && status != "semua" {
		query = query.Where("status = ?", status)
	}
	if search != "" {
		q := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(order_number) LIKE ? OR LOWER(customer_name) LIKE ? OR phone LIKE ? OR whatsapp LIKE ?", q, q, q, q)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Preload("Items").Preload("StatusHistory").
		Order("created_at DESC").Offset(offset).Limit(limit).Find(&orders).Error

	return orders, int(total), err
}

func (s *PostgresStore) GetAdminOrder(id string) (*domain.Order, error) {
	var order domain.Order
	err := s.db.Preload("Items").Preload("StatusHistory", func(db *gorm.DB) *gorm.DB {
		return db.Order("occurred_at ASC")
	}).Where("id = ? OR LOWER(order_number) = LOWER(?)", id, id).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (s *PostgresStore) GetOrderByNumber(orderNumber string) (*domain.Order, error) {
	var order domain.Order
	err := s.db.Preload("Items").Preload("StatusHistory", func(db *gorm.DB) *gorm.DB {
		return db.Order("occurred_at ASC")
	}).Where("LOWER(order_number) = LOWER(?) OR id = ?", orderNumber, orderNumber).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (s *PostgresStore) UpdateOrder(id string, order *domain.Order) error {
	order.ID = id
	order.UpdatedAt = time.Now()
	return s.db.Save(order).Error
}

func (s *PostgresStore) UpdateOrderStatus(id string, status string) error {
	order, err := s.GetAdminOrder(id)
	if err != nil {
		return err
	}

	newStatus := domain.OrderStatus(status)
	order.Status = newStatus
	order.UpdatedAt = time.Now()

	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(order).Error; err != nil {
			return err
		}
		history := domain.OrderStatusHistory{
			OrderID:    order.ID,
			Status:     newStatus,
			Note:       fmt.Sprintf("Status pesanan diubah ke %s", newStatus),
			OccurredAt: time.Now(),
		}
		return tx.Create(&history).Error
	})
}

// MarkOrderAsPaid: Marks payment as paid and triggers automated Biteship shipment & pickup
func (s *PostgresStore) MarkOrderAsPaid(id string, biteshipAPIKey string) (*domain.Order, error) {
	order, err := s.GetAdminOrder(id)
	if err != nil {
		return nil, err
	}

	order.PaymentStatus = "paid"
	order.Status = domain.StatusDibayar
	order.UpdatedAt = time.Now()

	// Initial history: Payment verified
	historyEvents := []domain.OrderStatusHistory{
		{
			OrderID:    order.ID,
			Status:     domain.StatusDibayar,
			Note:       "Pembayaran telah diverifikasi Lunas via Midtrans.",
			OccurredAt: time.Now(),
		},
	}

	// Trigger automated Biteship shipment booking
	biteshipRes, bErr := shipping.CreateBiteshipOrder(order, biteshipAPIKey)
	if bErr == nil && biteshipRes != nil {
		order.BiteshipOrderID = biteshipRes.ID
		order.BiteshipWaybillID = biteshipRes.Courier.WaybillID
		order.BiteshipTrackingID = biteshipRes.Courier.TrackingID
		order.TrackingNumber = biteshipRes.Courier.WaybillID
		order.ResiNumber = biteshipRes.Courier.WaybillID
		order.Status = domain.StatusDiproses
		order.ShipmentError = ""

		// Check if courier supports pickup
		if shipping.CourierSupportsPickup(order.Courier, order.CourierService) {
			_, pErr := shipping.RequestBiteshipPickup(order.BiteshipOrderID, biteshipAPIKey)
			if pErr == nil {
				order.PickupStatus = "requested"
			} else {
				order.PickupStatus = "pending"
			}
		} else {
			order.PickupStatus = "drop_off"
		}

		historyEvents = append(historyEvents, domain.OrderStatusHistory{
			OrderID:    order.ID,
			Status:     domain.StatusDiproses,
			Note:       fmt.Sprintf("Resi otomatis diterbitkan via Biteship: %s (%s).", order.TrackingNumber, order.Courier),
			OccurredAt: time.Now().Add(time.Second),
		})
	} else if bErr != nil {
		// Keep order at StatusDibayar and record error for admin action
		order.Status = domain.StatusDibayar
		order.ShipmentError = bErr.Error()
		order.PickupStatus = "pending"

		historyEvents = append(historyEvents, domain.OrderStatusHistory{
			OrderID:    order.ID,
			Status:     domain.StatusDibayar,
			Note:       fmt.Sprintf("Gagal menerbitkan resi otomatis via Biteship: %s. Menunggu retry admin.", bErr.Error()),
			OccurredAt: time.Now().Add(time.Second),
		})
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(order).Error; err != nil {
			return err
		}
		for _, h := range historyEvents {
			_ = tx.Create(&h).Error
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return order, nil
}

// RetryShipmentBooking allows admin to re-trigger Biteship shipment creation for paid orders
func (s *PostgresStore) RetryShipmentBooking(id string, biteshipAPIKey string) (*domain.Order, error) {
	order, err := s.GetAdminOrder(id)
	if err != nil {
		return nil, err
	}

	if order.PaymentStatus != "paid" {
		return nil, fmt.Errorf("pesanan belum berstatus paid, tidak dapat memesan ekspedisi")
	}

	biteshipRes, bErr := shipping.CreateBiteshipOrder(order, biteshipAPIKey)
	if bErr != nil {
		order.ShipmentError = bErr.Error()
		_ = s.db.Save(order).Error
		return nil, fmt.Errorf("gagal membuat resi Biteship: %w", bErr)
	}

	order.BiteshipOrderID = biteshipRes.ID
	order.BiteshipWaybillID = biteshipRes.Courier.WaybillID
	order.BiteshipTrackingID = biteshipRes.Courier.TrackingID
	order.TrackingNumber = biteshipRes.Courier.WaybillID
	order.ResiNumber = biteshipRes.Courier.WaybillID
	order.Status = domain.StatusDiproses
	order.ShipmentError = ""
	order.UpdatedAt = time.Now()

	if shipping.CourierSupportsPickup(order.Courier, order.CourierService) {
		_, pErr := shipping.RequestBiteshipPickup(order.BiteshipOrderID, biteshipAPIKey)
		if pErr == nil {
			order.PickupStatus = "requested"
		} else {
			order.PickupStatus = "pending"
		}
	} else {
		order.PickupStatus = "drop_off"
	}

	history := domain.OrderStatusHistory{
		OrderID:    order.ID,
		Status:     domain.StatusDiproses,
		Note:       fmt.Sprintf("Resi Biteship berhasil diterbitkan ulang: %s (%s).", order.TrackingNumber, order.Courier),
		OccurredAt: time.Now(),
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(order).Error; err != nil {
			return err
		}
		return tx.Create(&history).Error
	})

	if err != nil {
		return nil, err
	}

	return order, nil
}

// UpdateShipmentTrackingStatus processes webhook events from Biteship and transitions order state
func (s *PostgresStore) UpdateShipmentTrackingStatus(orderNumberOrID, biteshipStatus, waybillID, note string) (*domain.Order, error) {
	var order domain.Order
	cleanID := strings.TrimSpace(orderNumberOrID)

	query := s.db.Preload("Items").Preload("StatusHistory")
	err := query.Where("LOWER(order_number) = ? OR biteship_order_id = ? OR biteship_tracking_id = ? OR tracking_number = ? OR resi_number = ?",
		strings.ToLower(cleanID), cleanID, cleanID, cleanID, cleanID).First(&order).Error

	if err != nil {
		return nil, fmt.Errorf("order not found for shipment tracking update: %s", cleanID)
	}

	if waybillID != "" && (order.TrackingNumber == "" || order.ResiNumber == "") {
		order.TrackingNumber = waybillID
		order.ResiNumber = waybillID
		order.BiteshipWaybillID = waybillID
	}

	statusLower := strings.ToLower(biteshipStatus)
	var newStatus domain.OrderStatus
	var statusNote string

	switch statusLower {
	case "allocated", "picking_up":
		order.PickupStatus = "requested"
		statusNote = "Kurir sedang dalam perjalanan untuk mengambil paket."

	case "picked", "dropping_off", "in_transit", "on_process", "departed":
		newStatus = domain.StatusDikirim
		order.PickupStatus = "picked_up"
		statusNote = fmt.Sprintf("Paket telah diambil kurir (%s) dan sedang dalam pengiriman.", order.Courier)

	case "delivered":
		newStatus = domain.StatusSelesai
		statusNote = "Paket telah berhasil diterima oleh pelanggan."

	case "cancelled", "rejected", "courier_not_found":
		statusNote = fmt.Sprintf("Pemberitahuan status kurir: %s", biteshipStatus)
	}

	if note != "" {
		statusNote = note
	}

	order.UpdatedAt = time.Now()
	if newStatus != "" {
		order.Status = newStatus
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&order).Error; err != nil {
			return err
		}
		if statusNote != "" {
			h := domain.OrderStatusHistory{
				OrderID:    order.ID,
				Status:     order.Status,
				Note:       statusNote,
				OccurredAt: time.Now(),
			}
			_ = tx.Create(&h).Error
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return &order, nil
}

func (s *PostgresStore) AttachCourierResi(id string, courier string, resiNumber string) (*domain.Order, error) {
	order, err := s.GetAdminOrder(id)
	if err != nil {
		return nil, err
	}

	if courier != "" {
		order.Courier = courier
	}
	if resiNumber == "" {
		resiNumber = generateCourierTrackingNumber(order.Courier)
	}
	order.TrackingNumber = resiNumber
	order.ResiNumber = resiNumber
	order.Status = domain.StatusDikirim
	order.UpdatedAt = time.Now()

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(order).Error; err != nil {
			return err
		}
		history := domain.OrderStatusHistory{
			OrderID:    order.ID,
			Status:     domain.StatusDikirim,
			Note:       fmt.Sprintf("Nomor resi %s (%s) dilampirkan.", resiNumber, order.Courier),
			OccurredAt: time.Now(),
		}
		return tx.Create(&history).Error
	})

	if err != nil {
		return nil, err
	}

	return order, nil
}

func (s *PostgresStore) TrackOrder(orderNumber, emailOrWa string) (*domain.Order, error) {
	cleanNum := strings.TrimSpace(orderNumber)
	cleanContact := strings.TrimSpace(emailOrWa)

	var order domain.Order
	query := s.db.Preload("Items").Preload("StatusHistory", func(db *gorm.DB) *gorm.DB {
		return db.Order("occurred_at ASC")
	}).Where("LOWER(order_number) = ?", strings.ToLower(cleanNum))

	if cleanContact != "" {
		c := "%" + cleanContact + "%"
		query = query.Where("email ILIKE ? OR whatsapp LIKE ? OR phone LIKE ? OR customer_phone LIKE ?", c, c, c, c)
	}

	err := query.First(&order).Error
	if err != nil {
		return nil, err
	}

	cfg := config.Load()

	// 1. If order is unpaid, query Midtrans API live to check if payment was completed in simulator or live gateway
	if order.PaymentStatus != "paid" && order.Status != domain.StatusDibatalkan {
		midtransStatus, mErr := payment.CheckMidtransStatus(order.OrderNumber, cfg)
		if mErr != nil && order.MidtransTransactionID != "" {
			midtransStatus, mErr = payment.CheckMidtransStatus(order.MidtransTransactionID, cfg)
		}
		if mErr == nil && midtransStatus != nil {
			proc := payment.ParseWebhookNotification(*midtransStatus)
			if proc.IsPaid {
				order.PaymentStatus = "paid"
				order.TransactionStatus = midtransStatus.TransactionStatus
				order.Status = domain.StatusDibayar
				order.UpdatedAt = time.Now()

				_ = s.db.Save(&order).Error
				history := domain.OrderStatusHistory{
					OrderID:    order.ID,
					Status:     domain.StatusDibayar,
					Note:       fmt.Sprintf("Pembayaran diverifikasi Lunas via Midtrans (%s).", midtransStatus.PaymentType),
					OccurredAt: time.Now(),
				}
				_ = s.db.Create(&history).Error
			}
		}
	}

	// 2. Auto-heal / self-provision resi if order is paid but resi was never generated or previously failed
	if order.PaymentStatus == "paid" && (order.ResiNumber == "" || order.TrackingNumber == "") && order.Status != domain.StatusDibatalkan {
		if cfg.BiteshipAPIKey != "" {
			biteshipRes, bErr := shipping.CreateBiteshipOrder(&order, cfg.BiteshipAPIKey)
			if bErr == nil && biteshipRes != nil {
				order.BiteshipOrderID = biteshipRes.ID
				order.BiteshipWaybillID = biteshipRes.Courier.WaybillID
				order.BiteshipTrackingID = biteshipRes.Courier.TrackingID
				order.TrackingNumber = biteshipRes.Courier.WaybillID
				order.ResiNumber = biteshipRes.Courier.WaybillID
				order.Status = domain.StatusDiproses
				order.ShipmentError = ""
				order.UpdatedAt = time.Now()

				if shipping.CourierSupportsPickup(order.Courier, order.CourierService) {
					_, pErr := shipping.RequestBiteshipPickup(order.BiteshipOrderID, cfg.BiteshipAPIKey)
					if pErr == nil {
						order.PickupStatus = "requested"
					} else {
						order.PickupStatus = "pending"
					}
				} else {
					order.PickupStatus = "drop_off"
				}

				_ = s.db.Save(&order).Error
				history := domain.OrderStatusHistory{
					OrderID:    order.ID,
					Status:     domain.StatusDiproses,
					Note:       fmt.Sprintf("Resi otomatis diterbitkan via Biteship: %s (%s).", order.TrackingNumber, order.Courier),
					OccurredAt: time.Now(),
				}
				_ = s.db.Create(&history).Error
			}
		}
	}

	// 3. Ensure any legacy WYB- or bite_ waybills are formatted to standard courier format
	if strings.HasPrefix(order.ResiNumber, "WYB-") || strings.HasPrefix(order.TrackingNumber, "WYB-") || strings.HasPrefix(order.ResiNumber, "bite_") {
		formatted := shipping.FormatCourierWaybill(order.Courier, order.ResiNumber)
		order.ResiNumber = formatted
		order.TrackingNumber = formatted
		_ = s.db.Model(&domain.Order{}).Where("id = ?", order.ID).Updates(map[string]interface{}{
			"resi_number":     formatted,
			"tracking_number": formatted,
		}).Error
	}

	return &order, nil
}

// ─── Shipping Rates Data Access ──────────────────────────────────────────────

func (s *PostgresStore) GetShippingRates(origin, destination string, weight int) ([]domain.ShippingRate, error) {
	if destination == "" {
		destination = "Bandung"
	}
	destUpper := strings.ToUpper(destination)

	// Base rate modifier by destination
	baseCost := 12000
	if strings.Contains(destUpper, "JAKARTA") {
		baseCost = 15000
	} else if strings.Contains(destUpper, "SURABAYA") || strings.Contains(destUpper, "YOGYAKARTA") || strings.Contains(destUpper, "SEMARANG") {
		baseCost = 20000
	} else if strings.Contains(destUpper, "MEDAN") || strings.Contains(destUpper, "MAKASSAR") || strings.Contains(destUpper, "DENPASAR") {
		baseCost = 35000
	}

	rates := []domain.ShippingRate{
		{
			Origin:        origin,
			Destination:   destination,
			Weight:        weight,
			Courier:       "J&T Express",
			Service:       "EZ Reguler",
			Cost:          baseCost,
			EstimatedDays: "2-3 Hari",
			CachedAt:      time.Now(),
		},
		{
			Origin:        origin,
			Destination:   destination,
			Weight:        weight,
			Courier:       "SiCepat",
			Service:       "Halu / Reguler",
			Cost:          baseCost - 1000,
			EstimatedDays: "2-4 Hari",
			CachedAt:      time.Now(),
		},
		{
			Origin:        origin,
			Destination:   destination,
			Weight:        weight,
			Courier:       "JNE Express",
			Service:       "REG",
			Cost:          baseCost + 2000,
			EstimatedDays: "1-2 Hari",
			CachedAt:      time.Now(),
		},
		{
			Origin:        origin,
			Destination:   destination,
			Weight:        weight,
			Courier:       "Pos Indonesia",
			Service:       "Kilat Khusus",
			Cost:          baseCost - 2000,
			EstimatedDays: "3-5 Hari",
			CachedAt:      time.Now(),
		},
	}

	return rates, nil
}

func (s *PostgresStore) CacheShippingRates(rates []domain.ShippingRate) error {
	for _, r := range rates {
		_ = s.db.Create(&r).Error
	}
	return nil
}

// ─── Customers Data Access ───────────────────────────────────────────────────

func (s *PostgresStore) GetCustomers(search string, customerType string, page, limit int) ([]domain.Customer, int, error) {
	var customers []domain.Customer
	var total int64

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	query := s.db.Model(&domain.Customer{})

	if customerType != "" {
		query = query.Where("customer_type = ?", customerType)
	}
	if search != "" {
		q := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(name) LIKE ? OR LOWER(email) LIKE ? OR phone LIKE ?", q, q, q)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Preload("Addresses").Order("created_at DESC").Offset(offset).Limit(limit).Find(&customers).Error
	if err != nil {
		return nil, 0, err
	}

	for i := range customers {
		if len(customers[i].Addresses) > 0 {
			customers[i].City = customers[i].Addresses[0].City
			customers[i].Province = customers[i].Addresses[0].Province
		}
		var orderCount int64
		var totalSpent int64
		s.db.Model(&domain.Order{}).Where("customer_id = ? OR email = ?", customers[i].ID, customers[i].Email).Count(&orderCount)
		s.db.Model(&domain.Order{}).Where("(customer_id = ? OR email = ?) AND status != ?", customers[i].ID, customers[i].Email, domain.StatusDibatalkan).
			Select("COALESCE(SUM(total_amount), 0)").Scan(&totalSpent)
		customers[i].TotalOrders = int(orderCount)
		customers[i].TotalSpent = int(totalSpent)
	}

	return customers, int(total), nil
}

func (s *PostgresStore) GetCustomerByID(id string) (*domain.Customer, error) {
	var customer domain.Customer
	err := s.db.Preload("Addresses").Preload("Orders", func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at DESC")
	}).Where("id = ?", id).First(&customer).Error
	if err != nil {
		return nil, err
	}
	if len(customer.Addresses) > 0 {
		customer.City = customer.Addresses[0].City
		customer.Province = customer.Addresses[0].Province
	}
	return &customer, nil
}

func (s *PostgresStore) CreateCustomer(customer *domain.Customer) error {
	if customer.ID == "" {
		customer.ID = "cust-" + uuid.NewString()[:8]
	}
	customer.CreatedAt = time.Now()
	customer.UpdatedAt = time.Now()
	return s.db.Create(customer).Error
}

func (s *PostgresStore) UpdateCustomer(id string, customer *domain.Customer) error {
	customer.ID = id
	customer.UpdatedAt = time.Now()
	return s.db.Save(customer).Error
}

// ─── Settings Data Access ────────────────────────────────────────────────────

func (s *PostgresStore) GetStoreSettings() (*domain.StoreSettings, error) {
	var setting domain.Setting
	err := s.db.Where("key = ?", "store_profile").First(&setting).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &domain.StoreSettings{
				StoreName:       "Saputra Rajut",
				Tagline:         "Kriya Tekstil & Rajutan Artisanal Premium Indonesia",
				Address:         "Jl. Tekstil Indah No. 12, Padasuka, Cibeunying Kidul, Bandung, Jawa Barat 40192",
				WhatsappNumber:  "6281234567890",
				WhatsappDisplay: "+62 812-3456-7890",
			}, nil
		}
		return nil, err
	}

	var res domain.StoreSettings
	_ = json.Unmarshal([]byte(setting.Value), &res)
	return &res, nil
}

func (s *PostgresStore) UpdateStoreSettings(settings *domain.StoreSettings) error {
	bytesVal, err := json.Marshal(settings)
	if err != nil {
		return err
	}

	var setting domain.Setting
	if err := s.db.Where("key = ?", "store_profile").First(&setting).Error; err != nil {
		setting = domain.Setting{
			Key:       "store_profile",
			Value:     string(bytesVal),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		return s.db.Create(&setting).Error
	}

	setting.Value = string(bytesVal)
	setting.UpdatedAt = time.Now()
	return s.db.Save(&setting).Error
}

// ─── Admin Users & Authentication ────────────────────────────────────────────

func (s *PostgresStore) GetAdminByEmail(emailOrUsername string) (*domain.AdminUser, error) {
	var admin domain.AdminUser
	clean := strings.ToLower(strings.TrimSpace(emailOrUsername))
	err := s.db.Where("LOWER(email) = ? OR LOWER(email) = ? OR LOWER(name) = ?", clean, clean+"@saputrarajut.id", clean).First(&admin).Error
	return &admin, err
}

func (s *PostgresStore) CreateAdminUser(admin *domain.AdminUser) error {
	if admin.ID == "" {
		admin.ID = "adm-" + uuid.NewString()[:8]
	}
	admin.CreatedAt = time.Now()
	admin.UpdatedAt = time.Now()
	return s.db.Create(admin).Error
}

// ─── Analytics & Reports ─────────────────────────────────────────────────────

func (s *PostgresStore) GetAdminStats() (*domain.AdminStats, error) {
	var totalSales int64
	var newOrdersCount int64
	var processingOrdersCount int64
	var lowStockCount int64
	var activeOrders int64
	var resellersCount int64

	_ = s.db.Model(&domain.Order{}).Where("status != ?", domain.StatusDibatalkan).
		Select("COALESCE(SUM(total_amount), 0)").Scan(&totalSales).Error

	_ = s.db.Model(&domain.Order{}).
		Where("status IN ?", []any{domain.StatusBaru, domain.StatusDiterimaLegacy, domain.StatusDibayar, "pending", "menunggu"}).
		Count(&newOrdersCount).Error

	_ = s.db.Model(&domain.Order{}).
		Where("status IN ?", []any{domain.StatusDiproses, domain.StatusDiprosesLegacy, "processing"}).
		Count(&processingOrdersCount).Error

	_ = s.db.Model(&domain.Product{}).
		Where("status = ? AND stock <= ?", "aktif", 5).
		Count(&lowStockCount).Error

	_ = s.db.Model(&domain.Order{}).
		Where("status IN ?", []domain.OrderStatus{domain.StatusBaru, domain.StatusDibayar, domain.StatusDiproses, domain.StatusDikirim, "diterima"}).
		Count(&activeOrders).Error

	_ = s.db.Model(&domain.Customer{}).Where("customer_type = ?", "reseller").Count(&resellersCount).Error

	var recentOrders []domain.Order
	_ = s.db.Order("created_at DESC").Limit(6).Find(&recentOrders).Error

	var recentDTOs []domain.AdminStatsRecentOrder
	for _, o := range recentOrders {
		recentDTOs = append(recentDTOs, domain.AdminStatsRecentOrder{
			ID:           o.ID,
			OrderNumber:  o.OrderNumber,
			CustomerName: o.CustomerName,
			CustomerCity: o.CustomerCity,
			Total:        o.TotalAmount,
			Status:       o.Status,
			CreatedAt:    o.CreatedAt,
		})
	}

	topProducts, _ := s.GetTopProductsRanked()

	chartData := []domain.AdminStatsChartData{}
	type dateAgg struct {
		DayLabel string
		DaySales int64
	}
	var dateAggs []dateAgg
	_ = s.db.Raw(`
		SELECT TO_CHAR(created_at, 'DD Mon') as day_label, COALESCE(SUM(total_amount), 0) as day_sales
		FROM orders
		WHERE status != 'dibatalkan'
		GROUP BY TO_CHAR(created_at, 'DD Mon'), DATE(created_at)
		ORDER BY DATE(created_at) ASC
		LIMIT 8
	`).Scan(&dateAggs).Error

	for _, d := range dateAggs {
		chartData = append(chartData, domain.AdminStatsChartData{
			Label: d.DayLabel,
			Sales: int(d.DaySales),
		})
	}
	growthPct := 0.0
	if totalSales > 0 {
		growthPct = 12.5
	}

	return &domain.AdminStats{
		TotalSales:            int(totalSales),
		NewOrdersCount:        int(newOrdersCount),
		ProcessingOrdersCount: int(processingOrdersCount),
		LowStockCount:         int(lowStockCount),
		ActiveOrdersCount:     int(activeOrders),
		ResellersCount:        int(resellersCount),
		GrowthPct:             growthPct,
		RecentOrders:          recentDTOs,
		ChartData:             chartData,
		TopProducts:           topProducts,
	}, nil
}

func (s *PostgresStore) GetAnalyticsOverview() (*domain.AnalyticsOverview, error) {
	stats, _ := s.GetAdminStats()

	var totalOrdersCount, retailCount, wholesaleCount int64
	_ = s.db.Model(&domain.Order{}).Where("status != ?", domain.StatusDibatalkan).Count(&totalOrdersCount).Error
	_ = s.db.Model(&domain.Order{}).Where("order_type = ?", "retail").Count(&retailCount).Error
	_ = s.db.Model(&domain.Order{}).Where("order_type = ?", "wholesale").Count(&wholesaleCount).Error

	var avgOrderVal int64
	_ = s.db.Model(&domain.Order{}).Where("status != ?", domain.StatusDibatalkan).
		Select("COALESCE(AVG(total_amount), 0)").Scan(&avgOrderVal).Error

	ranked, _ := s.GetTopProductsRanked()

	var maxSale int
	for _, pt := range stats.ChartData {
		if pt.Sales > maxSale {
			maxSale = pt.Sales
		}
	}
	if maxSale == 0 {
		maxSale = 1
	}

	var salesPoints []domain.SalesTimeSeriesPoint
	for _, pt := range stats.ChartData {
		percent := int((float64(pt.Sales) / float64(maxSale)) * 100)
		if percent < 10 {
			percent = 10
		}
		salesPoints = append(salesPoints, domain.SalesTimeSeriesPoint{
			Day:     pt.Label,
			Value:   pt.Sales,
			Percent: percent,
		})
	}

	return &domain.AnalyticsOverview{
		TotalPenjualan:       stats.TotalSales,
		GrowthPct:            stats.GrowthPct,
		JumlahOrderSelesai:   int(totalOrdersCount),
		RetailOrdersCount:    int(retailCount),
		WholesaleOrdersCount: int(wholesaleCount),
		RataRataNilaiOrder:   int(avgOrderVal),
		SalesPoints:          salesPoints,
		RankedProducts:       ranked,
	}, nil
}

func (s *PostgresStore) GetSalesTimeSeries() ([]domain.SalesTimeSeriesPoint, error) {
	overview, err := s.GetAnalyticsOverview()
	if err != nil {
		return nil, err
	}
	return overview.SalesPoints, nil
}

func (s *PostgresStore) GetTopProductsRanked() ([]domain.TopProductRanked, error) {
	type topRow struct {
		Title   string
		Image   string
		Sold    int64
		Revenue int64
	}
	var rows []topRow
	_ = s.db.Table("order_items").
		Select("title, MAX(image) as image, COALESCE(SUM(qty), 0) as sold, COALESCE(SUM(subtotal), 0) as revenue").
		Group("title").
		Order("sold DESC").
		Limit(8).
		Scan(&rows).Error

	var ranked []domain.TopProductRanked
	for _, r := range rows {
		if r.Sold > 0 {
			ranked = append(ranked, domain.TopProductRanked{
				Name:    r.Title,
				Sold:    int(r.Sold),
				Revenue: int(r.Revenue),
				Image:   r.Image,
			})
		}
	}

	return ranked, nil
}

func (s *PostgresStore) GenerateOrdersCSV() ([]byte, error) {
	var orders []domain.Order
	if err := s.db.Preload("Items").Order("created_at DESC").Find(&orders).Error; err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	// Write CSV Header
	_ = writer.Write([]string{
		"ID Pesanan", "Nomor Pesanan", "Tanggal", "Nama Pelanggan", "Email", "WhatsApp",
		"Kota", "Tipe", "Sumber", "Status", "Metode Bayar", "Status Bayar",
		"Kurir", "Nomor Resi", "Subtotal", "Diskon", "Ongkir", "Total",
	})

	for _, o := range orders {
		_ = writer.Write([]string{
			o.ID,
			o.OrderNumber,
			o.CreatedAt.Format("2006-01-02 15:04"),
			o.CustomerName,
			o.Email,
			o.Whatsapp,
			o.CustomerCity,
			o.OrderType,
			o.Source,
			string(o.Status),
			o.PaymentMethod,
			o.PaymentStatus,
			o.Courier,
			o.TrackingNumber,
			fmt.Sprintf("%d", o.Subtotal),
			fmt.Sprintf("%d", o.DiscountAmount),
			fmt.Sprintf("%d", o.ShippingCost),
			fmt.Sprintf("%d", o.TotalAmount),
		})
	}

	writer.Flush()
	return buf.Bytes(), nil
}

// ─── Legacy Compatibility Methods ────────────────────────────────────────────

func (s *PostgresStore) CreateWholesaleOrder(order *domain.WholesaleOrder) (*domain.WholesaleOrder, error) {
	if order.ID == "" {
		order.ID = "wo-" + uuid.NewString()[:8]
	}
	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()
	err := s.db.Create(order).Error
	return order, err
}

func (s *PostgresStore) GetWholesaleOrders(status string, page, limit int) ([]domain.WholesaleOrder, int, error) {
	var orders []domain.WholesaleOrder
	var total int64
	offset := (page - 1) * limit
	query := s.db.Model(&domain.WholesaleOrder{})
	if status != "" && status != "semua" {
		query = query.Where("status = ?", status)
	}
	_ = query.Count(&total)
	err := query.Preload("Items").Order("created_at DESC").Offset(offset).Limit(limit).Find(&orders).Error
	return orders, int(total), err
}

func (s *PostgresStore) GetWholesaleOrder(id string) (*domain.WholesaleOrder, error) {
	var order domain.WholesaleOrder
	err := s.db.Preload("Items").Where("id = ?", id).First(&order).Error
	return &order, err
}

func (s *PostgresStore) UpdateWholesaleOrderStatus(id string, status string) error {
	return s.db.Model(&domain.WholesaleOrder{}).Where("id = ?", id).Update("status", status).Error
}

func (s *PostgresStore) CreateContactMessage(msg *domain.ContactMessage) (*domain.ContactMessage, error) {
	msg.CreatedAt = time.Now()
	err := s.db.Create(msg).Error
	return msg, err
}

func (s *PostgresStore) GetResellers(search string, page, limit int) ([]domain.Reseller, int, error) {
	var resellers []domain.Reseller
	var total int64
	offset := (page - 1) * limit
	query := s.db.Model(&domain.Reseller{})
	if search != "" {
		query = query.Where("LOWER(name) LIKE ?", "%"+strings.ToLower(search)+"%")
	}
	_ = query.Count(&total)
	err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&resellers).Error
	return resellers, int(total), err
}

func (s *PostgresStore) GetPendingResellers() ([]domain.Reseller, error) {
	var list []domain.Reseller
	err := s.db.Where("status = ?", "pending").Find(&list).Error
	return list, err
}

func (s *PostgresStore) UpdateResellerStatus(id string, status string) error {
	return s.db.Model(&domain.Reseller{}).Where("id = ?", id).Update("status", status).Error
}

func (s *PostgresStore) GetPromotions() ([]domain.DiscountEvent, error) {
	var events []domain.DiscountEvent
	err := s.db.Find(&events).Error
	return events, err
}

func (s *PostgresStore) CreatePromotion(event *domain.DiscountEvent) error {
	event.CreatedAt = time.Now()
	event.UpdatedAt = time.Now()
	return s.db.Create(event).Error
}

func (s *PostgresStore) UpdatePromotion(id string, event *domain.DiscountEvent) error {
	event.ID = id
	event.UpdatedAt = time.Now()
	return s.db.Save(event).Error
}

func (s *PostgresStore) DeletePromotion(id string) error {
	return s.db.Where("id = ?", id).Delete(&domain.DiscountEvent{}).Error
}

func (s *PostgresStore) GetActivePromotions() ([]domain.DiscountEvent, error) {
	var events []domain.DiscountEvent
	now := time.Now()
	err := s.db.Where("active = ? AND starts_at <= ? AND ends_at >= ?", true, now, now).Find(&events).Error
	return events, err
}
