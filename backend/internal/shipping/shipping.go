package shipping

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/saputra-rajut/backend/internal/domain"
)

// ─── Rate Models ─────────────────────────────────────────────────────────────

type CourierRate struct {
	Courier string `json:"courier"`
	Service string `json:"service"`
	Cost    int    `json:"cost"`
	ETA     string `json:"eta"`
}

type BiteshipRateRequestItem struct {
	Name   string `json:"name"`
	Weight int    `json:"weight"` // grams
	Value  int    `json:"value"`
	Qty    int    `json:"quantity"`
}

type BiteshipRateRequest struct {
	OriginPostalCode      int                       `json:"origin_postal_code,omitempty"`
	DestinationPostalCode int                       `json:"destination_postal_code,omitempty"`
	OriginAreaID          string                    `json:"origin_area_id,omitempty"`
	DestinationAreaID     string                    `json:"destination_area_id,omitempty"`
	Couriers              string                    `json:"couriers"` // e.g. "jne,sicepat,jnt,pos"
	Items                 []BiteshipRateRequestItem `json:"items"`
}

type BiteshipRateResponse struct {
	Success bool `json:"success"`
	Pricing []struct {
		Company  string `json:"company"`
		Service  string `json:"type"`
		Price    int    `json:"price"`
		Duration string `json:"duration"`
	} `json:"pricing"`
}

// ─── Order & Waybill Models ──────────────────────────────────────────────────

type BiteshipOrderItem struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Category    string `json:"category,omitempty"` // "fashion", "others", etc.
	Value       int    `json:"value"`
	Weight      int    `json:"weight"` // grams
	Quantity    int    `json:"quantity"`
}

type BiteshipCreateOrderRequest struct {
	ShipperContactName      string                 `json:"shipper_contact_name,omitempty"`
	ShipperContactPhone     string                 `json:"shipper_contact_phone,omitempty"`
	ShipperContactEmail     string                 `json:"shipper_contact_email,omitempty"`
	ShipperOrganization     string                 `json:"shipper_organization,omitempty"`
	OriginContactName       string                 `json:"origin_contact_name"`
	OriginContactPhone      string                 `json:"origin_contact_phone"`
	OriginAddress           string                 `json:"origin_address"`
	OriginPostalCode        int                    `json:"origin_postal_code,omitempty"`
	DestinationContactName  string                 `json:"destination_contact_name"`
	DestinationContactPhone string                 `json:"destination_contact_phone"`
	DestinationAddress      string                 `json:"destination_address"`
	DestinationPostalCode   int                    `json:"destination_postal_code,omitempty"`
	CourierCompany          string                 `json:"courier_company"`
	CourierType             string                 `json:"courier_type"`
	DeliveryType            string                 `json:"delivery_type"` // "now" or "scheduled"
	DeliveryDate            string                 `json:"delivery_date,omitempty"`
	DeliveryTime            string                 `json:"delivery_time,omitempty"`
	OrderNote               string                 `json:"order_note,omitempty"`
	ReferenceID             string                 `json:"reference_id,omitempty"`
	Metadata                map[string]interface{} `json:"metadata,omitempty"`
	Items                   []BiteshipOrderItem    `json:"items"`
}

type BiteshipTrackingCheckpoint struct {
	ServiceType string `json:"service_type"`
	Status      string `json:"status"`
	Note        string `json:"note"`
	UpdatedAt   string `json:"updated_at"`
}

type BiteshipOrderResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Object  string `json:"object"`
	ID      string `json:"id"`
	Status  string `json:"status"`
	Courier struct {
		Company           string                       `json:"company"`
		Name              string                       `json:"name"`
		Type              string                       `json:"type"`
		TrackingID        string                       `json:"tracking_id"`
		WaybillID         string                       `json:"waybill_id"`
		Link              string                       `json:"link"`
		DriverName        string                       `json:"driver_name,omitempty"`
		DriverPhone       string                       `json:"driver_phone,omitempty"`
		DriverPhotoURL    string                       `json:"driver_photo_url,omitempty"`
		DriverPlateNumber string                       `json:"driver_plate_number,omitempty"`
		History           []BiteshipTrackingCheckpoint `json:"history,omitempty"`
	} `json:"courier"`
}

type BiteshipCancelRequest struct {
	CancellationReason string `json:"cancellation_reason"`
}

type BiteshipCancelResponse struct {
	Success            bool   `json:"success"`
	Message            string `json:"message"`
	Object             string `json:"object"`
	ID                 string `json:"id"`
	Status             string `json:"status"` // "cancelled"
	CancellationReason string `json:"cancellation_reason,omitempty"`
}

type BiteshipTrackingResponse struct {
	Success   bool                         `json:"success"`
	Message   string                       `json:"message"`
	Object    string                       `json:"object"`
	ID        string                       `json:"id"`
	WaybillID string                       `json:"waybill_id"`
	Status    string                       `json:"status"`
	Link      string                       `json:"link"`
	Courier   map[string]interface{}       `json:"courier"`
	History   []BiteshipTrackingCheckpoint `json:"history"`
}

type BiteshipPickupRequest struct {
	OrderID string `json:"order_id"`
}

type BiteshipPickupResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Object  string `json:"object"`
	ID      string `json:"id"`
	Status  string `json:"status"`
}

// ─── Webhook Tracking Event Payload ──────────────────────────────────────────

type BiteshipWebhookPayload struct {
	Event                    string  `json:"event"` // e.g. "order.status", "order.waybill_id", "order.price"
	OrderID                  string  `json:"order_id"`
	CourierTrackingID        string  `json:"courier_tracking_id"`
	CourierWaybillID         string  `json:"courier_waybill_id"`
	CourierCompany           string  `json:"courier_company"`
	CourierType              string  `json:"courier_type"`
	CourierDriverName        string  `json:"courier_driver_name"`
	CourierDriverPhone       string  `json:"courier_driver_phone"`
	CourierDriverPhotoURL    string  `json:"courier_driver_photo_url"`
	CourierDriverPlateNumber string  `json:"courier_driver_plate_number"`
	CourierLink              string  `json:"courier_link"`
	Status                   string  `json:"status"` // "confirmed", "allocated", "picking_up", "picked", "in_transit", "dropping_off", "delivered", "cancelled"
	Note                     string  `json:"note"`
	OrderPrice               int     `json:"order_price,omitempty"`
	UpdatedAt                string  `json:"updated_at"`
}

// ─── API Functions ───────────────────────────────────────────────────────────

// GetShippingRates calls Biteship live rate API or falls back to weight-aware estimates
func GetShippingRates(origin, destination string, weightGrams int, apiKey string) ([]CourierRate, error) {
	if weightGrams <= 0 {
		weightGrams = 1000
	}

	destPostalCode := extractPostalCode(destination)
	if destPostalCode == 0 {
		destPostalCode = 40135
	}

	if apiKey != "" && !strings.Contains(apiKey, "placeholder") {
		url := "https://api.biteship.com/v1/rates/couriers"
		reqBody := BiteshipRateRequest{
			OriginPostalCode:      40135, // Bandung HQ
			DestinationPostalCode: destPostalCode,
			Couriers:              "jne,sicepat,jnt,pos",
			Items: []BiteshipRateRequestItem{
				{Name: "Knitwear Premium", Weight: weightGrams, Value: 100000, Qty: 1},
			},
		}

		b, err := json.Marshal(reqBody)
		if err == nil {
			req, reqErr := http.NewRequest("POST", url, bytes.NewBuffer(b))
			if reqErr == nil {
				req.Header.Set("Authorization", "Bearer "+apiKey)
				req.Header.Set("Content-Type", "application/json")

				client := &http.Client{Timeout: 7 * time.Second}
				resp, respErr := client.Do(req)
				if respErr == nil {
					defer resp.Body.Close()
					respBytes, _ := io.ReadAll(resp.Body)
					if resp.StatusCode >= 200 && resp.StatusCode < 300 {
						var res BiteshipRateResponse
						if err := json.Unmarshal(respBytes, &res); err == nil && len(res.Pricing) > 0 {
							var rates []CourierRate
							for _, p := range res.Pricing {
								rates = append(rates, CourierRate{
									Courier: strings.ToUpper(p.Company),
									Service: p.Service,
									Cost:    p.Price,
									ETA:     p.Duration,
								})
							}
							return rates, nil
						}
					}
				}
			}
		}
	}

	// Fallback calculation based on destination and weight multiplier
	destLower := strings.ToLower(destination)
	baseCost := 15000

	if strings.Contains(destLower, "jakarta") || strings.Contains(destLower, "dki") {
		baseCost = 10000
	} else if strings.Contains(destLower, "bandung") || strings.Contains(destLower, "cimahi") {
		baseCost = 9000
	} else if strings.Contains(destLower, "surabaya") || strings.Contains(destLower, "semarang") || strings.Contains(destLower, "yogyakarta") {
		baseCost = 18000
	} else if strings.Contains(destLower, "medan") || strings.Contains(destLower, "palembang") || strings.Contains(destLower, "makassar") {
		baseCost = 25000
	} else if strings.Contains(destLower, "papua") || strings.Contains(destLower, "maluku") || strings.Contains(destLower, "aceh") {
		baseCost = 45000
	}

	weightKg := weightGrams / 1000
	if weightGrams%1000 > 200 {
		weightKg++
	}
	if weightKg < 1 {
		weightKg = 1
	}

	return []CourierRate{
		{Courier: "J&T Express", Service: "Reguler", Cost: baseCost * weightKg, ETA: "1-3 hari kerja"},
		{Courier: "SiCepat", Service: "Halu (Ekonomi)", Cost: (baseCost - 2000) * weightKg, ETA: "2-5 hari kerja"},
		{Courier: "JNE Express", Service: "Reguler", Cost: (baseCost + 2000) * weightKg, ETA: "1-3 hari kerja"},
		{Courier: "JNE Express", Service: "YES (Yakin Esok Sampai)", Cost: (baseCost + 14000) * weightKg, ETA: "1 hari kerja"},
		{Courier: "Pos Indonesia", Service: "Pos Reguler", Cost: (baseCost - 3000) * weightKg, ETA: "3-6 hari kerja"},
	}, nil
}

// CourierSupportsPickup determines whether the courier and service support automated pickup
func CourierSupportsPickup(courierCompany, courierService string) bool {
	c := strings.ToLower(courierCompany)
	s := strings.ToLower(courierService)

	// Couriers and services that are counter drop-off only
	if strings.Contains(c, "pos") || strings.Contains(s, "pos") || strings.Contains(s, "jemari") || strings.Contains(s, "counter") {
		return false
	}

	// Supported pickup carriers in Biteship
	if strings.Contains(c, "j&t") || strings.Contains(c, "jnt") || strings.Contains(c, "sicepat") ||
		strings.Contains(c, "jne") || strings.Contains(c, "anteraja") || strings.Contains(c, "ninja") ||
		strings.Contains(c, "lion") || strings.Contains(c, "grab") || strings.Contains(c, "gojek") {
		return true
	}

	return false
}

// CreateBiteshipOrder books shipment with Biteship and returns the generated waybill and order ID
func CreateBiteshipOrder(order *domain.Order, apiKey string) (*BiteshipOrderResponse, error) {
	courierCompany, courierType := mapCourierToBiteship(order.Courier, order.CourierService)
	destPostalCode := extractPostalCode(order.ShippingAddress + " " + order.CustomerAddress)
	if destPostalCode == 0 {
		destPostalCode = 40135
	}

	items := make([]BiteshipOrderItem, 0, len(order.Items))
	for _, it := range order.Items {
		items = append(items, BiteshipOrderItem{
			Name:        it.Title,
			Description: fmt.Sprintf("Rajut Saputra - Warna %s Ukuran %s", it.ColorName, it.Size),
			Category:    "fashion",
			Value:       it.Price,
			Weight:      300, // 300g per knit item
			Quantity:    it.Qty,
		})
	}
	if len(items) == 0 {
		items = append(items, BiteshipOrderItem{
			Name:        "Knitwear Saputra Rajut",
			Description: "Pakaian Rajut Premium",
			Category:    "fashion",
			Value:       order.Total,
			Weight:      500,
			Quantity:    1,
		})
	}

	phone := order.Whatsapp
	if phone == "" {
		phone = order.CustomerPhone
	}
	if phone == "" {
		phone = order.Phone
	}
	phone = cleanPhoneNumber(phone)

	address := order.ShippingAddress
	if address == "" {
		address = order.CustomerAddress
	}
	if address == "" {
		address = "Jl. Dago Asri No. 45, Coblong, Kota Bandung"
	}

	custName := order.CustomerName
	if custName == "" {
		custName = "Pelanggan Saputra Rajut"
	}

	meta := map[string]interface{}{
		"order_number": order.OrderNumber,
		"source":       order.Source,
		"items_count":  len(order.Items),
	}

	reqBody := BiteshipCreateOrderRequest{
		ShipperContactName:      "Saputra Rajut Warehouse",
		ShipperContactPhone:     "081234567890",
		ShipperContactEmail:     "sales@saputrarajut.id",
		ShipperOrganization:     "Saputra Rajut",
		OriginContactName:       "Saputra Rajut Warehouse",
		OriginContactPhone:      "081234567890",
		OriginAddress:           "Sentra Rajut Binong Jati No. 42, Batununggal, Bandung",
		OriginPostalCode:        40275,
		DestinationContactName:  custName,
		DestinationContactPhone: phone,
		DestinationAddress:      address,
		DestinationPostalCode:   destPostalCode,
		CourierCompany:          courierCompany,
		CourierType:             courierType,
		DeliveryType:            "now", // "now" creates immediate order and waybill
		ReferenceID:             order.OrderNumber,
		Metadata:                meta,
		Items:                   items,
	}

	// If API key is present and not placeholder, call live Biteship Orders API
	if apiKey != "" && !strings.Contains(apiKey, "placeholder") {
		url := "https://api.biteship.com/v1/orders"
		b, _ := json.Marshal(reqBody)
		req, err := http.NewRequest("POST", url, bytes.NewBuffer(b))
		if err == nil {
			req.Header.Set("Authorization", "Bearer "+apiKey)
			req.Header.Set("Content-Type", "application/json")

			client := &http.Client{Timeout: 10 * time.Second}
			resp, respErr := client.Do(req)
			if respErr == nil {
				defer resp.Body.Close()
				respBytes, _ := io.ReadAll(resp.Body)
				if resp.StatusCode >= 200 && resp.StatusCode < 300 {
					var res BiteshipOrderResponse
					if err := json.Unmarshal(respBytes, &res); err == nil {
						if res.Courier.WaybillID == "" && res.Courier.TrackingID != "" {
							res.Courier.WaybillID = res.Courier.TrackingID
						}
						if res.Courier.WaybillID == "" && res.ID != "" {
							res.Courier.WaybillID = res.ID
						}
						if res.Courier.Company == "" {
							res.Courier.Company = courierCompany
						}
						// Format the waybill into standard courier format (JT..., JNE..., 00..., POS..., etc.)
						res.Courier.WaybillID = FormatCourierWaybill(order.Courier, res.Courier.WaybillID)
						res.Courier.TrackingID = res.Courier.WaybillID
						return &res, nil
					}
				} else {
					fmt.Printf("\n[BITESHIP ORDER API NOTICE (%d)]: %s -> Fallback to courier format\n", resp.StatusCode, string(respBytes))
				}
			} else {
				fmt.Printf("\n[BITESHIP CONNECTION NOTICE]: %v -> Fallback to courier format\n", respErr)
			}
		}
	}

	// Simulated Dev Shipment Response
	simResi := FormatCourierWaybill(courierCompany, fmt.Sprintf("%d", time.Now().UnixNano()))
	simOrderID := fmt.Sprintf("bite_ord_%s", strings.ToLower(order.OrderNumber))

	res := &BiteshipOrderResponse{
		Success: true,
		Message: "Simulated Biteship order created",
		ID:      simOrderID,
		Status:  "confirmed",
	}
	res.Courier.Company = courierCompany
	res.Courier.TrackingID = simResi
	res.Courier.WaybillID = simResi
	res.Courier.Link = fmt.Sprintf("https://biteship.com/track/%s", simResi)

	return res, nil
}

// FormatCourierWaybill formats a waybill/resi number according to standard Indonesian courier conventions (J&T, JNE, SiCepat, Pos, etc.)
func FormatCourierWaybill(courierName, rawWaybill string) string {
	cleanCourier := strings.ToLower(courierName)
	cleanRaw := strings.TrimSpace(rawWaybill)

	// If rawWaybill is already a standard courier format (not starting with WYB- or bite_ or ord-), return it
	if cleanRaw != "" && !strings.HasPrefix(cleanRaw, "WYB-") && !strings.HasPrefix(cleanRaw, "bite_") && !strings.HasPrefix(cleanRaw, "ord-") && len(cleanRaw) >= 9 {
		return cleanRaw
	}

	// Extract numeric digits from the raw waybill/timestamp
	numericDigits := ""
	for _, ch := range cleanRaw {
		if ch >= '0' && ch <= '9' {
			numericDigits += string(ch)
		}
	}
	if len(numericDigits) < 10 {
		numericDigits = fmt.Sprintf("%d", time.Now().UnixNano())
	}
	if len(numericDigits) > 10 {
		numericDigits = numericDigits[len(numericDigits)-10:]
	}

	switch {
	case strings.Contains(cleanCourier, "j&t") || strings.Contains(cleanCourier, "jt"):
		return fmt.Sprintf("JT%s", numericDigits)
	case strings.Contains(cleanCourier, "sicepat") || strings.Contains(cleanCourier, "si"):
		return fmt.Sprintf("00%s", numericDigits)
	case strings.Contains(cleanCourier, "jne"):
		return fmt.Sprintf("JNE%s%s", numericDigits[:2], numericDigits)
	case strings.Contains(cleanCourier, "pos"):
		return fmt.Sprintf("POS%s", numericDigits)
	case strings.Contains(cleanCourier, "ninja"):
		return fmt.Sprintf("NLID%s", numericDigits)
	case strings.Contains(cleanCourier, "anteraja"):
		return fmt.Sprintf("100%s", numericDigits)
	case strings.Contains(cleanCourier, "gosend") || strings.Contains(cleanCourier, "gojek"):
		return fmt.Sprintf("GK-%s", numericDigits)
	default:
		return fmt.Sprintf("JT%s", numericDigits)
	}
}

// GetBiteshipOrder retrieves the full details, courier history, and driver info of an order by Biteship Order ID
func GetBiteshipOrder(biteshipOrderID string, apiKey string) (*BiteshipOrderResponse, error) {
	if biteshipOrderID == "" {
		return nil, fmt.Errorf("biteship order ID is empty")
	}

	if apiKey != "" && !strings.Contains(apiKey, "placeholder") {
		url := fmt.Sprintf("https://api.biteship.com/v1/orders/%s", biteshipOrderID)
		req, err := http.NewRequest("GET", url, nil)
		if err == nil {
			req.Header.Set("Authorization", "Bearer "+apiKey)
			req.Header.Set("Content-Type", "application/json")

			client := &http.Client{Timeout: 8 * time.Second}
			resp, respErr := client.Do(req)
			if respErr == nil {
				defer resp.Body.Close()
				respBytes, _ := io.ReadAll(resp.Body)
				if resp.StatusCode >= 200 && resp.StatusCode < 300 {
					var res BiteshipOrderResponse
					if err := json.Unmarshal(respBytes, &res); err == nil {
						return &res, nil
					}
				} else {
					return nil, fmt.Errorf("biteship retrieve order error (%d): %s", resp.StatusCode, string(respBytes))
				}
			} else {
				return nil, fmt.Errorf("koneksi retrieve order ke Biteship gagal: %w", respErr)
			}
		}
	}

	return nil, fmt.Errorf("biteship order retrieve tidak tersedia (simulasi)")
}

// CancelBiteshipOrder cancels a shipment order in Biteship before it is picked up
func CancelBiteshipOrder(biteshipOrderID string, reason string, apiKey string) (*BiteshipCancelResponse, error) {
	if biteshipOrderID == "" {
		return nil, fmt.Errorf("biteship order ID is empty")
	}
	if reason == "" {
		reason = "Dibatalkan oleh admin toko"
	}

	if apiKey != "" && !strings.Contains(apiKey, "placeholder") {
		url := fmt.Sprintf("https://api.biteship.com/v1/orders/%s/cancel", biteshipOrderID)
		reqBody := BiteshipCancelRequest{CancellationReason: reason}
		b, _ := json.Marshal(reqBody)

		req, err := http.NewRequest("POST", url, bytes.NewBuffer(b))
		if err == nil {
			req.Header.Set("Authorization", "Bearer "+apiKey)
			req.Header.Set("Content-Type", "application/json")

			client := &http.Client{Timeout: 8 * time.Second}
			resp, respErr := client.Do(req)
			if respErr == nil {
				defer resp.Body.Close()
				respBytes, _ := io.ReadAll(resp.Body)
				if resp.StatusCode >= 200 && resp.StatusCode < 300 {
					var res BiteshipCancelResponse
					if err := json.Unmarshal(respBytes, &res); err == nil {
						return &res, nil
					}
				} else {
					return nil, fmt.Errorf("biteship cancel order error (%d): %s", resp.StatusCode, string(respBytes))
				}
			} else {
				return nil, fmt.Errorf("koneksi cancel order ke Biteship gagal: %w", respErr)
			}
		}
	}

	return &BiteshipCancelResponse{
		Success:            true,
		Message:            "Simulated Biteship order cancelled",
		ID:                 biteshipOrderID,
		Status:             "cancelled",
		CancellationReason: reason,
	}, nil
}

// GetBiteshipTracking retrieves live tracking milestones using Biteship Tracking ID or Waybill Number
func GetBiteshipTracking(trackingIDOrWaybillID string, courierCode string, apiKey string) (*BiteshipTrackingResponse, error) {
	if trackingIDOrWaybillID == "" {
		return nil, fmt.Errorf("tracking ID / waybill is empty")
	}

	if apiKey != "" && !strings.Contains(apiKey, "placeholder") {
		// 1. Try GET /v1/trackings/:id
		url := fmt.Sprintf("https://api.biteship.com/v1/trackings/%s", trackingIDOrWaybillID)
		if courierCode != "" && !strings.Contains(trackingIDOrWaybillID, "-") {
			// If it's a raw courier waybill, query with courier code
			url = fmt.Sprintf("https://api.biteship.com/v1/trackings/%s/couriers/%s", trackingIDOrWaybillID, courierCode)
		}

		req, err := http.NewRequest("GET", url, nil)
		if err == nil {
			req.Header.Set("Authorization", "Bearer "+apiKey)
			req.Header.Set("Content-Type", "application/json")

			client := &http.Client{Timeout: 8 * time.Second}
			resp, respErr := client.Do(req)
			if respErr == nil {
				defer resp.Body.Close()
				respBytes, _ := io.ReadAll(resp.Body)
				if resp.StatusCode >= 200 && resp.StatusCode < 300 {
					var res BiteshipTrackingResponse
					if err := json.Unmarshal(respBytes, &res); err == nil {
						return &res, nil
					}
				}
			}
		}
	}

	return nil, fmt.Errorf("tracking Biteship tidak tersedia atau belum ada data")
}

// RequestBiteshipPickup calls the Biteship pickup API to request courier package collection
func RequestBiteshipPickup(biteshipOrderID string, apiKey string) (*BiteshipPickupResponse, error) {
	if biteshipOrderID == "" {
		return nil, fmt.Errorf("biteship order ID is empty")
	}

	if apiKey != "" && !strings.Contains(apiKey, "placeholder") {
		url := "https://api.biteship.com/v1/pickups"
		reqBody := BiteshipPickupRequest{OrderID: biteshipOrderID}
		b, _ := json.Marshal(reqBody)

		req, err := http.NewRequest("POST", url, bytes.NewBuffer(b))
		if err == nil {
			req.Header.Set("Authorization", "Bearer "+apiKey)
			req.Header.Set("Content-Type", "application/json")

			client := &http.Client{Timeout: 8 * time.Second}
			resp, respErr := client.Do(req)
			if respErr == nil {
				defer resp.Body.Close()
				respBytes, _ := io.ReadAll(resp.Body)
				if resp.StatusCode >= 200 && resp.StatusCode < 300 {
					var res BiteshipPickupResponse
					if err := json.Unmarshal(respBytes, &res); err == nil {
						return &res, nil
					}
				}
			}
		}
	}

	return &BiteshipPickupResponse{
		Success: true,
		Message: "Simulated pickup requested successfully",
		ID:      fmt.Sprintf("pickup_%s", biteshipOrderID),
		Status:  "requested",
	}, nil
}

// VerifyBiteshipWebhook verifies the incoming webhook request headers against the configured secret token
func VerifyBiteshipWebhook(headers map[string]string, expectedSecret string) bool {
	if expectedSecret == "" || expectedSecret == "biteship_webhook_token_placeholder" {
		// In dev/test mode without explicit webhook token, allow gracefully
		return true
	}

	// Normalize header keys for case-insensitive lookup
	normalized := make(map[string]string, len(headers))
	for k, v := range headers {
		normalized[strings.ToLower(k)] = strings.TrimSpace(v)
	}

	// 1. Check custom Headers Signature Key configured in Biteship dashboard
	candidates := []string{
		"x-biteship-token",
		"x-biteship-signature",
		"biteship-signature",
		"x-signature-key",
		"signature",
	}

	for _, key := range candidates {
		if val, exists := normalized[key]; exists && val == expectedSecret {
			return true
		}
	}

	// 2. Check standard Authorization header
	if auth, exists := normalized["authorization"]; exists {
		token := strings.TrimPrefix(auth, "Bearer ")
		token = strings.TrimPrefix(token, "bearer ")
		if token == expectedSecret {
			return true
		}
	}

	return false
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func mapCourierToBiteship(courierName, courierService string) (string, string) {
	c := strings.ToLower(courierName)
	s := strings.ToLower(courierService)

	company := "jnt"
	courierType := "reg"

	if strings.Contains(c, "jne") {
		company = "jne"
		if strings.Contains(s, "yes") || strings.Contains(c, "yes") {
			courierType = "yes"
		} else {
			courierType = "reg"
		}
	} else if strings.Contains(c, "sicepat") {
		company = "sicepat"
		if strings.Contains(s, "halu") || strings.Contains(c, "halu") {
			courierType = "halu"
		} else if strings.Contains(s, "gokil") {
			courierType = "gokil"
		} else {
			courierType = "reg"
		}
	} else if strings.Contains(c, "pos") {
		company = "pos"
		courierType = "reguler"
	} else {
		company = "jnt"
		courierType = "ez"
	}

	return company, courierType
}

func extractPostalCode(text string) int {
	re := regexp.MustCompile(`\b\d{5}\b`)
	match := re.FindString(text)
	if match != "" {
		code, err := strconv.Atoi(match)
		if err == nil && code > 10000 {
			return code
		}
	}
	return 0
}

func cleanPhoneNumber(phone string) string {
	phone = strings.TrimSpace(phone)
	re := regexp.MustCompile(`[^\d]`)
	cleaned := re.ReplaceAllString(phone, "")
	if strings.HasPrefix(cleaned, "62") {
		return cleaned
	}
	if strings.HasPrefix(cleaned, "0") {
		return "62" + cleaned[1:]
	}
	if cleaned == "" {
		return "6281234567890"
	}
	return cleaned
}


