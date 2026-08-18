package handlers

import (
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/saputra-rajut/backend/internal/config"
	"github.com/saputra-rajut/backend/internal/domain"
	"github.com/saputra-rajut/backend/internal/payment"
	"github.com/saputra-rajut/backend/internal/shipping"
)

// ─── Midtrans Core API Webhooks ───────────────────────────────────────────────

// MidtransWebhookHealth returns the status and configuration metadata of the Midtrans webhook listener.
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

// MidtransWebhook processes asynchronous payment notifications from Midtrans.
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

// ─── Biteship Logistics Webhooks ──────────────────────────────────────────────

// BiteshipWebhookHealth returns the status and health metadata of the Biteship webhook listener.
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

// BiteshipWebhook processes real-time shipment status updates and courier checkpoint changes.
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
