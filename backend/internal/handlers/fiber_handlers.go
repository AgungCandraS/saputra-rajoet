package handlers

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/saputra-rajut/backend/internal/config"
	"github.com/saputra-rajut/backend/internal/domain"
	"github.com/saputra-rajut/backend/internal/payment"
	"github.com/saputra-rajut/backend/internal/shipping"
	"github.com/saputra-rajut/backend/internal/store"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type API struct {
	Store store.Store
}

func NewAPI(s store.Store) *API {
	return &API{Store: s}
}

func (a *API) Health(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok", "service": "saputra-rajut-api", "timestamp": time.Now().UTC()})
}

// ─── Products Handlers ───────────────────────────────────────────────────────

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

func (a *API) FeaturedProducts(c *fiber.Ctx) error {
	products, err := a.Store.GetFeaturedProducts()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fiber.Map{"message": "Gagal memuat produk unggulan.", "code": "internal_error"},
		})
	}
	return c.JSON(products)
}

func (a *API) ListCategories(c *fiber.Ctx) error {
	categories, err := a.Store.GetCategories()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fiber.Map{"message": "Gagal memuat kategori.", "code": "internal_error"},
		})
	}
	return c.JSON(categories)
}

// ─── Wholesale Handlers ──────────────────────────────────────────────────────

func (a *API) ListWholesale(c *fiber.Ctx) error {
	tiers, err := a.Store.GetWholesaleTiers()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fiber.Map{"message": "Gagal memuat paket grosir.", "code": "internal_error"},
		})
	}
	return c.JSON(tiers)
}

func (a *API) CalculateWholesalePrice(c *fiber.Ctx) error {
	var req domain.WholesalePriceCalculationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	resp, err := a.Store.CalculateWholesalePrice(req.ProductID, req.Quantity)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(resp)
}

// ─── Discounts / Vouchers ────────────────────────────────────────────────────

func (a *API) ValidateDiscount(c *fiber.Ctx) error {
	var req domain.ValidateVoucherRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	resp, err := a.Store.ValidateVoucher(req.Code, req.Subtotal)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(resp)
}

// ─── Shipping Rates ──────────────────────────────────────────────────────────

func (a *API) GetShippingRates(c *fiber.Ctx) error {
	cfg := config.Load()
	origin := c.Query("origin", "Bandung")
	destination := c.Query("destination", c.Query("city", "Bandung"))
	weight := c.QueryInt("weight", 1000)

	rates, err := shipping.GetShippingRates(origin, destination, weight, cfg.BiteshipAPIKey)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(rates)
}

// ─── Orders & Tracking ───────────────────────────────────────────────────────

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
	methodLower := strings.ToLower(created.PaymentMethod)
	paymentType := created.PaymentDetails.PaymentType
	if paymentType == "" {
		if strings.Contains(methodLower, "mandiri") {
			paymentType = "echannel"
		} else if strings.Contains(methodLower, "gopay") {
			paymentType = "gopay"
		} else if strings.Contains(methodLower, "shopeepay") {
			paymentType = "shopeepay"
		} else if strings.Contains(methodLower, "qris") {
			paymentType = "qris"
		} else if strings.Contains(methodLower, "card") || strings.Contains(methodLower, "kredit") || strings.Contains(methodLower, "credit") {
			paymentType = "credit_card"
		} else if strings.Contains(methodLower, "va") || strings.Contains(methodLower, "virtual") || strings.Contains(methodLower, "transfer") || strings.Contains(methodLower, "bank") || strings.Contains(methodLower, "midtrans") {
			paymentType = "bank_transfer"
		}
	}

	if paymentType != "" && !strings.Contains(methodLower, "cod") && !strings.Contains(methodLower, "manual") {
		cfg := config.Load()
		details, err := payment.ChargeMidtrans(created, paymentType, &created.PaymentDetails, cfg)
		if err != nil {
			fmt.Printf("\n[MIDTRANS ERROR] Gagal memproses charge: %v\n\n", err)
			// Return clear error to buyer instead of leaving order hanging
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

func (a *API) GetSettings(c *fiber.Ctx) error {
	settings, err := a.Store.GetStoreSettings()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(settings)
}

// ─── Admin Authentication ────────────────────────────────────────────────────

func (a *API) AdminLogin(c *fiber.Ctx) error {
	var req struct {
		Email      string `json:"email"`
		Password   string `json:"password"`
		RememberMe bool   `json:"rememberMe"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format permintaan tidak valid."})
	}

	admin, err := a.Store.GetAdminByEmail(req.Email)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Email atau kata sandi tidak valid.",
		})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Email atau kata sandi tidak valid.",
		})
	}

	// Generate JWT Token
	cfg := config.Load()
	secret := []byte(cfg.JWTSecret)
	if len(secret) == 0 {
		secret = []byte("saputra-rajut-dev-secret-change-me")
	}

	ttl := 24 * time.Hour
	if req.RememberMe {
		ttl = 30 * 24 * time.Hour
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":   admin.ID,
		"email": admin.Email,
		"name":  admin.Name,
		"role":  admin.Role,
		"exp":   time.Now().Add(ttl).Unix(),
	})

	tokenString, err := token.SignedString(secret)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal menerbitkan sesi token."})
	}

	return c.JSON(fiber.Map{
		"token": tokenString,
		"email": admin.Email,
		"name":  admin.Name,
		"role":  admin.Role,
	})
}

func (a *API) AdminMe(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthenticated"})
	}

	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
	cfg := config.Load()
	secret := []byte(cfg.JWTSecret)
	if len(secret) == 0 {
		secret = []byte("saputra-rajut-dev-secret-change-me")
	}

	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		return secret, nil
	})
	if err != nil || !token.Valid {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Sesi kedaluwarsa atau token tidak valid."})
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid claims"})
	}

	return c.JSON(fiber.Map{
		"id":    claims["sub"],
		"email": claims["email"],
		"name":  claims["name"],
		"role":  claims["role"],
	})
}

// ─── Admin Orders Handlers ───────────────────────────────────────────────────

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

func (a *API) GetAdminOrder(c *fiber.Ctx) error {
	order, err := a.Store.GetAdminOrder(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Order tidak ditemukan."})
	}
	return c.JSON(order)
}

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

func (a *API) MarkOrderPaid(c *fiber.Ctx) error {
	cfg := config.Load()
	updated, err := a.Store.MarkOrderAsPaid(c.Params("id"), cfg.BiteshipAPIKey)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(updated)
}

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

func (a *API) GetBiteshipOrderLive(c *fiber.Ctx) error {
	cfg := config.Load()
	orderID := c.Params("id")
	order, err := a.Store.GetAdminOrder(orderID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Order tidak ditemukan."})
	}

	if order.BiteshipOrderID != "" {
		res, err := shipping.GetBiteshipOrder(order.BiteshipOrderID, cfg.BiteshipAPIKey)
		if err == nil && res != nil {
			return c.JSON(res)
		}
	}

	trackingKey := order.BiteshipTrackingID
	if trackingKey == "" {
		trackingKey = order.BiteshipWaybillID
	}
	if trackingKey == "" {
		trackingKey = order.ResiNumber
	}

	if trackingKey != "" {
		res, err := shipping.GetBiteshipTracking(trackingKey, order.Courier, cfg.BiteshipAPIKey)
		if err == nil && res != nil {
			return c.JSON(res)
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
		"error": "Belum ada informasi tracking Biteship untuk pesanan ini.",
	})
}

func (a *API) CancelBiteshipShipment(c *fiber.Ctx) error {
	cfg := config.Load()
	orderID := c.Params("id")
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.BodyParser(&req)

	order, err := a.Store.GetAdminOrder(orderID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Order tidak ditemukan."})
	}

	if order.BiteshipOrderID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Pesanan tidak memiliki ID Biteship aktif."})
	}

	res, err := shipping.CancelBiteshipOrder(order.BiteshipOrderID, req.Reason, cfg.BiteshipAPIKey)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("Gagal membatalkan pengiriman Biteship: %v", err)})
	}

	_, _ = a.Store.UpdateShipmentTrackingStatus(order.OrderNumber, "cancelled", order.ResiNumber, fmt.Sprintf("Pengiriman Biteship dibatalkan admin: %s", req.Reason))

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Pengiriman Biteship berhasil dibatalkan.",
		"data":    res,
	})
}

func (a *API) PublicTrackShipment(c *fiber.Ctx) error {
	cfg := config.Load()
	waybill := strings.TrimSpace(c.Params("waybill"))
	courier := c.Query("courier", "")

	if waybill == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Nomor resi / waybill harus diisi."})
	}

	// 1. Direct Biteship Tracking API query
	res, err := shipping.GetBiteshipTracking(waybill, courier, cfg.BiteshipAPIKey)
	if err == nil && res != nil && (len(res.History) > 0 || res.Success) {
		return c.JSON(res)
	}

	// 2. Lookup by Order Number / Resi Number in DB to fetch Biteship Order Details
	order, dbErr := a.Store.GetAdminOrder(waybill)
	if dbErr == nil && order != nil {
		if order.BiteshipOrderID != "" {
			biteshipOrder, bErr := shipping.GetBiteshipOrder(order.BiteshipOrderID, cfg.BiteshipAPIKey)
			if bErr == nil && biteshipOrder != nil && len(biteshipOrder.Courier.History) > 0 {
				return c.JSON(biteshipOrder)
			}
		}

		// Fallback construct tracking response from local order status histories
		history := make([]shipping.BiteshipTrackingCheckpoint, 0)
		for _, h := range order.StatusHistory {
			history = append(history, shipping.BiteshipTrackingCheckpoint{
				Note:      h.Note,
				Status:    string(h.Status),
				UpdatedAt: h.OccurredAt.Format(time.RFC3339),
			})
		}
		if len(history) == 0 {
			history = append(history, shipping.BiteshipTrackingCheckpoint{
				Note:      fmt.Sprintf("Pesanan #%s sedang dipersiapkan oleh pihak pengirim.", order.OrderNumber),
				Status:    string(order.Status),
				UpdatedAt: order.UpdatedAt.Format(time.RFC3339),
			})
		}

		trackingRes := &shipping.BiteshipTrackingResponse{
			Success:   true,
			Message:   "Shipment tracking retrieved successfully",
			Object:    "tracking",
			ID:        order.BiteshipOrderID,
			WaybillID: order.TrackingNumber,
			Status:    strings.ToLower(string(order.Status)),
			Link:      fmt.Sprintf("https://biteship.com/track/%s", order.TrackingNumber),
			Courier: map[string]interface{}{
				"company":     order.Courier,
				"name":        order.Courier,
				"tracking_id": order.TrackingNumber,
				"waybill_id":  order.TrackingNumber,
				"history":     history,
			},
			History: history,
		}

		return c.JSON(trackingRes)
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
		"error": "Data pelacakan belum ditemukan di sistem ekspedisi.",
	})
}

// ─── Admin Products Handlers ─────────────────────────────────────────────────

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

func (a *API) SaveProduct(c *fiber.Ctx) error {
	var prod domain.Product
	if err := c.BodyParser(&prod); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid product data"})
	}

	if err := a.Store.SaveProduct(&prod); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(prod)
}

func (a *API) UpdateProduct(c *fiber.Ctx) error {
	var prod domain.Product
	if err := c.BodyParser(&prod); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid product data"})
	}

	id := c.Params("id")
	if err := a.Store.UpdateProduct(id, &prod); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(prod)
}

func (a *API) DeleteProduct(c *fiber.Ctx) error {
	if err := a.Store.DeleteProduct(c.Params("id")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

func (a *API) BulkStockProduct(c *fiber.Ctx) error {
	var req struct {
		IDs   []string `json:"ids"`
		Delta int      `json:"delta"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid body"})
	}
	if err := a.Store.BulkUpdateStock(req.IDs, req.Delta); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

func (a *API) BulkStatusProduct(c *fiber.Ctx) error {
	var req struct {
		IDs    []string `json:"ids"`
		Status string   `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid body"})
	}
	if err := a.Store.BulkUpdateStatus(req.IDs, req.Status); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

func (a *API) BulkDeleteProduct(c *fiber.Ctx) error {
	var req struct {
		IDs []string `json:"ids"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid body"})
	}
	if err := a.Store.BulkDeleteProducts(req.IDs); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// ─── Admin Customers Handlers ────────────────────────────────────────────────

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

func (a *API) GetCustomer(c *fiber.Ctx) error {
	customer, err := a.Store.GetCustomerByID(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Pelanggan tidak ditemukan."})
	}
	return c.JSON(customer)
}

func (a *API) SaveCustomer(c *fiber.Ctx) error {
	var cust domain.Customer
	if err := c.BodyParser(&cust); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid body"})
	}
	if err := a.Store.CreateCustomer(&cust); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(cust)
}

func (a *API) UpdateCustomer(c *fiber.Ctx) error {
	var cust domain.Customer
	if err := c.BodyParser(&cust); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid body"})
	}
	id := c.Params("id")
	if err := a.Store.UpdateCustomer(id, &cust); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(cust)
}

// ─── Admin Discounts Handlers ────────────────────────────────────────────────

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

func (a *API) SaveDiscount(c *fiber.Ctx) error {
	var d domain.Discount
	if err := c.BodyParser(&d); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid discount data"})
	}
	if err := a.Store.CreateDiscount(&d); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(d)
}

func (a *API) UpdateDiscount(c *fiber.Ctx) error {
	var d domain.Discount
	if err := c.BodyParser(&d); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid discount data"})
	}
	id := c.Params("id")
	if err := a.Store.UpdateDiscount(id, &d); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(d)
}

func (a *API) DeleteDiscount(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := a.Store.DeleteDiscount(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// ─── Admin Wholesale & Settings ──────────────────────────────────────────────

func (a *API) UpdateWholesaleTier(c *fiber.Ctx) error {
	var tier domain.WholesaleTier
	if err := c.BodyParser(&tier); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid body"})
	}
	id := c.Params("id")
	if err := a.Store.UpdateWholesaleTier(id, &tier); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(tier)
}

func (a *API) GetWholesaleEligibleProducts(c *fiber.Ctx) error {
	eligible, err := a.Store.GetWholesaleEligibleProducts()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(eligible)
}

func (a *API) UpdateWholesaleEligibleProducts(c *fiber.Ctx) error {
	var req struct {
		TierID     string   `json:"tierId"`
		ProductIDs []string `json:"productIds"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid body"})
	}
	if err := a.Store.UpdateWholesaleEligibleProducts(req.ProductIDs, req.TierID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

func (a *API) UpdateSettings(c *fiber.Ctx) error {
	var settings domain.StoreSettings
	if err := c.BodyParser(&settings); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid body"})
	}
	if err := a.Store.UpdateStoreSettings(&settings); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(settings)
}

// ─── Admin Analytics & Reports ───────────────────────────────────────────────

func (a *API) GetAdminStats(c *fiber.Ctx) error {
	stats, err := a.Store.GetAdminStats()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(stats)
}

func (a *API) GetAdminAnalyticsOverview(c *fiber.Ctx) error {
	overview, err := a.Store.GetAnalyticsOverview()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(overview)
}

func (a *API) GetAdminAnalyticsSalesTimeSeries(c *fiber.Ctx) error {
	series, err := a.Store.GetSalesTimeSeries()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(series)
}

func (a *API) GetAdminAnalyticsTopProducts(c *fiber.Ctx) error {
	ranked, err := a.Store.GetTopProductsRanked()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(ranked)
}

func (a *API) ExportOrdersCSV(c *fiber.Ctx) error {
	csvData, err := a.Store.GenerateOrdersCSV()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=pesanan-saputrarajut-%s.csv", time.Now().Format("20060102-150405")))
	return c.Send(csvData)
}

// ─── Webhooks & Gateway Status ──────────────────────────────────────────────

func (a *API) GetGatewayStatus(c *fiber.Ctx) error {
	cfg := config.Load()
	midtransConnected := cfg.MidtransServerKey != "" && cfg.MidtransServerKey != "your_midtrans_server_key_here"
	statusText := "Belum Dikonfigurasi"
	if midtransConnected {
		if cfg.MidtransIsProduction {
			statusText = "Terhubung (Production)"
		} else {
			statusText = "Terhubung (Sandbox / Development)"
		}
	}

	biteshipConnected := cfg.BiteshipAPIKey != "" && cfg.BiteshipAPIKey != "biteship_test_key_placeholder"
	shippingStatus := "Terhubung (Tarif Internal)"
	if biteshipConnected {
		shippingStatus = "Terhubung (Biteship API)"
	}

	return c.JSON(fiber.Map{
		"paymentGateway": fiber.Map{
			"provider":      "Midtrans",
			"connected":     midtransConnected,
			"isProduction":  cfg.MidtransIsProduction,
			"statusDisplay": statusText,
		},
		"shippingGateway": fiber.Map{
			"provider":      "Biteship / Ekspedisi",
			"connected":     true,
			"statusDisplay": shippingStatus,
		},
	})
}

func (a *API) MidtransWebhookHealth(c *fiber.Ctx) error {
	cfg := config.Load()
	keyStatus := "configured"
	if cfg.MidtransServerKey == "" || cfg.MidtransServerKey == "your_midtrans_server_key_here" {
		keyStatus = "missing"
	}
	return c.JSON(fiber.Map{
		"status":           "active",
		"provider":         "Midtrans Indonesia",
		"server_key":       keyStatus,
		"is_production":    cfg.MidtransIsProduction,
		"endpoint":         "/api/webhooks/midtrans",
		"message":          "Webhook listener siap menerima notifikasi Core API dari Midtrans.",
		"supported_events": []string{"capture", "settlement", "pending", "deny", "cancel", "expire"},
	})
}

func (a *API) MidtransWebhook(c *fiber.Ctx) error {
	cfg := config.Load()

	// 1. Parse Midtrans Notification Payload
	var payload payment.MidtransNotificationPayload
	if err := c.BodyParser(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Format payload webhook tidak valid.",
		})
	}

	fmt.Printf("\n[MIDTRANS NOTIFICATION] OrderID: %s | Status: %s | Fraud: %s | GrossAmount: %s | PaymentType: %s\n",
		payload.OrderID, payload.TransactionStatus, payload.FraudStatus, payload.GrossAmount, payload.PaymentType)

	if payload.OrderID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "order_id tidak ditemukan dalam payload notifikasi.",
		})
	}

	// 2. Verify Signature
	if cfg.MidtransServerKey != "" && cfg.MidtransServerKey != "your_midtrans_server_key_here" {
		if !payment.VerifyMidtransSignature(payload.OrderID, payload.StatusCode, payload.GrossAmount, cfg.MidtransServerKey, payload.SignatureKey) {
			fmt.Printf("[MIDTRANS WARNING] Signature verification failed for order_id: %s\n", payload.OrderID)
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid signature_key verification.",
			})
		}
	}

	// 3. Find Order in Store
	order, err := a.Store.GetOrderByNumber(payload.OrderID)
	if err != nil || order == nil {
		// Return 200 OK so Midtrans doesn't keep hammering retries for unknown test IDs
		fmt.Printf("[MIDTRANS INFO] Pesanan %s tidak ditemukan di database. Webhook diabaikan.\n", payload.OrderID)
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":   "ignored",
			"message":  fmt.Sprintf("Pesanan dengan order_id %s tidak ditemukan di database.", payload.OrderID),
			"order_id": payload.OrderID,
		})
	}

	// 4. Parse Webhook Notification per payment method
	parsed := payment.ParseWebhookNotification(payload)

	order.MidtransTransactionID = payload.TransactionID
	order.TransactionStatus = payload.TransactionStatus
	if parsed.PaymentMethodTitle != "" {
		order.PaymentMethod = parsed.PaymentMethodTitle
	}

	// Merge Payment Details (preserve existing fields if webhook is minimal)
	if parsed.PaymentDetails.PaymentType != "" {
		order.PaymentDetails.PaymentType = parsed.PaymentDetails.PaymentType
	}
	if parsed.PaymentDetails.Bank != "" {
		order.PaymentDetails.Bank = parsed.PaymentDetails.Bank
	}
	if parsed.PaymentDetails.VANumber != "" {
		order.PaymentDetails.VANumber = parsed.PaymentDetails.VANumber
	}
	if parsed.PaymentDetails.BillKey != "" {
		order.PaymentDetails.BillKey = parsed.PaymentDetails.BillKey
	}
	if parsed.PaymentDetails.BillerCode != "" {
		order.PaymentDetails.BillerCode = parsed.PaymentDetails.BillerCode
	}
	if parsed.PaymentDetails.MaskedCard != "" {
		order.PaymentDetails.MaskedCard = parsed.PaymentDetails.MaskedCard
	}

	// 5. Handle Status: PAID (Settlement / Capture+Accept)
	if parsed.IsPaid {
		// Idempotency check: if already marked paid and has resi, return 200 OK without re-generating resi
		if order.PaymentStatus == "paid" && order.ResiNumber != "" {
			fmt.Printf("[MIDTRANS INFO] Pesanan %s sudah berstatus paid dan memiliki resi. Melewati duplikasi resi.\n", order.OrderNumber)
			return c.JSON(fiber.Map{
				"status":       "already_paid",
				"order_number": order.OrderNumber,
				"resi_number":  order.ResiNumber,
				"message":      "Pesanan sudah lunas sebelumnya (idempotent).",
			})
		}

		now := time.Now()
		order.Payment = domain.PaymentObject{
			Method:        order.PaymentMethod,
			Status:        "paid",
			TransactionID: payload.TransactionID,
			PaidAt:        &now,
		}

		// Persist payment details & method before triggering auto-resi
		_ = a.Store.UpdateOrder(order.ID, order)

		// Mark order as paid & auto-generate courier tracking resi via Biteship
		updatedOrder, err := a.Store.MarkOrderAsPaid(order.ID, cfg.BiteshipAPIKey)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": fmt.Sprintf("Gagal memperbarui status pembayaran: %v", err),
			})
		}

		fmt.Printf("[MIDTRANS SUCCESS] Pesanan %s (%s) berhasil diverifikasi lunas. Resi otomatis: %s\n",
			updatedOrder.OrderNumber, updatedOrder.PaymentMethod, updatedOrder.ResiNumber)

		return c.JSON(fiber.Map{
			"status":         "success",
			"order_number":   updatedOrder.OrderNumber,
			"order_status":   updatedOrder.Status,
			"payment_method": updatedOrder.PaymentMethod,
			"resi_number":    updatedOrder.ResiNumber,
			"message":        "Pembayaran berhasil diverifikasi oleh Midtrans dan resi otomatis diterbitkan.",
		})
	}

	// 6. Handle Status: PENDING / CHALLENGED
	if parsed.IsPending {
		order.PaymentStatus = "unpaid"
		_ = a.Store.UpdateOrder(order.ID, order)
		return c.JSON(fiber.Map{
			"status":       "pending",
			"order_number": order.OrderNumber,
			"message":      "Menunggu penyelesaian pembayaran oleh pelanggan.",
		})
	}

	// 7. Handle Status: FAILED / DENIED / CANCELLED / EXPIRED
	if parsed.IsFailed {
		statusLower := strings.ToLower(payload.TransactionStatus)
		order.PaymentStatus = statusLower
		_ = a.Store.UpdateOrder(order.ID, order)
		_ = a.Store.UpdateOrderStatus(order.ID, string(domain.StatusDibatalkan))
		return c.JSON(fiber.Map{
			"status":         statusLower,
			"order_number":   order.OrderNumber,
			"failure_reason": parsed.FailureReason,
			"message":        fmt.Sprintf("Transaksi Midtrans tidak berhasil (%s). Pesanan dibatalkan.", statusLower),
		})
	}

	_ = a.Store.UpdateOrder(order.ID, order)
	return c.JSON(fiber.Map{
		"status":             "received",
		"transaction_status": payload.TransactionStatus,
		"order_id":           payload.OrderID,
	})
}

// ─── Biteship Webhook Handler ───────────────────────────────────────────────

func (a *API) BiteshipWebhookHealth(c *fiber.Ctx) error {
	cfg := config.Load()
	keyStatus := "configured"
	if cfg.BiteshipAPIKey == "" || cfg.BiteshipAPIKey == "biteship_test_key_placeholder" {
		keyStatus = "missing"
	}
	return c.JSON(fiber.Map{
		"status":           "active",
		"provider":         "Biteship Logistics",
		"api_key":          keyStatus,
		"endpoint":         "/api/webhooks/biteship",
		"message":          "Webhook listener siap menerima notifikasi tracking shipment dari Biteship.",
		"supported_events": []string{"order.status", "order.waybill_id", "order.price"},
	})
}

func (a *API) BiteshipWebhook(c *fiber.Ctx) error {
	cfg := config.Load()

	// 1. Verify Webhook Authenticity using configured Headers Signature Key & Secret
	headers := c.GetReqHeaders()
	flatHeaders := make(map[string]string, len(headers))
	for k, v := range headers {
		if len(v) > 0 {
			flatHeaders[k] = v[0]
		}
	}

	if !shipping.VerifyBiteshipWebhook(flatHeaders, cfg.BiteshipWebhookToken) {
		fmt.Printf("[BITESHIP WARNING] Webhook signature verification failed for incoming request\n")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Autentikasi webhook Biteship gagal. Header signature tidak cocok.",
		})
	}

	// 2. Parse Biteship Webhook Notification Payload
	var payload shipping.BiteshipWebhookPayload
	if err := c.BodyParser(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Format payload webhook Biteship tidak valid.",
		})
	}

	fmt.Printf("\n[BITESHIP NOTIFICATION] Event: %s | OrderID: %s | Status: %s | Waybill: %s | Courier: %s\n",
		payload.Event, payload.OrderID, payload.Status, payload.CourierWaybillID, payload.CourierCompany)

	if payload.OrderID == "" && payload.CourierTrackingID == "" && payload.CourierWaybillID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Order ID / Tracking ID tidak ditemukan dalam payload.",
		})
	}

	searchKey := payload.OrderID
	if searchKey == "" {
		searchKey = payload.CourierWaybillID
	}
	if searchKey == "" {
		searchKey = payload.CourierTrackingID
	}

	updatedOrder, err := a.Store.UpdateShipmentTrackingStatus(searchKey, payload.Status, payload.CourierWaybillID, payload.Note)
	if err != nil {
		fmt.Printf("[BITESHIP WARNING] Update tracking status failed: %v\n", err)
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  "ignored",
			"message": fmt.Sprintf("Pesanan tidak ditemukan atau tidak diperbarui: %v", err),
		})
	}

	fmt.Printf("[BITESHIP SUCCESS] Status pesanan %s berhasil diperbarui ke: %s (PickupStatus: %s)\n",
		updatedOrder.OrderNumber, updatedOrder.Status, updatedOrder.PickupStatus)

	return c.JSON(fiber.Map{
		"status":        "success",
		"order_number":  updatedOrder.OrderNumber,
		"order_status":  updatedOrder.Status,
		"pickup_status": updatedOrder.PickupStatus,
		"resi_number":   updatedOrder.ResiNumber,
		"message":       "Status pengiriman Biteship berhasil diperbarui.",
	})
}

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

func (a *API) UpdateResellerStatus(c *fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if err := a.Store.UpdateResellerStatus(id, req.Status); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"status": "success", "message": "Status reseller berhasil diperbarui."})
}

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

func (a *API) GetAdminWholesaleOrder(c *fiber.Ctx) error {
	id := c.Params("id")
	order, err := a.Store.GetWholesaleOrder(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Pesanan grosir tidak ditemukan"})
	}
	return c.JSON(order)
}

func (a *API) UpdateWholesaleOrderStatus(c *fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if err := a.Store.UpdateWholesaleOrderStatus(id, req.Status); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"status": "success", "message": "Status pesanan grosir berhasil diperbarui."})
}

// ─── Route Setup ─────────────────────────────────────────────────────────────

func SetupRoutes(router fiber.Router, s store.Store) {
	api := NewAPI(s)

	router.Get("/health", api.Health)

	// Public Storefront APIs
	router.Get("/products", api.ListProducts)
	router.Get("/products/featured", api.FeaturedProducts)
	router.Get("/products/:slug", api.GetProductBySlug)
	router.Get("/categories", api.ListCategories)
	router.Get("/wholesale", api.ListWholesale)
	router.Get("/wholesale/tiers", api.ListWholesale)
	router.Post("/wholesale/calculate-price", api.CalculateWholesalePrice)
	router.Post("/discounts/validate", api.ValidateDiscount)
	router.Get("/shipping/rates", api.GetShippingRates)
	router.Get("/shipping/track/:waybill", api.PublicTrackShipment)
	router.Get("/orders/track", api.TrackOrder)
	router.Post("/orders/track", api.TrackOrder)
	router.Post("/orders", api.CreateOrder)
	router.Post("/contact", api.SubmitContact)
	router.Get("/settings", api.GetSettings)

	// Admin Auth
	router.Post("/admin/auth/login", api.AdminLogin)
	router.Get("/admin/auth/me", api.AdminMe)

	// Admin Dashboard & Analytics
	router.Get("/admin/stats", api.GetAdminStats)
	router.Get("/admin/analytics/overview", api.GetAdminAnalyticsOverview)
	router.Get("/admin/analytics/sales-timeseries", api.GetAdminAnalyticsSalesTimeSeries)
	router.Get("/admin/analytics/top-products", api.GetAdminAnalyticsTopProducts)
	router.Get("/admin/reports/export-csv", api.ExportOrdersCSV)
	router.Get("/admin/orders/export-csv", api.ExportOrdersCSV)

	// Admin Orders
	router.Get("/admin/orders", api.ListAdminOrders)
	router.Get("/admin/orders/:id", api.GetAdminOrder)
	router.Get("/admin/orders/:id/biteship", api.GetBiteshipOrderLive)
	router.Post("/admin/orders/:id/biteship/cancel", api.CancelBiteshipShipment)
	router.Put("/admin/orders/:id/status", api.UpdateOrderStatus)
	router.Post("/admin/orders/:id/mark-paid", api.MarkOrderPaid)
	router.Post("/admin/orders/:id/retry-shipment", api.RetryOrderShipment)
	router.Post("/admin/orders/:id/attach-resi", api.AttachOrderResi)

	// Admin Products
	router.Get("/admin/products", api.ListAdminProducts)
	router.Post("/admin/products", api.SaveProduct)
	router.Put("/admin/products/:id", api.UpdateProduct)
	router.Delete("/admin/products/:id", api.DeleteProduct)
	router.Post("/admin/products/bulk-stock", api.BulkStockProduct)
	router.Post("/admin/products/bulk-status", api.BulkStatusProduct)
	router.Post("/admin/products/bulk-delete", api.BulkDeleteProduct)

	// Admin Customers
	router.Get("/admin/customers", api.ListCustomers)
	router.Get("/admin/customers/:id", api.GetCustomer)
	router.Post("/admin/customers", api.SaveCustomer)
	router.Put("/admin/customers/:id", api.UpdateCustomer)

	// Admin Discounts
	router.Get("/admin/discounts", api.ListDiscounts)
	router.Post("/admin/discounts", api.SaveDiscount)
	router.Put("/admin/discounts/:id", api.UpdateDiscount)
	router.Delete("/admin/discounts/:id", api.DeleteDiscount)

	// Admin Wholesale & Settings
	router.Put("/admin/wholesale/tiers/:id", api.UpdateWholesaleTier)
	router.Get("/admin/wholesale/eligible-products", api.GetWholesaleEligibleProducts)
	router.Put("/admin/wholesale/eligible-products", api.UpdateWholesaleEligibleProducts)
	router.Get("/admin/wholesale/orders", api.ListAdminWholesaleOrders)
	router.Get("/admin/wholesale/orders/:id", api.GetAdminWholesaleOrder)
	router.Put("/admin/wholesale/orders/:id/status", api.UpdateWholesaleOrderStatus)
	router.Get("/admin/resellers/orders", api.ListAdminWholesaleOrders)
	router.Get("/admin/resellers/orders/:id", api.GetAdminWholesaleOrder)
	router.Put("/admin/resellers/orders/:id/status", api.UpdateWholesaleOrderStatus)
	router.Get("/admin/gateway-status", api.GetGatewayStatus)
	router.Put("/admin/settings", api.UpdateSettings)

	// Resellers & Webhooks
	router.Get("/admin/resellers", api.ListResellers)
	router.Put("/admin/resellers/:id/status", api.UpdateResellerStatus)
	router.Get("/webhooks/midtrans", api.MidtransWebhookHealth)
	router.Post("/webhooks/midtrans", api.MidtransWebhook)
	router.Get("/webhooks/biteship", api.BiteshipWebhookHealth)
	router.Post("/webhooks/biteship", api.BiteshipWebhook)
}
