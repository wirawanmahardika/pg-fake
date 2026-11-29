package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Service struct {
	repo       *Repository
	httpClient *http.Client
	retryDelay []time.Duration
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		retryDelay: []time.Duration{0, 2 * time.Second, 5 * time.Second},
	}
}

// DispatchAsync sends a webhook notification asynchronously with automatic retries.
func (s *Service) DispatchAsync(txID, merchantID, targetURL string, payload map[string]any) {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return
	}
	eventStatus, _ := payload["transaction_status"].(string)

	go func() {
		for idx, delay := range s.retryDelay {
			if delay > 0 {
				time.Sleep(delay)
			}
			attempt := idx + 1
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			ok := s.sendOnce(ctx, txID, merchantID, targetURL, eventStatus, payloadBytes, attempt)
			cancel()
			if ok {
				return
			}
		}
	}()
}

// DispatchSync sends a webhook once synchronously (useful for tests and manual retries).
func (s *Service) DispatchSync(ctx context.Context, txID, merchantID, targetURL, eventStatus string, payloadBytes []byte, attempt int) bool {
	return s.sendOnce(ctx, txID, merchantID, targetURL, eventStatus, payloadBytes, attempt)
}

func (s *Service) RetryLog(ctx context.Context, logID uint) (string, error) {
	existing, err := s.repo.FindByID(ctx, logID)
	if err != nil {
		return "", err
	}
	s.sendOnce(ctx, existing.TransactionID, existing.MerchantID, existing.TargetURL, existing.EventStatus, []byte(existing.RequestPayload), existing.Attempt+1)
	return existing.TransactionID, nil
}

func (s *Service) ListByTransaction(ctx context.Context, txID string) ([]WebhookLog, error) {
	return s.repo.FindByTransactionID(ctx, txID)
}

func (s *Service) sendOnce(ctx context.Context, txID, merchantID, targetURL, eventStatus string, payloadBytes []byte, attempt int) bool {
	start := time.Now()
	entry := &WebhookLog{
		TransactionID:  txID,
		MerchantID:     merchantID,
		TargetURL:      targetURL,
		EventStatus:    eventStatus,
		RequestPayload: string(payloadBytes),
		Attempt:        attempt,
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(payloadBytes))
	if err != nil {
		entry.ErrorMessage = fmt.Sprintf("build request: %v", err)
		entry.LatencyMs = time.Since(start).Milliseconds()
		_ = s.repo.Create(context.Background(), entry)
		return false
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "pg-fake-webhook/1.0")

	resp, err := s.httpClient.Do(req)
	entry.LatencyMs = time.Since(start).Milliseconds()
	if err != nil {
		entry.ErrorMessage = err.Error()
		_ = s.repo.Create(context.Background(), entry)
		return false
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	entry.ResponseStatus = resp.StatusCode
	entry.ResponseBody = string(bodyBytes)
	entry.IsSuccess = resp.StatusCode >= 200 && resp.StatusCode < 300

	_ = s.repo.Create(context.Background(), entry)
	return entry.IsSuccess
}
