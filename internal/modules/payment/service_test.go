package payment

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"testing"

	"github.com/wirawan/pg-fake/internal/platform/database"
)

func TestComputeSignatureKey(t *testing.T) {
	orderID := "ORDER-101"
	statusCode := "200"
	grossAmount := "150000.00"
	serverKey := "PGF-server-ABC123"

	sum := sha512.Sum512([]byte(orderID + statusCode + grossAmount + serverKey))
	expected := hex.EncodeToString(sum[:])

	got := ComputeSignatureKey(orderID, statusCode, grossAmount, serverKey)
	if got != expected {
		t.Fatalf("signature mismatch: got %s, want %s", got, expected)
	}
}

func TestStateMachineTransitions(t *testing.T) {
	cases := []struct {
		from  string
		to    string
		valid bool
	}{
		{StatusCreated, StatusPending, true},
		{StatusCreated, StatusCancel, true},
		{StatusCreated, StatusExpire, true},
		{StatusCreated, StatusSettlement, false},
		{StatusPending, StatusSettlement, true},
		{StatusPending, StatusCapture, true},
		{StatusPending, StatusDeny, true},
		{StatusPending, StatusCancel, true},
		{StatusPending, StatusExpire, true},
		// Final states are immutable
		{StatusSettlement, StatusCancel, false},
		{StatusSettlement, StatusExpire, false},
		{StatusCapture, StatusDeny, false},
		{StatusDeny, StatusSettlement, false},
		{StatusCancel, StatusPending, false},
		{StatusExpire, StatusSettlement, false},
	}

	for _, tc := range cases {
		got := CanTransitionTo(tc.from, tc.to)
		if got != tc.valid {
			t.Errorf("CanTransitionTo(%q, %q) = %v, want %v", tc.from, tc.to, got, tc.valid)
		}
	}
}

type stubMerchantReader struct {
	info MerchantInfo
}

func (s *stubMerchantReader) GetMerchantInfo(_ context.Context, _ string) (MerchantInfo, error) {
	return s.info, nil
}

func TestSnapAndCorePayloadValidation(t *testing.T) {
	db, err := database.OpenSQLite(":memory:", &Transaction{}, &TransactionItem{})
	if err != nil {
		t.Fatalf("open memory sqlite: %v", err)
	}

	mInfo := MerchantInfo{
		ID:                "merch-1",
		Name:              "Test Store",
		MerchantCode:      "G12345",
		ServerKey:         "PGF-server-TEST",
		DefaultExpiryMins: 60,
	}
	svc := NewService(NewRepository(db), &stubMerchantReader{info: mInfo}, nil, "http://localhost:8080")
	ctx := context.Background()

	// Empty order_id should fail
	var badSnap SnapRequest
	badSnap.TransactionDetails.GrossAmount = 10000
	if _, err := svc.CreateSnapTransaction(ctx, mInfo, badSnap); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("expected ErrInvalidPayload for empty order_id, got %v", err)
	}

	// Non-positive gross_amount should fail
	var zeroSnap SnapRequest
	zeroSnap.TransactionDetails.OrderID = "ORD-ZERO"
	zeroSnap.TransactionDetails.GrossAmount = 0
	if _, err := svc.CreateSnapTransaction(ctx, mInfo, zeroSnap); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("expected ErrInvalidPayload for zero gross_amount, got %v", err)
	}

	// Valid Snap request succeeds
	var validSnap SnapRequest
	validSnap.TransactionDetails.OrderID = "ORD-1"
	validSnap.TransactionDetails.GrossAmount = 50000
	resp, err := svc.CreateSnapTransaction(ctx, mInfo, validSnap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Token == "" || resp.RedirectURL == "" {
		t.Fatalf("expected non-empty token and redirect_url, got %+v", resp)
	}

	// Duplicate order_id for same merchant should fail
	if _, err := svc.CreateSnapTransaction(ctx, mInfo, validSnap); !errors.Is(err, ErrDuplicateOrderID) {
		t.Fatalf("expected ErrDuplicateOrderID, got %v", err)
	}

	// Core API missing payment_type should fail
	var badCore CoreChargeRequest
	badCore.TransactionDetails.OrderID = "ORD-CORE-BAD"
	badCore.TransactionDetails.GrossAmount = 25000
	if _, err := svc.ChargeCore(ctx, mInfo, badCore); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("expected ErrInvalidPayload for missing payment_type, got %v", err)
	}
}
