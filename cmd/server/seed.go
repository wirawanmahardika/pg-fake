package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/wirawan/pg-fake/internal/modules/merchant"
	"github.com/wirawan/pg-fake/internal/modules/payment"
	"github.com/wirawan/pg-fake/internal/modules/webhook"
	"gorm.io/gorm"
)

// seedDemoData populates idempotent demo merchants, transactions, and webhook logs.
func seedDemoData(ctx context.Context, db *gorm.DB) error {
	now := time.Now()

	demoMerchants := []merchant.Merchant{
		{
			ID:                "11111111-1111-1111-1111-111111111101",
			Name:              "Toko Portfolio Demo",
			MerchantCode:      "G100000001",
			ServerKey:         "PGF-server-DEMO00000001",
			ClientKey:         "PGF-client-DEMO00000001",
			NotificationURL:   "http://localhost:3000/api/webhooks/midtrans",
			FinishURL:         "http://localhost:3000/orders/finish",
			DefaultExpiryMins: 1440,
			IsActive:          true,
		},
		{
			ID:                "11111111-1111-1111-1111-111111111102",
			Name:              "SaaS Billing Demo",
			MerchantCode:      "G100000002",
			ServerKey:         "PGF-server-DEMO00000002",
			ClientKey:         "PGF-client-DEMO00000002",
			NotificationURL:   "http://localhost:4000/webhook",
			FinishURL:         "http://localhost:4000/billing/done",
			DefaultExpiryMins: 720,
			IsActive:          true,
		},
	}

	for _, m := range demoMerchants {
		var existing merchant.Merchant
		err := db.WithContext(ctx).First(&existing, "merchant_code = ?", m.MerchantCode).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := db.WithContext(ctx).Create(&m).Error; err != nil {
				return err
			}
			log.Printf("seeded merchant: %s (ServerKey: %s)", m.Name, m.ServerKey)
		} else if err != nil {
			return err
		}
	}

	primary := demoMerchants[0]
	paidAt := now.Add(-15 * time.Minute)
	snapCreated := "demo-snap-created-001"
	snapPending := "demo-snap-pending-002"
	snapSettled := "demo-snap-settled-003"

	demoTxs := []payment.Transaction{
		{
			ID:            "22222222-2222-2222-2222-222222222201",
			MerchantID:    primary.ID,
			OrderID:       "INV-DEMO-CREATED-001",
			SnapToken:     &snapCreated,
			GrossAmount:   150000,
			Currency:      "IDR",
			Status:        payment.StatusCreated,
			FraudStatus:   "accept",
			StatusCode:    payment.StatusCodeFor(payment.StatusCreated),
			CustomerName:  "Budi Santoso",
			CustomerEmail: "budi@example.com",
			ExpiryTime:    now.Add(24 * time.Hour),
			Items: []payment.TransactionItem{
				{ItemID: "SKU-01", Name: "Kaos Polos Premium", Price: 75000, Quantity: 2},
			},
		},
		{
			ID:             "22222222-2222-2222-2222-222222222202",
			MerchantID:     primary.ID,
			OrderID:        "INV-DEMO-PENDING-002",
			SnapToken:      &snapPending,
			GrossAmount:    275000,
			Currency:       "IDR",
			Status:         payment.StatusPending,
			FraudStatus:    "accept",
			StatusCode:     payment.StatusCodeFor(payment.StatusPending),
			PaymentType:    "bank_transfer",
			PaymentChannel: "bca",
			VANumber:       "700011234567890",
			CustomerName:   "Siti Aminah",
			CustomerEmail:  "siti@example.com",
			ExpiryTime:     now.Add(12 * time.Hour),
			Items: []payment.TransactionItem{
				{ItemID: "SKU-02", Name: "Jaket Hoodie", Price: 275000, Quantity: 1},
			},
		},
		{
			ID:             "22222222-2222-2222-2222-222222222203",
			MerchantID:     primary.ID,
			OrderID:        "INV-DEMO-SETTLED-003",
			SnapToken:      &snapSettled,
			GrossAmount:    85000,
			Currency:       "IDR",
			Status:         payment.StatusSettlement,
			FraudStatus:    "accept",
			StatusCode:     payment.StatusCodeFor(payment.StatusSettlement),
			PaymentType:    "qris",
			PaymentChannel: "qris",
			QRString:       "00020101021226PGFAKEINV-DEMO-SETTLED-003850005802ID5910PG-FAKE6304ABCD",
			CustomerName:   "Andi Wijaya",
			CustomerEmail:  "andi@example.com",
			ExpiryTime:     now.Add(23 * time.Hour),
			PaidAt:         &paidAt,
			Items: []payment.TransactionItem{
				{ItemID: "SKU-03", Name: "Topi Baseball", Price: 85000, Quantity: 1},
			},
		},
		{
			ID:             "22222222-2222-2222-2222-222222222204",
			MerchantID:     primary.ID,
			OrderID:        "INV-DEMO-EXPIRED-004",
			GrossAmount:    420000,
			Currency:       "IDR",
			Status:         payment.StatusExpire,
			FraudStatus:    "accept",
			StatusCode:     payment.StatusCodeFor(payment.StatusExpire),
			PaymentType:    "bank_transfer",
			PaymentChannel: "bni",
			VANumber:       "827798765432101",
			CustomerName:   "Dewi Lestari",
			CustomerEmail:  "dewi@example.com",
			ExpiryTime:     now.Add(-2 * time.Hour),
		},
		{
			ID:             "22222222-2222-2222-2222-222222222205",
			MerchantID:     primary.ID,
			OrderID:        "INV-DEMO-DENIED-005",
			GrossAmount:    500000,
			Currency:       "IDR",
			Status:         payment.StatusDeny,
			FraudStatus:    "deny",
			StatusCode:     payment.StatusCodeFor(payment.StatusDeny),
			PaymentType:    "credit_card",
			PaymentChannel: "visa",
			CustomerName:   "Rizky Pratama",
			CustomerEmail:  "rizky@example.com",
			ExpiryTime:     now.Add(-1 * time.Hour),
		},
	}

	mInfo := toPaymentMerchantInfo(&primary)
	for _, tx := range demoTxs {
		var existing payment.Transaction
		err := db.WithContext(ctx).First(&existing, "merchant_id = ? AND order_id = ?", tx.MerchantID, tx.OrderID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			tx.CreatedAt = now.Add(-30 * time.Minute)
			if err := db.WithContext(ctx).Create(&tx).Error; err != nil {
				return err
			}
			log.Printf("seeded transaction: %s (%s)", tx.OrderID, tx.Status)

			if tx.Status == payment.StatusSettlement || tx.Status == payment.StatusPending {
				payloadBytes, _ := json.Marshal(payment.BuildMidtransPayload(&tx, mInfo))
				logEntry := webhook.WebhookLog{
					TransactionID:  tx.ID,
					MerchantID:     primary.ID,
					TargetURL:      primary.NotificationURL,
					EventStatus:    tx.Status,
					RequestPayload: string(payloadBytes),
					ResponseStatus: 200,
					ResponseBody:   `{"status":"ok"}`,
					Attempt:        1,
					IsSuccess:      true,
					LatencyMs:      24,
				}
				if err := db.WithContext(ctx).Create(&logEntry).Error; err != nil {
					return err
				}
			}
		} else if err != nil {
			return err
		}
	}

	return nil
}
