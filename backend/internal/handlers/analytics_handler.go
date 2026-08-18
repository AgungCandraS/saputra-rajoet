package handlers

import (
	"github.com/gofiber/fiber/v2"
)

// ─── Admin Analytics & Metrics Handlers ───────────────────────────────────────

// GetAdminStats returns high-level KPI dashboard metrics computed directly in PostgreSQL.
func (a *API) GetAdminStats(c *fiber.Ctx) error {
	stats, err := a.Store.GetAdminStats()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(stats)
}

// GetAdminAnalyticsOverview returns 30-day analytics summary, growth, and conversion rates.
func (a *API) GetAdminAnalyticsOverview(c *fiber.Ctx) error {
	overview, err := a.Store.GetAnalyticsOverview()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(overview)
}

// GetAdminAnalyticsSalesTimeSeries returns aggregated daily sales trends.
func (a *API) GetAdminAnalyticsSalesTimeSeries(c *fiber.Ctx) error {
	series, err := a.Store.GetSalesTimeSeries()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(series)
}

// GetAdminAnalyticsTopProducts returns ranking of best-selling products by quantity and revenue.
func (a *API) GetAdminAnalyticsTopProducts(c *fiber.Ctx) error {
	ranked, err := a.Store.GetTopProductsRanked()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(ranked)
}
