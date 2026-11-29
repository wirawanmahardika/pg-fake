package ui

import "time"

type ItemView struct {
	Name     string
	Price    int64
	Quantity int
}

type CheckoutView struct {
	Token           string
	MerchantName    string
	OrderID         string
	GrossAmount     int64
	Status          string
	PaymentType     string
	PaymentChannel  string
	VANumber        string
	QRString        string
	CustomerName    string
	CustomerEmail   string
	FinishURL       string
	ExpiryUnix      int64
	ExpiryFormatted string
	IsEmbed         bool
	Items           []ItemView
	PayloadJSON     string
}

type TransactionRowView struct {
	ID             string
	OrderID        string
	SnapToken      string
	GrossAmount    int64
	Status         string
	PaymentType    string
	PaymentChannel string
	CustomerName   string
	CreatedAt      time.Time
}

type TransactionDetailView struct {
	ID              string
	OrderID         string
	MerchantName    string
	SnapToken       string
	GrossAmount     int64
	Status          string
	StatusCode      string
	FraudStatus     string
	PaymentType     string
	PaymentChannel  string
	VANumber        string
	QRString        string
	CustomerName    string
	CustomerEmail   string
	ExpiryFormatted string
	PaidFormatted   string
	Items           []ItemView
}
