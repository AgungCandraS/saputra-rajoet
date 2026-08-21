package handlers

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/saputra-rajut/backend/internal/domain"
	"gorm.io/gorm"
)

// ─── Public Product Handlers ───────────────────────────────────────────────────

// ListProducts returns paginated and filtered catalog products.
func (a *API) ListProducts(c *fiber.Ctx) error {
	filters := domain.ProductFilters{
		Category: c.Query("category"),
		Color:    c.Query("color"),
		Size:     c.Query("size"),
		Sort:     c.Query("sort"),
		Page:     c.QueryInt("page", 1),
		Limit:    c.QueryInt("limit", 12),
		Query:    c.Query("q"),
	}

	resp, err := a.Store.GetProducts(filters)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fiber.Map{"message": "Gagal memuat produk.", "code": "internal_error"},
		})
	}
	return c.JSON(resp)
}

// GetProductBySlug returns a single product by slug or unique ID.
func (a *API) GetProductBySlug(c *fiber.Ctx) error {
	slugOrID := c.Params("slug")
	product, err := a.Store.GetProductBySlugOrID(slugOrID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": fiber.Map{"message": "Produk tidak ditemukan.", "code": "not_found"},
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fiber.Map{"message": "Gagal memuat produk.", "code": "internal_error"},
		})
	}
	return c.JSON(product)
}

// FeaturedProducts returns highlighted / bestselling products for the homepage.
func (a *API) FeaturedProducts(c *fiber.Ctx) error {
	products, err := a.Store.GetFeaturedProducts()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fiber.Map{"message": "Gagal memuat produk unggulan.", "code": "internal_error"},
		})
	}
	return c.JSON(products)
}

// ─── Admin Product Management Handlers ────────────────────────────────────────

// ListAdminProducts returns paginated products with admin inventory controls.
func (a *API) ListAdminProducts(c *fiber.Ctx) error {
	search := c.Query("search", "")
	category := c.Query("category", "semua")
	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 10)

	products, total, err := a.Store.GetAdminProducts(search, category, page, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data": products,
		"meta": fiber.Map{
			"total": total,
			"page":  page,
			"limit": limit,
		},
	})
}

type ProductPayload struct {
	ID              string                    `json:"id"`
	SKU             string                    `json:"sku"`
	Title           string                    `json:"title"`
	Slug            string                    `json:"slug"`
	BasePrice       int                       `json:"basePrice"`
	Price           int                       `json:"price"`
	OriginalPrice   *int                      `json:"originalPrice"`
	DiscountPrice   *int                      `json:"discountPrice"`
	Images          []string                  `json:"images"`
	Category        string                    `json:"category"`
	CategoryLabel   string                    `json:"categoryLabel"`
	Color           string                    `json:"color"`
	ColorHex        string                    `json:"colorHex"`
	ColorVariants   []domain.ColorVariantItem `json:"colorVariants"`
	Sizes           []string                  `json:"sizes"`
	SizeChart       []domain.SizeChartRow     `json:"sizeChart"`
	Gauge           string                    `json:"gauge"`
	Material        string                    `json:"material"`
	MaterialTags    []string                  `json:"materialTags"`
	Description     string                    `json:"description"`
	CareDetails     string                    `json:"careDetails"`
	ShippingReturns string                    `json:"shippingReturns"`
	ShopeeURL       string                    `json:"shopeeUrl"`
	TiktokURL       string                    `json:"tiktokUrl"`
	IsNew           bool                      `json:"isNew"`
	IsBestSeller    bool                      `json:"isBestSeller"`
	Stock           int                       `json:"stock"`
	Status          string                    `json:"status"`
	Variants        []domain.ProductVariant   `json:"variants"`
}

func parseProductFromPayload(req ProductPayload) (*domain.Product, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, errors.New("nama produk wajib diisi")
	}

	basePrice := req.BasePrice
	if basePrice <= 0 && req.Price > 0 {
		basePrice = req.Price
	}
	if basePrice <= 0 && req.OriginalPrice != nil && *req.OriginalPrice > 0 {
		basePrice = *req.OriginalPrice
	}
	if basePrice <= 0 {
		return nil, errors.New("harga jual produk harus lebih dari Rp 0")
	}

	var discountPrice *int
	if req.DiscountPrice != nil && *req.DiscountPrice > 0 && *req.DiscountPrice < basePrice {
		discountPrice = req.DiscountPrice
	} else if req.OriginalPrice != nil && *req.OriginalPrice > req.Price && req.Price > 0 {
		p := req.Price
		discountPrice = &p
		basePrice = *req.OriginalPrice
	}

	category := strings.TrimSpace(req.Category)
	if category == "" {
		category = "baju"
	}

	categoryLabel := req.CategoryLabel
	if categoryLabel == "" {
		switch category {
		case "baju":
			categoryLabel = "Baju & Sweater Rajut"
		case "celana":
			categoryLabel = "Celana Rajut"
		case "rok":
			categoryLabel = "Rok Rajut"
		case "aksesoris":
			categoryLabel = "Cardigan & Aksesoris"
		default:
			categoryLabel = "Produk Rajut"
		}
	}

	status := req.Status
	if status == "" {
		status = "aktif"
	}

	prod := &domain.Product{
		ID:              req.ID,
		SKU:             req.SKU,
		Title:           title,
		Slug:            req.Slug,
		BasePrice:       basePrice,
		DiscountPrice:   discountPrice,
		Images:          req.Images,
		Category:        category,
		CategoryLabel:   categoryLabel,
		Color:           req.Color,
		ColorHex:        req.ColorHex,
		ColorVariants:   req.ColorVariants,
		Sizes:           req.Sizes,
		SizeChart:       req.SizeChart,
		Gauge:           req.Gauge,
		MaterialTags:    req.MaterialTags,
		Description:     req.Description,
		CareDetails:     req.CareDetails,
		ShippingReturns: req.ShippingReturns,
		ShopeeURL:       strings.TrimSpace(req.ShopeeURL),
		TiktokURL:       strings.TrimSpace(req.TiktokURL),
		IsNew:           req.IsNew,
		IsBestSeller:    req.IsBestSeller,
		Stock:           req.Stock,
		Status:          status,
		Variants:        req.Variants,
	}

	return prod, nil
}

// SaveProduct creates a new product in the database.
func (a *API) SaveProduct(c *fiber.Ctx) error {
	var req ProductPayload
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format data produk tidak valid."})
	}

	prod, err := parseProductFromPayload(req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if err := a.Store.SaveProduct(prod); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(prod)
}

// UpdateProduct updates an existing product by ID.
func (a *API) UpdateProduct(c *fiber.Ctx) error {
	var req ProductPayload
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format data produk tidak valid."})
	}

	id := c.Params("id")
	req.ID = id

	prod, err := parseProductFromPayload(req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if err := a.Store.UpdateProduct(id, prod); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(prod)
}

// DeleteProduct removes a product from the catalog.
func (a *API) DeleteProduct(c *fiber.Ctx) error {
	if err := a.Store.DeleteProduct(c.Params("id")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// BulkStockProduct adjusts inventory stock for multiple selected products.
func (a *API) BulkStockProduct(c *fiber.Ctx) error {
	var req struct {
		IDs   []string `json:"ids"`
		Delta int      `json:"delta"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format payload tidak valid."})
	}
	if err := a.Store.BulkUpdateStock(req.IDs, req.Delta); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// BulkStatusProduct toggles publication status (aktif / arsip) for multiple products.
func (a *API) BulkStatusProduct(c *fiber.Ctx) error {
	var req struct {
		IDs    []string `json:"ids"`
		Status string   `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format payload tidak valid."})
	}
	if err := a.Store.BulkUpdateStatus(req.IDs, req.Status); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// BulkDeleteProduct deletes multiple products in a batch operation.
func (a *API) BulkDeleteProduct(c *fiber.Ctx) error {
	var req struct {
		IDs []string `json:"ids"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format payload tidak valid."})
	}
	if err := a.Store.BulkDeleteProducts(req.IDs); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}
