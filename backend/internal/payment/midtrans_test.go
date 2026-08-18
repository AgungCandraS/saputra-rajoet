package payment_test

import (
	"crypto/sha512"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/saputra-rajut/backend/internal/config"
	"github.com/saputra-rajut/backend/internal/domain"
	"github.com/saputra-rajut/backend/internal/payment"
)

func TestVerifyMidtransSignature(t *testing.T) {
	orderID := "SR-TEST-1001"
	statusCode := "200"
	grossAmount := "150000"
	serverKey := "SB-Mid-server-TEST12345"

	// Calculate expected valid signature
	raw := orderID + statusCode + grossAmount + serverKey
	hasher := sha512.New()
	hasher.Write([]byte(raw))
	validSig := hex.EncodeToString(hasher.Sum(nil))

	// 1. Valid Signature Test
	if !payment.VerifyMidtransSignature(orderID, statusCode, grossAmount, serverKey, validSig) {
		t.Errorf("expected signature verification to succeed for valid signature")
	}

	// 2. Case Insensitive Check
	if !payment.VerifyMidtransSignature(orderID, statusCode, grossAmount, serverKey, strings.ToUpper(validSig)) {
		t.Errorf("expected signature verification to succeed for uppercase signature")
	}

	// 3. Tampered Payload Check
	tamperedGrossAmount := "100000"
	if payment.VerifyMidtransSignature(orderID, statusCode, tamperedGrossAmount, serverKey, validSig) {
		t.Errorf("expected signature verification to fail for tampered gross amount")
	}

	// 4. Invalid Signature Check
	invalidSig := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	if payment.VerifyMidtransSignature(orderID, statusCode, grossAmount, serverKey, invalidSig) {
		t.Errorf("expected signature verification to fail for invalid signature")
	}
}

func TestChargeMidtrans_DevSimulationGuard(t *testing.T) {
	order := &domain.Order{
		ID:          "ord-test-1",
		OrderNumber: "SR-TEST-DEV-1",
		Total:       250000,
		CustomerName: "Budi Santoso",
		Email:       "budi@example.com",
		Whatsapp:    "081234567890",
		Items: []domain.OrderItem{
			{ProductID: "prod-1", Title: "Kardigan Rajut", Price: 250000, Qty: 1},
		},
	}

	// Case 1: In Development (IsProduction=false, Env=development) -> Should run dev simulation and return VA
	devCfg := config.Config{
		MidtransServerKey:    "",
		MidtransIsProduction: false,
		Env:                  "development",
	}

	vaDetails, err := payment.ChargeMidtrans(order, "bank_transfer", &domain.PaymentDetailsObject{Bank: "BCA"}, devCfg)
	if err != nil {
		t.Fatalf("expected dev simulation to succeed in dev mode, got err: %v", err)
	}
	if vaDetails.VANumber == "" || !strings.HasPrefix(vaDetails.VANumber, "8801") {
		t.Errorf("expected simulated BCA VA starting with 8801, got: %s", vaDetails.VANumber)
	}
	if order.TransactionStatus != "pending" {
		t.Errorf("expected simulated order transaction status to be 'pending', got: %s", order.TransactionStatus)
	}

	// Case 2: In Production (IsProduction=true) with Missing Key -> MUST RETURN ERROR AND NEVER SIMULATE!
	prodCfg := config.Config{
		MidtransServerKey:    "",
		MidtransIsProduction: true,
		Env:                  "production",
	}

	_, prodErr := payment.ChargeMidtrans(order, "bank_transfer", &domain.PaymentDetailsObject{Bank: "BCA"}, prodCfg)
	if prodErr == nil {
		t.Fatalf("SECURITY VIOLATION: expected ChargeMidtrans to return hard error in production without key, but got nil error!")
	}
	if !strings.Contains(prodErr.Error(), "production") {
		t.Errorf("expected error message mentioning production, got: %v", prodErr)
	}
}

func TestChargeMidtrans_AllChannelsSimulation(t *testing.T) {
	devCfg := config.Config{
		MidtransServerKey:    "",
		MidtransIsProduction: false,
		Env:                  "development",
	}

	order := &domain.Order{
		ID:          "ord-channels-1",
		OrderNumber: "SR-CHANNELS-1",
		Total:       320000,
		CustomerName: "Siti Rahma",
	}

	// 1. Mandiri E-Channel
	mandiriRes, err := payment.ChargeMidtrans(order, "echannel", &domain.PaymentDetailsObject{Bank: "MANDIRI"}, devCfg)
	if err != nil || mandiriRes.BillerCode != "70012" || mandiriRes.BillKey == "" {
		t.Errorf("failed Mandiri E-Channel simulation: %+v, err: %v", mandiriRes, err)
	}

	// 2. GoPay
	gopayRes, err := payment.ChargeMidtrans(order, "gopay", &domain.PaymentDetailsObject{}, devCfg)
	if err != nil || gopayRes.QRString == "" || gopayRes.DeeplinkURL == "" {
		t.Errorf("failed GoPay simulation: %+v, err: %v", gopayRes, err)
	}

	// 3. ShopeePay
	shopeeRes, err := payment.ChargeMidtrans(order, "shopeepay", &domain.PaymentDetailsObject{}, devCfg)
	if err != nil || shopeeRes.QRString == "" || shopeeRes.DeeplinkURL == "" {
		t.Errorf("failed ShopeePay simulation: %+v, err: %v", shopeeRes, err)
	}

	// 4. QRIS
	qrisRes, err := payment.ChargeMidtrans(order, "qris", &domain.PaymentDetailsObject{}, devCfg)
	if err != nil || qrisRes.QRString == "" {
		t.Errorf("failed QRIS simulation: %+v, err: %v", qrisRes, err)
	}

	// 5. Credit Card
	cardRes, err := payment.ChargeMidtrans(order, "credit_card", &domain.PaymentDetailsObject{CardToken: "tok-123"}, devCfg)
	if err != nil || cardRes.MaskedCard == "" {
		t.Errorf("failed Credit Card simulation: %+v, err: %v", cardRes, err)
	}
}

func TestParseWebhookNotification_AllPaymentMethods(t *testing.T) {
	// 1. Bank Transfer (BCA)
	bcaPayload := payment.MidtransNotificationPayload{
		OrderID:           "SR-PAY-001",
		PaymentType:       "bank_transfer",
		TransactionStatus: "settlement",
		VANumbers: []payment.MidtransVANumber{
			{Bank: "bca", VANumber: "880123456789"},
		},
	}
	bcaRes := payment.ParseWebhookNotification(bcaPayload)
	if !bcaRes.IsPaid || bcaRes.PaymentDetails.Bank != "BCA" || bcaRes.PaymentDetails.VANumber != "880123456789" {
		t.Errorf("failed parsing BCA VA webhook: %+v", bcaRes)
	}

	// 2. Bank Transfer (Permata)
	permataPayload := payment.MidtransNotificationPayload{
		OrderID:           "SR-PAY-002",
		PaymentType:       "bank_transfer",
		TransactionStatus: "settlement",
		PermataVANumber:   "881023456789",
	}
	permataRes := payment.ParseWebhookNotification(permataPayload)
	if !permataRes.IsPaid || permataRes.PaymentDetails.Bank != "PERMATA" || permataRes.PaymentDetails.VANumber != "881023456789" {
		t.Errorf("failed parsing Permata VA webhook: %+v", permataRes)
	}

	// 3. Mandiri E-Channel
	mandiriPayload := payment.MidtransNotificationPayload{
		OrderID:           "SR-PAY-003",
		PaymentType:       "echannel",
		TransactionStatus: "settlement",
		BillerCode:        "70012",
		BillKey:           "9901234567",
	}
	mandiriRes := payment.ParseWebhookNotification(mandiriPayload)
	if !mandiriRes.IsPaid || mandiriRes.PaymentDetails.Bank != "MANDIRI" || mandiriRes.PaymentDetails.BillerCode != "70012" || mandiriRes.PaymentDetails.BillKey != "9901234567" {
		t.Errorf("failed parsing Mandiri E-Channel webhook: %+v", mandiriRes)
	}

	// 4. GoPay
	gopayPayload := payment.MidtransNotificationPayload{
		OrderID:           "SR-PAY-004",
		PaymentType:       "gopay",
		TransactionStatus: "settlement",
	}
	gopayRes := payment.ParseWebhookNotification(gopayPayload)
	if !gopayRes.IsPaid || gopayRes.PaymentDetails.PaymentType != "gopay" {
		t.Errorf("failed parsing GoPay webhook: %+v", gopayRes)
	}

	// 5. ShopeePay
	shopeePayload := payment.MidtransNotificationPayload{
		OrderID:           "SR-PAY-005",
		PaymentType:       "shopeepay",
		TransactionStatus: "settlement",
	}
	shopeeRes := payment.ParseWebhookNotification(shopeePayload)
	if !shopeeRes.IsPaid || shopeeRes.PaymentDetails.PaymentType != "shopeepay" {
		t.Errorf("failed parsing ShopeePay webhook: %+v", shopeeRes)
	}

	// 6. QRIS
	qrisPayload := payment.MidtransNotificationPayload{
		OrderID:           "SR-PAY-006",
		PaymentType:       "qris",
		TransactionStatus: "settlement",
	}
	qrisRes := payment.ParseWebhookNotification(qrisPayload)
	if !qrisRes.IsPaid || qrisRes.PaymentDetails.PaymentType != "qris" {
		t.Errorf("failed parsing QRIS webhook: %+v", qrisRes)
	}

	// 7. Credit Card - Capture + Accept -> PAID
	ccAcceptPayload := payment.MidtransNotificationPayload{
		OrderID:           "SR-PAY-007",
		PaymentType:       "credit_card",
		TransactionStatus: "capture",
		FraudStatus:       "accept",
		MaskedCard:        "4811-1111-XXXX-1114",
		Bank:              "bca",
	}
	ccAcceptRes := payment.ParseWebhookNotification(ccAcceptPayload)
	if !ccAcceptRes.IsPaid || ccAcceptRes.PaymentDetails.MaskedCard != "4811-1111-XXXX-1114" {
		t.Errorf("failed parsing CC Capture+Accept webhook: %+v", ccAcceptRes)
	}

	// 8. Credit Card - Capture + Challenge -> NOT PAID (PENDING)
	ccChallengePayload := payment.MidtransNotificationPayload{
		OrderID:           "SR-PAY-008",
		PaymentType:       "credit_card",
		TransactionStatus: "capture",
		FraudStatus:       "challenge",
	}
	ccChallengeRes := payment.ParseWebhookNotification(ccChallengePayload)
	if ccChallengeRes.IsPaid || !ccChallengeRes.IsPending {
		t.Errorf("CC Capture+Challenge must NOT be marked paid, got: %+v", ccChallengeRes)
	}

	// 9. Credit Card - Settlement -> PAID
	ccSettlementPayload := payment.MidtransNotificationPayload{
		OrderID:           "SR-PAY-009",
		PaymentType:       "credit_card",
		TransactionStatus: "settlement",
	}
	ccSettlementRes := payment.ParseWebhookNotification(ccSettlementPayload)
	if !ccSettlementRes.IsPaid {
		t.Errorf("CC Settlement must be marked paid, got: %+v", ccSettlementRes)
	}

	// 10. Credit Card - Deny -> FAILED
	ccDenyPayload := payment.MidtransNotificationPayload{
		OrderID:           "SR-PAY-010",
		PaymentType:       "credit_card",
		TransactionStatus: "deny",
	}
	ccDenyRes := payment.ParseWebhookNotification(ccDenyPayload)
	if !ccDenyRes.IsFailed {
		t.Errorf("CC Deny must be marked failed, got: %+v", ccDenyRes)
	}

	// 11. Unrecognized payment_type -> logs warning
	unknownPayload := payment.MidtransNotificationPayload{
		OrderID:           "SR-PAY-999",
		PaymentType:       "crypto_lightning",
		TransactionStatus: "settlement",
	}
	unknownRes := payment.ParseWebhookNotification(unknownPayload)
	if unknownRes.Warning == "" {
		t.Errorf("expected warning on unrecognized payment type")
	}
	if !unknownRes.IsPaid {
		t.Errorf("fallback should still check settlement status")
	}
}

func TestChargeMidtrans_SequentialMultiMethodNoLeakage(t *testing.T) {
	devCfg := config.Config{
		MidtransServerKey:    "",
		MidtransIsProduction: false,
		Env:                  "development",
	}

	// 1. First order: BCA VA
	order1 := &domain.Order{OrderNumber: "SR-SEQ-1", Total: 100000}
	res1, err := payment.ChargeMidtrans(order1, "bank_transfer", &domain.PaymentDetailsObject{Bank: "BCA"}, devCfg)
	if err != nil || res1.PaymentType != "bank_transfer" || res1.Bank != "BCA" || !strings.HasPrefix(res1.VANumber, "8801") {
		t.Fatalf("Step 1 BCA VA failed: %+v, err: %v", res1, err)
	}

	// 2. Second order without refresh: User selects QRIS (even if previous bank string was present)
	order2 := &domain.Order{OrderNumber: "SR-SEQ-2", Total: 150000}
	res2, err := payment.ChargeMidtrans(order2, "qris", &domain.PaymentDetailsObject{Bank: "QRIS"}, devCfg)
	if err != nil || res2.PaymentType != "qris" || res2.QRString == "" {
		t.Fatalf("Step 2 QRIS failed: %+v, err: %v", res2, err)
	}
	if res2.VANumber != "" {
		t.Fatalf("Step 2 QRIS leaked VA number: %s", res2.VANumber)
	}

	// 3. Third order without refresh: User selects GoPay
	order3 := &domain.Order{OrderNumber: "SR-SEQ-3", Total: 200000}
	res3, err := payment.ChargeMidtrans(order3, "gopay", &domain.PaymentDetailsObject{Bank: "GOPAY"}, devCfg)
	if err != nil || res3.PaymentType != "gopay" || res3.DeeplinkURL == "" {
		t.Fatalf("Step 3 GoPay failed: %+v, err: %v", res3, err)
	}
	if res3.VANumber != "" {
		t.Fatalf("Step 3 GoPay leaked VA number: %s", res3.VANumber)
	}

	// 4. Fourth order without refresh: User selects Mandiri E-Channel
	order4 := &domain.Order{OrderNumber: "SR-SEQ-4", Total: 250000}
	res4, err := payment.ChargeMidtrans(order4, "echannel", &domain.PaymentDetailsObject{Bank: "MANDIRI"}, devCfg)
	if err != nil || res4.PaymentType != "echannel" || res4.BillerCode != "70012" || res4.BillKey == "" {
		t.Fatalf("Step 4 Mandiri failed: %+v, err: %v", res4, err)
	}

	// 5. Fifth order: User selects Alfamart CStore
	order5 := &domain.Order{OrderNumber: "SR-SEQ-5", Total: 300000}
	res5, err := payment.ChargeMidtrans(order5, "cstore", &domain.PaymentDetailsObject{Bank: "ALFAMART"}, devCfg)
	if err != nil || res5.PaymentType != "cstore" || res5.Bank != "ALFAMART" || res5.VANumber == "" {
		t.Fatalf("Step 5 Alfamart failed: %+v, err: %v", res5, err)
	}
}
