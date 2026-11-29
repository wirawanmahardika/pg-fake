package payment

import (
	"context"
	"log"
	"time"
)

// StartExpireWorker periodically marks overdue pending/created transactions as expired.
func StartExpireWorker(ctx context.Context, svc *Service, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				count, err := svc.ExpireOverdueTransactions(ctx)
				if err != nil {
					log.Printf("expire worker error: %v", err)
				} else if count > 0 {
					log.Printf("expire worker: expired %d overdue transactions", count)
				}
			}
		}
	}()
}
