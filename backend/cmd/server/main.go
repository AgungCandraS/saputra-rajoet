package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/saputra-rajut/backend/internal/config"
	"github.com/saputra-rajut/backend/internal/domain"
	"github.com/saputra-rajut/backend/internal/handlers"
	"github.com/saputra-rajut/backend/internal/store"
)

func main() {
	// Load .env from backend/ or monorepo root (best-effort)
	_ = godotenv.Load()
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")
	_ = godotenv.Load(filepath.Join("backend", ".env"))

	cfg := config.Load()

	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout})

	gormCfg := &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Warn),
	}
	if cfg.Env == "development" {
		gormCfg.Logger = gormlogger.Default.LogMode(gormlogger.Info)
	}

	db, err := gorm.Open(postgres.Open(cfg.DBURL), gormCfg)
	if err != nil {
		log.Fatal().Err(err).Msg("gagal koneksi PostgreSQL — pastikan PostgreSQL service aktif dan konfigurasi database valid")
	}
	_ = db.Exec(`DO $$ BEGIN
		IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'discounts' AND column_name = 'id' AND data_type LIKE '%int%') THEN
			DROP TABLE IF EXISTS discounts CASCADE;
		END IF;
		IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'customers' AND column_name = 'id' AND data_type LIKE '%int%') THEN
			DROP TABLE IF EXISTS customers CASCADE;
		END IF;
		IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'wholesale_tiers') THEN
			BEGIN ALTER TABLE wholesale_tiers ALTER COLUMN min_qty DROP NOT NULL; EXCEPTION WHEN OTHERS THEN NULL; END;
			BEGIN ALTER TABLE wholesale_tiers ALTER COLUMN price_per_unit DROP NOT NULL; EXCEPTION WHEN OTHERS THEN NULL; END;
			BEGIN ALTER TABLE wholesale_tiers ALTER COLUMN discount_pct DROP NOT NULL; EXCEPTION WHEN OTHERS THEN NULL; END;
			UPDATE wholesale_tiers SET min_qty = 12 WHERE min_qty IS NULL;
			UPDATE wholesale_tiers SET price_per_unit = 0 WHERE price_per_unit IS NULL;
			UPDATE wholesale_tiers SET discount_pct = 0 WHERE discount_pct IS NULL;
		END IF;
		IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'orders') THEN
			BEGIN ALTER TABLE orders ALTER COLUMN subtotal DROP NOT NULL; EXCEPTION WHEN OTHERS THEN NULL; END;
			BEGIN ALTER TABLE orders ALTER COLUMN total DROP NOT NULL; EXCEPTION WHEN OTHERS THEN NULL; END;
			UPDATE orders SET subtotal = 0 WHERE subtotal IS NULL;
			UPDATE orders SET total = 0 WHERE total IS NULL;
		END IF;
		IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'order_items') THEN
			BEGIN ALTER TABLE order_items ALTER COLUMN price DROP NOT NULL; EXCEPTION WHEN OTHERS THEN NULL; END;
			BEGIN ALTER TABLE order_items ALTER COLUMN subtotal DROP NOT NULL; EXCEPTION WHEN OTHERS THEN NULL; END;
			UPDATE order_items SET price = 0 WHERE price IS NULL;
			UPDATE order_items SET subtotal = 0 WHERE subtotal IS NULL;
		END IF;
	END $$;`).Error

	if err := db.AutoMigrate(
		&domain.Product{},
		&domain.ProductVariant{},
		&domain.ProductImage{},
		&domain.Category{},
		&domain.WholesaleTier{},
		&domain.WholesaleEligibleProduct{},
		&domain.Customer{},
		&domain.CustomerAddress{},
		&domain.Order{},
		&domain.OrderItem{},
		&domain.OrderStatusHistory{},
		&domain.Discount{},
		&domain.AdminUser{},
		&domain.Setting{},
		&domain.ShippingRate{},
		&domain.ContactMessage{},
		&domain.Reseller{},
		&domain.WholesaleOrder{},
		&domain.WholesaleOrderItem{},
		&domain.Payment{},
		&domain.DiscountEvent{},
	); err != nil {
		log.Fatal().Err(err).Msg("AutoMigrate gagal")
	}

	dataDir := resolveDataDir(cfg.DataDir)
	pgStore := store.NewPostgresStore(db, dataDir)

	if err := pgStore.SeedIfEmpty(); err != nil {
		log.Error().Err(err).Msg("seed gagal (server tetap jalan)")
	}

	app := fiber.New(fiber.Config{
		AppName:      "Saputra Rajut API",
		ErrorHandler: fiberErrorHandler,
		BodyLimit:    15 * 1024 * 1024, // 15MB limit for image uploads
	})
	app.Use(recover.New())
	app.Use(logger.New())

	// Security Headers Middleware
	app.Use(func(c *fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "SAMEORIGIN")
		c.Set("X-XSS-Protection", "1; mode=block")
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		return c.Next()
	})

	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOriginsCSV,
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-Requested-With",
		AllowCredentials: true,
	}))

	// Ensure uploads directory exists and serve statically
	_ = os.MkdirAll("./uploads", 0755)
	app.Static("/uploads", "./uploads")

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message":       "🧶 Saputra Rajut API Server is running.",
			"status":        "ok",
			"frontend_url":  "http://localhost:3000",
			"health":        "http://localhost:8080/health",
			"documentation": "http://localhost:8080/api/products",
		})
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "saputra-rajut-api"})
	})

	api := app.Group("/api")
	handlers.SetupRoutes(api, pgStore)

	addr := ":" + cfg.Port
	fmt.Printf("🧶 Saputra Rajut API listening on http://localhost%s\n", addr)
	fmt.Printf("   env      : %s\n", cfg.Env)
	fmt.Printf("   data dir : %s\n", dataDir)
	fmt.Printf("   cors     : %s\n", cfg.CORSOriginsCSV)
	log.Fatal().Err(app.Listen(addr)).Msg("server stopped")
}

func resolveDataDir(configured string) string {
	candidates := []string{configured, "data", "backend/data", filepath.Join("..", "data")}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			return c
		}
	}
	return configured
}

func fiberErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}
	return c.Status(code).JSON(fiber.Map{
		"error": fiber.Map{
			"message": err.Error(),
			"code":    "internal_error",
		},
	})
}
