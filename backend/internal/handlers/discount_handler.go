package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/saputra-rajut/backend/internal/domain"
)

// ─── Public Discount Validation Handler ───────────────────────────────────────

// ValidateDiscount validates a voucher code against cart subtotal for checkout.
func (a *API) ValidateDiscount(c *fiber.Ctx) error {
	var req domain.ValidateVoucherRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format payload tidak valid."})
	}

	resp, err := a.Store.ValidateVoucher(req.Code, req.Subtotal)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(resp)
}

// ─── Admin Discount Management Handlers ───────────────────────────────────────

// ListDiscounts returns paginated discount coupons and vouchers.
func (a *API) ListDiscounts(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 10)

	discounts, total, err := a.Store.GetDiscounts(page, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data": discounts,
		"meta": fiber.Map{
			"total": total,
			"page":  page,
			"limit": limit,
		},
	})
}

// SaveDiscount creates a new promotional discount voucher.
func (a *API) SaveDiscount(c *fiber.Ctx) error {
	var d domain.Discount
	if err := c.BodyParser(&d); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format data diskon tidak valid."})
	}
	if err := a.Store.CreateDiscount(&d); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(d)
}

// UpdateDiscount updates an existing discount voucher by ID.
func (a *API) UpdateDiscount(c *fiber.Ctx) error {
	var d domain.Discount
	if err := c.BodyParser(&d); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format data diskon tidak valid."})
	}
	id := c.Params("id")
	if err := a.Store.UpdateDiscount(id, &d); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(d)
}

// DeleteDiscount removes a promotional discount voucher by ID.
func (a *API) DeleteDiscount(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := a.Store.DeleteDiscount(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}
