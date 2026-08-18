package handlers

import (
	"errors"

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

// ListCategories returns all product categories with count metadata.
func (a *API) ListCategories(c *fiber.Ctx) error {
	categories, err := a.Store.GetCategories()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fiber.Map{"message": "Gagal memuat kategori.", "code": "internal_error"},
		})
	}
	return c.JSON(categories)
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

// SaveProduct creates a new product in the database.
func (a *API) SaveProduct(c *fiber.Ctx) error {
	var prod domain.Product
	if err := c.BodyParser(&prod); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format data produk tidak valid."})
	}

	if err := a.Store.SaveProduct(&prod); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(prod)
}

// UpdateProduct updates an existing product by ID.
func (a *API) UpdateProduct(c *fiber.Ctx) error {
	var prod domain.Product
	if err := c.BodyParser(&prod); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format data produk tidak valid."})
	}

	id := c.Params("id")
	if err := a.Store.UpdateProduct(id, &prod); err != nil {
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
