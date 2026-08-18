package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/saputra-rajut/backend/internal/domain"
)

// ─── Public Wholesale Handlers ────────────────────────────────────────────────

// ListWholesale returns all wholesale tiers for buyers.
func (a *API) ListWholesale(c *fiber.Ctx) error {
	tiers, err := a.Store.GetWholesaleTiers()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fiber.Map{"message": "Gagal memuat paket grosir.", "code": "internal_error"},
		})
	}
	return c.JSON(tiers)
}

// CalculateWholesalePrice calculates discounted bulk unit prices and subtotal based on quantity.
func (a *API) CalculateWholesalePrice(c *fiber.Ctx) error {
	var req domain.WholesalePriceCalculationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format payload tidak valid."})
	}

	resp, err := a.Store.CalculateWholesalePrice(req.ProductID, req.Quantity)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(resp)
}

// ─── Admin Wholesale Configuration Handlers ──────────────────────────────────

// UpdateWholesaleTier updates wholesale minimum quantity and price per piece.
func (a *API) UpdateWholesaleTier(c *fiber.Ctx) error {
	var tier domain.WholesaleTier
	if err := c.BodyParser(&tier); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format payload tidak valid."})
	}
	id := c.Params("id")
	if err := a.Store.UpdateWholesaleTier(id, &tier); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(tier)
}

// GetWholesaleEligibleProducts returns the list of products eligible for wholesale mix & match.
func (a *API) GetWholesaleEligibleProducts(c *fiber.Ctx) error {
	eligible, err := a.Store.GetWholesaleEligibleProducts()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(eligible)
}

// UpdateWholesaleEligibleProducts configures allowed products for a wholesale tier.
func (a *API) UpdateWholesaleEligibleProducts(c *fiber.Ctx) error {
	var req struct {
		TierID     string   `json:"tierId"`
		ProductIDs []string `json:"productIds"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format payload tidak valid."})
	}
	if err := a.Store.UpdateWholesaleEligibleProducts(req.ProductIDs, req.TierID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// ─── Admin Wholesale Orders Handlers ──────────────────────────────────────────

// ListAdminWholesaleOrders returns paginated wholesale / reseller orders.
func (a *API) ListAdminWholesaleOrders(c *fiber.Ctx) error {
	status := c.Query("status", "")
	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 10)

	orders, total, err := a.Store.GetWholesaleOrders(status, page, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{
		"data": orders,
		"meta": fiber.Map{"total": total, "page": page, "limit": limit},
	})
}

// GetAdminWholesaleOrder returns detailed wholesale order information by ID.
func (a *API) GetAdminWholesaleOrder(c *fiber.Ctx) error {
	id := c.Params("id")
	order, err := a.Store.GetWholesaleOrder(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Pesanan grosir tidak ditemukan"})
	}
	return c.JSON(order)
}

// UpdateWholesaleOrderStatus advances production or payment state for a wholesale order.
func (a *API) UpdateWholesaleOrderStatus(c *fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format payload tidak valid."})
	}
	if err := a.Store.UpdateWholesaleOrderStatus(id, req.Status); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"status": "success", "message": "Status pesanan grosir berhasil diperbarui."})
}
