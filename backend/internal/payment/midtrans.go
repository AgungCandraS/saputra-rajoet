package payment

import (
	"bytes"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/saputra-rajut/backend/internal/config"
	"github.com/saputra-rajut/backend/internal/domain"
)

// ─── Midtrans Request Structs ────────────────────────────────────────────────

type MidtransTransactionDetails struct {
	OrderID     string `json:"order_id"`
	GrossAmount int    `json:"gross_amount"`
}

type MidtransAddress struct {
	FirstName   string `json:"first_name,omitempty"`
	LastName    string `json:"last_name,omitempty"`
	Address     string `json:"address,omitempty"`
	City        string `json:"city,omitempty"`
	PostalCode  string `json:"postal_code,omitempty"`
	Phone       string `json:"phone,omitempty"`
	CountryCode string `json:"country_code,omitempty"`
}

type MidtransCustomerDetails struct {
	FirstName       string           `json:"first_name,omitempty"`
	LastName        string           `json:"last_name,omitempty"`
	Email           string           `json:"email,omitempty"`
	Phone           string           `json:"phone,omitempty"`
	BillingAddress  *MidtransAddress `json:"billing_address,omitempty"`
	ShippingAddress *MidtransAddress `json:"shipping_address,omitempty"`
}

type MidtransItemDetail struct {
	ID       string `json:"id"`
	Price    int    `json:"price"`
	Quantity int    `json:"quantity"`
	Name     string `json:"name"`
}

type MidtransBankTransfer struct {
	Bank     string `json:"bank"`
	VaNumber string `json:"va_number,omitempty"`
}

type MidtransEchannel struct {
	BillInfo1 string `json:"bill_info1"`
	BillInfo2 string `json:"bill_info2"`
}

type MidtransGopay struct {
	EnableCallback bool   `json:"enable_callback,omitempty"`
	CallbackURL    string `json:"callback_url,omitempty"`
}

type MidtransShopeepay struct {
	CallbackURL string `json:"callback_url,omitempty"`
}

type MidtransQris struct {
	Acquirer string `json:"acquirer,omitempty"`
}

type MidtransCreditCard struct {
	TokenID        string `json:"token_id"`
	Authentication bool   `json:"authentication"`
}

type MidtransCstore struct {
	Store   string `json:"store"`
	Message string `json:"message,omitempty"`
}

type MidtransChargeRequest struct {
	PaymentType        string                     `json:"payment_type"`
	TransactionDetails MidtransTransactionDetails `json:"transaction_details"`
	CustomerDetails    *MidtransCustomerDetails   `json:"customer_details,omitempty"`
	ItemDetails        []MidtransItemDetail       `json:"item_details,omitempty"`
	BankTransfer       *MidtransBankTransfer      `json:"bank_transfer,omitempty"`
	Echannel           *MidtransEchannel          `json:"echannel,omitempty"`
	Gopay              *MidtransGopay             `json:"gopay,omitempty"`
	Shopeepay          *MidtransShopeepay         `json:"shopeepay,omitempty"`
	Qris               *MidtransQris              `json:"qris,omitempty"`
	CreditCard         *MidtransCreditCard        `json:"credit_card,omitempty"`
	Cstore             *MidtransCstore            `json:"cstore,omitempty"`
}

// ─── Midtrans Response Structs ───────────────────────────────────────────────

type MidtransVANumber struct {
	Bank     string `json:"bank"`
	VANumber string `json:"va_number"`
}

type MidtransAction struct {
	Name   string `json:"name"`
	Method string `json:"method"`
	URL    string `json:"url"`
}

type MidtransChargeResponse struct {
	StatusCode         string             `json:"status_code"`
	StatusMessage      string             `json:"status_message"`
	TransactionID      string             `json:"transaction_id"`
	OrderID            string             `json:"order_id"`
	GrossAmount        string             `json:"gross_amount"`
	Currency           string             `json:"currency"`
	PaymentType        string             `json:"payment_type"`
	TransactionTime    string             `json:"transaction_time"`
	TransactionStatus  string             `json:"transaction_status"`
	FraudStatus        string             `json:"fraud_status"`
	VANumbers          []MidtransVANumber `json:"va_numbers,omitempty"`
	PermataVANumber    string             `json:"permata_va_number,omitempty"`
	BillKey            string             `json:"bill_key,omitempty"`
	BillerCode         string             `json:"biller_code,omitempty"`
	QRString           string             `json:"qr_string,omitempty"`
	PaymentCode        string             `json:"payment_code,omitempty"`
	Store              string             `json:"store,omitempty"`
	Actions            []MidtransAction   `json:"actions,omitempty"`
	RedirectURL        string             `json:"redirect_url,omitempty"`
	MaskedCard         string             `json:"masked_card,omitempty"`
	ValidationMessages []string           `json:"validation_messages,omitempty"`
}

type MidtransNotificationPayload struct {
	TransactionTime     string             `json:"transaction_time"`
	TransactionStatus   string             `json:"transaction_status"`
	TransactionID       string             `json:"transaction_id"`
	StatusMessage       string             `json:"status_message"`
	StatusCode          string             `json:"status_code"`
	SignatureKey        string             `json:"signature_key"`
	PaymentType         string             `json:"payment_type"`
	OrderID             string             `json:"order_id"`
	MerchantID          string             `json:"merchant_id"`
	GrossAmount         string             `json:"gross_amount"`
	FraudStatus         string             `json:"fraud_status"`
	Currency            string             `json:"currency"`
	SettlementTime      string             `json:"settlement_time"`
	ApprovalCode        string             `json:"approval_code"`
	VANumbers           []MidtransVANumber `json:"va_numbers,omitempty"`
	PermataVANumber     string             `json:"permata_va_number,omitempty"`
	BillKey             string             `json:"bill_key,omitempty"`
	BillerCode          string             `json:"biller_code,omitempty"`
	PaymentCode         string             `json:"payment_code,omitempty"`
	Store               string             `json:"store,omitempty"`
	MaskedCard          string             `json:"masked_card,omitempty"`
	Bank                string             `json:"bank,omitempty"`
	Issuer              string             `json:"issuer,omitempty"`
	Acquirer            string             `json:"acquirer,omitempty"`
	ChannelResponseCode string             `json:"channel_response_code,omitempty"`
	ChannelResponseMessage string          `json:"channel_response_message,omitempty"`
}

// ─── Parsed Webhook Result ──────────────────────────────────────────────────

type ParsedWebhookResult struct {
	PaymentMethodTitle string
	IsPaid             bool
	IsPending          bool
	IsFailed           bool
	FailureReason      string
	PaymentDetails     domain.PaymentDetailsObject
	Warning            string
}

// ParseWebhookNotification parses Midtrans webhook notification payload per payment method.
func ParseWebhookNotification(payload MidtransNotificationPayload) ParsedWebhookResult {
	res := ParsedWebhookResult{
		PaymentDetails: domain.PaymentDetailsObject{
			PaymentType: payload.PaymentType,
		},
	}

	statusLower := strings.ToLower(strings.TrimSpace(payload.TransactionStatus))
	fraudLower := strings.ToLower(strings.TrimSpace(payload.FraudStatus))
	pt := strings.ToLower(strings.TrimSpace(payload.PaymentType))

	switch pt {
	case "bank_transfer":
		var bankName string
		if len(payload.VANumbers) > 0 {
			bankName = strings.ToUpper(payload.VANumbers[0].Bank)
			res.PaymentDetails.Bank = bankName
			res.PaymentDetails.VANumber = payload.VANumbers[0].VANumber
		} else if payload.PermataVANumber != "" {
			bankName = "PERMATA"
			res.PaymentDetails.Bank = "PERMATA"
			res.PaymentDetails.VANumber = payload.PermataVANumber
		} else if payload.Bank != "" {
			bankName = strings.ToUpper(payload.Bank)
			res.PaymentDetails.Bank = bankName
		} else {
			bankName = "BCA"
			res.PaymentDetails.Bank = "BCA"
		}

		res.PaymentMethodTitle = fmt.Sprintf("Midtrans (%s Virtual Account)", bankName)

		switch statusLower {
		case "settlement", "capture":
			res.IsPaid = true
		case "pending":
			res.IsPending = true
		case "deny", "cancel", "expire", "failure":
			res.IsFailed = true
			res.FailureReason = fmt.Sprintf("Virtual Account expired/cancelled (%s)", statusLower)
		}

	case "echannel":
		res.PaymentDetails.Bank = "MANDIRI"
		res.PaymentDetails.BillKey = payload.BillKey
		res.PaymentDetails.BillerCode = payload.BillerCode
		res.PaymentMethodTitle = "Midtrans (Mandiri Livin Bill)"

		switch statusLower {
		case "settlement", "capture":
			res.IsPaid = true
		case "pending":
			res.IsPending = true
		case "deny", "cancel", "expire", "failure":
			res.IsFailed = true
			res.FailureReason = fmt.Sprintf("Mandiri Bill expired/cancelled (%s)", statusLower)
		}

	case "gopay":
		res.PaymentDetails.PaymentType = "gopay"
		res.PaymentMethodTitle = "Midtrans (GoPay E-Wallet)"

		switch statusLower {
		case "settlement", "capture":
			res.IsPaid = true
		case "pending":
			res.IsPending = true
		case "deny", "cancel", "expire", "failure":
			res.IsFailed = true
			res.FailureReason = fmt.Sprintf("GoPay payment %s", statusLower)
		}

	case "shopeepay":
		res.PaymentDetails.PaymentType = "shopeepay"
		res.PaymentMethodTitle = "Midtrans (ShopeePay E-Wallet)"

		switch statusLower {
		case "settlement", "capture":
			res.IsPaid = true
		case "pending":
			res.IsPending = true
		case "deny", "cancel", "expire", "failure":
			res.IsFailed = true
			res.FailureReason = fmt.Sprintf("ShopeePay payment %s", statusLower)
		}

	case "qris":
		res.PaymentDetails.PaymentType = "qris"
		res.PaymentMethodTitle = "Midtrans (QRIS Instant)"

		switch statusLower {
		case "settlement", "capture":
			res.IsPaid = true
		case "pending":
			res.IsPending = true
		case "deny", "cancel", "expire", "failure":
			res.IsFailed = true
			res.FailureReason = fmt.Sprintf("QRIS payment %s", statusLower)
		}

	case "credit_card":
		res.PaymentDetails.PaymentType = "credit_card"
		res.PaymentDetails.MaskedCard = payload.MaskedCard
		if payload.Bank != "" {
			res.PaymentDetails.Bank = strings.ToUpper(payload.Bank)
		}
		res.PaymentMethodTitle = "Midtrans (Kartu Kredit / Debit)"

		switch statusLower {
		case "capture":
			switch fraudLower {
			case "accept", "":
				res.IsPaid = true
			case "challenge":
				res.IsPending = true
				res.FailureReason = "Fraud status challenged — waiting for review"
			case "deny":
				res.IsFailed = true
				res.FailureReason = "Fraud status denied by bank / Midtrans FDS"
			}
		case "settlement":
			res.IsPaid = true
		case "pending":
			res.IsPending = true
		case "deny":
			res.IsFailed = true
			res.FailureReason = "Kartu kredit ditolak oleh bank penerbit"
		case "cancel", "expire", "failure":
			res.IsFailed = true
			res.FailureReason = fmt.Sprintf("Transaksi kartu kredit %s", statusLower)
		}

	case "cstore":
		storeName := strings.Title(strings.ToLower(payload.Store))
		if storeName == "" {
			storeName = "Minimarket"
		}
		res.PaymentDetails.Bank = strings.ToUpper(storeName)
		res.PaymentDetails.VANumber = payload.PaymentCode
		res.PaymentMethodTitle = fmt.Sprintf("Midtrans (Gerai %s)", storeName)

		switch statusLower {
		case "settlement", "capture":
			res.IsPaid = true
		case "pending":
			res.IsPending = true
		case "deny", "cancel", "expire", "failure":
			res.IsFailed = true
			res.FailureReason = fmt.Sprintf("Pembayaran kasir %s", statusLower)
		}

	default:
		warningMsg := fmt.Sprintf("⚠️ [MIDTRANS WEBHOOK WARNING] Unrecognized payment_type '%s' for Order #%s", payload.PaymentType, payload.OrderID)
		fmt.Println(warningMsg)
		res.Warning = warningMsg
		res.PaymentMethodTitle = fmt.Sprintf("Midtrans (%s)", strings.ToUpper(payload.PaymentType))

		// Fallback status mapping
		switch statusLower {
		case "settlement", "capture":
			res.IsPaid = true
		case "pending":
			res.IsPending = true
		case "deny", "cancel", "expire", "failure":
			res.IsFailed = true
			res.FailureReason = fmt.Sprintf("Transaksi %s", statusLower)
		}
	}

	return res
}

// ─── Signature Verification ──────────────────────────────────────────────────

func VerifyMidtransSignature(orderID, statusCode, grossAmount, serverKey, signatureKey string) bool {
	if serverKey == "" || signatureKey == "" {
		return false
	}
	raw := orderID + statusCode + grossAmount + serverKey
	hasher := sha512.New()
	hasher.Write([]byte(raw))
	expectedSignature := hex.EncodeToString(hasher.Sum(nil))
	return strings.EqualFold(expectedSignature, signatureKey)
}

// ─── Core API Charge Function ────────────────────────────────────────────────

func ChargeMidtrans(order *domain.Order, paymentType string, details *domain.PaymentDetailsObject, cfg config.Config) (*domain.PaymentDetailsObject, error) {
	if details == nil {
		details = &domain.PaymentDetailsObject{}
	}

	// 1. Strict Environment Guard for Dev Simulation
	serverKey := strings.TrimSpace(cfg.MidtransServerKey)
	if serverKey == "" || serverKey == "your_midtrans_server_key_here" {
		if cfg.MidtransIsProduction || strings.EqualFold(cfg.Env, "production") {
			return nil, fmt.Errorf("MIDTRANS_SERVER_KEY belum dikonfigurasi di environment production")
		}

		// STRICT DEV-ONLY SIMULATION
		fmt.Printf("\n⚠️  [CRITICAL DEV-ONLY SIMULATION] MIDTRANS_SERVER_KEY belum dikonfigurasi. Menjalankan simulasi pembayaran DEV untuk Order #%s. JANGAN GUNAKAN DI PRODUCTION!\n\n", order.OrderNumber)

		simulated := simulateDevPayment(order, paymentType, details)
		order.MidtransOrderID = order.OrderNumber
		order.MidtransTransactionID = fmt.Sprintf("sim-trx-%d", time.Now().UnixNano())
		order.TransactionStatus = "pending"
		order.PaymentDetails = *simulated
		return simulated, nil
	}

	// 2. Real Midtrans Core API Call
	baseURL := "https://api.sandbox.midtrans.com/v2/charge"
	if cfg.MidtransIsProduction {
		baseURL = "https://api.midtrans.com/v2/charge"
	}

	reqBody := buildChargePayload(order, paymentType, details, cfg)
	payloadBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("gagal menyusun request payload Midtrans: %w", err)
	}

	fmt.Printf("\n[MIDTRANS CHARGE REQ] %s\n", string(payloadBytes))

	req, err := http.NewRequest("POST", baseURL, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return nil, fmt.Errorf("gagal membuat http request ke Midtrans: %w", err)
	}

	authStr := base64.StdEncoding.EncodeToString([]byte(serverKey + ":"))
	req.Header.Set("Authorization", "Basic "+authStr)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("koneksi ke gateway pembayaran Midtrans gagal: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca respon dari Midtrans: %w", err)
	}

	fmt.Printf("[MIDTRANS CHARGE RESP] (Status: %d) %s\n\n", resp.StatusCode, string(respBytes))

	var chargeRes MidtransChargeResponse
	if err := json.Unmarshal(respBytes, &chargeRes); err != nil {
		return nil, fmt.Errorf("respon Midtrans tidak valid (status %d): %s", resp.StatusCode, string(respBytes))
	}

	// Check status code from Midtrans (200, 201 are success/pending created)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		errMsg := chargeRes.StatusMessage
		if len(chargeRes.ValidationMessages) > 0 {
			errMsg = fmt.Sprintf("%s (%s)", errMsg, strings.Join(chargeRes.ValidationMessages, ", "))
		}
		if errMsg == "" {
			errMsg = string(respBytes)
		}
		return nil, fmt.Errorf("Midtrans charge error (%s): %s", chargeRes.StatusCode, errMsg)
	}

	// 3. Extract Payment Details from Midtrans Response
	resultDetails := &domain.PaymentDetailsObject{
		PaymentType: chargeRes.PaymentType,
		RedirectURL: chargeRes.RedirectURL,
		MaskedCard:  chargeRes.MaskedCard,
	}

	// VA Bank Transfer
	if len(chargeRes.VANumbers) > 0 {
		resultDetails.Bank = strings.ToUpper(chargeRes.VANumbers[0].Bank)
		resultDetails.VANumber = chargeRes.VANumbers[0].VANumber
	} else if chargeRes.PermataVANumber != "" {
		resultDetails.Bank = "PERMATA"
		resultDetails.VANumber = chargeRes.PermataVANumber
	}

	// Mandiri Bill E-Channel
	if chargeRes.BillKey != "" || chargeRes.BillerCode != "" {
		resultDetails.Bank = "MANDIRI"
		resultDetails.BillKey = chargeRes.BillKey
		resultDetails.BillerCode = chargeRes.BillerCode
	}

	// QRIS & E-Wallets
	if chargeRes.QRString != "" {
		resultDetails.QRString = chargeRes.QRString
	}

	// Convenience Store (Indomaret / Alfamart)
	if chargeRes.PaymentCode != "" {
		resultDetails.VANumber = chargeRes.PaymentCode
		resultDetails.PaymentType = "cstore"
		if chargeRes.Store != "" {
			resultDetails.Bank = strings.ToUpper(chargeRes.Store)
		}
	}

	for _, act := range chargeRes.Actions {
		actName := strings.ToLower(act.Name)
		if strings.Contains(actName, "qr") || act.Name == "generate-qr-code" {
			resultDetails.QRURL = act.URL
		}
		if strings.Contains(actName, "deeplink") || act.Name == "deeplink-redirect" {
			resultDetails.DeeplinkURL = act.URL
		}
	}

	if resultDetails.QRURL == "" && resultDetails.QRString != "" {
		resultDetails.QRURL = fmt.Sprintf("https://api.qrserver.com/v1/create-qr-code/?size=300x300&data=%s", url.QueryEscape(resultDetails.QRString))
	} else if resultDetails.QRURL == "" && resultDetails.DeeplinkURL != "" {
		resultDetails.QRURL = fmt.Sprintf("https://api.qrserver.com/v1/create-qr-code/?size=300x300&data=%s", url.QueryEscape(resultDetails.DeeplinkURL))
	}

	// Update order entity
	order.MidtransOrderID = chargeRes.OrderID
	order.MidtransTransactionID = chargeRes.TransactionID
	order.TransactionStatus = chargeRes.TransactionStatus
	order.PaymentDetails = *resultDetails

	return resultDetails, nil
}

// CheckMidtransStatus queries the Midtrans Core API GET /v2/{order_id}/status to get live transaction status
func CheckMidtransStatus(orderIDOrTransactionID string, cfg config.Config) (*MidtransNotificationPayload, error) {
	cleanID := strings.TrimSpace(orderIDOrTransactionID)
	if cleanID == "" {
		return nil, fmt.Errorf("order ID or transaction ID is empty")
	}

	if cfg.MidtransServerKey == "" || strings.Contains(cfg.MidtransServerKey, "placeholder") {
		return nil, fmt.Errorf("midtrans server key is not configured")
	}

	baseURL := "https://api.sandbox.midtrans.com/v2"
	if cfg.MidtransIsProduction {
		baseURL = "https://api.midtrans.com/v2"
	}
	url := fmt.Sprintf("%s/%s/status", baseURL, cleanID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create status request: %w", err)
	}

	auth := base64.StdEncoding.EncodeToString([]byte(cfg.MidtransServerKey + ":"))
	req.Header.Set("Authorization", "Basic "+auth)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Midtrans status API: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		var payload MidtransNotificationPayload
		if err := json.Unmarshal(bodyBytes, &payload); err != nil {
			return nil, fmt.Errorf("failed to parse Midtrans status response: %w", err)
		}
		return &payload, nil
	}

	return nil, fmt.Errorf("midtrans status API returned code %d: %s", resp.StatusCode, string(bodyBytes))
}

// ─── Helpers: Build Charge Payload ───────────────────────────────────────────

func buildChargePayload(order *domain.Order, paymentType string, details *domain.PaymentDetailsObject, cfg config.Config) MidtransChargeRequest {
	frontendBase := strings.TrimRight(cfg.FrontendURL, "/")
	if frontendBase == "" {
		frontendBase = "http://localhost:3000"
	}
	callbackURL := fmt.Sprintf("%s/checkout/success?orderNumber=%s", frontendBase, order.OrderNumber)

	var firstName, lastName string
	nameParts := strings.Fields(strings.TrimSpace(order.CustomerName))
	if len(nameParts) > 0 {
		firstName = nameParts[0]
		if len(nameParts) > 1 {
			lastName = strings.Join(nameParts[1:], " ")
		}
	}
	if firstName == "" {
		firstName = "Pelanggan"
	}

	email := order.Email
	if email == "" {
		email = "customer@saputrarajut.id"
	}
	phone := order.Whatsapp
	if phone == "" {
		phone = order.Phone
	}
	if phone == "" {
		phone = "08123456789"
	}

	city := order.CustomerCity
	if city == "" {
		city = "Bandung"
	}

	addr := &MidtransAddress{
		FirstName:   firstName,
		LastName:    lastName,
		Address:     order.ShippingAddress,
		City:        city,
		Phone:       phone,
		CountryCode: "IDN",
	}

	req := MidtransChargeRequest{
		TransactionDetails: MidtransTransactionDetails{
			OrderID:     order.OrderNumber,
			GrossAmount: order.Total,
		},
		CustomerDetails: &MidtransCustomerDetails{
			FirstName:       firstName,
			LastName:        lastName,
			Email:           email,
			Phone:           phone,
			ShippingAddress: addr,
			BillingAddress:  addr,
		},
	}

	// Midtrans rule: sum(item_details) MUST strictly equal GrossAmount and cannot contain negative prices.
	var itemsTotal int
	var validItems []MidtransItemDetail
	for _, itm := range order.Items {
		name := strings.ReplaceAll(itm.Title, `"`, "")
		if len(name) > 50 {
			name = name[:50]
		}
		if itm.Price > 0 && itm.Qty > 0 {
			validItems = append(validItems, MidtransItemDetail{
				ID:       fmt.Sprintf("%s-%s", itm.ProductID, itm.Size),
				Price:    itm.Price,
				Quantity: itm.Qty,
				Name:     name,
			})
			itemsTotal += itm.Price * itm.Qty
		}
	}
	if order.ShippingCost > 0 {
		validItems = append(validItems, MidtransItemDetail{
			ID:       "SHIPPING",
			Price:    order.ShippingCost,
			Quantity: 1,
			Name:     fmt.Sprintf("Ongkir (%s)", order.Courier),
		})
		itemsTotal += order.ShippingCost
	}

	// Midtrans rule: sum(item_details) MUST strictly equal GrossAmount and cannot contain negative prices.
	if itemsTotal == order.Total && len(validItems) > 0 {
		req.ItemDetails = validItems
	}

	// Resolve payment method channel
	pt := strings.ToLower(strings.TrimSpace(paymentType))
	bank := strings.ToLower(strings.TrimSpace(details.Bank))

	switch pt {
	case "echannel", "mandiri":
		req.PaymentType = "echannel"
		req.Echannel = &MidtransEchannel{
			BillInfo1: "Payment For:",
			BillInfo2: "Saputra Rajut",
		}

	case "gopay":
		req.PaymentType = "gopay"
		req.Gopay = &MidtransGopay{
			EnableCallback: true,
			CallbackURL:    callbackURL,
		}

	case "shopeepay":
		req.PaymentType = "shopeepay"
		req.Shopeepay = &MidtransShopeepay{
			CallbackURL: callbackURL,
		}

	case "qris":
		req.PaymentType = "qris"
		req.Qris = &MidtransQris{Acquirer: "gopay"}

	case "credit_card", "card":
		req.PaymentType = "credit_card"
		req.CreditCard = &MidtransCreditCard{
			TokenID:        details.CardToken,
			Authentication: true,
		}

	case "cstore":
		req.PaymentType = "cstore"
		if strings.Contains(bank, "alfa") || strings.Contains(pt, "alfa") {
			req.Cstore = &MidtransCstore{
				Store:   "alfamart",
				Message: "Saputra Rajut",
			}
		} else {
			req.Cstore = &MidtransCstore{
				Store:   "indomaret",
				Message: "Saputra Rajut",
			}
		}

	case "bank_transfer", "va":
		req.PaymentType = "bank_transfer"
		switch bank {
		case "bni":
			req.BankTransfer = &MidtransBankTransfer{Bank: "bni"}
		case "bri":
			req.BankTransfer = &MidtransBankTransfer{Bank: "bri"}
		case "permata":
			req.BankTransfer = &MidtransBankTransfer{Bank: "permata"}
		case "cimb":
			req.BankTransfer = &MidtransBankTransfer{Bank: "cimb"}
		default:
			req.BankTransfer = &MidtransBankTransfer{Bank: "bca"}
		}

	default:
		// Fallback detection based on paymentType or bank keywords
		switch {
		case strings.Contains(pt, "mandiri") || bank == "mandiri":
			req.PaymentType = "echannel"
			req.Echannel = &MidtransEchannel{
				BillInfo1: "Payment For:",
				BillInfo2: "Saputra Rajut",
			}
		case strings.Contains(pt, "gopay") || bank == "gopay":
			req.PaymentType = "gopay"
			req.Gopay = &MidtransGopay{
				EnableCallback: true,
				CallbackURL:    callbackURL,
			}
		case strings.Contains(pt, "shopee") || bank == "shopeepay":
			req.PaymentType = "shopeepay"
			req.Shopeepay = &MidtransShopeepay{
				CallbackURL: callbackURL,
			}
		case strings.Contains(pt, "qris") || bank == "qris":
			req.PaymentType = "qris"
			req.Qris = &MidtransQris{Acquirer: "gopay"}
		case strings.Contains(pt, "credit") || strings.Contains(pt, "kredit") || strings.Contains(pt, "card"):
			req.PaymentType = "credit_card"
			req.CreditCard = &MidtransCreditCard{
				TokenID:        details.CardToken,
				Authentication: true,
			}
		case strings.Contains(pt, "indomaret") || bank == "indomaret":
			req.PaymentType = "cstore"
			req.Cstore = &MidtransCstore{Store: "indomaret", Message: "Saputra Rajut"}
		case strings.Contains(pt, "alfamart") || bank == "alfamart":
			req.PaymentType = "cstore"
			req.Cstore = &MidtransCstore{Store: "alfamart", Message: "Saputra Rajut"}
		case strings.Contains(pt, "bni") || bank == "bni":
			req.PaymentType = "bank_transfer"
			req.BankTransfer = &MidtransBankTransfer{Bank: "bni"}
		case strings.Contains(pt, "bri") || bank == "bri":
			req.PaymentType = "bank_transfer"
			req.BankTransfer = &MidtransBankTransfer{Bank: "bri"}
		case strings.Contains(pt, "permata") || bank == "permata":
			req.PaymentType = "bank_transfer"
			req.BankTransfer = &MidtransBankTransfer{Bank: "permata"}
		case strings.Contains(pt, "cimb") || bank == "cimb":
			req.PaymentType = "bank_transfer"
			req.BankTransfer = &MidtransBankTransfer{Bank: "cimb"}
		default:
			req.PaymentType = "bank_transfer"
			req.BankTransfer = &MidtransBankTransfer{Bank: "bca"}
		}
	}

	return req
}

// ─── Helpers: Dev Simulation ─────────────────────────────────────────────────

func simulateDevPayment(order *domain.Order, paymentType string, details *domain.PaymentDetailsObject) *domain.PaymentDetailsObject {
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	res := &domain.PaymentDetailsObject{}

	pt := strings.ToLower(strings.TrimSpace(paymentType))
	bank := strings.ToUpper(strings.TrimSpace(details.Bank))

	switch {
	case pt == "echannel" || strings.Contains(pt, "mandiri") || (pt == "bank_transfer" && bank == "MANDIRI"):
		res.PaymentType = "echannel"
		res.Bank = "MANDIRI"
		res.BillerCode = "70012"
		res.BillKey = fmt.Sprintf("99012%06d", rnd.Intn(1000000))

	case pt == "gopay" || strings.Contains(pt, "gopay"):
		res.PaymentType = "gopay"
		res.Bank = "GOPAY"
		res.QRString = fmt.Sprintf("00020101021226590014ID.LINKAJA.WWW011893600911%010d5204541153033605802ID5913Saputra Rajut6007Bandung610540192", rnd.Int63n(10000000000))
		res.QRURL = fmt.Sprintf("https://api.qrserver.com/v1/create-qr-code/?size=300x300&data=%s", url.QueryEscape(res.QRString))
		res.DeeplinkURL = fmt.Sprintf("https://simulator.sandbox.midtrans.com/gopay/partner/app/payment-pin?id=%s", order.OrderNumber)

	case pt == "shopeepay" || strings.Contains(pt, "shopee"):
		res.PaymentType = "shopeepay"
		res.Bank = "SHOPEEPAY"
		res.QRString = fmt.Sprintf("00020101021226590014ID.SHOPEEPAY.WWW011893600911%010d5204541153033605802ID5913Saputra Rajut6007Bandung610540192", rnd.Int63n(10000000000))
		res.QRURL = fmt.Sprintf("https://api.qrserver.com/v1/create-qr-code/?size=300x300&data=%s", url.QueryEscape(res.QRString))
		res.DeeplinkURL = fmt.Sprintf("https://simulator.sandbox.midtrans.com/shopeepay/partner/app/payment-pin?id=%s", order.OrderNumber)

	case pt == "qris" || strings.Contains(pt, "qris"):
		res.PaymentType = "qris"
		res.Bank = "QRIS"
		res.QRString = fmt.Sprintf("00020101021226590014ID.QRIS.WWW011893600911%010d5204541153033605802ID5913Saputra Rajut6007Bandung610540192", rnd.Int63n(10000000000))
		res.QRURL = fmt.Sprintf("https://api.qrserver.com/v1/create-qr-code/?size=300x300&data=%s", url.QueryEscape(res.QRString))

	case pt == "credit_card" || strings.Contains(pt, "card") || strings.Contains(pt, "kredit") || strings.Contains(pt, "credit"):
		res.PaymentType = "credit_card"
		res.MaskedCard = "4811-1111-XXXX-1114"
		if details.CardToken != "" {
			res.CardToken = details.CardToken
		}

	case pt == "cstore" || strings.Contains(pt, "indomaret") || strings.Contains(pt, "alfamart"):
		res.PaymentType = "cstore"
		store := "Indomaret"
		if strings.Contains(strings.ToLower(details.Bank), "alfa") || strings.Contains(pt, "alfa") {
			store = "Alfamart"
		}
		res.Bank = strings.ToUpper(store)
		res.VANumber = fmt.Sprintf("8910%08d", rnd.Intn(100000000))

	case pt == "bank_transfer" || strings.Contains(pt, "va") || strings.Contains(pt, "transfer") || strings.Contains(pt, "bank"):
		res.PaymentType = "bank_transfer"
		if bank == "" {
			bank = "BCA"
		}
		res.Bank = bank
		var prefix string
		switch bank {
		case "BNI":
			prefix = "8808"
		case "BRI":
			prefix = "8809"
		case "PERMATA":
			prefix = "8810"
		case "CIMB":
			prefix = "8811"
		default:
			res.Bank = "BCA"
			prefix = "8801" // BCA
		}
		res.VANumber = fmt.Sprintf("%s%010d", prefix, rnd.Int63n(10000000000))

	default:
		res.PaymentType = "bank_transfer"
		res.Bank = "BCA"
		res.VANumber = fmt.Sprintf("8801%010d", rnd.Int63n(10000000000))
	}

	return res
}
