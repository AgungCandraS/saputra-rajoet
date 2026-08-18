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

// SeedDatabase inserts realistic seed dataset into PostgreSQL.
// It is idempotent and can safely be run on startup or on demand.
func (s *PostgresStore) SeedDatabase() error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 1. Seed Admin Users (Primary & New Superadmin)
		var mainAdmin domain.AdminUser
		if err := tx.Where("LOWER(email) = ?", "admin@saputrarajut.id").First(&mainAdmin).Error; err != nil {
			hashedPw, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
			if err != nil {
				return fmt.Errorf("failed to hash admin password: %w", err)
			}
			admin := domain.AdminUser{
				ID:           "adm-" + uuid.NewString()[:8],
				Name:         "Saputra Administrator",
				Email:        "admin@saputrarajut.id",
				PasswordHash: string(hashedPw),
				Role:         "superadmin",
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			}
			if err := tx.Create(&admin).Error; err != nil {
				return fmt.Errorf("failed to create seed admin: %w", err)
			}
		}

		var superAdmin domain.AdminUser
		if err := tx.Where("LOWER(email) = ?", "superadmin@saputrarajut.id").First(&superAdmin).Error; err != nil {
			hashedPw, err := bcrypt.GenerateFromPassword([]byte("SaputraRajut2026!"), bcrypt.DefaultCost)
			if err != nil {
				return fmt.Errorf("failed to hash superadmin password: %w", err)
			}
			sAdmin := domain.AdminUser{
				ID:           "adm-super-" + uuid.NewString()[:6],
				Name:         "Master Admin Saputra Rajut",
				Email:        "superadmin@saputrarajut.id",
				PasswordHash: string(hashedPw),
				Role:         "superadmin",
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			}
			if err := tx.Create(&sAdmin).Error; err != nil {
				return fmt.Errorf("failed to create seed superadmin: %w", err)
			}
		}

		// 2. Seed Store Settings
		var settingCount int64
		tx.Model(&domain.Setting{}).Count(&settingCount)
		if settingCount == 0 {
			defaultSettings := domain.StoreSettings{
				StoreName:       "Saputra Rajut",
				Tagline:         "Kriya Tekstil & Rajutan Artisanal Premium Indonesia",
				Address:         "Jl. Tekstil Indah No. 12, Padasuka, Cibeunying Kidul, Bandung, Jawa Barat 40192",
				WhatsappNumber:  "6281234567890",
				WhatsappDisplay: "+62 812-3456-7890",
				LogoURL:         "https://images.unsplash.com/photo-1578587018452-892bacefd3f2?w=120",
				AccentColor:     "#6B2D2D",
				BannerImages: []string{
					"https://images.unsplash.com/photo-1620799140188-3b2a02fd9a77?w=1200",
					"https://images.unsplash.com/photo-1578587018452-892bacefd3f2?w=1200",
				},
				Couriers: []domain.CourierOption{
					{Icon: "pos", Name: "Pos Indonesia", Tier: "Standard", Checked: true},
					{Icon: "jne", Name: "JNE Express", Tier: "Preferred", Checked: true},
					{Icon: "gosend", Name: "GoSend", Tier: "Same Day", Checked: false},
					{Icon: "jnt", Name: "J&T Express", Tier: "EZ Reguler", Checked: true},
					{Icon: "sicepat", Name: "SiCepat", Tier: "Halu/Reguler", Checked: true},
				},
			}
			jsonBytes, _ := json.Marshal(defaultSettings)
			setting := domain.Setting{
				Key:       "store_profile",
				Value:     string(jsonBytes),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
			_ = tx.Create(&setting).Error
		}

		// 3. Seed Wholesale Tiers
		var tierCount int64
		tx.Model(&domain.WholesaleTier{}).Count(&tierCount)
		if tierCount == 0 {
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
				if err := tx.Create(&t).Error; err != nil {
					return fmt.Errorf("failed to seed wholesale tier: %w", err)
				}
			}
		}

		// 4. Seed Discounts / Vouchers
		var discountCount int64
		tx.Model(&domain.Discount{}).Count(&discountCount)
		if discountCount == 0 {
			now := time.Now()
			vouchers := []domain.Discount{
				{
					ID:          "vch-001",
					Code:        "HEMAT10",
					Type:        "percent",
					Value:       10,
					ValidFrom:   now.AddDate(0, -1, 0),
					ValidUntil:  now.AddDate(1, 0, 0),
					UsageLimit:  500,
					UsedCount:   48,
					TargetScope: "all",
					Active:      true,
					CreatedAt:   now,
					UpdatedAt:   now,
				},
				{
					ID:          "vch-002",
					Code:        "GROSIRSERU",
					Type:        "fixed",
					Value:       50000,
					ValidFrom:   now.AddDate(0, -1, 0),
					ValidUntil:  now.AddDate(1, 0, 0),
					UsageLimit:  200,
					UsedCount:   21,
					TargetScope: "all",
					Active:      true,
					CreatedAt:   now,
					UpdatedAt:   now,
				},
				{
					ID:          "vch-003",
					Code:        "WELCOME2026",
					Type:        "percent",
					Value:       15,
					ValidFrom:   now.AddDate(0, 0, -7),
					ValidUntil:  now.AddDate(0, 3, 0),
					UsageLimit:  1000,
					UsedCount:   115,
					TargetScope: "all",
					Active:      true,
					CreatedAt:   now,
					UpdatedAt:   now,
				},
				{
					ID:          "vch-004",
					Code:        "EXPIRED50",
					Type:        "fixed",
					Value:       50000,
					ValidFrom:   now.AddDate(0, -3, 0),
					ValidUntil:  now.AddDate(0, -1, 0),
					UsageLimit:  50,
					UsedCount:   50,
					TargetScope: "all",
					Active:      false,
					CreatedAt:   now.AddDate(0, -3, 0),
					UpdatedAt:   now.AddDate(0, -1, 0),
				},
			}
			for _, v := range vouchers {
				item := v
				if err := tx.Create(&item).Error; err != nil {
					return fmt.Errorf("failed to seed discount %s: %w", item.Code, err)
				}
			}
		}

		// 5. Seed Categories
		var catCount int64
		tx.Model(&domain.Category{}).Count(&catCount)
		if catCount == 0 {
			categories := []domain.Category{
				{ID: "cat-baju", Label: "Baju Rajut", Slug: "baju", Image: "https://images.unsplash.com/photo-1620799140188-3b2a02fd9a77?w=400"},
				{ID: "cat-celana", Label: "Celana Rajut", Slug: "celana", Image: "https://images.unsplash.com/photo-1519689680058-324335c77eba?w=400"},
				{ID: "cat-rok", Label: "Rok Rajut", Slug: "rok", Image: "https://images.unsplash.com/photo-1583496661160-fb5886a773c2?w=400"},
				{ID: "cat-aksesoris", Label: "Cardigan & Aksesoris", Slug: "aksesoris", Image: "https://images.unsplash.com/photo-1578587018452-892bacefd3f2?w=400"},
			}
			for _, c := range categories {
				c.CreatedAt = time.Now()
				c.UpdatedAt = time.Now()
				_ = tx.Create(&c).Error
			}
		}

		// 6. Seed Products with Variants & Images
		var prodCount int64
		tx.Model(&domain.Product{}).Count(&prodCount)
		if prodCount == 0 {
			productsData := getSeedProducts()
			for _, p := range productsData {
				variants := p.Variants
				images := p.ProductImages
				p.Variants = nil
				p.ProductImages = nil

				if err := tx.Create(&p).Error; err != nil {
					return fmt.Errorf("failed to seed product %s: %w", p.Title, err)
				}

				for _, v := range variants {
					v.ProductID = p.ID
					_ = tx.Create(&v).Error
				}
				for _, img := range images {
					img.ProductID = p.ID
					_ = tx.Create(&img).Error
				}

				// Mark wholesale eligible
				eligible := domain.WholesaleEligibleProduct{
					ProductID: p.ID,
					TierID:    "tier-12",
					Eligible:  true,
					CreatedAt: time.Now(),
				}
				_ = tx.Create(&eligible).Error
			}
		}

		// 7. Seed Customers
		var customerCount int64
		tx.Model(&domain.Customer{}).Count(&customerCount)
		if customerCount == 0 {
			customersData := getSeedCustomers()
			for _, c := range customersData {
				addresses := c.Addresses
				c.Addresses = nil
				if err := tx.Create(&c).Error; err != nil {
					return fmt.Errorf("failed to seed customer %s: %w", c.Name, err)
				}
				for _, addr := range addresses {
					addr.CustomerID = c.ID
					_ = tx.Create(&addr).Error
				}
			}
		}

		// 8. Seed Orders
		var orderCount int64
		tx.Model(&domain.Order{}).Count(&orderCount)
		if orderCount == 0 {
			ordersData := getSeedOrders()
			for _, o := range ordersData {
				items := o.Items
				history := o.StatusHistory
				o.Items = nil
				o.StatusHistory = nil

				if err := tx.Create(&o).Error; err != nil {
					return fmt.Errorf("failed to seed order %s: %w", o.OrderNumber, err)
				}
				for _, itm := range items {
					itm.OrderID = o.ID
					_ = tx.Create(&itm).Error
				}
				for _, h := range history {
					h.OrderID = o.ID
					_ = tx.Create(&h).Error
				}
			}
		}

		return nil
	})
}

// ─── Seed Data Helper Generators ─────────────────────────────────────────────

func getSeedProducts() []domain.Product {
	now := time.Now()
	return []domain.Product{
		{
			ID:              "prod-001",
			Title:           "Sweater Rajut Oversized \"Archipelago\"",
			Slug:            "sweater-rajut-oversized-archipelago",
			SKU:             "SR-SWT-001",
			BasePrice:       245000,
			Category:        "baju",
			CategoryLabel:   "Baju Rajut",
			Color:           "Krem Gading",
			ColorHex:        "#F5E6C8",
			Sizes:           []string{"S", "M", "L", "XL"},
			Gauge:           "7gg Knit",
			MaterialTags:    []string{"100% Premium Acrylic", "Soft Touch", "Anti Gatal"},
			Description:     "Sweater rajut rajutan premium dengan siluet oversized modern. Menggunakan benang rajut lembut 7 gauge yang hangat namun tetap adem di iklim tropis.",
			CareDetails:     "Cuci lembut dengan tangan, jangan diperas kencang, jemur mendatar di tempat teduh.",
			ShippingReturns: "Garansi retur 7 hari jika cacat jahitan pabrik.",
			IsNew:           true,
			IsBestSeller:    true,
			Stock:           148,
			Status:          "aktif",
			Images: []string{
				"https://images.unsplash.com/photo-1620799140188-3b2a02fd9a77?w=800&q=80",
				"https://images.unsplash.com/photo-1578587018452-892bacefd3f2?w=800&q=80",
			},
			Variants: []domain.ProductVariant{
				{Warna: "Krem Gading", ColorHex: "#F5E6C8", Ukuran: "S", Stock: 35, SKU: "SR-SWT-001-KRM-S"},
				{Warna: "Krem Gading", ColorHex: "#F5E6C8", Ukuran: "M", Stock: 50, SKU: "SR-SWT-001-KRM-M"},
				{Warna: "Krem Gading", ColorHex: "#F5E6C8", Ukuran: "L", Stock: 40, SKU: "SR-SWT-001-KRM-L"},
				{Warna: "Krem Gading", ColorHex: "#F5E6C8", Ukuran: "XL", Stock: 23, SKU: "SR-SWT-001-KRM-XL"},
			},
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			ID:              "prod-002",
			Title:           "Cardigan Rajut Cable Knit \"Bandung\"",
			Slug:            "cardigan-rajut-cable-knit-bandung",
			SKU:             "SR-CRD-002",
			BasePrice:       275000,
			Category:        "aksesoris",
			CategoryLabel:   "Cardigan & Aksesoris",
			Color:           "Hijau Lumut",
			ColorHex:        "#163428",
			Sizes:           []string{"S", "M", "L", "XL"},
			Gauge:           "5gg Cable Chunky",
			MaterialTags:    []string{"Chunky Knit", "Buttoned", "Ribbed Hem"},
			Description:     "Cardigan rajut dengan motif kepang (cable knit) klasik khas Bandung. Dilengkapi kancing batok kelapa artisanal.",
			CareDetails:     "Gunakan deterjen cair lembut, setrika uap suhu rendah.",
			ShippingReturns: "Garansi tukar size dalam 3 hari setelah barang diterima.",
			IsNew:           true,
			IsBestSeller:    true,
			Stock:           112,
			Status:          "aktif",
			Images: []string{
				"https://images.unsplash.com/photo-1578587018452-892bacefd3f2?w=800&q=80",
				"https://images.unsplash.com/photo-1620799140188-3b2a02fd9a77?w=800&q=80",
			},
			Variants: []domain.ProductVariant{
				{Warna: "Hijau Lumut", ColorHex: "#163428", Ukuran: "S", Stock: 25, SKU: "SR-CRD-002-HJU-S"},
				{Warna: "Hijau Lumut", ColorHex: "#163428", Ukuran: "M", Stock: 42, SKU: "SR-CRD-002-HJU-M"},
				{Warna: "Hijau Lumut", ColorHex: "#163428", Ukuran: "L", Stock: 30, SKU: "SR-CRD-002-HJU-L"},
				{Warna: "Hijau Lumut", ColorHex: "#163428", Ukuran: "XL", Stock: 15, SKU: "SR-CRD-002-HJU-XL"},
			},
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			ID:              "prod-003",
			Title:           "Celana Rajut Wide Leg \"Java\"",
			Slug:            "celana-rajut-wide-leg-java",
			SKU:             "SR-CLN-003",
			BasePrice:       215000,
			Category:        "celana",
			CategoryLabel:   "Celana Rajut",
			Color:           "Cokelat Kayu",
			ColorHex:        "#8B5A2B",
			Sizes:           []string{"S", "M", "L", "XL"},
			Gauge:           "12gg Fine Gauge",
			MaterialTags:    []string{"Elastic Waist", "Flowy Fit", "Breathable"},
			Description:     "Celana rajut berpotongan lurus longgar yang jatuh elegan. Pinggang elastis nyaman untuk daily wear maupun formal.",
			CareDetails:     "Gantung menggunakan hanger busa tebal agar tidak melar.",
			ShippingReturns: "Garansi retur 7 hari.",
			IsNew:           false,
			IsBestSeller:    true,
			Stock:           88,
			Status:          "aktif",
			Images: []string{
				"https://images.unsplash.com/photo-1519689680058-324335c77eba?w=800&q=80",
			},
			Variants: []domain.ProductVariant{
				{Warna: "Cokelat Kayu", ColorHex: "#8B5A2B", Ukuran: "S", Stock: 20, SKU: "SR-CLN-003-CKL-S"},
				{Warna: "Cokelat Kayu", ColorHex: "#8B5A2B", Ukuran: "M", Stock: 35, SKU: "SR-CLN-003-CKL-M"},
				{Warna: "Cokelat Kayu", ColorHex: "#8B5A2B", Ukuran: "L", Stock: 25, SKU: "SR-CLN-003-CKL-L"},
				{Warna: "Cokelat Kayu", ColorHex: "#8B5A2B", Ukuran: "XL", Stock: 8, SKU: "SR-CLN-003-CKL-XL"},
			},
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			ID:              "prod-004",
			Title:           "Rok Rajut Pleated \"Pasundan\"",
			Slug:            "rok-rajut-pleated-pasundan",
			SKU:             "SR-ROK-004",
			BasePrice:       195000,
			Category:        "rok",
			CategoryLabel:   "Rok Rajut",
			Color:           "Krem Gading",
			ColorHex:        "#F5E6C8",
			Sizes:           []string{"S", "M", "L"},
			Gauge:           "10gg Rib Pleat",
			MaterialTags:    []string{"Pleated Texture", "A-Line", "Comfort Stretch"},
			Description:     "Rok rajut plisket A-line yang anggun. Tekstur rajut kokoh tidak mudah kusut dan elastis di pinggang.",
			CareDetails:     "Cuci lembut, jangan disikat, jemur mendatar.",
			ShippingReturns: "Garansi retur 7 hari.",
			IsNew:           false,
			IsBestSeller:    false,
			Stock:           64,
			Status:          "aktif",
			Images: []string{
				"https://images.unsplash.com/photo-1583496661160-fb5886a773c2?w=800&q=80",
			},
			Variants: []domain.ProductVariant{
				{Warna: "Krem Gading", ColorHex: "#F5E6C8", Ukuran: "S", Stock: 18, SKU: "SR-ROK-004-KRM-S"},
				{Warna: "Krem Gading", ColorHex: "#F5E6C8", Ukuran: "M", Stock: 28, SKU: "SR-ROK-004-KRM-M"},
				{Warna: "Krem Gading", ColorHex: "#F5E6C8", Ukuran: "L", Stock: 18, SKU: "SR-ROK-004-KRM-L"},
			},
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			ID:              "prod-005",
			Title:           "Turtleneck Rajut Minimalis \"Bromo\"",
			Slug:            "turtleneck-rajut-minimalis-bromo",
			SKU:             "SR-TRT-005",
			BasePrice:       220000,
			Category:        "baju",
			CategoryLabel:   "Baju Rajut",
			Color:           "Hitam Warm",
			ColorHex:        "#1B1C19",
			Sizes:           []string{"S", "M", "L", "XL"},
			Gauge:           "12gg Ribbed Knit",
			MaterialTags:    []string{"High Neck", "Slim Fit", "Ultra Soft"},
			Description:     "Atasan turtleneck rajut ribbing halus yang pas di badan, memberi siluet ramping dan perlindungan ekstra di cuaca dingin.",
			CareDetails:     "Cuci dengan air dingin, hindari pemutih.",
			ShippingReturns: "Garansi retur 7 hari.",
			IsNew:           true,
			IsBestSeller:    false,
			Stock:           75,
			Status:          "aktif",
			Images: []string{
				"https://images.unsplash.com/photo-1576566588028-4147f3842f27?w=800&q=80",
			},
			Variants: []domain.ProductVariant{
				{Warna: "Hitam Warm", ColorHex: "#1B1C19", Ukuran: "S", Stock: 15, SKU: "SR-TRT-005-HTM-S"},
				{Warna: "Hitam Warm", ColorHex: "#1B1C19", Ukuran: "M", Stock: 30, SKU: "SR-TRT-005-HTM-M"},
				{Warna: "Hitam Warm", ColorHex: "#1B1C19", Ukuran: "L", Stock: 20, SKU: "SR-TRT-005-HTM-L"},
				{Warna: "Hitam Warm", ColorHex: "#1B1C19", Ukuran: "XL", Stock: 10, SKU: "SR-TRT-005-HTM-XL"},
			},
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			ID:              "prod-006",
			Title:           "Vest Rajut Rompi V-Neck \"Priangan\"",
			Slug:            "vest-rajut-rompi-v-neck-priangan",
			SKU:             "SR-VST-006",
			BasePrice:       165000,
			Category:        "aksesoris",
			CategoryLabel:   "Cardigan & Aksesoris",
			Color:           "Abu Terang",
			ColorHex:        "#D1D5DB",
			Sizes:           []string{"M", "L", "XL"},
			Gauge:           "7gg V-Neck",
			MaterialTags:    []string{"Layering Essential", "V-Neck", "Preppy Look"},
			Description:     "Rompi rajut V-neck serbaguna untuk layering dengan kemeja atau kaos basic.",
			CareDetails:     "Gunakan laundry net saat dicuci mesin putaran rendah.",
			ShippingReturns: "Garansi retur 7 hari.",
			IsNew:           false,
			IsBestSeller:    true,
			Stock:           90,
			Status:          "aktif",
			Images: []string{
				"https://images.unsplash.com/photo-1591047139829-d91aecb6caea?w=800&q=80",
			},
			Variants: []domain.ProductVariant{
				{Warna: "Abu Terang", ColorHex: "#D1D5DB", Ukuran: "M", Stock: 40, SKU: "SR-VST-006-ABU-M"},
				{Warna: "Abu Terang", ColorHex: "#D1D5DB", Ukuran: "L", Stock: 35, SKU: "SR-VST-006-ABU-L"},
				{Warna: "Abu Terang", ColorHex: "#D1D5DB", Ukuran: "XL", Stock: 15, SKU: "SR-VST-006-ABU-XL"},
			},
			CreatedAt: now,
			UpdatedAt: now,
		},
	}
}

func getSeedCustomers() []domain.Customer {
	now := time.Now()
	return []domain.Customer{
		{
			ID:           "cust-001",
			Name:         "Siti Rahmawati",
			Email:        "siti.rahmawati@gmail.com",
			Phone:        "081298765432",
			CustomerType: "retail",
			Addresses: []domain.CustomerAddress{
				{
					AddressLine: "Jl. Dago Asri No. 45, Coblong",
					City:        "Bandung",
					Province:    "Jawa Barat",
					PostalCode:  "40135",
					IsPrimary:   true,
				},
			},
			CreatedAt: now.AddDate(0, -2, 0),
			UpdatedAt: now,
		},
		{
			ID:           "cust-002",
			Name:         "Budi Santoso (Butik Rajut Nusantara)",
			Email:        "budi.rajut@gmail.com",
			Phone:        "081388776655",
			CustomerType: "reseller",
			Addresses: []domain.CustomerAddress{
				{
					AddressLine: "Jl. Malioboro No. 88, Danurejan",
					City:        "Yogyakarta",
					Province:    "DI Yogyakarta",
					PostalCode:  "55213",
					IsPrimary:   true,
				},
			},
			CreatedAt: now.AddDate(0, -4, 0),
			UpdatedAt: now,
		},
		{
			ID:           "cust-003",
			Name:         "Dewi Lestari",
			Email:        "dewi.lestari@yahoo.com",
			Phone:        "081122334455",
			CustomerType: "retail",
			Addresses: []domain.CustomerAddress{
				{
					AddressLine: "Jl. Senopati No. 19, Kebayoran Baru",
					City:        "Jakarta Selatan",
					Province:    "DKI Jakarta",
					PostalCode:  "12190",
					IsPrimary:   true,
				},
			},
			CreatedAt: now.AddDate(0, -1, 0),
			UpdatedAt: now,
		},
		{
			ID:           "cust-004",
			Name:         "Ahmad Fauzi (Grosir Busana Surabaya)",
			Email:        "ahmad.fauzi@outlook.com",
			Phone:        "085677889900",
			CustomerType: "reseller",
			Addresses: []domain.CustomerAddress{
				{
					AddressLine: "Pusat Grosir Surabaya Lt. 2 Blok B No. 12",
					City:        "Surabaya",
					Province:    "Jawa Timur",
					PostalCode:  "60174",
					IsPrimary:   true,
				},
			},
			CreatedAt: now.AddDate(0, -6, 0),
			UpdatedAt: now,
		},
	}
}

func getSeedOrders() []domain.Order {
	now := time.Now()
	return []domain.Order{
		{
			ID:               "ord-1001",
			OrderNumber:      "SR-8821",
			CustomerName:     "Siti Rahmawati",
			Email:            "siti.rahmawati@gmail.com",
			Whatsapp:         "081298765432",
			CustomerPhone:    "081298765432",
			CustomerAddress:  "Jl. Dago Asri No. 45, Coblong, Bandung",
			ShippingAddress:  "Jl. Dago Asri No. 45, Coblong, Bandung",
			CustomerCity:     "Bandung",
			OrderType:        "retail",
			Source:           "web",
			Subtotal:         490000,
			DiscountAmount:   49000,
			VoucherCode:      "HEMAT10",
			ShippingCost:     15000,
			Total:            456000,
			TotalAmount:      456000,
			Status:           domain.StatusDikirim,
			PaymentStatus:    "paid",
			PaymentMethod:    "BCA Virtual Account",
			Courier:          "J&T Express",
			CourierService:   "EZ Reguler",
			TrackingNumber:   "JT981245890",
			ResiNumber:       "JT981245890",
			EstimatedArrival: "2-3 Hari",
			CreatedAt:        now.Add(-24 * time.Hour),
			UpdatedAt:        now,
			Items: []domain.OrderItem{
				{
					ProductID: "prod-001",
					Title:     "Sweater Rajut Oversized \"Archipelago\"",
					Size:      "M",
					ColorName: "Krem Gading",
					ColorHex:  "#F5E6C8",
					Qty:       2,
					Price:     245000,
					Subtotal:  490000,
					Image:     "https://images.unsplash.com/photo-1620799140188-3b2a02fd9a77?w=200",
				},
			},
			StatusHistory: []domain.OrderStatusHistory{
				{Status: domain.StatusBaru, Note: "Pesanan masuk dari Web Checkout", OccurredAt: now.Add(-24 * time.Hour)},
				{Status: domain.StatusDibayar, Note: "Pembayaran lunas via BCA VA (Auto-Verified)", OccurredAt: now.Add(-23 * time.Hour)},
				{Status: domain.StatusDiproses, Note: "Pesanan dipacking di gudang Bandung", OccurredAt: now.Add(-18 * time.Hour)},
				{Status: domain.StatusDikirim, Note: "Diserahkan ke kurir J&T Express. Resi: JT981245890", OccurredAt: now.Add(-12 * time.Hour)},
			},
		},
		{
			ID:               "ord-1002",
			OrderNumber:      "SR-8822",
			CustomerName:     "Dewi Lestari",
			Email:            "dewi.lestari@yahoo.com",
			Whatsapp:         "081122334455",
			CustomerPhone:    "081122334455",
			CustomerAddress:  "Jl. Senopati No. 19, Kebayoran Baru, Jakarta Selatan",
			ShippingAddress:  "Jl. Senopati No. 19, Kebayoran Baru, Jakarta Selatan",
			CustomerCity:     "Jakarta Selatan",
			OrderType:        "retail",
			Source:           "web",
			Subtotal:         275000,
			DiscountAmount:   0,
			ShippingCost:     18000,
			Total:            293000,
			TotalAmount:      293000,
			Status:           domain.StatusDiproses,
			PaymentStatus:    "paid",
			PaymentMethod:    "QRIS",
			Courier:          "SiCepat",
			CourierService:   "Reguler",
			TrackingNumber:   "SI891240182",
			ResiNumber:       "SI891240182",
			EstimatedArrival: "1-2 Hari",
			CreatedAt:        now.Add(-6 * time.Hour),
			UpdatedAt:        now,
			Items: []domain.OrderItem{
				{
					ProductID: "prod-002",
					Title:     "Cardigan Rajut Cable Knit \"Bandung\"",
					Size:      "L",
					ColorName: "Hijau Lumut",
					ColorHex:  "#163428",
					Qty:       1,
					Price:     275000,
					Subtotal:  275000,
					Image:     "https://images.unsplash.com/photo-1578587018452-892bacefd3f2?w=200",
				},
			},
			StatusHistory: []domain.OrderStatusHistory{
				{Status: domain.StatusBaru, Note: "Pesanan masuk dari Web", OccurredAt: now.Add(-6 * time.Hour)},
				{Status: domain.StatusDibayar, Note: "Pembayaran QRIS lunas", OccurredAt: now.Add(-5 * time.Hour)},
				{Status: domain.StatusDiproses, Note: "Sedang proses QC & packaging", OccurredAt: now.Add(-2 * time.Hour)},
			},
		},
		{
			ID:               "ord-1003",
			OrderNumber:      "SR-8823",
			CustomerName:     "Budi Santoso",
			Email:            "budi.rajut@gmail.com",
			Whatsapp:         "081388776655",
			CustomerPhone:    "081388776655",
			CustomerAddress:  "Jl. Malioboro No. 88, Danurejan, Yogyakarta",
			ShippingAddress:  "Jl. Malioboro No. 88, Danurejan, Yogyakarta",
			CustomerCity:     "Yogyakarta",
			OrderType:        "wholesale",
			Source:           "wa",
			Subtotal:         1728000,
			DiscountAmount:   0,
			ShippingCost:     0,
			Total:            1728000,
			TotalAmount:      1728000,
			Status:           domain.StatusDiproses,
			PaymentStatus:    "paid",
			PaymentMethod:    "Transfer Manual BCA",
			Courier:          "JNE Express",
			CourierService:   "Trucking / JTR",
			TrackingNumber:   "JNE772189012",
			ResiNumber:       "JNE772189012",
			EstimatedArrival: "3-4 Hari",
			CreatedAt:        now.Add(-48 * time.Hour),
			UpdatedAt:        now,
			Items: []domain.OrderItem{
				{
					ProductID:   "prod-001",
					Title:       "Paket Grosir 2 Lusin (Mix Model)",
					Size:        "All Size",
					ColorName:   "Mix 4 Warna",
					Qty:         24,
					Price:       72000,
					Subtotal:    1728000,
					IsWholesale: true,
					Image:       "https://images.unsplash.com/photo-1620799140188-3b2a02fd9a77?w=200",
				},
			},
			StatusHistory: []domain.OrderStatusHistory{
				{Status: domain.StatusBaru, Note: "Order grosir via WhatsApp", OccurredAt: now.Add(-48 * time.Hour)},
				{Status: domain.StatusDibayar, Note: "Transfer DP/Pelunasan BCA terkonfirmasi", OccurredAt: now.Add(-46 * time.Hour)},
				{Status: domain.StatusDiproses, Note: "Proses produksi & bundling 2 lusin", OccurredAt: now.Add(-24 * time.Hour)},
			},
		},
	}
}
