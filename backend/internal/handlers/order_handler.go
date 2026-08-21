package handlers

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/saputra-rajut/backend/internal/config"
	"github.com/saputra-rajut/backend/internal/domain"
	"github.com/saputra-rajut/backend/internal/payment"
	"gorm.io/gorm"
)

// ─── Public Order & Tracking Handlers ─────────────────────────────────────────

// CreateOrder places a new customer order and optionally initializes Midtrans payment charge.
func (a *API) CreateOrder(c *fiber.Ctx) error {
	var order domain.Order
	if err := c.BodyParser(&order); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": fiber.Map{"message": "Payload pesanan tidak valid.", "code": "bad_request"},
		})
	}
	if order.CustomerName == "" || (order.Whatsapp == "" && order.Phone == "") || len(order.Items) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": fiber.Map{"message": "Nama, kontak WhatsApp/telepon, dan item pesanan wajib diisi.", "code": "bad_request"},
		})
	}

	created, err := a.Store.CreateOrder(&order)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fiber.Map{"message": "Gagal membuat pesanan.", "code": "internal_error"},
		})
	}

	// Trigger Midtrans Core API charge if online payment
	bankUpper := strings.ToUpper(strings.TrimSpace(created.PaymentDetails.Bank))
	paymentType := strings.ToLower(strings.TrimSpace(created.PaymentDetails.PaymentType))
	methodLower := strings.ToLower(created.PaymentMethod)

	if bankUpper == "MANDIRI" || strings.Contains(methodLower, "mandiri") || paymentType == "echannel" {
		paymentType = "echannel"
		created.PaymentDetails.PaymentType = "echannel"
		created.PaymentDetails.Bank = "MANDIRI"
	} else if bankUpper == "GOPAY" || strings.Contains(methodLower, "gopay") || paymentType == "gopay" {
		paymentType = "gopay"
		created.PaymentDetails.PaymentType = "gopay"
		created.PaymentDetails.Bank = "GOPAY"
	} else if bankUpper == "SHOPEEPAY" || strings.Contains(methodLower, "shopeepay") || paymentType == "shopeepay" {
		paymentType = "shopeepay"
		created.PaymentDetails.PaymentType = "shopeepay"
		created.PaymentDetails.Bank = "SHOPEEPAY"
	} else if bankUpper == "QRIS" || strings.Contains(methodLower, "qris") || paymentType == "qris" {
		paymentType = "qris"
		created.PaymentDetails.PaymentType = "qris"
		created.PaymentDetails.Bank = "QRIS"
	} else if paymentType == "cstore" || strings.Contains(methodLower, "indomaret") || strings.Contains(methodLower, "alfamart") {
		paymentType = "cstore"
		created.PaymentDetails.PaymentType = "cstore"
	} else if paymentType == "credit_card" || paymentType == "card" || strings.Contains(methodLower, "card") {
		paymentType = "credit_card"
		created.PaymentDetails.PaymentType = "credit_card"
	} else if !strings.Contains(methodLower, "cod") && !strings.Contains(methodLower, "manual") {
		paymentType = "bank_transfer"
		created.PaymentDetails.PaymentType = "bank_transfer"
		if bankUpper != "" {
			created.PaymentDetails.Bank = bankUpper
		} else {
			created.PaymentDetails.Bank = "BCA"
		}
	}

	if paymentType != "" && !strings.Contains(methodLower, "cod") && !strings.Contains(methodLower, "manual") {
		cfg := config.Load()
		details, err := payment.ChargeMidtrans(created, paymentType, &created.PaymentDetails, cfg)
		if err != nil {
			fmt.Printf("\n[MIDTRANS ERROR] Gagal memproses charge: %v\n\n", err)
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": fiber.Map{
					"message": fmt.Sprintf("Pembayaran gagal diproses: %v", err),
					"code":    "payment_charge_failed",
				},
			})
		}
		if details != nil {
			created.PaymentDetails = *details
			_ = a.Store.UpdateOrder(created.ID, created)
		}
	}

	return c.Status(fiber.StatusCreated).JSON(created)
}

// TrackOrder finds an order by number and optional email/whatsapp verification.
func (a *API) TrackOrder(c *fiber.Ctx) error {
	orderNumber := c.Query("orderNumber")
	emailOrWa := c.Query("emailOrWa", c.Query("email"))

	if c.Method() == fiber.MethodPost {
		var req struct {
			OrderNumber     string `json:"orderNumber"`
			OrderNo         string `json:"order_number"`
			EmailOrWa       string `json:"emailOrWa"`
			EmailOrWhatsapp string `json:"email_or_whatsapp"`
		}
		if err := c.BodyParser(&req); err == nil {
			if req.OrderNumber != "" {
				orderNumber = req.OrderNumber
			} else if req.OrderNo != "" {
				orderNumber = req.OrderNo
			}
			if req.EmailOrWa != "" {
				emailOrWa = req.EmailOrWa
			} else if req.EmailOrWhatsapp != "" {
				emailOrWa = req.EmailOrWhatsapp
			}
		}
	}

	if orderNumber == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": fiber.Map{"message": "Nomor pesanan wajib diisi.", "code": "bad_request"},
		})
	}

	order, err := a.Store.TrackOrder(orderNumber, emailOrWa)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": fiber.Map{"message": "Pesanan tidak ditemukan. Periksa nomor pesanan Anda.", "code": "not_found"},
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fiber.Map{"message": "Gagal melacak pesanan.", "code": "internal_error"},
		})
	}
	return c.JSON(order)
}

// ─── Admin Orders Management Handlers ─────────────────────────────────────────

// ListAdminOrders returns paginated orders with status filtering for the ERP table.
func (a *API) ListAdminOrders(c *fiber.Ctx) error {
	status := c.Query("status", "semua")
	search := c.Query("search", "")
	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 10)

	orders, total, err := a.Store.GetAdminOrders(status, search, page, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data": orders,
		"meta": fiber.Map{
			"total": total,
			"page":  page,
			"limit": limit,
		},
	})
}

// GetAdminOrder returns full details of a specific order for admin inspection.
func (a *API) GetAdminOrder(c *fiber.Ctx) error {
	order, err := a.Store.GetAdminOrder(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Order tidak ditemukan."})
	}
	return c.JSON(order)
}

// UpdateOrderStatus updates the lifecycle state of an order.
func (a *API) UpdateOrderStatus(c *fiber.Ctx) error {
	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid body"})
	}

	if err := a.Store.UpdateOrderStatus(c.Params("id"), req.Status); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// MarkOrderPaid marks an order as paid manually and auto-books Biteship shipment if enabled.
func (a *API) MarkOrderPaid(c *fiber.Ctx) error {
	cfg := config.Load()
	updated, err := a.Store.MarkOrderAsPaid(c.Params("id"), cfg.BiteshipAPIKey)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(updated)
}

// RetryOrderShipment re-triggers shipment booking on Biteship API for paid orders.
func (a *API) RetryOrderShipment(c *fiber.Ctx) error {
	cfg := config.Load()
	updated, err := a.Store.RetryShipmentBooking(c.Params("id"), cfg.BiteshipAPIKey)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": fmt.Sprintf("Gagal menerbitkan resi Biteship: %v", err),
		})
	}
	return c.JSON(updated)
}

// AttachOrderResi manually assigns a courier tracking number to an order.
func (a *API) AttachOrderResi(c *fiber.Ctx) error {
	var req struct {
		Courier    string `json:"courier"`
		ResiNumber string `json:"resiNumber"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid body"})
	}

	updated, err := a.Store.AttachCourierResi(c.Params("id"), req.Courier, req.ResiNumber)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(updated)
}

// ExportOrdersCSV exports all orders into a formatted CSV report.
func (a *API) ExportOrdersCSV(c *fiber.Ctx) error {
	csvData, err := a.Store.GenerateOrdersCSV()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=pesanan-saputrarajut-%s.csv", time.Now().Format("20060102-150405")))
	return c.Send(csvData)
}
