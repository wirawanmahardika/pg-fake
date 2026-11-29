package webhook

import (
	"context"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, entry *WebhookLog) error {
	return r.db.WithContext(ctx).Create(entry).Error
}

func (r *Repository) FindByTransactionID(ctx context.Context, txID string) ([]WebhookLog, error) {
	var logs []WebhookLog
	err := r.db.WithContext(ctx).
		Where("transaction_id = ?", txID).
		Order("created_at DESC, id DESC").
		Find(&logs).Error
	return logs, err
}

func (r *Repository) FindByID(ctx context.Context, id uint) (*WebhookLog, error) {
	var entry WebhookLog
	if err := r.db.WithContext(ctx).First(&entry, id).Error; err != nil {
		return nil, err
	}
	return &entry, nil
}
