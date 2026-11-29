package payment

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type ListFilter struct {
	Search string
	Status string
	Limit  int
}

type Stats struct {
	Total      int64
	Pending    int64
	Settlement int64
	Failed     int64
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, tx *Transaction) error {
	err := r.db.WithContext(ctx).Create(tx).Error
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "unique") {
		return ErrDuplicateOrderID
	}
	return err
}

func (r *Repository) FindByOrderID(ctx context.Context, merchantID, orderID string) (*Transaction, error) {
	var tx Transaction
	err := r.db.WithContext(ctx).Preload("Items").First(&tx, "merchant_id = ? AND order_id = ?", merchantID, orderID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrTransactionNotFound
	}
	return &tx, err
}

func (r *Repository) FindBySnapToken(ctx context.Context, token string) (*Transaction, error) {
	var tx Transaction
	err := r.db.WithContext(ctx).Preload("Items").First(&tx, "snap_token = ?", token).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrTransactionNotFound
	}
	return &tx, err
}

func (r *Repository) FindByID(ctx context.Context, id string) (*Transaction, error) {
	var tx Transaction
	err := r.db.WithContext(ctx).Preload("Items").First(&tx, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrTransactionNotFound
	}
	return &tx, err
}

// UpdateAtomic executes fn inside a GORM database transaction to ensure state consistency.
func (r *Repository) UpdateAtomic(ctx context.Context, id string, fn func(*Transaction) error) (*Transaction, error) {
	var updated *Transaction
	err := r.db.WithContext(ctx).Transaction(func(dbTx *gorm.DB) error {
		var tx Transaction
		if err := dbTx.Preload("Items").First(&tx, "id = ?", id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrTransactionNotFound
			}
			return err
		}
		if err := fn(&tx); err != nil {
			return err
		}
		if err := dbTx.Save(&tx).Error; err != nil {
			return err
		}
		updated = &tx
		return nil
	})
	return updated, err
}

func (r *Repository) List(ctx context.Context, filter ListFilter) ([]Transaction, error) {
	q := r.db.WithContext(ctx).Model(&Transaction{})
	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}
	if filter.Search != "" {
		like := "%" + strings.TrimSpace(filter.Search) + "%"
		q = q.Where("order_id LIKE ? OR customer_name LIKE ? OR customer_email LIKE ?", like, like, like)
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	var list []Transaction
	err := q.Order("created_at DESC").Limit(limit).Find(&list).Error
	return list, err
}

func (r *Repository) FindExpiredPending(ctx context.Context, now time.Time) ([]Transaction, error) {
	var list []Transaction
	err := r.db.WithContext(ctx).
		Where("status IN ? AND expiry_time <= ?", []string{StatusCreated, StatusPending}, now).
		Find(&list).Error
	return list, err
}

func (r *Repository) GetStats(ctx context.Context) (Stats, error) {
	var stats Stats
	if err := r.db.WithContext(ctx).Model(&Transaction{}).Count(&stats.Total).Error; err != nil {
		return stats, err
	}
	_ = r.db.WithContext(ctx).Model(&Transaction{}).Where("status IN ?", []string{StatusCreated, StatusPending}).Count(&stats.Pending).Error
	_ = r.db.WithContext(ctx).Model(&Transaction{}).Where("status IN ?", []string{StatusSettlement, StatusCapture}).Count(&stats.Settlement).Error
	_ = r.db.WithContext(ctx).Model(&Transaction{}).Where("status IN ?", []string{StatusDeny, StatusCancel, StatusExpire}).Count(&stats.Failed).Error
	return stats, nil
}
