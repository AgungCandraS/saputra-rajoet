package domain

import (
	"time"

	"gorm.io/gorm"
)

// ─── Product Models ──────────────────────────────────────────────────────────

type ProductVariant struct {
	ID            uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
	ProductID     string         `json:"productId" gorm:"index;type:varchar(50);not null"`
	Warna         string         `json:"warna" gorm:"column:warna;type:varchar(50);not null"`
	ColorHex      string         `json:"colorHex" gorm:"column:color_hex;type:varchar(20)"`
	Image         string         `json:"image,omitempty" gorm:"column:image;type:text"`
	Ukuran        string         `json:"ukuran" gorm:"column:ukuran;type:varchar(20);not null"`
	Stock         int            `json:"stock" gorm:"not null;default:0"`
	SKU           string         `json:"sku" gorm:"type:varchar(100)"`
	PriceOverride *int           `json:"priceOverride,omitempty" gorm:"column:price_override"`
}

type SizeChartRow struct {
	Size           string `json:"size"`
	PanjangBaju    string `json:"panjangBaju"`
	LebarDada      string `json:"lebarDada"`
	PanjangLengan  string `json:"panjangLengan"`
	LingkarPinggul string `json:"lingkarPinggul,omitempty"`
}

type ColorVariantItem struct {
	Name     string `json:"name"`
	Hex      string `json:"hex,omitempty"`
	ImageURL string `json:"imageUrl,omitempty"`
}

type ProductImage struct {
	ID        uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	ProductID string         `json:"productId" gorm:"index;type:varchar(50);not null"`
	URL       string         `json:"url" gorm:"type:text;not null"`
	SortOrder int            `json:"sortOrder" gorm:"default:0"`
}

type Product struct {
	ID              string             `json:"id" gorm:"primaryKey;type:varchar(50)"`
	CreatedAt       time.Time          `json:"createdAt"`
	UpdatedAt       time.Time          `json:"updatedAt"`
	DeletedAt       gorm.DeletedAt     `json:"-" gorm:"index"`
	SKU             string             `json:"sku" gorm:"type:varchar(100)"`
	Title           string             `json:"title" gorm:"index;not null"`
	Slug            string             `json:"slug" gorm:"uniqueIndex;not null"`
	BasePrice       int                `json:"basePrice" gorm:"column:base_price;not null"`
	DiscountPrice   *int               `json:"discountPrice" gorm:"column:discount_price"`
	Price           int                `json:"price" gorm:"-"`                   // Calculated dynamic effective price
	OriginalPrice   *int               `json:"originalPrice,omitempty" gorm:"-"` // Calculated original price if discounted
	Images          []string           `json:"images" gorm:"type:jsonb;serializer:json"`
	Category        string             `json:"category" gorm:"index;type:varchar(50);not null"`
	CategoryLabel   string             `json:"categoryLabel" gorm:"column:category_label"`
	Color           string             `json:"color" gorm:"type:varchar(50)"`
	ColorHex        string             `json:"colorHex" gorm:"column:color_hex;type:varchar(20)"`
	ColorVariants   []ColorVariantItem `json:"colorVariants,omitempty" gorm:"type:jsonb;serializer:json"`
	Sizes           []string           `json:"sizes" gorm:"type:jsonb;serializer:json"`
	SizeChart       []SizeChartRow     `json:"sizeChart,omitempty" gorm:"type:jsonb;serializer:json"`
	Gauge           string             `json:"gauge" gorm:"type:varchar(50)"`
	MaterialTags    []string           `json:"materialTags" gorm:"type:jsonb;serializer:json"`
	Description     string             `json:"description" gorm:"type:text"`
	CareDetails     string             `json:"careDetails" gorm:"column:care_details;type:text"`
	ShippingReturns string             `json:"shippingReturns" gorm:"column:shipping_returns;type:text"`
	ShopeeURL       string             `json:"shopeeUrl,omitempty" gorm:"column:shopee_url;type:varchar(255)"`
	TiktokURL       string             `json:"tiktokUrl,omitempty" gorm:"column:tiktok_url;type:varchar(255)"`
	IsNew           bool               `json:"isNew" gorm:"column:is_new;default:false"`
	IsBestSeller    bool               `json:"isBestSeller" gorm:"column:is_bestseller;default:false"`
	Stock           int                `json:"stock" gorm:"not null;default:0"`
	Status          string             `json:"status" gorm:"type:varchar(20);default:'aktif'"` // 'aktif' or 'draf'
	Variants        []ProductVariant   `json:"variants,omitempty" gorm:"foreignKey:ProductID"`
	ProductImages   []ProductImage     `json:"productImages,omitempty" gorm:"foreignKey:ProductID"`
}

type Category struct {
	ID        string         `json:"id" gorm:"primaryKey;type:varchar(50)"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	Label     string         `json:"label" gorm:"not null"`
	Slug      string         `json:"slug" gorm:"uniqueIndex;not null"`
	Count     int            `json:"count" gorm:"-"`
	Image     string         `json:"image,omitempty"`
}

// ─── Wholesale Models ────────────────────────────────────────────────────────

type WholesaleTier struct {
	ID            string         `json:"id" gorm:"primaryKey;type:varchar(50)"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
	Name          string         `json:"name" gorm:"default:''"` // e.g. "1 Lusin (12 pcs)"
	Badge         string         `json:"badge,omitempty"`
	MinQty        int            `json:"minQty" gorm:"column:min_qty;default:12"` // in pcs (e.g. 12)
	MinQtyDozen   int            `json:"minQtyDozen" gorm:"column:min_qty_dozen;default:1"`
	PricePerUnit  int            `json:"pricePerUnit" gorm:"column:price_per_unit;default:0"`
	PricePerPiece string         `json:"pricePerPiece,omitempty" gorm:"column:price_per_piece"`
	DiscountPct   int            `json:"discountPct" gorm:"column:discount_pct;default:0"`
	Active        bool           `json:"active" gorm:"default:true"`
	Perks         []string       `json:"perks" gorm:"type:jsonb;serializer:json"`
	Description   string         `json:"description" gorm:"type:text"`
	IsPopular     bool           `json:"isPopular" gorm:"column:is_popular;default:false"`
}

type WholesaleEligibleProduct struct {
	ID        uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	ProductID string    `json:"productId" gorm:"index;type:varchar(50);not null"`
	TierID    string    `json:"tierId" gorm:"index;type:varchar(50);not null"`
	Eligible  bool      `json:"eligible" gorm:"default:true"`
	CreatedAt time.Time `json:"createdAt"`
}

// ─── Customer Models ─────────────────────────────────────────────────────────

type CustomerAddress struct {
	ID          uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	CustomerID  string         `json:"customerId" gorm:"index;type:varchar(50);not null"`
	AddressLine string         `json:"addressLine" gorm:"column:address_line;type:text;not null"`
	City        string         `json:"city" gorm:"type:varchar(100)"`
	Province    string         `json:"province" gorm:"type:varchar(100)"`
	PostalCode  string         `json:"postalCode" gorm:"column:postal_code;type:varchar(20)"`
	IsPrimary   bool           `json:"isPrimary" gorm:"column:is_primary;default:true"`
}

type Customer struct {
	ID           string            `json:"id" gorm:"primaryKey;type:varchar(50)"`
	CreatedAt    time.Time         `json:"createdAt"`
	UpdatedAt    time.Time         `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt    `json:"-" gorm:"index"`
	Name         string            `json:"name" gorm:"not null"`
	Email        string            `json:"email" gorm:"index"`
	Phone        string            `json:"phone" gorm:"index"`
	CustomerType string            `json:"customerType" gorm:"column:customer_type;type:varchar(20);default:'retail'"` // retail / reseller
	Addresses    []CustomerAddress `json:"addresses" gorm:"foreignKey:CustomerID"`
	Orders       []Order           `json:"orders,omitempty" gorm:"foreignKey:CustomerID"`
	City         string            `json:"city,omitempty" gorm:"-"`
	Province     string            `json:"province,omitempty" gorm:"-"`
	TotalOrders  int               `json:"totalOrders,omitempty" gorm:"-"`
	TotalSpent   int               `json:"totalSpent,omitempty" gorm:"-"`
}

// ─── Order Models ────────────────────────────────────────────────────────────

type OrderStatus string

const (
	StatusBaru       OrderStatus = "Baru"
	StatusDibayar    OrderStatus = "Dibayar"
	StatusDiproses   OrderStatus = "Diproses"
	StatusDikirim    OrderStatus = "Dikirim"
	StatusSelesai    OrderStatus = "Selesai"
	StatusDibatalkan OrderStatus = "Dibatalkan"

	// Legacy lowercase aliases for backward compatibility
	StatusDiterimaLegacy OrderStatus = "diterima"
	StatusDiprosesLegacy OrderStatus = "diproses"
	StatusDikirimLegacy  OrderStatus = "dikirim"
	StatusSelesaiLegacy  OrderStatus = "selesai"
)

type OrderStatusHistory struct {
	ID         uint           `json:"id,omitempty" gorm:"primaryKey;autoIncrement"`
	CreatedAt  time.Time      `json:"-"`
	UpdatedAt  time.Time      `json:"-"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
	OrderID    string         `json:"orderId" gorm:"index;type:varchar(50);not null"`
	Status     OrderStatus    `json:"status" gorm:"type:varchar(50);not null"`
	Note       string         `json:"note"`
	OccurredAt time.Time      `json:"occurredAt" gorm:"not null"`
}

type OrderItem struct {
	ID              uint           `json:"id,omitempty" gorm:"primaryKey;autoIncrement"`
	CreatedAt       time.Time      `json:"-"`
	UpdatedAt       time.Time      `json:"-"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
	OrderID         string         `json:"orderId" gorm:"index;type:varchar(50);not null"`
	ProductID       string         `json:"productId" gorm:"index;type:varchar(50);not null"`
	VariantID       *uint          `json:"variantId,omitempty" gorm:"column:variant_id"`
	Title           string         `json:"title" gorm:"default:''"`
	Size            string         `json:"size"`
	ColorName       string         `json:"colorName" gorm:"column:color_name"`
	ColorHex        string         `json:"colorHex" gorm:"column:color_hex"`
	Image           string         `json:"image,omitempty"`
	Qty             int            `json:"qty" gorm:"default:1"`
	Price           int            `json:"price" gorm:"default:0"`
	DiscountApplied int            `json:"discountApplied" gorm:"column:discount_applied;default:0"`
	Subtotal        int            `json:"subtotal" gorm:"default:0"`
	IsWholesale     bool           `json:"isWholesale" gorm:"column:is_wholesale;default:false"`
}

type PaymentObject struct {
	Method        string     `json:"method"`
	Status        string     `json:"status"`
	TransactionID string     `json:"transactionId"`
	PaidAt        *time.Time `json:"paidAt,omitempty"`
}

type PaymentDetailsObject struct {
	PaymentType string `json:"paymentType,omitempty"`
	Bank        string `json:"bank,omitempty"`
	VANumber    string `json:"vaNumber,omitempty"`
	BillKey     string `json:"billKey,omitempty"`
	BillerCode  string `json:"billerCode,omitempty"`
	QRString    string `json:"qrString,omitempty"`
	QRURL       string `json:"qrUrl,omitempty"`
	DeeplinkURL string `json:"deeplinkUrl,omitempty"`
	RedirectURL string `json:"redirectUrl,omitempty"`
	CardToken   string `json:"cardToken,omitempty"`
	MaskedCard  string `json:"maskedCard,omitempty"`
}

type CourierObject struct {
	Name            string `json:"name"`
	Service         string `json:"service"`
	TrackingNumber  string `json:"trackingNumber"`
	ShippingCost    int    `json:"shippingCost"`
	OriginCity      string `json:"originCity,omitempty"`
	DestinationCity string `json:"destinationCity,omitempty"`
}

type Order struct {
	ID                    string               `json:"id" gorm:"primaryKey;type:varchar(50)"`
	CreatedAt             time.Time            `json:"createdAt" gorm:"index"`
	UpdatedAt             time.Time            `json:"updatedAt"`
	DeletedAt             gorm.DeletedAt       `json:"-" gorm:"index"`
	OrderNumber           string               `json:"orderNumber" gorm:"uniqueIndex;not null;type:varchar(50)"`
	CustomerID            *string              `json:"customerId,omitempty" gorm:"column:customer_id;type:varchar(50);index"`
	OrderType             string               `json:"orderType" gorm:"column:order_type;type:varchar(20);default:'retail'"`
	Source                string               `json:"source" gorm:"type:varchar(20);default:'web'"` // web / wa / tiktokshop / shopee
	CustomerName          string               `json:"customerName" gorm:"column:customer_name;default:''"`
	Email                 string               `json:"email"`
	Whatsapp              string               `json:"whatsapp"`
	Phone                 string               `json:"phone" gorm:"column:phone"`
	CustomerPhone         string               `json:"customerPhone" gorm:"column:customer_phone"`
	CustomerAddress       string               `json:"customerAddress" gorm:"column:customer_address"`
	ShippingAddress       string               `json:"shippingAddress" gorm:"column:shipping_address"`
	CustomerCity          string               `json:"customerCity,omitempty" gorm:"column:customer_city"`
	Subtotal              int                  `json:"subtotal" gorm:"default:0"`
	DiscountAmount        int                  `json:"discountAmount" gorm:"column:discount_amount;default:0"`
	VoucherCode           string               `json:"voucherCode,omitempty" gorm:"column:voucher_code"`
	ShippingCost          int                  `json:"shippingCost" gorm:"column:shipping_cost;default:0"`
	Total                 int                  `json:"total" gorm:"default:0"`
	TotalAmount           int                  `json:"totalAmount" gorm:"column:total_amount;default:0"`
	Status                OrderStatus          `json:"status" gorm:"type:varchar(30);default:'Baru';index"`
	PaymentStatus         string               `json:"paymentStatus" gorm:"column:payment_status;type:varchar(20);default:'unpaid';not null"` // unpaid / paid / failed / refund
	PaymentMethod         string               `json:"paymentMethod" gorm:"column:payment_method"`
	Courier               string               `json:"courier"`
	CourierService        string               `json:"courierService" gorm:"column:courier_service"`
	ResiNumber            string               `json:"resiNumber" gorm:"column:resi_number"`
	TrackingNumber        string               `json:"trackingNumber" gorm:"column:tracking_number"`
	EstimatedArrival      string               `json:"estimatedArrival" gorm:"column:estimated_arrival"`
	InvoiceURL            string               `json:"invoiceUrl,omitempty" gorm:"column:invoice_url"`
	MidtransOrderID       string               `json:"midtransOrderId,omitempty" gorm:"column:midtrans_order_id;type:varchar(100);index"`
	MidtransTransactionID string               `json:"midtransTransactionId,omitempty" gorm:"column:midtrans_transaction_id;type:varchar(100);index"`
	TransactionStatus     string               `json:"transactionStatus,omitempty" gorm:"column:transaction_status;type:varchar(50)"`
	BiteshipOrderID       string               `json:"biteshipOrderId,omitempty" gorm:"column:biteship_order_id;type:varchar(100);index"`
	BiteshipWaybillID     string               `json:"biteshipWaybillId,omitempty" gorm:"column:biteship_waybill_id;type:varchar(100);index"`
	BiteshipTrackingID    string               `json:"biteshipTrackingId,omitempty" gorm:"column:biteship_tracking_id;type:varchar(100);index"`
	PickupStatus          string               `json:"pickupStatus,omitempty" gorm:"column:pickup_status;type:varchar(50);default:'pending'"` // pending / requested / picked_up / drop_off / not_supported
	ShipmentError         string               `json:"shipmentError,omitempty" gorm:"column:shipment_error;type:text"`
	PaymentDetails        PaymentDetailsObject `json:"paymentDetails,omitempty" gorm:"column:payment_details;type:jsonb;serializer:json"`
	Items                 []OrderItem          `json:"items" gorm:"foreignKey:OrderID"`
	StatusHistory         []OrderStatusHistory `json:"statusHistory" gorm:"foreignKey:OrderID"`
	Payment               PaymentObject        `json:"payment" gorm:"type:jsonb;serializer:json"`
	CourierObj            CourierObject        `json:"courierObj" gorm:"column:courier_obj;type:jsonb;serializer:json"`
}

// ─── Discount / Voucher Models ───────────────────────────────────────────────

type Discount struct {
	ID          string         `json:"id" gorm:"primaryKey;type:varchar(50)"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	Code        string         `json:"code" gorm:"uniqueIndex;type:varchar(50);not null"`
	Type        string         `json:"type" gorm:"type:varchar(20);not null"` // percent / fixed
	Value       int            `json:"value" gorm:"not null"`                 // e.g. 10 (%) or 50000 (IDR)
	ValidFrom   time.Time      `json:"validFrom" gorm:"column:valid_from;not null"`
	ValidUntil  time.Time      `json:"validUntil" gorm:"column:valid_until;not null"`
	UsageLimit  int            `json:"usageLimit" gorm:"column:usage_limit;default:0"`
	UsedCount   int            `json:"usedCount" gorm:"column:used_count;default:0"`
	MinSpend    int            `json:"minSpend" gorm:"column:min_spend;default:0"`
	TargetScope string         `json:"targetScope" gorm:"column:target_scope;type:varchar(50);default:'all'"` // all / category / reseller
	Active      bool           `json:"active" gorm:"default:true"`
}

// ─── Admin Users & Settings ──────────────────────────────────────────────────

type AdminUser struct {
	ID           string         `json:"id" gorm:"primaryKey;type:varchar(50)"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
	Name         string         `json:"name" gorm:"not null"`
	Email        string         `json:"email" gorm:"uniqueIndex;type:varchar(100);not null"`
	PasswordHash string         `json:"-" gorm:"column:password_hash;not null"`
	Role         string         `json:"role" gorm:"type:varchar(50);default:'admin'"`
}

type Setting struct {
	ID        uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Key       string    `json:"key" gorm:"uniqueIndex;type:varchar(100);not null"`
	Value     string    `json:"value" gorm:"type:text;not null"`
}

type PaymentChannelSetting struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Desc    string `json:"desc"`
	Enabled bool   `json:"enabled"`
}

type StoreSettings struct {
	StoreName        string                  `json:"storeName"`
	Tagline          string                  `json:"tagline"`
	Address          string                  `json:"address"`
	WhatsappNumber   string                  `json:"whatsappNumber"`
	WhatsappDisplay  string                  `json:"whatsappDisplay"`
	WhatsappGreeting string                  `json:"whatsappGreeting,omitempty"`
	LogoURL          string                  `json:"logoUrl"`
	AccentColor      string                  `json:"accentColor"`
	ShopeeStoreURL   string                  `json:"shopeeStoreUrl,omitempty"`
	TiktokStoreURL   string                  `json:"tiktokStoreUrl,omitempty"`
	BannerImages     []string                `json:"bannerImages"`
	Couriers         []CourierOption         `json:"couriers"`
	PaymentChannels  []PaymentChannelSetting `json:"paymentChannels,omitempty"`
}

type CourierOption struct {
	Icon    string `json:"icon"`
	Name    string `json:"name"`
	Tier    string `json:"tier"`
	Checked bool   `json:"checked"`
}

// ─── Shipping Rates Model ────────────────────────────────────────────────────

type ShippingRate struct {
	ID            uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Origin        string    `json:"origin" gorm:"index:idx_shipping_cache;type:varchar(100)"`
	Destination   string    `json:"destination" gorm:"index:idx_shipping_cache;type:varchar(100)"`
	Weight        int       `json:"weight" gorm:"index:idx_shipping_cache"`
	Courier       string    `json:"courier" gorm:"index:idx_shipping_cache;type:varchar(50)"`
	Service       string    `json:"service" gorm:"index:idx_shipping_cache;type:varchar(50)"`
	Cost          int       `json:"cost" gorm:"not null"`
	EstimatedDays string    `json:"estimatedDays" gorm:"column:estimated_days;type:varchar(50)"`
	CachedAt      time.Time `json:"cachedAt" gorm:"not null"`
}

// ─── Legacy / Compatibility Models (Contact, Reseller, Payments) ─────────────

type ContactMessage struct {
	ID          uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"-"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	NamaLengkap string         `json:"namaLengkap" gorm:"not null"`
	Email       string         `json:"email" gorm:"not null"`
	Subjek      string         `json:"subjek" gorm:"not null"`
	Pesan       string         `json:"pesan" gorm:"type:text;not null"`
}

type Reseller struct {
	ID              string         `json:"id" gorm:"primaryKey;type:varchar(50)"`
	CreatedAt       time.Time      `json:"joinedAt" gorm:"column:joined_at"`
	UpdatedAt       time.Time      `json:"updatedAt"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
	Name            string         `json:"name" gorm:"not null"`
	City            string         `json:"city"`
	Province        string         `json:"province"`
	Avatar          string         `json:"avatar"`
	TierID          string         `json:"tierId" gorm:"column:tier_id;type:varchar(50)"`
	Badge           string         `json:"badge" gorm:"type:varchar(50);default:'Standard'"`
	TotalSales      int            `json:"totalSales" gorm:"column:total_sales"`
	LastRestockAt   time.Time      `json:"lastRestockAt" gorm:"column:last_restock_at"`
	Status          string         `json:"status" gorm:"type:varchar(20);default:'aktif'"`
	ContactPerson   string         `json:"contactPerson" gorm:"column:contact_person"`
	ContactWhatsapp string         `json:"contactWhatsapp" gorm:"column:contact_whatsapp"`
	Verified        bool           `json:"verified" gorm:"default:false"`
	OTP             string         `json:"-" gorm:"column:otp;type:varchar(6)"`
	OTPExpiresAt    *time.Time     `json:"-" gorm:"column:otp_expires_at"`
}

type WholesaleOrderItem struct {
	ID            uint   `json:"-" gorm:"primaryKey;autoIncrement"`
	OrderID       string `json:"orderId" gorm:"index;type:varchar(50)"`
	ProductID     string `json:"productId"`
	Title         string `json:"title"`
	Image         string `json:"image"`
	ColorName     string `json:"colorName"`
	ColorHex      string `json:"colorHex"`
	QtyDozen      int    `json:"qtyDozen"`
	PricePerDozen int    `json:"pricePerDozen"`
	Subtotal      int    `json:"subtotal"`
}

type WholesaleOrder struct {
	ID                  string               `json:"id" gorm:"primaryKey;type:varchar(50)"`
	CreatedAt           time.Time            `json:"createdAt"`
	UpdatedAt           time.Time            `json:"updatedAt"`
	DeletedAt           gorm.DeletedAt       `json:"-" gorm:"index"`
	OrderNumber         string               `json:"orderNumber" gorm:"uniqueIndex;not null"`
	ResellerID          string               `json:"resellerId"`
	ResellerName        string               `json:"resellerName"`
	ResellerTier        string               `json:"resellerTier"`
	ResellerCity        string               `json:"resellerCity"`
	ContactPerson       string               `json:"contactPerson"`
	ContactWhatsapp     string               `json:"contactWhatsapp"`
	Status              string               `json:"status"`
	Items               []WholesaleOrderItem `json:"items" gorm:"foreignKey:OrderID"`
	TotalAmount         int                  `json:"totalAmount"`
	DpAmount            int                  `json:"dpAmount"`
	DpPaid              bool                 `json:"dpPaid"`
	DpPaidAt            *time.Time           `json:"dpPaidAt,omitempty"`
	PelunasanPaid       bool                 `json:"pelunasanPaid"`
	PelunasanPaidAt     *time.Time           `json:"pelunasanPaidAt,omitempty"`
	ProductionStartDate *time.Time           `json:"productionStartDate,omitempty"`
	ProductionDays      int                  `json:"productionDays"`
	Courier             CourierObject        `json:"courier" gorm:"type:jsonb;serializer:json"`
	MoqCompliant        bool                 `json:"moqCompliant"`
}

type Payment struct {
	ID                  string         `json:"id" gorm:"primaryKey;type:varchar(50)"`
	CreatedAt           time.Time      `json:"createdAt"`
	UpdatedAt           time.Time      `json:"updatedAt"`
	DeletedAt           gorm.DeletedAt `json:"-" gorm:"index"`
	OrderID             string         `json:"orderId" gorm:"type:varchar(50);index;not null"`
	Provider            string         `json:"provider" gorm:"type:varchar(50);default:'midtrans'"`
	ProviderReferenceID string         `json:"providerReferenceId" gorm:"column:provider_reference_id;type:varchar(100);index"`
	Method              string         `json:"method" gorm:"type:varchar(50)"`
	Amount              int            `json:"amount" gorm:"not null"`
	Status              string         `json:"status" gorm:"type:varchar(20);default:'pending'"`
	PaidAt              *time.Time     `json:"paidAt"`
	RawWebhookPayload   string         `json:"rawWebhookPayload" gorm:"column:raw_webhook_payload;type:jsonb;serializer:json"`
}

type DiscountEvent struct {
	ID        string         `json:"id" gorm:"primaryKey;type:varchar(50)"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	Name      string         `json:"name" gorm:"not null"`
	Type      string         `json:"type" gorm:"type:varchar(20);not null"`
	Value     int            `json:"value" gorm:"not null"`
	Scope     string         `json:"scope" gorm:"type:varchar(20);not null"`
	ScopeRef  *string        `json:"scopeRef" gorm:"column:scope_ref;type:varchar(100)"`
	StartsAt  time.Time      `json:"startsAt" gorm:"column:starts_at;not null"`
	EndsAt    time.Time      `json:"endsAt" gorm:"column:ends_at;not null"`
	Active    bool           `json:"active" gorm:"default:true"`
}

// ─── Query, Pagination & Analytics Transfer Objects ──────────────────────────

type ProductFilters struct {
	Category string `json:"category"`
	Color    string `json:"color"`
	Size     string `json:"size"`
	Sort     string `json:"sort"`
	Page     int    `json:"page"`
	Limit    int    `json:"limit"`
	Query    string `json:"query"`
}

type PaginationMeta struct {
	Total int `json:"total"`
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

type PaginatedResponse[T any] struct {
	Data []T            `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

type AdminStatsRecentOrder struct {
	ID           string      `json:"id"`
	OrderNumber  string      `json:"orderNumber"`
	CustomerName string      `json:"customerName"`
	CustomerCity string      `json:"customerCity"`
	Total        int         `json:"total"`
	Status       OrderStatus `json:"status"`
	CreatedAt    time.Time   `json:"createdAt"`
}

type AdminStatsChartData struct {
	Label string `json:"label"`
	Sales int    `json:"sales"`
}

type AdminStats struct {
	TotalSales            int                     `json:"totalSales"`
	NewOrdersCount        int                     `json:"newOrdersCount"`
	ProcessingOrdersCount int                     `json:"processingOrdersCount"`
	LowStockCount         int                     `json:"lowStockCount"`
	ActiveOrdersCount     int                     `json:"activeOrdersCount"`
	ResellersCount        int                     `json:"resellersCount"`
	GrowthPct             float64                 `json:"growthPct"`
	RecentOrders          []AdminStatsRecentOrder `json:"recentOrders"`
	ChartData             []AdminStatsChartData   `json:"chartData"`
	TopProducts           []TopProductRanked      `json:"topProducts"`
}

type TopProductRanked struct {
	Name    string `json:"name"`
	Sold    int    `json:"sold"`
	Revenue int    `json:"revenue"`
	Image   string `json:"image,omitempty"`
}

type SalesTimeSeriesPoint struct {
	Day     string `json:"day"`
	Value   int    `json:"value"`
	Percent int    `json:"percent"`
}

type AnalyticsOverview struct {
	TotalPenjualan      int                    `json:"totalPenjualan"`
	GrowthPct           float64                `json:"growthPct"`
	JumlahOrderSelesai  int                    `json:"jumlahOrderSelesai"`
	RetailOrdersCount   int                    `json:"retailOrdersCount"`
	WholesaleOrdersCount int                   `json:"wholesaleOrdersCount"`
	RataRataNilaiOrder  int                    `json:"rataRataNilaiOrder"`
	SalesPoints         []SalesTimeSeriesPoint `json:"salesPoints"`
	RankedProducts      []TopProductRanked     `json:"rankedProducts"`
}

type ValidateVoucherRequest struct {
	Code     string `json:"code"`
	Subtotal int    `json:"subtotal"`
}

type ValidateVoucherResponse struct {
	Valid          bool   `json:"valid"`
	Code           string `json:"code"`
	DiscountAmount int    `json:"discountAmount"`
	Type           string `json:"type"`
	Value          int    `json:"value"`
	Message        string `json:"message"`
}

type WholesalePriceCalculationRequest struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

type WholesalePriceCalculationResponse struct {
	ProductID       string `json:"productId"`
	Quantity        int    `json:"quantity"`
	BasePrice       int    `json:"basePrice"`
	UnitPrice       int    `json:"unitPrice"`
	TotalPrice      int    `json:"totalPrice"`
	Savings         int    `json:"savings"`
	TierLabel       string `json:"tierLabel"`
	IsWholesale     bool   `json:"isWholesale"`
}
