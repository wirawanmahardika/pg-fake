package payment

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
)

type SnapItemRequest struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Price    int64  `json:"price"`
	Quantity int    `json:"quantity"`
}

type SnapRequest struct {
	TransactionDetails struct {
		OrderID     string `json:"order_id"`
		GrossAmount int64  `json:"gross_amount"`
	} `json:"transaction_details"`
	CustomerDetails *struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Email     string `json:"email"`
		Phone     string `json:"phone"`
	} `json:"customer_details"`
	ItemDetails     []SnapItemRequest `json:"item_details"`
	EnabledPayments []string          `json:"enabled_payments"`
	Expiry          *struct {
		Duration int    `json:"duration"`
		Unit     string `json:"unit"`
	} `json:"expiry"`
}

type CoreChargeRequest struct {
	PaymentType        string `json:"payment_type"`
	TransactionDetails struct {
		OrderID     string `json:"order_id"`
		GrossAmount int64  `json:"gross_amount"`
	} `json:"transaction_details"`
	BankTransfer *struct {
		Bank string `json:"bank"`
	} `json:"bank_transfer"`
	CustomerDetails *struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Email     string `json:"email"`
		Phone     string `json:"phone"`
	} `json:"customer_details"`
	ItemDetails []SnapItemRequest `json:"item_details"`
}

type SnapResponse struct {
	Token       string `json:"token"`
	RedirectURL string `json:"redirect_url"`
}

type Service struct {
	repo     *Repository
	merchant MerchantReader
	webhook  WebhookDispatcher
	baseURL  string
}

func NewService(repo *Repository, merchant MerchantReader, webhook WebhookDispatcher, baseURL string) *Service {
	return &Service{
		repo:     repo,
		merchant: merchant,
		webhook:  webhook,
		baseURL:  strings.TrimRight(baseURL, "/"),
	}
}

func (s *Service) CreateSnapTransaction(ctx context.Context, m MerchantInfo, req SnapRequest) (*SnapResponse, error) {
	orderID := strings.TrimSpace(req.TransactionDetails.OrderID)
	if orderID == "" || req.TransactionDetails.GrossAmount <= 0 {
		return nil, ErrInvalidPayload
	}

	token := uuid.NewString()
	expiryMins := m.DefaultExpiryMins
	if expiryMins <= 0 {
		expiryMins = 1440
	}
	expiryTime := time.Now().Add(time.Duration(expiryMins) * time.Minute)
	if req.Expiry != nil && req.Expiry.Duration > 0 {
		expiryTime = computeExpiry(req.Expiry.Duration, req.Expiry.Unit)
	}

	enabledJSON, _ := json.Marshal(req.EnabledPayments)

	tx := &Transaction{
		ID:              uuid.NewString(),
		MerchantID:      m.ID,
		OrderID:         orderID,
		SnapToken:       &token,
		GrossAmount:     req.TransactionDetails.GrossAmount,
		Currency:        "IDR",
		Status:          StatusCreated,
		FraudStatus:     "accept",
		StatusCode:      StatusCodeFor(StatusCreated),
		EnabledPayments: string(enabledJSON),
		ExpiryTime:      expiryTime,
		Items:           mapItems(req.ItemDetails),
	}

	if req.CustomerDetails != nil {
		tx.CustomerName = strings.TrimSpace(req.CustomerDetails.FirstName + " " + req.CustomerDetails.LastName)
		tx.CustomerEmail = strings.TrimSpace(req.CustomerDetails.Email)
		tx.CustomerPhone = strings.TrimSpace(req.CustomerDetails.Phone)
	}

	if err := s.repo.Create(ctx, tx); err != nil {
		return nil, err
	}

	return &SnapResponse{
		Token:       token,
		RedirectURL: fmt.Sprintf("%s/pay/%s", s.baseURL, token),
	}, nil
}

func (s *Service) ChargeCore(ctx context.Context, m MerchantInfo, req CoreChargeRequest) (map[string]any, error) {
	orderID := strings.TrimSpace(req.TransactionDetails.OrderID)
	if orderID == "" || req.TransactionDetails.GrossAmount <= 0 || strings.TrimSpace(req.PaymentType) == "" {
		return nil, ErrInvalidPayload
	}

	paymentType := strings.ToLower(strings.TrimSpace(req.PaymentType))
	channel := paymentType
	if paymentType == "bank_transfer" && req.BankTransfer != nil && req.BankTransfer.Bank != "" {
		channel = strings.ToLower(strings.TrimSpace(req.BankTransfer.Bank))
	} else if paymentType == "echannel" {
		channel = "mandiri"
	}

	vaNumber, qrString := generatePaymentInstruction(paymentType, channel, orderID, req.TransactionDetails.GrossAmount)

	expiryMins := m.DefaultExpiryMins
	if expiryMins <= 0 {
		expiryMins = 1440
	}

	tx := &Transaction{
		ID:             uuid.NewString(),
		MerchantID:     m.ID,
		OrderID:        orderID,
		GrossAmount:    req.TransactionDetails.GrossAmount,
		Currency:       "IDR",
		Status:         StatusPending,
		FraudStatus:    "accept",
		StatusCode:     StatusCodeFor(StatusPending),
		PaymentType:    paymentType,
		PaymentChannel: channel,
		VANumber:       vaNumber,
		QRString:       qrString,
		ExpiryTime:     time.Now().Add(time.Duration(expiryMins) * time.Minute),
		Items:          mapItems(req.ItemDetails),
	}

	if req.CustomerDetails != nil {
		tx.CustomerName = strings.TrimSpace(req.CustomerDetails.FirstName + " " + req.CustomerDetails.LastName)
		tx.CustomerEmail = strings.TrimSpace(req.CustomerDetails.Email)
		tx.CustomerPhone = strings.TrimSpace(req.CustomerDetails.Phone)
	}

	if err := s.repo.Create(ctx, tx); err != nil {
		return nil, err
	}

	payload := BuildMidtransPayload(tx, m)
	s.dispatchWebhook(ctx, tx, m, payload)
	return payload, nil
}

func (s *Service) SelectPaymentMethod(ctx context.Context, token, paymentType, channel string) (*Transaction, MerchantInfo, error) {
	tx, err := s.repo.FindBySnapToken(ctx, token)
	if err != nil {
		return nil, MerchantInfo{}, err
	}

	m, err := s.merchant.GetMerchantInfo(ctx, tx.MerchantID)
	if err != nil {
		return nil, MerchantInfo{}, err
	}

	if time.Now().After(tx.ExpiryTime) && !IsFinalStatus(tx.Status) {
		expiredTx, _ := s.transitionTransaction(ctx, tx.ID, StatusExpire, m)
		return expiredTx, m, ErrTransactionExpired
	}

	updated, err := s.repo.UpdateAtomic(ctx, tx.ID, func(t *Transaction) error {
		if IsFinalStatus(t.Status) {
			return ErrInvalidStateTransition
		}
		if t.Status == StatusCreated && !CanTransitionTo(t.Status, StatusPending) {
			return ErrInvalidStateTransition
		}

		vaNumber, qrString := generatePaymentInstruction(paymentType, channel, t.OrderID, t.GrossAmount)
		t.PaymentType = paymentType
		t.PaymentChannel = channel
		t.VANumber = vaNumber
		t.QRString = qrString
		t.Status = StatusPending
		t.StatusCode = StatusCodeFor(StatusPending)
		return nil
	})
	if err != nil {
		return nil, m, err
	}

	s.dispatchWebhook(ctx, updated, m, BuildMidtransPayload(updated, m))
	return updated, m, nil
}

func (s *Service) SimulateAction(ctx context.Context, token, action string) (*Transaction, MerchantInfo, error) {
	tx, err := s.repo.FindBySnapToken(ctx, token)
	if err != nil {
		return nil, MerchantInfo{}, err
	}
	m, err := s.merchant.GetMerchantInfo(ctx, tx.MerchantID)
	if err != nil {
		return nil, MerchantInfo{}, err
	}

	targetStatus := strings.ToLower(strings.TrimSpace(action))
	if targetStatus == StatusSettlement && tx.PaymentType == "credit_card" {
		targetStatus = StatusCapture
	}

	updated, err := s.transitionTransaction(ctx, tx.ID, targetStatus, m)
	return updated, m, err
}

func (s *Service) SimulateActionByID(ctx context.Context, txID, action string) (*Transaction, MerchantInfo, error) {
	tx, err := s.repo.FindByID(ctx, txID)
	if err != nil {
		return nil, MerchantInfo{}, err
	}
	m, err := s.merchant.GetMerchantInfo(ctx, tx.MerchantID)
	if err != nil {
		return nil, MerchantInfo{}, err
	}

	targetStatus := strings.ToLower(strings.TrimSpace(action))
	if targetStatus == StatusSettlement && tx.PaymentType == "credit_card" {
		targetStatus = StatusCapture
	}

	updated, err := s.transitionTransaction(ctx, tx.ID, targetStatus, m)
	return updated, m, err
}

func (s *Service) GetStatusByOrderID(ctx context.Context, m MerchantInfo, orderID string) (map[string]any, error) {
	tx, err := s.repo.FindByOrderID(ctx, m.ID, orderID)
	if err != nil {
		return nil, err
	}
	return BuildMidtransPayload(tx, m), nil
}

func (s *Service) CancelByOrderID(ctx context.Context, m MerchantInfo, orderID string) (map[string]any, error) {
	tx, err := s.repo.FindByOrderID(ctx, m.ID, orderID)
	if err != nil {
		return nil, err
	}
	updated, err := s.transitionTransaction(ctx, tx.ID, StatusCancel, m)
	if err != nil {
		return nil, err
	}
	return BuildMidtransPayload(updated, m), nil
}

func (s *Service) ExpireByOrderID(ctx context.Context, m MerchantInfo, orderID string) (map[string]any, error) {
	tx, err := s.repo.FindByOrderID(ctx, m.ID, orderID)
	if err != nil {
		return nil, err
	}
	updated, err := s.transitionTransaction(ctx, tx.ID, StatusExpire, m)
	if err != nil {
		return nil, err
	}
	return BuildMidtransPayload(updated, m), nil
}

func (s *Service) GetBySnapToken(ctx context.Context, token string) (*Transaction, MerchantInfo, error) {
	tx, err := s.repo.FindBySnapToken(ctx, token)
	if err != nil {
		return nil, MerchantInfo{}, err
	}
	m, err := s.merchant.GetMerchantInfo(ctx, tx.MerchantID)
	if err != nil {
		return nil, MerchantInfo{}, err
	}
	return tx, m, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*Transaction, MerchantInfo, error) {
	tx, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, MerchantInfo{}, err
	}
	m, err := s.merchant.GetMerchantInfo(ctx, tx.MerchantID)
	if err != nil {
		return nil, MerchantInfo{}, err
	}
	return tx, m, nil
}

func (s *Service) List(ctx context.Context, filter ListFilter) ([]Transaction, error) {
	return s.repo.List(ctx, filter)
}

func (s *Service) GetStats(ctx context.Context) (Stats, error) {
	return s.repo.GetStats(ctx)
}

// ExpireOverdueTransactions finds pending/created transactions past expiry_time and marks them expired.
func (s *Service) ExpireOverdueTransactions(ctx context.Context) (int, error) {
	expiredList, err := s.repo.FindExpiredPending(ctx, time.Now())
	if err != nil {
		return 0, err
	}
	count := 0
	for _, tx := range expiredList {
		m, err := s.merchant.GetMerchantInfo(ctx, tx.MerchantID)
		if err != nil {
			continue
		}
		if _, err := s.transitionTransaction(ctx, tx.ID, StatusExpire, m); err == nil {
			count++
		}
	}
	return count, nil
}

func (s *Service) transitionTransaction(ctx context.Context, id, targetStatus string, m MerchantInfo) (*Transaction, error) {
	updated, err := s.repo.UpdateAtomic(ctx, id, func(t *Transaction) error {
		if !CanTransitionTo(t.Status, targetStatus) {
			return ErrInvalidStateTransition
		}
		t.Status = targetStatus
		t.StatusCode = StatusCodeFor(targetStatus)
		if targetStatus == StatusDeny {
			t.FraudStatus = "deny"
		} else {
			t.FraudStatus = "accept"
		}
		if targetStatus == StatusSettlement || targetStatus == StatusCapture {
			now := time.Now()
			t.PaidAt = &now
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.dispatchWebhook(ctx, updated, m, BuildMidtransPayload(updated, m))
	return updated, nil
}

func (s *Service) dispatchWebhook(ctx context.Context, tx *Transaction, m MerchantInfo, payload map[string]any) {
	if s.webhook == nil || strings.TrimSpace(m.NotificationURL) == "" {
		return
	}
	s.webhook.Dispatch(ctx, WebhookEvent{
		TransactionID:   tx.ID,
		MerchantID:      m.ID,
		NotificationURL: m.NotificationURL,
		Payload:         payload,
	})
}

// BuildMidtransPayload builds a Midtrans-compatible notification/status JSON map.
func BuildMidtransPayload(tx *Transaction, m MerchantInfo) map[string]any {
	grossStr := FormatGrossAmount(tx.GrossAmount)
	sig := ComputeSignatureKey(tx.OrderID, tx.StatusCode, grossStr, m.ServerKey)

	payload := map[string]any{
		"transaction_time":   tx.CreatedAt.Format("2006-01-02 15:04:05"),
		"transaction_status": tx.Status,
		"transaction_id":     tx.ID,
		"status_message":     "midtrans payment notification",
		"status_code":        tx.StatusCode,
		"signature_key":      sig,
		"payment_type":       tx.PaymentType,
		"order_id":           tx.OrderID,
		"merchant_id":        m.MerchantCode,
		"gross_amount":       grossStr,
		"fraud_status":       tx.FraudStatus,
		"currency":           tx.Currency,
		"expiry_time":        tx.ExpiryTime.Format("2006-01-02 15:04:05"),
	}

	if tx.PaidAt != nil {
		payload["settlement_time"] = tx.PaidAt.Format("2006-01-02 15:04:05")
	}
	if tx.VANumber != "" {
		payload["va_numbers"] = []map[string]string{
			{
				"bank":      tx.PaymentChannel,
				"va_number": tx.VANumber,
			},
		}
	}
	if tx.QRString != "" {
		payload["qr_string"] = tx.QRString
	}

	return payload
}

func mapItems(items []SnapItemRequest) []TransactionItem {
	res := make([]TransactionItem, 0, len(items))
	for _, it := range items {
		res = append(res, TransactionItem{
			ItemID:   it.ID,
			Name:     it.Name,
			Price:    it.Price,
			Quantity: it.Quantity,
		})
	}
	return res
}

func computeExpiry(duration int, unit string) time.Time {
	switch strings.ToLower(strings.TrimSpace(unit)) {
	case "minute", "minutes":
		return time.Now().Add(time.Duration(duration) * time.Minute)
	case "hour", "hours":
		return time.Now().Add(time.Duration(duration) * time.Hour)
	case "day", "days":
		return time.Now().Add(time.Duration(duration) * 24 * time.Hour)
	default:
		return time.Now().Add(time.Duration(duration) * time.Minute)
	}
}

func generatePaymentInstruction(paymentType, channel, orderID string, amount int64) (vaNumber string, qrString string) {
	switch paymentType {
	case "bank_transfer", "echannel":
		prefix := "8800"
		switch channel {
		case "bca":
			prefix = "70001"
		case "bni":
			prefix = "8277"
		case "bri":
			prefix = "26215"
		case "mandiri":
			prefix = "70012"
		case "permata":
			prefix = "8528"
		}
		vaNumber = prefix + randomDigits(10)
	case "qris", "gopay", "shopeepay":
		qrString = fmt.Sprintf("00020101021226PGFAKE%s%d5802ID5910PG-FAKE6304ABCD", orderID, amount)
	}
	return vaNumber, qrString
}

func randomDigits(n int) string {
	b := make([]byte, n)
	for i := range b {
		num, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			b[i] = '0'
			continue
		}
		b[i] = byte('0' + num.Int64())
	}
	return string(b)
}
