package payment

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

const (
	StatusCreated    = "created"
	StatusPending    = "pending"
	StatusSettlement = "settlement"
	StatusCapture    = "capture"
	StatusDeny       = "deny"
	StatusCancel     = "cancel"
	StatusExpire     = "expire"
)

var (
	ErrTransactionNotFound    = errors.New("transaksi tidak ditemukan")
	ErrDuplicateOrderID       = errors.New("order_id sudah digunakan")
	ErrInvalidStateTransition = errors.New("transisi status transaksi tidak valid")
	ErrInvalidPayload         = errors.New("payload transaksi tidak valid")
	ErrTransactionExpired     = errors.New("transaksi sudah kedaluwarsa")
)

// Transaction represents a Midtrans-compatible Snap or Core API transaction.
type Transaction struct {
	ID              string            `gorm:"primaryKey;size:36"`
	MerchantID      string            `gorm:"size:36;not null;uniqueIndex:idx_merchant_order"`
	OrderID         string            `gorm:"size:128;not null;uniqueIndex:idx_merchant_order"`
	SnapToken       *string           `gorm:"size:64;uniqueIndex"`
	GrossAmount     int64             `gorm:"not null"`
	Currency        string            `gorm:"size:10;default:IDR;not null"`
	Status          string            `gorm:"size:24;index;not null"`
	FraudStatus     string            `gorm:"size:24;default:accept;not null"`
	StatusCode      string            `gorm:"size:10;not null"`
	PaymentType     string            `gorm:"size:32"`
	PaymentChannel  string            `gorm:"size:32"`
	VANumber        string            `gorm:"size:64"`
	QRString        string            `gorm:"type:text"`
	CustomerName    string            `gorm:"size:120"`
	CustomerEmail   string            `gorm:"size:120"`
	CustomerPhone   string            `gorm:"size:40"`
	EnabledPayments string            `gorm:"type:text"`
	ExpiryTime      time.Time         `gorm:"index;not null"`
	PaidAt          *time.Time
	Items           []TransactionItem `gorm:"foreignKey:TransactionID;constraint:OnDelete:CASCADE"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type TransactionItem struct {
	ID            uint   `gorm:"primaryKey"`
	TransactionID string `gorm:"size:36;index;not null"`
	ItemID        string `gorm:"size:64"`
	Name          string `gorm:"size:120;not null"`
	Price         int64  `gorm:"not null"`
	Quantity      int    `gorm:"not null"`
}

// MerchantInfo is the minimal merchant data needed by the payment module.
type MerchantInfo struct {
	ID                string
	Name              string
	MerchantCode      string
	ServerKey         string
	NotificationURL   string
	FinishURL         string
	UnfinishURL       string
	ErrorURL          string
	DefaultExpiryMins int
}

// WebhookEvent is dispatched asynchronously whenever a transaction status changes.
type WebhookEvent struct {
	TransactionID   string
	MerchantID      string
	NotificationURL string
	Payload         map[string]any
}

// WebhookDispatcher decouples payment from the webhook module.
type WebhookDispatcher interface {
	Dispatch(ctx context.Context, event WebhookEvent)
}

// MerchantReader decouples payment from the merchant module.
type MerchantReader interface {
	GetMerchantInfo(ctx context.Context, merchantID string) (MerchantInfo, error)
}

// IsFinalStatus reports whether a transaction status is immutable.
func IsFinalStatus(status string) bool {
	switch status {
	case StatusSettlement, StatusCapture, StatusDeny, StatusCancel, StatusExpire:
		return true
	default:
		return false
	}
}

// CanTransitionTo enforces strict Midtrans-like state machine transitions.
func CanTransitionTo(from, to string) bool {
	if IsFinalStatus(from) {
		return false
	}
	switch from {
	case StatusCreated:
		return to == StatusPending || to == StatusCancel || to == StatusExpire
	case StatusPending:
		return to == StatusSettlement || to == StatusCapture || to == StatusDeny || to == StatusCancel || to == StatusExpire
	default:
		return false
	}
}

// FormatGrossAmount formats IDR integer amount to Midtrans two-decimal string.
func FormatGrossAmount(amount int64) string {
	return fmt.Sprintf("%d.00", amount)
}

// ComputeSignatureKey computes Midtrans SHA512(order_id + status_code + gross_amount + server_key).
func ComputeSignatureKey(orderID, statusCode, grossAmount, serverKey string) string {
	raw := orderID + statusCode + grossAmount + serverKey
	sum := sha512.Sum512([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// StatusCodeFor maps transaction status to Midtrans HTTP-like status_code string.
func StatusCodeFor(status string) string {
	switch status {
	case StatusSettlement, StatusCapture:
		return "200"
	case StatusCreated, StatusPending:
		return "201"
	case StatusDeny, StatusCancel:
		return "202"
	case StatusExpire:
		return "407"
	default:
		return "200"
	}
}
