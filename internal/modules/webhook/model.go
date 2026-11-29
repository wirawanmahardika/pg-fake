package webhook

import "time"

// WebhookLog records each HTTP notification delivery attempt to a merchant's NotificationURL.
type WebhookLog struct {
	ID             uint      `gorm:"primaryKey"`
	TransactionID  string    `gorm:"size:36;index;not null"`
	MerchantID     string    `gorm:"size:36;index;not null"`
	TargetURL      string    `gorm:"size:512;not null"`
	EventStatus    string    `gorm:"size:32;not null"`
	RequestPayload string    `gorm:"type:text;not null"`
	ResponseStatus int       `gorm:"not null"`
	ResponseBody   string    `gorm:"type:text"`
	Attempt        int       `gorm:"not null"`
	IsSuccess      bool      `gorm:"not null"`
	ErrorMessage   string    `gorm:"type:text"`
	LatencyMs      int64     `gorm:"not null"`
	CreatedAt      time.Time
}
