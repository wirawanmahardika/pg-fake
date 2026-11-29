package merchant

import (
	"errors"
	"time"
)

var (
	ErrMerchantNotFound     = errors.New("merchant tidak ditemukan")
	ErrMerchantInactive     = errors.New("merchant sedang dinonaktifkan")
	ErrInvalidMerchantInput = errors.New("input merchant tidak valid")
)

// Merchant represents a portfolio application registered on pg-fake.
type Merchant struct {
	ID                string    `gorm:"primaryKey;size:36"`
	Name              string    `gorm:"size:120;not null"`
	MerchantCode      string    `gorm:"size:32;uniqueIndex;not null"`
	ServerKey         string    `gorm:"size:64;uniqueIndex;not null"`
	ClientKey         string    `gorm:"size:64;uniqueIndex;not null"`
	NotificationURL   string    `gorm:"size:512"`
	FinishURL         string    `gorm:"size:512"`
	UnfinishURL       string    `gorm:"size:512"`
	ErrorURL          string    `gorm:"size:512"`
	DefaultExpiryMins int       `gorm:"default:1440;not null"`
	IsActive          bool      `gorm:"default:true;not null"`
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type CreateInput struct {
	Name              string
	NotificationURL   string
	FinishURL         string
	UnfinishURL       string
	ErrorURL          string
	DefaultExpiryMins int
}

type UpdateInput struct {
	Name              string
	NotificationURL   string
	FinishURL         string
	UnfinishURL       string
	ErrorURL          string
	DefaultExpiryMins int
}
