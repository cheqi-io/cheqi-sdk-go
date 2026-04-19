package models

// Ptr returns a pointer to the given value.
func Ptr[T any](v T) *T { return &v }

// Deref safely dereferences a pointer, returning the zero value if nil.
func Deref[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

// EncryptedReceipt represents an encrypted receipt received via webhook or API.
type EncryptedReceipt struct {
	RecipientID              string `json:"recipientId,omitempty"`
	EncryptedReceipt         string `json:"encryptedReceipt"`
	EncryptedSymmetricKey    string `json:"encryptedSymmetricKey"`
	PublicKey                string `json:"publicKey,omitempty"`
	EncryptedCustomerDetails string `json:"encryptedCustomerDetails,omitempty"`
	EncryptedCustomerAesKey  string `json:"encryptedCustomerAesKey,omitempty"`
	TemplateHash             string `json:"templateHash,omitempty"`
}

// CreditNoteEnvelope represents a delivered credit note envelope received via webhook or API.
type CreditNoteEnvelope struct {
	CheqiCreditNote *CheqiCreditNote `json:"cheqiCreditNote,omitempty"`
	UblCreditNote   *string          `json:"ublCreditNote,omitempty"`
}

// CreditNoteResult represents the result of credit note processing.
type CreditNoteResult struct {
	Success        bool                       `json:"success"`
	DeliveryStatus DeliveryStatus             `json:"deliveryStatus,omitempty"`
	Response       *CreditNoteCreatedResponse `json:"response,omitempty"`
	ErrorMessage   string                     `json:"errorMessage,omitempty"`
}

// DeliveryStatus represents the outcome of receipt delivery.
type DeliveryStatus string

const (
	DeliveryStatusDeliveredDigital DeliveryStatus = "DELIVERED_DIGITAL"
	DeliveryStatusDeliveredEmail   DeliveryStatus = "DELIVERED_EMAIL"
	DeliveryStatusCustomerNotFound DeliveryStatus = "CUSTOMER_NOT_FOUND"
	DeliveryStatusFailed           DeliveryStatus = "FAILED"
)

// ReceiptStatus represents the status of a receipt.
type ReceiptStatus string

const (
	ReceiptStatusPending   ReceiptStatus = "PENDING"
	ReceiptStatusDelivered ReceiptStatus = "DELIVERED"
	ReceiptStatusFailed    ReceiptStatus = "FAILED"
)
