package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/saputra-rajut/backend/internal/domain"
)

// ListCategories returns all product categories with dynamic active item counts.
func (a *API) ListCategories(c *fiber.Ctx) error {
	categories, err := a.Store.GetCategories()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(categories)
}

// CreateCategory adds a new product category.
func (a *API) CreateCategory(c *fiber.Ctx) error {
	var req struct {
		Label string `json:"label"`
		Slug  string `json:"slug"`
		Image string `json:"image"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format payload kategori tidak valid."})
	}
	if strings.TrimSpace(req.Label) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Nama label kategori wajib diisi."})
	}

	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		slug = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(req.Label), " ", "-"))
	}

	cat := domain.Category{
		Label: strings.TrimSpace(req.Label),
		Slug:  slug,
		Image: strings.TrimSpace(req.Image),
	}

	if err := a.Store.SaveCategory(&cat); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(cat)
}

// UpdateCategory updates an existing category.
func (a *API) UpdateCategory(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID kategori tidak boleh kosong."})
	}

	var req struct {
		Label string `json:"label"`
		Slug  string `json:"slug"`
		Image string `json:"image"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format payload kategori tidak valid."})
	}

	cat := domain.Category{
		Label: strings.TrimSpace(req.Label),
		Slug:  strings.TrimSpace(req.Slug),
		Image: strings.TrimSpace(req.Image),
	}

	if err := a.Store.UpdateCategory(id, &cat); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "Kategori berhasil diperbarui."})
}

// DeleteCategory removes a category.
func (a *API) DeleteCategory(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID kategori tidak boleh kosong."})
	}

	if err := a.Store.DeleteCategory(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "Kategori berhasil dihapus."})
}
