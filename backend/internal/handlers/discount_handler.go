package handlers

import (
	"strings"
	"time"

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

type DiscountPayload struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	Type        string    `json:"type"`
	Value       int       `json:"value"`
	ValidFrom   time.Time `json:"validFrom"`
	ValidUntil  any       `json:"validUntil"`
	UsageLimit  int       `json:"usageLimit"`
	UsedCount   int       `json:"usedCount"`
	MinSpend    int       `json:"minSpend"`
	TargetScope string    `json:"targetScope"`
	Target      string    `json:"target"`
	IsActive    *bool     `json:"isActive"`
	Active      *bool     `json:"active"`
}

func parseDiscountTime(v any) time.Time {
	if v == nil {
		return time.Time{}
	}
	if t, ok := v.(time.Time); ok {
		return t
	}
	if s, ok := v.(string); ok && s != "" {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			return t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
		}
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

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
	var payload DiscountPayload
	if err := c.BodyParser(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format data diskon tidak valid."})
	}

	isActive := true
	if payload.IsActive != nil {
		isActive = *payload.IsActive
	} else if payload.Active != nil {
		isActive = *payload.Active
	}

	target := payload.TargetScope
	if target == "" {
		target = payload.Target
	}
	if target == "" {
		target = "Semua"
	}

	validUntil := parseDiscountTime(payload.ValidUntil)
	if validUntil.IsZero() {
		validUntil = time.Now().AddDate(1, 0, 0)
	}

	d := domain.Discount{
		ID:          payload.ID,
		Code:        strings.ToUpper(strings.TrimSpace(payload.Code)),
		Type:        payload.Type,
		Value:       payload.Value,
		ValidFrom:   payload.ValidFrom,
		ValidUntil:  validUntil,
		UsageLimit:  payload.UsageLimit,
		UsedCount:   payload.UsedCount,
		MinSpend:    payload.MinSpend,
		TargetScope: target,
		Active:      isActive,
	}

	if err := a.Store.CreateDiscount(&d); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(d)
}

// UpdateDiscount updates an existing discount voucher by ID.
func (a *API) UpdateDiscount(c *fiber.Ctx) error {
	var payload DiscountPayload
	if err := c.BodyParser(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format data diskon tidak valid."})
	}
	id := c.Params("id")

	var d domain.Discount
	d.Code = payload.Code
	d.Type = payload.Type
	d.Value = payload.Value
	d.MinSpend = payload.MinSpend
	d.UsageLimit = payload.UsageLimit
	d.TargetScope = payload.TargetScope
	if d.TargetScope == "" {
		d.TargetScope = payload.Target
	}
	if payload.ValidUntil != nil {
		d.ValidUntil = parseDiscountTime(payload.ValidUntil)
	}

	if payload.IsActive != nil {
		d.Active = *payload.IsActive
	} else if payload.Active != nil {
		d.Active = *payload.Active
	} else {
		d.Active = true
	}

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
