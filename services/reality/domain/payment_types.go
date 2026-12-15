package domain

// PaymentRequest is created for an order before payment is submitted.
type PaymentRequest struct {
	OrderID      string `json:"order_id"`
	ProviderID   string `json:"provider_id"`
	ProviderRef  string `json:"provider_reference"`
	AmountMinor  int64  `json:"amount_minor"`
	Currency     string `json:"currency"`
	BillingUnit  string `json:"billing_unit"`
	Instructions string `json:"instructions,omitempty"`
}

// PaymentConfirmation is verified provider evidence for an order.
type PaymentConfirmation struct {
	OrderID        string `json:"order_id"`
	ProviderID     string `json:"provider_id"`
	ProviderRef    string `json:"provider_reference"`
	Status         string `json:"status"` // succeeded|failed
	AmountMinor    int64  `json:"amount_minor"`
	Currency       string `json:"currency"`
	ConfirmationID string `json:"confirmation_id,omitempty"`
}
