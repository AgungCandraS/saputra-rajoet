package handlers

import (
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/saputra-rajut/backend/internal/config"
	"github.com/saputra-rajut/backend/internal/shipping"
)

// ─── Public Shipping Rate & Tracking Handlers ─────────────────────────────────

// GetShippingRates calculates courier shipping costs across available delivery options.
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

// PublicTrackShipment queries Biteship tracking API or resolves tracking via database.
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

// ─── Admin Biteship Courier Controls ──────────────────────────────────────────

// GetBiteshipOrderLive fetches real-time Biteship order tracking checkpoints for an order.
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

// CancelBiteshipShipment cancels an ongoing Biteship order dispatch.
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
