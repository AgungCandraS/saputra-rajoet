package handlers_test

import (
	"bytes"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/saputra-rajut/backend/internal/domain"
	"github.com/saputra-rajut/backend/internal/handlers"
	"github.com/saputra-rajut/backend/internal/payment"
	"github.com/saputra-rajut/backend/internal/store"
)

type mockStore struct {
	store.Store
	orders map[string]*domain.Order
}

func newMockStore() *mockStore {
	return &mockStore{
		orders: make(map[string]*domain.Order),
	}
}

func (m *mockStore) CreateOrder(order *domain.Order) (*domain.Order, error) {
	if order.ID == "" {
		order.ID = fmt.Sprintf("ord-%d", time.Now().UnixNano())
	}
	if order.OrderNumber == "" {
		order.OrderNumber = fmt.Sprintf("SR-%d", time.Now().UnixNano())
	}
	order.Status = domain.StatusBaru
	order.PaymentStatus = "unpaid"
	m.orders[order.OrderNumber] = order
	return order, nil
}

func (m *mockStore) GetOrderByNumber(orderNumber string) (*domain.Order, error) {
	ord, ok := m.orders[orderNumber]
	if !ok {
		return nil, fmt.Errorf("order not found")
	}
	return ord, nil
}

func (m *mockStore) UpdateOrder(id string, order *domain.Order) error {
	m.orders[order.OrderNumber] = order
	return nil
}

func (m *mockStore) UpdateOrderStatus(id string, status string) error {
	for _, ord := range m.orders {
		if ord.ID == id {
			ord.Status = domain.OrderStatus(status)
			return nil
		}
	}
	return nil
}

func (m *mockStore) MarkOrderAsPaid(id string, biteshipAPIKey string) (*domain.Order, error) {
	for _, ord := range m.orders {
		if ord.ID == id {
			ord.PaymentStatus = "paid"
			ord.Status = domain.StatusDiproses
			if ord.ResiNumber == "" {
				ord.ResiNumber = "JT987654321"
				ord.TrackingNumber = "JT987654321"
				ord.BiteshipWaybillID = "JT987654321"
				ord.PickupStatus = "requested"
			}
			return ord, nil
		}
	}
	return nil, fmt.Errorf("order not found")
}

func (m *mockStore) RetryShipmentBooking(id string, biteshipAPIKey string) (*domain.Order, error) {
	for _, ord := range m.orders {
		if ord.ID == id {
			ord.BiteshipWaybillID = "JT999888777"
			ord.ResiNumber = "JT999888777"
			ord.TrackingNumber = "JT999888777"
			ord.Status = domain.StatusDiproses
			ord.PickupStatus = "requested"
			ord.ShipmentError = ""
			return ord, nil
		}
	}
	return nil, fmt.Errorf("order not found")
}

func (m *mockStore) UpdateShipmentTrackingStatus(orderNumberOrID, biteshipStatus, waybillID, note string) (*domain.Order, error) {
	for _, ord := range m.orders {
		if ord.ID == orderNumberOrID || ord.OrderNumber == orderNumberOrID || ord.BiteshipWaybillID == waybillID {
			if waybillID != "" {
				ord.ResiNumber = waybillID
				ord.TrackingNumber = waybillID
				ord.BiteshipWaybillID = waybillID
			}
			switch biteshipStatus {
			case "allocated", "picking_up":
				ord.PickupStatus = "requested"
			case "picked", "dropping_off", "in_transit", "on_process":
				ord.Status = domain.StatusDikirim
				ord.PickupStatus = "picked_up"
			case "delivered":
				ord.Status = domain.StatusSelesai
			}
			return ord, nil
		}
	}
	return nil, fmt.Errorf("order not found")
}

func setupTestApp(ms *mockStore) *fiber.App {
	app := fiber.New()
	api := app.Group("/api")
	handlers.SetupRoutes(api, ms)
	return app
}

func TestGetGatewayStatus(t *testing.T) {
	ms := newMockStore()
	app := setupTestApp(ms)

	req := httptest.NewRequest("GET", "/api/admin/gateway-status", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got: %d", resp.StatusCode)
	}

	var res struct {
		PaymentGateway struct {
			Provider      string `json:"provider"`
			StatusDisplay string `json:"statusDisplay"`
		} `json:"paymentGateway"`
		ShippingGateway struct {
			Provider      string `json:"provider"`
			StatusDisplay string `json:"statusDisplay"`
		} `json:"shippingGateway"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if res.PaymentGateway.Provider != "Midtrans" {
		t.Errorf("expected PaymentGateway provider Midtrans, got: %s", res.PaymentGateway.Provider)
	}
	if res.ShippingGateway.Provider == "" {
		t.Errorf("expected ShippingGateway provider to be populated")
	}
}

func TestMidtransWebhook_SignatureVerificationAndIdempotency(t *testing.T) {
	testServerKey := "SB-Mid-server-SECRETKEY123"
	os.Setenv("MIDTRANS_SERVER_KEY", testServerKey)
	defer os.Unsetenv("MIDTRANS_SERVER_KEY")

	ms := newMockStore()
	app := setupTestApp(ms)

	// Create test order
	orderNo := "SR-WEBHOOK-991"
	ord := &domain.Order{
		ID:          "ord-991",
		OrderNumber: orderNo,
		CustomerName: "Citra Lestari",
		Total:       175000,
		Courier:     "J&T Express",
	}
	_, _ = ms.CreateOrder(ord)

	// Calculate valid signature: SHA512(order_id + status_code + gross_amount + server_key)
	statusCode := "200"
	grossAmount := "175000"
	hasher := sha512.New()
	hasher.Write([]byte(orderNo + statusCode + grossAmount + testServerKey))
	validSig := hex.EncodeToString(hasher.Sum(nil))

	// 1. Invalid Signature Test -> MUST BE REJECTED 401
	invalidPayload := payment.MidtransNotificationPayload{
		OrderID:           orderNo,
		StatusCode:        statusCode,
		GrossAmount:       grossAmount,
		TransactionStatus: "settlement",
		SignatureKey:      "invalid_tampered_signature_hex",
		PaymentType:       "bank_transfer",
	}
	bInvalid, _ := json.Marshal(invalidPayload)
	req1 := httptest.NewRequest("POST", "/api/webhooks/midtrans", bytes.NewBuffer(bInvalid))
	req1.Header.Set("Content-Type", "application/json")
	resp1, err := app.Test(req1)
	if err != nil {
		t.Fatalf("req1 error: %v", err)
	}
	if resp1.StatusCode != http.StatusUnauthorized {
		t.Errorf("SECURITY FAILURE: expected 401 Unauthorized for invalid signature, got %d", resp1.StatusCode)
	}

	// Verify order status was NOT changed
	storedOrd, _ := ms.GetOrderByNumber(orderNo)
	if storedOrd.PaymentStatus == "paid" {
		t.Errorf("order must NOT be marked paid with invalid signature")
	}

	// 2. Valid Settlement Webhook -> Order status updated to Dibayar, resi auto-generated!
	validPayload := payment.MidtransNotificationPayload{
		OrderID:           orderNo,
		StatusCode:        statusCode,
		GrossAmount:       grossAmount,
		TransactionStatus: "settlement",
		SignatureKey:      validSig,
		PaymentType:       "bank_transfer",
		TransactionID:     "trx-midtrans-8888",
	}
	bValid, _ := json.Marshal(validPayload)
	req2 := httptest.NewRequest("POST", "/api/webhooks/midtrans", bytes.NewBuffer(bValid))
	req2.Header.Set("Content-Type", "application/json")
	resp2, err := app.Test(req2)
	if err != nil {
		t.Fatalf("req2 error: %v", err)
	}
	if resp2.StatusCode != http.StatusOK {
		t.Errorf("expected 200 OK for valid settlement notification, got %d", resp2.StatusCode)
	}

	// Check order after settlement
	storedOrd, _ = ms.GetOrderByNumber(orderNo)
	if storedOrd.PaymentStatus != "paid" {
		t.Errorf("expected PaymentStatus to be 'paid', got: %s", storedOrd.PaymentStatus)
	}
	if storedOrd.ResiNumber == "" {
		t.Errorf("expected automated courier resi to be generated, got empty resi")
	}

	// 3. Duplicate Webhook Notification -> Idempotency check!
	req3 := httptest.NewRequest("POST", "/api/webhooks/midtrans", bytes.NewBuffer(bValid))
	req3.Header.Set("Content-Type", "application/json")
	resp3, err := app.Test(req3)
	if err != nil {
		t.Fatalf("req3 error: %v", err)
	}
	if resp3.StatusCode != http.StatusOK {
		t.Errorf("expected 200 OK for duplicate notification, got %d", resp3.StatusCode)
	}

	var res3 map[string]interface{}
	_ = json.NewDecoder(resp3.Body).Decode(&res3)
	if res3["status"] != "already_paid" {
		t.Errorf("expected status 'already_paid' on duplicate notification, got %v", res3["status"])
	}

	// 4. Mandiri E-Channel Webhook -> Valid Settlement
	mandiriOrderNo := "SR-MANDIRI-101"
	_, _ = ms.CreateOrder(&domain.Order{
		ID:          "ord-mandiri-101",
		OrderNumber: mandiriOrderNo,
		CustomerName: "Ahmad Dani",
		Total:       200000,
		Courier:     "J&T Express",
	})

	hasher.Reset()
	hasher.Write([]byte(mandiriOrderNo + "200" + "200000" + testServerKey))
	mandiriSig := hex.EncodeToString(hasher.Sum(nil))

	mandiriPayload := payment.MidtransNotificationPayload{
		OrderID:           mandiriOrderNo,
		StatusCode:        "200",
		GrossAmount:       "200000",
		TransactionStatus: "settlement",
		SignatureKey:      mandiriSig,
		PaymentType:       "echannel",
		BillerCode:        "70012",
		BillKey:           "990123456789",
		TransactionID:     "trx-mandiri-123",
	}
	bMandiri, _ := json.Marshal(mandiriPayload)
	reqMandiri := httptest.NewRequest("POST", "/api/webhooks/midtrans", bytes.NewBuffer(bMandiri))
	reqMandiri.Header.Set("Content-Type", "application/json")
	respMandiri, err := app.Test(reqMandiri)
	if err != nil || respMandiri.StatusCode != http.StatusOK {
		t.Fatalf("failed Mandiri webhook test: %v, status: %d", err, respMandiri.StatusCode)
	}

	storedMandiri, _ := ms.GetOrderByNumber(mandiriOrderNo)
	if storedMandiri.PaymentStatus != "paid" || storedMandiri.PaymentDetails.BillerCode != "70012" {
		t.Errorf("expected Mandiri order to be paid with biller_code 70012, got: %+v", storedMandiri)
	}

	// 5. Credit Card Webhook -> Capture + Accept
	ccOrderNo := "SR-CC-202"
	_, _ = ms.CreateOrder(&domain.Order{
		ID:          "ord-cc-202",
		OrderNumber: ccOrderNo,
		CustomerName: "Rina Wijaya",
		Total:       500000,
		Courier:     "JNE Express",
	})

	hasher.Reset()
	hasher.Write([]byte(ccOrderNo + "200" + "500000" + testServerKey))
	ccSig := hex.EncodeToString(hasher.Sum(nil))

	ccPayload := payment.MidtransNotificationPayload{
		OrderID:           ccOrderNo,
		StatusCode:        "200",
		GrossAmount:       "500000",
		TransactionStatus: "capture",
		FraudStatus:       "accept",
		SignatureKey:      ccSig,
		PaymentType:       "credit_card",
		MaskedCard:        "4811-1111-XXXX-1114",
		Bank:              "bca",
		TransactionID:     "trx-cc-999",
	}
	bCC, _ := json.Marshal(ccPayload)
	reqCC := httptest.NewRequest("POST", "/api/webhooks/midtrans", bytes.NewBuffer(bCC))
	reqCC.Header.Set("Content-Type", "application/json")
	respCC, err := app.Test(reqCC)
	if err != nil || respCC.StatusCode != http.StatusOK {
		t.Fatalf("failed Credit Card webhook test: %v, status: %d", err, respCC.StatusCode)
	}

	storedCC, _ := ms.GetOrderByNumber(ccOrderNo)
	if storedCC.PaymentStatus != "paid" || storedCC.PaymentDetails.MaskedCard != "4811-1111-XXXX-1114" {
		t.Errorf("expected CC order to be paid with masked card, got: %+v", storedCC)
	}
}

func TestBiteshipWebhook_TrackingAndStateTransitions(t *testing.T) {
	ms := newMockStore()
	app := setupTestApp(ms)

	orderNo := "SR-BS-101"
	ord, _ := ms.CreateOrder(&domain.Order{
		ID:                "ord-bs-101",
		OrderNumber:       orderNo,
		CustomerName:      "Budi Santoso",
		Status:            domain.StatusDiproses,
		PaymentStatus:     "paid",
		Courier:           "J&T Express",
		BiteshipWaybillID: "JT11223344",
		ResiNumber:        "JT11223344",
		TrackingNumber:    "JT11223344",
		PickupStatus:      "requested",
	})

	// 1. Health check
	reqH := httptest.NewRequest("GET", "/api/webhooks/biteship", nil)
	respH, err := app.Test(reqH)
	if err != nil || respH.StatusCode != http.StatusOK {
		t.Fatalf("Biteship webhook health check failed: %v", err)
	}

	// 2. Webhook: courier picked up package -> status becomes Dikirim
	bsPayload1 := map[string]interface{}{
		"event":              "order.status",
		"order_id":           ord.ID,
		"status":             "in_transit",
		"courier_waybill_id": "JT11223344",
		"courier_company":    "jet",
		"note":               "Paket dalam perjalanan menuju kota tujuan.",
	}
	b1, _ := json.Marshal(bsPayload1)
	req1 := httptest.NewRequest("POST", "/api/webhooks/biteship", bytes.NewBuffer(b1))
	req1.Header.Set("Content-Type", "application/json")
	resp1, err := app.Test(req1)
	if err != nil || resp1.StatusCode != http.StatusOK {
		t.Fatalf("Biteship webhook in_transit failed: %v, status: %d", err, resp1.StatusCode)
	}

	stored1, _ := ms.GetOrderByNumber(orderNo)
	if stored1.Status != domain.StatusDikirim || stored1.PickupStatus != "picked_up" {
		t.Errorf("expected order status to be 'Dikirim' & PickupStatus 'picked_up', got status=%s, pickup=%s", stored1.Status, stored1.PickupStatus)
	}

	// 3. Webhook: delivered -> status becomes Selesai
	bsPayload2 := map[string]interface{}{
		"event":              "order.status",
		"order_id":           ord.ID,
		"status":             "delivered",
		"courier_waybill_id": "JT11223344",
		"note":               "Paket telah diterima oleh penerima.",
	}
	b2, _ := json.Marshal(bsPayload2)
	req2 := httptest.NewRequest("POST", "/api/webhooks/biteship", bytes.NewBuffer(b2))
	req2.Header.Set("Content-Type", "application/json")
	resp2, err := app.Test(req2)
	if err != nil || resp2.StatusCode != http.StatusOK {
		t.Fatalf("Biteship webhook delivered failed: %v, status: %d", err, resp2.StatusCode)
	}

	stored2, _ := ms.GetOrderByNumber(orderNo)
	if stored2.Status != domain.StatusSelesai {
		t.Errorf("expected order status to be 'Selesai', got status=%s", stored2.Status)
	}
}

func TestAdminRetryOrderShipment(t *testing.T) {
	ms := newMockStore()
	app := setupTestApp(ms)

	orderNo := "SR-RETRY-01"
	ord, _ := ms.CreateOrder(&domain.Order{
		ID:            "ord-retry-01",
		OrderNumber:   orderNo,
		CustomerName:  "Dewi Lestari",
		Status:        domain.StatusDibayar,
		PaymentStatus: "paid",
		Courier:       "SiCepat",
		ShipmentError: "Temporary network timeout to carrier",
	})

	req := httptest.NewRequest("POST", fmt.Sprintf("/api/admin/orders/%s/retry-shipment", ord.ID), nil)
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("Admin retry shipment failed: %v, status: %d", err, resp.StatusCode)
	}

	stored, _ := ms.GetOrderByNumber(orderNo)
	if stored.Status != domain.StatusDiproses || stored.BiteshipWaybillID != "JT999888777" {
		t.Errorf("expected order to be updated to Diproses with new waybill, got status=%s, waybill=%s", stored.Status, stored.BiteshipWaybillID)
	}
}
