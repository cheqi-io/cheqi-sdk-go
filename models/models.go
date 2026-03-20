package models

import (
	"encoding/json"
	"time"
)

// CardDetails contains card identification details.
type CardDetails struct {
	PaymentAccountNumber    string       `json:"paymentAccountNumber,omitempty"`
	PaymentAccountReference string       `json:"paymentAccountReference,omitempty"`
	CardProvider            CardProvider `json:"cardProvider,omitempty"`
	LastFourDigits          string       `json:"lastFourDigits,omitempty"`
}

// PaymentAccountDetails contains payment account details (IBAN, etc).
type PaymentAccountDetails struct {
	Identifier string `json:"identifier,omitempty"`
	BIC        string `json:"bic,omitempty"`
	BankName   string `json:"bankName,omitempty"`
	HolderName string `json:"holderName,omitempty"`
}

// IdentificationDetails identifies the customer receiving the receipt.
type IdentificationDetails struct {
	PaymentType           PaymentType            `json:"paymentType,omitempty"`
	CardDetails           *CardDetails           `json:"cardDetails,omitempty"`
	PaymentAccountDetails *PaymentAccountDetails `json:"paymentAccountDetails,omitempty"`
	PaymentIDs            []string               `json:"paymentIds,omitempty"`
	RecipientEmail        string                 `json:"recipientEmail,omitempty"`
	CheqiReceiptID        string                 `json:"cheqiReceiptId,omitempty"`
	PairingCode           string                 `json:"pairingCode,omitempty"`
}

// Recipient represents a customer device with a public key.
type Recipient struct {
	ID              string          `json:"id,omitempty"`
	ReceiverType    ReceiverType    `json:"receiverType,omitempty"`
	PublicKey       string          `json:"publicKey,omitempty"`
	KeyAlgorithm    string          `json:"keyAlgorithm,omitempty"`
	AcceptedFormats []ReceiptFormat `json:"acceptedFormats,omitempty"`
	KeyCreatedAt    *time.Time      `json:"keyCreatedAt,omitempty"`
}

// RecipientResolutionResponse is the response from customer matching.
type RecipientResolutionResponse struct {
	CustomerFound       bool                `json:"customerFound"`
	MatchID             string              `json:"matchId,omitempty"`
	Recipients          []Recipient         `json:"recipients,omitempty"`
	ExpiresAt           *time.Time          `json:"expiresAt,omitempty"`
	Instructions        string              `json:"instructions,omitempty"`
	BuyerCountryCode    string              `json:"buyerCountryCode,omitempty"`
	RecipientEntityType RecipientEntityType `json:"recipientEntityType,omitempty"`
}

// Tax represents a tax entry on a product or receipt.
type Tax struct {
	Rate          *float64 `json:"rate"`
	Type          string   `json:"type"`
	TaxableAmount string   `json:"taxableAmount,omitempty"`
	Amount        string   `json:"amount,omitempty"`
	Label         string   `json:"label,omitempty"`
}

// Discount represents a discount on a product or receipt.
type Discount struct {
	Amount     string   `json:"amount,omitempty"`
	Percentage *float64 `json:"percentage,omitempty"`
	Label      string   `json:"label,omitempty"`
}

// Charge represents an extra charge on a product or receipt.
type Charge struct {
	Amount     string   `json:"amount,omitempty"`
	Percentage *float64 `json:"percentage,omitempty"`
	Label      string   `json:"label,omitempty"`
}

// Barcode represents a barcode or QR code on a receipt.
type Barcode struct {
	Type  BarcodeType `json:"type"`
	Data  string      `json:"data"`
	Label string      `json:"label,omitempty"`
}

// Period represents a billing/service period.
type Period struct {
	StartDate   string `json:"startDate,omitempty"`
	EndDate     string `json:"endDate,omitempty"`
	Description string `json:"description,omitempty"`
}

// Identifier represents a merchant-defined identifier.
type Identifier struct {
	Type  string `json:"type,omitempty"`
	Value string `json:"value,omitempty"`
}

// Product represents a line item on a receipt.
type Product struct {
	Name         string     `json:"name,omitempty"`
	Identifier   string     `json:"identifier,omitempty"`
	Description  string     `json:"description,omitempty"`
	BrandName    string     `json:"brandName,omitempty"`
	Quantity     *float64   `json:"quantity,omitempty"`
	BaseQuantity *float64   `json:"baseQuantity,omitempty"`
	UnitCode     UnitCode   `json:"unitCode,omitempty"`
	UnitPrice    string     `json:"unitPrice,omitempty"`
	Discounts    []Discount `json:"discounts,omitempty"`
	Charges      []Charge   `json:"charges,omitempty"`
	Taxes        []Tax      `json:"taxes,omitempty"`
	Subtotal     string     `json:"subtotal,omitempty"`
	Total        string     `json:"total,omitempty"`
	Barcodes     []Barcode  `json:"barcodes,omitempty"`
	Period       *Period    `json:"period,omitempty"`
}

// NotificationDisplayCode represents notification display preferences.
type NotificationDisplayCode struct {
	Type string `json:"type,omitempty"`
	Data string `json:"data,omitempty"`
}

// VatMetadata contains VAT metadata for cross-border transactions.
type VatMetadata struct {
	SupplierCountry     string              `json:"supplierCountry,omitempty"`
	BuyerCountry        string              `json:"buyerCountry,omitempty"`
	CrossBorder         bool                `json:"crossBorder"`
	RecipientEntityType RecipientEntityType `json:"recipientEntityType,omitempty"`
	VatOnReceipt        bool                `json:"vatOnReceipt"`
	VatRegime           VatRegime           `json:"vatRegime,omitempty"`
	TaxesApplied        *bool               `json:"taxesApplied,omitempty"`
}

// ReceiptTemplateRequest is the request DTO for generating receipt templates.
type ReceiptTemplateRequest struct {
	ChildCompanyID  string       `json:"childCompanyId,omitempty"`
	DocumentNumber  string       `json:"documentNumber,omitempty"`
	Identifiers     []Identifier `json:"identifiers,omitempty"`
	IssueDate       *time.Time   `json:"issueDate,omitempty"`
	Currency        string       `json:"currency,omitempty"`
	ReceiptSubtotal string       `json:"receiptSubtotal,omitempty"`
	TotalBeforeTax  string       `json:"totalBeforeTax,omitempty"`
	TotalTaxAmount  string       `json:"totalTaxAmount,omitempty"`
	TotalAmount     string       `json:"totalAmount,omitempty"`
	Products        []Product    `json:"products,omitempty"`
	Discounts       []Discount   `json:"discounts,omitempty"`
	Charges         []Charge     `json:"charges,omitempty"`
	Taxes           []Tax        `json:"taxes,omitempty"`
	Barcodes        []Barcode    `json:"barcodes,omitempty"`
	TransactionDate *time.Time   `json:"transactionDate,omitempty"`
	PurchaseDate    *time.Time   `json:"purchaseDate,omitempty"`
	Period          *Period      `json:"period,omitempty"`
	Note            string       `json:"note,omitempty"`

	// VAT metadata — not serialized in the inner request JSON.
	BuyerCountryCode    string              `json:"-"`
	RecipientEntityType RecipientEntityType `json:"-"`
	TaxesApplied        *bool               `json:"-"`
}

// ReceiptTemplateGenerationRequest wraps the template request with metadata.
type ReceiptTemplateGenerationRequest struct {
	ReceiptTemplateRequest *ReceiptTemplateRequest `json:"receiptTemplateRequest"`
	ReceiptFormats         []ReceiptFormat         `json:"formats"`
	BuyerCountryCode       string                  `json:"buyerCountryCode,omitempty"`
	RecipientEntityType    RecipientEntityType     `json:"recipientEntityType,omitempty"`
	TaxesApplied           *bool                   `json:"taxesApplied,omitempty"`
}

// CheqiReceipt represents a complete receipt in Cheqi JSON format.
type CheqiReceipt json.RawMessage

// MarshalJSON implements json.Marshaler.
func (r CheqiReceipt) MarshalJSON() ([]byte, error) {
	return json.RawMessage(r), nil
}

// UnmarshalJSON implements json.Unmarshaler.
func (r *CheqiReceipt) UnmarshalJSON(data []byte) error {
	*r = CheqiReceipt(data)
	return nil
}

// ReceiptTemplateResponse is the response from template generation.
type ReceiptTemplateResponse struct {
	Cheqi       *CheqiReceipt `json:"cheqi,omitempty"`
	UBL         string        `json:"ubl,omitempty"`
	VatMetadata *VatMetadata  `json:"vatMetadata,omitempty"`
}

// ReceiptEnvelope contains receipt data in multiple formats.
type ReceiptEnvelope struct {
	CheqiReceipt *CheqiReceipt `json:"cheqiReceipt,omitempty"`
	UblXml       string        `json:"ublXml,omitempty"`
	VatMetadata  *VatMetadata  `json:"vatMetadata,omitempty"`
}

// EncryptedReceiptRequestDto is a DTO for encrypted receipt submission.
type EncryptedReceiptRequestDto struct {
	RecipientID             string                   `json:"recipientId"`
	ReceiverType            ReceiverType             `json:"receiverType,omitempty"`
	ReceiptFormats          []ReceiptFormat          `json:"receiptFormats,omitempty"`
	EncryptedReceipt        string                   `json:"encryptedReceipt"`
	EncryptedSymmetricKey   string                   `json:"encryptedSymmetricKey"`
	PublicKey               string                   `json:"publicKey,omitempty"`
	NotificationDisplayCode *NotificationDisplayCode `json:"notificationDisplayCode,omitempty"`
}

// EncryptedReceiptsRequest is the batch request for encrypted receipt submission.
type EncryptedReceiptsRequest struct {
	MatchID           string                       `json:"matchId"`
	EncryptedReceipts []EncryptedReceiptRequestDto `json:"encryptedReceipts"`
	TemplateHash      string                       `json:"templateHash,omitempty"`
}

// ReceiptCreatedResponse is the API response after receipt creation.
type ReceiptCreatedResponse struct {
	CheqiReceiptID string     `json:"cheqiReceiptId,omitempty"`
	CreatedAt      *time.Time `json:"createdAt,omitempty"`
	TemplateHash   string     `json:"templateHash,omitempty"`
}

// EncryptedReceipt represents an encrypted receipt from the API or webhook.
type EncryptedReceipt struct {
	RecipientID              string `json:"recipientId,omitempty"`
	EncryptedReceipt         string `json:"encryptedReceipt"`
	EncryptedSymmetricKey    string `json:"encryptedSymmetricKey"`
	PublicKey                string `json:"publicKey,omitempty"`
	EncryptedCustomerDetails string `json:"encryptedCustomerDetails,omitempty"`
	EncryptedCustomerAesKey  string `json:"encryptedCustomerAesKey,omitempty"`
	TemplateHash             string `json:"templateHash,omitempty"`
}

// EmailReceiptRequest is the request to send a receipt via email.
type EmailReceiptRequest struct {
	CustomerEmail string        `json:"customerEmail"`
	CheqiReceipt  *CheqiReceipt `json:"cheqiReceipt"`
}

// PaymentInfo contains payment information.
type PaymentInfo struct {
	PaymentMethod string `json:"paymentMethod,omitempty"`
	CardProvider  string `json:"cardProvider,omitempty"`
	LastFour      string `json:"lastFour,omitempty"`
}

// ReceiptStatus represents the status of a receipt.
type ReceiptStatus string

const (
	ReceiptStatusPending   ReceiptStatus = "PENDING"
	ReceiptStatusDelivered ReceiptStatus = "DELIVERED"
	ReceiptStatusFailed    ReceiptStatus = "FAILED"
)
