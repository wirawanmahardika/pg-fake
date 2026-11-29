package merchant

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, m *Merchant) error {
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *Repository) FindAll(ctx context.Context) ([]Merchant, error) {
	var merchants []Merchant
	err := r.db.WithContext(ctx).Order("created_at DESC").Find(&merchants).Error
	return merchants, err
}

func (r *Repository) FindByID(ctx context.Context, id string) (*Merchant, error) {
	var m Merchant
	err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrMerchantNotFound
	}
	return &m, err
}

func (r *Repository) FindByServerKey(ctx context.Context, serverKey string) (*Merchant, error) {
	var m Merchant
	err := r.db.WithContext(ctx).First(&m, "server_key = ?", serverKey).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrMerchantNotFound
	}
	return &m, err
}

func (r *Repository) Update(ctx context.Context, m *Merchant) error {
	return r.db.WithContext(ctx).Save(m).Error
}

func (r *Repository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&Merchant{}).Count(&count).Error
	return count, err
}
