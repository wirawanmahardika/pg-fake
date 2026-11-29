package ui

// MerchantItem is the view model rendered by merchant templates.
type MerchantItem struct {
	ID                string
	Name              string
	MerchantCode      string
	ServerKey         string
	ClientKey         string
	NotificationURL   string
	FinishURL         string
	DefaultExpiryMins int
	IsActive          bool
}
