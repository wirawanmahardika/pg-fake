package payment_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/wirawan/pg-fake/internal/modules/merchant"
	"github.com/wirawan/pg-fake/internal/modules/payment"
	"github.com/wirawan/pg-fake/internal/modules/webhook"
	"github.com/wirawan/pg-fake/internal/platform/database"
	"github.com/wirawan/pg-fake/internal/platform/middleware"
)

type testMerchantAdapter struct {
	svc *merchant.Service
}

func (a *testMerchantAdapter) GetMerchantInfo(ctx context.Context, id string) (payment.MerchantInfo, error) {
	m, err := a.svc.GetByID(ctx, id)
	if err != nil {
		return payment.MerchantInfo{}, err
	}
	return toInfo(m), nil
}

type testWebhookAdapter struct {
	svc *webhook.Service
}

func (a *testWebhookAdapter) Dispatch(_ context.Context, event payment.WebhookEvent) {
	a.svc.DispatchAsync(event.TransactionID, event.MerchantID, event.NotificationURL, event.Payload)
}

func toInfo(m *merchant.Merchant) payment.MerchantInfo {
	return payment.MerchantInfo{
		ID:                m.ID,
		Name:              m.Name,
		MerchantCode:      m.MerchantCode,
		ServerKey:         m.ServerKey,
		NotificationURL:   m.NotificationURL,
		FinishURL:         m.FinishURL,
		DefaultExpiryMins: m.DefaultExpiryMins,
	}
}

func TestEndToEndSnapCheckoutAndWebhook(t *testing.T) {
	// 1. Setup mock merchant webhook receiver
	var mu sync.Mutex
	var received []map[string]any
	webhookDone := make(chan struct{}, 2)

	mockWebhookSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		received = append(received, body)
		mu.Unlock()
		webhookDone <- struct{}{}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer mockWebhookSrv.Close()

	// 2. Setup in-memory SQLite + modules
	db, err := database.OpenSQLite(
		":memory:",
		&merchant.Merchant{},
		&payment.Transaction{},
		&payment.TransactionItem{},
		&webhook.WebhookLog{},
	)
	if err != nil {
		t.Fatalf("open sqlite memory: %v", err)
	}

	merchantSvc := merchant.NewService(merchant.NewRepository(db))
	webhookSvc := webhook.NewService(webhook.NewRepository(db))
	paymentSvc := payment.NewService(
		payment.NewRepository(db),
		&testMerchantAdapter{svc: merchantSvc},
		&testWebhookAdapter{svc: webhookSvc},
		"http://localhost:8080",
	)

	apiHandler := payment.NewAPIHandler(paymentSvc, func(local any) (payment.MerchantInfo, bool) {
		m, ok := local.(*merchant.Merchant)
		if !ok || m == nil {
			return payment.MerchantInfo{}, false
		}
		return toInfo(m), true
	})
	webHandler := payment.NewWebHandler(paymentSvc, nil)

	app := fiber.New()
	apiHandler.RegisterRoutes(app, middleware.MidtransBasicAuth(merchantSvc))
	webHandler.RegisterPublicRoutes(app)

	// 3. Create Merchant
	ctx := context.Background()
	m, err := merchantSvc.Create(ctx, merchant.CreateInput{
		Name:            "Portfolio Shop",
		NotificationURL: mockWebhookSrv.URL,
		FinishURL:       "http://localhost:3000/finish",
	})
	if err != nil {
		t.Fatalf("create merchant: %v", err)
	}

	// 4. Create Snap Transaction via Midtrans-compatible API
	snapReqBody := `{"transaction_details":{"order_id":"INV-E2E-001","gross_amount":125000}}`
	req := httptest.NewRequest(http.MethodPost, "/snap/v1/transactions", strings.NewReader(snapReqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(m.ServerKey+":")))

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("snap request: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d", resp.StatusCode)
	}

	var snapResp payment.SnapResponse
	if err := json.NewDecoder(resp.Body).Decode(&snapResp); err != nil {
		t.Fatalf("decode snap response: %v", err)
	}
	if snapResp.Token == "" {
		t.Fatal("expected non-empty snap token")
	}

	// 5. Select payment method (BCA VA)
	form := url.Values{}
	form.Set("payment_type", "bank_transfer")
	form.Set("channel", "bca")
	selectReq := httptest.NewRequest(http.MethodPost, "/pay/"+snapResp.Token+"/select", bytes.NewBufferString(form.Encode()))
	selectReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	selectResp, err := app.Test(selectReq, -1)
	if err != nil {
		t.Fatalf("select method: %v", err)
	}
	if selectResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on select, got %d", selectResp.StatusCode)
	}

	// 6. Simulate Settlement
	simForm := url.Values{}
	simForm.Set("action", "settlement")
	simReq := httptest.NewRequest(http.MethodPost, "/pay/"+snapResp.Token+"/simulate", bytes.NewBufferString(simForm.Encode()))
	simReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	simResp, err := app.Test(simReq, -1)
	if err != nil {
		t.Fatalf("simulate settlement: %v", err)
	}
	if simResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on simulate, got %d", simResp.StatusCode)
	}

	// 7. Wait for both webhooks (pending + settlement)
	for i := 0; i < 2; i++ {
		select {
		case <-webhookDone:
		case <-time.After(3 * time.Second):
			t.Fatalf("timed out waiting for webhook %d", i+1)
		}
	}

	mu.Lock()
	defer mu.Unlock()
	if len(received) < 2 {
		t.Fatalf("expected at least 2 webhooks, got %d", len(received))
	}

	var foundSettlement bool
	for _, w := range received {
		if w["transaction_status"] == payment.StatusSettlement {
			foundSettlement = true
			expectedSig := payment.ComputeSignatureKey("INV-E2E-001", "200", "125000.00", m.ServerKey)
			if w["signature_key"] != expectedSig {
				t.Fatalf("webhook signature mismatch: got %v, want %s", w["signature_key"], expectedSig)
			}
		}
	}
	if !foundSettlement {
		t.Fatalf("settlement webhook not received; got %+v", received)
	}

	// 8. Final state must reject cancel
	cancelReq := httptest.NewRequest(http.MethodPost, "/v2/INV-E2E-001/cancel", nil)
	cancelReq.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(m.ServerKey+":")))
	cancelResp, err := app.Test(cancelReq, -1)
	if err != nil {
		t.Fatalf("cancel request: %v", err)
	}
	if cancelResp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 412/409 Conflict when cancelling settled tx, got %d", cancelResp.StatusCode)
	}
}
