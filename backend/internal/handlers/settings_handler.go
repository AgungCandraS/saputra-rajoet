package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/saputra-rajut/backend/internal/config"
	"github.com/saputra-rajut/backend/internal/domain"
)

// ─── Public & Admin Store Settings Handlers ───────────────────────────────────

// GetSettings retrieves public branding, contact numbers, and store metadata.
func (a *API) GetSettings(c *fiber.Ctx) error {
	settings, err := a.Store.GetStoreSettings()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(settings)
}

// UpdateSettings persists branding updates, WhatsApp contact info, and store configurations.
func (a *API) UpdateSettings(c *fiber.Ctx) error {
	var settings domain.StoreSettings
	if err := c.BodyParser(&settings); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format payload pengaturan tidak valid."})
	}
	if err := a.Store.UpdateStoreSettings(&settings); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(settings)
}

// GetGatewayStatus checks connection states of Midtrans Payment Gateway & Biteship Logistics.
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
