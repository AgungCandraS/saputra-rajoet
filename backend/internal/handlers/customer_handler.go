package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/saputra-rajut/backend/internal/domain"
)

// ─── Public Contact Submission Handler ────────────────────────────────────────

// SubmitContact handles customer inquiry messages from the contact form.
func (a *API) SubmitContact(c *fiber.Ctx) error {
	var msg domain.ContactMessage
	if err := c.BodyParser(&msg); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": fiber.Map{"message": "Payload kontak tidak valid.", "code": "bad_request"},
		})
	}
	if msg.NamaLengkap == "" || msg.Email == "" || msg.Pesan == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": fiber.Map{"message": "Nama, email, dan pesan wajib diisi.", "code": "bad_request"},
		})
	}

	if _, err := a.Store.CreateContactMessage(&msg); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fiber.Map{"message": "Gagal mengirim pesan.", "code": "internal_error"},
		})
	}
	return c.JSON(fiber.Map{"success": true})
}

// ─── Admin Customer Management Handlers ───────────────────────────────────────

// ListCustomers returns paginated customers with optional search and type filter.
func (a *API) ListCustomers(c *fiber.Ctx) error {
	search := c.Query("search", "")
	customerType := c.Query("type", "")
	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 10)

	customers, total, err := a.Store.GetCustomers(search, customerType, page, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data": customers,
		"meta": fiber.Map{
			"total": total,
			"page":  page,
			"limit": limit,
		},
	})
}

// GetCustomer returns full customer profile including order history.
func (a *API) GetCustomer(c *fiber.Ctx) error {
	id := c.Params("id")
	cust, err := a.Store.GetCustomerByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Pelanggan tidak ditemukan"})
	}
	return c.JSON(cust)
}

// SaveCustomer creates a new customer profile.
func (a *API) SaveCustomer(c *fiber.Ctx) error {
	var cust domain.Customer
	if err := c.BodyParser(&cust); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format data pelanggan tidak valid."})
	}
	if err := a.Store.CreateCustomer(&cust); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(cust)
}

// UpdateCustomer updates customer metadata or contact info.
func (a *API) UpdateCustomer(c *fiber.Ctx) error {
	var cust domain.Customer
	if err := c.BodyParser(&cust); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format data pelanggan tidak valid."})
	}
	id := c.Params("id")
	if err := a.Store.UpdateCustomer(id, &cust); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(cust)
}

// ─── Admin Reseller Mitra Handlers ───────────────────────────────────────────

// ListResellers returns paginated reseller partners and pending approval count.
func (a *API) ListResellers(c *fiber.Ctx) error {
	search := c.Query("search", "")
	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 10)

	resellers, total, err := a.Store.GetResellers(search, page, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	pending, _ := a.Store.GetPendingResellers()
	return c.JSON(fiber.Map{
		"data":    resellers,
		"meta":    fiber.Map{"total": total, "page": page, "limit": limit},
		"pending": pending,
	})
}

// UpdateResellerStatus approves (aktif) or suspends (suspended) a reseller partner.
func (a *API) UpdateResellerStatus(c *fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format payload tidak valid."})
	}
	if err := a.Store.UpdateResellerStatus(id, req.Status); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"status": "success", "message": "Status reseller berhasil diperbarui."})
}
