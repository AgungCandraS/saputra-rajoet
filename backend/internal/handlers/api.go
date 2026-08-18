package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/saputra-rajut/backend/internal/store"
)

// API encapsulates the application's HTTP handler methods and shared dependencies.
type API struct {
	Store store.Store
}

// NewAPI constructs an API instance with the given backing store.
func NewAPI(s store.Store) *API {
	return &API{Store: s}
}

// Health returns the service heartbeat status and UTC timestamp.
func (a *API) Health(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":    "ok",
		"service":   "saputra-rajut-api",
		"timestamp": time.Now().UTC(),
	})
}
