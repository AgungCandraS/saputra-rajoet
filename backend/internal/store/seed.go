package store

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/saputra-rajut/backend/internal/domain"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// SeedDatabase inserts essential baseline accounts and configurations into PostgreSQL.
// It creates baseline accounts and settings only if they do not exist yet.
func (s *PostgresStore) SeedDatabase() error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 1. Seed Primary Admin User (Full Master Access)
		var mainAdmin domain.AdminUser
		if err := tx.Where("LOWER(email) = ?", "admin@saputrarajut.id").First(&mainAdmin).Error; err != nil {
			hashedPw, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
			if err != nil {
				return fmt.Errorf("failed to hash admin password: %w", err)
			}
			admin := domain.AdminUser{
				ID:           "adm-" + uuid.NewString()[:8],
				Name:         "Administrator",
				Email:        "admin@saputrarajut.id",
				PasswordHash: string(hashedPw),
				Role:         "admin",
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			}
			if err := tx.Create(&admin).Error; err != nil {
				return fmt.Errorf("failed to create seed admin: %w", err)
			}
		}

		// Remove superadmin account from database
		_ = tx.Where("LOWER(email) = ?", "superadmin@saputrarajut.id").Delete(&domain.AdminUser{}).Error

		// 3. Seed / Update Store Settings Baseline
		defaultSettings := domain.StoreSettings{
			StoreName:       "Saputra Rajut",
			Tagline:         "Kriya Tekstil & Rajutan Artisanal Premium Indonesia",
			Address:         "Jl. Tekstil Indah No. 12, Padasuka, Cibeunying Kidul, Bandung, Jawa Barat 40192",
			WhatsappNumber:  "6281234567890",
			WhatsappDisplay: "+62 812-3456-7890",
			WhatsappGreeting: "Halo Saputra Rajut, saya tertarik memesan produk rajutan artisanal...",
			LogoURL:         "/logo.png",
			AccentColor:     "#C5A059",
			Couriers: []domain.CourierOption{
				{Icon: "jne", Name: "JNE Express", Tier: "Preferred", Checked: true},
				{Icon: "jnt", Name: "J&T Express", Tier: "EZ Reguler", Checked: true},
				{Icon: "sicepat", Name: "SiCepat", Tier: "Halu/Reguler", Checked: true},
				{Icon: "pos", Name: "Pos Indonesia", Tier: "Standard", Checked: true},
				{Icon: "gosend", Name: "GoSend", Tier: "Same Day", Checked: false},
			},
		}
		jsonBytes, _ := json.Marshal(defaultSettings)

		var existingSetting domain.Setting
		if err := tx.Where("key = ?", "store_profile").First(&existingSetting).Error; err != nil {
			setting := domain.Setting{
				Key:       "store_profile",
				Value:     string(jsonBytes),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
			_ = tx.Create(&setting).Error
		} else {
			// Update logo and accent color in existing profile if previously set to dummy
			var currentSettings domain.StoreSettings
			if err := json.Unmarshal([]byte(existingSetting.Value), &currentSettings); err == nil {
				if currentSettings.AccentColor == "#1B3B2B" || currentSettings.AccentColor == "#6B2D2D" || currentSettings.AccentColor == "" {
					currentSettings.AccentColor = "#C5A059"
				}
				if currentSettings.LogoURL == "" || currentSettings.LogoURL == "https://images.unsplash.com/photo-1578587018452-892bacefd3f2?w=120" {
					currentSettings.LogoURL = "/logo.png"
				}
				updatedJSON, _ := json.Marshal(currentSettings)
				existingSetting.Value = string(updatedJSON)
				existingSetting.UpdatedAt = time.Now()
				_ = tx.Save(&existingSetting).Error
			}
		}

		// 4. Seed Categories (Catalog Taxonomy)
		categories := []domain.Category{
			{ID: "cat-baju", Label: "Baju & Sweater Rajut", Slug: "baju"},
			{ID: "cat-celana", Label: "Celana Rajut", Slug: "celana"},
			{ID: "cat-rok", Label: "Rok Rajut", Slug: "rok"},
			{ID: "cat-aksesoris", Label: "Cardigan & Aksesoris", Slug: "aksesoris"},
		}
		for _, c := range categories {
			var existing domain.Category
			if err := tx.Where("id = ? OR slug = ?", c.ID, c.Slug).First(&existing).Error; err != nil {
				c.CreatedAt = time.Now()
				c.UpdatedAt = time.Now()
				_ = tx.Create(&c).Error
			}
		}

		// 5. Seed Wholesale Pricing Tiers
		tiers := []domain.WholesaleTier{
			{
				ID:            "tier-12",
				Name:          "1 Lusin (12 pcs)",
				Badge:         "Paket Pemula",
				MinQty:        12,
				MinQtyDozen:   1,
				PricePerUnit:  78000,
				PricePerPiece: "Rp 78.000",
				DiscountPct:   18,
				Active:        true,
				Description:   "Cocok untuk pemilik butik kecil & pemula bisnis rajut.",
				Perks:         []string{"Bebas Mix Model & Ukuran", "Prioritas Pengiriman Standar", "Foto Katalog High-Res"},
				IsPopular:     false,
				CreatedAt:     time.Now(),
				UpdatedAt:     time.Now(),
			},
			{
				ID:            "tier-24",
				Name:          "2 Lusin (24 pcs)",
				Badge:         "Paling Laris",
				MinQty:        24,
				MinQtyDozen:   2,
				PricePerUnit:  72000,
				PricePerPiece: "Rp 72.000",
				DiscountPct:   24,
				Active:        true,
				Description:   "Paling diminati reseller aktif toko online & offline.",
				Perks:         []string{"Harga Grosir Kompetitif", "Prioritas QC & Packing", "Akses Koleksi Baru H-3", "Gratis Label Hangtag"},
				IsPopular:     true,
				CreatedAt:     time.Now(),
				UpdatedAt:     time.Now(),
			},
			{
				ID:            "tier-36",
				Name:          "3 Lusin (36 pcs)",
				Badge:         "Distributor",
				MinQty:        36,
				MinQtyDozen:   3,
				PricePerUnit:  65000,
				PricePerPiece: "Rp 65.000",
				DiscountPct:   31,
				Active:        true,
				Description:   "Margin keuntungan maksimal untuk agen & distributor regional.",
				Perks:         []string{"Harga Pabrik Langsung", "Free Ongkir Jawa & Bali", "Custom Tag Brand Sendiri", "Dukungan Retur Cacat 100%"},
				IsPopular:     false,
				CreatedAt:     time.Now(),
				UpdatedAt:     time.Now(),
			},
		}
		for _, t := range tiers {
			var existing domain.WholesaleTier
			if err := tx.Where("id = ?", t.ID).First(&existing).Error; err != nil {
				_ = tx.Create(&t).Error
			}
		}

		return nil
	})
}
