package models

import "time"

// CreditNoteTemplateRequest is the request DTO for generating credit note templates.
type CreditNoteTemplateRequest struct {
	DocumentNumber    string     `json:"documentNumber,omitempty"`
	IssueDate         *time.Time `json:"issueDate,omitempty"`
	Currency          string     `json:"currency,omitempty"`
	CreditNoteSubtotal string   `json:"creditNoteSubtotal,omitempty"`
	TotalBeforeTax    string     `json:"totalBeforeTax,omitempty"`
	TotalTaxAmount    string     `json:"totalTaxAmount,omitempty"`
	TotalAmount       string     `json:"totalAmount,omitempty"`
	Products          []Product  `json:"products,omitempty"`
	Taxes             []Tax      `json:"taxes,omitempty"`
	Note              string     `json:"note,omitempty"`
	Reason            string     `json:"reason,omitempty"`
}

// CreditNoteTemplateGenerationRequest wraps the credit note template request.
type CreditNoteTemplateGenerationRequest struct {
	CreditNoteTemplateRequest *CreditNoteTemplateRequest `json:"creditNoteTemplateRequest"`
	ReceiptFormats            []ReceiptFormat            `json:"formats"`
	BuyerCountryCode          string                     `json:"buyerCountryCode,omitempty"`
	RecipientEntityType       RecipientEntityType        `json:"recipientEntityType,omitempty"`
}

// CreditNoteTemplateResponse is the response from credit note template generation.
type CreditNoteTemplateResponse struct {
	Cheqi       *CheqiReceipt `json:"cheqi,omitempty"`
	UBL         string        `json:"ubl,omitempty"`
	VatMetadata *VatMetadata  `json:"vatMetadata,omitempty"`
}

// EncryptedCreditNote is a DTO for encrypted credit note submission.
type EncryptedCreditNote struct {
	RecipientID           string       `json:"recipientId"`
	ReceiverType          ReceiverType `json:"receiverType,omitempty"`
	PublicKey             string       `json:"publicKey,omitempty"`
	EncryptedCreditNote   string       `json:"encryptedCreditNote"`
	EncryptedSymmetricKey string       `json:"encryptedSymmetricKey"`
}

// EncryptedCreditNotesRequest is the batch request for encrypted credit notes.
type EncryptedCreditNotesRequest struct {
	MatchID                string                `json:"matchId"`
	ParentCheqiReceiptID   string                `json:"parentCheqiReceiptId"`
	EncryptedCreditNotes   []EncryptedCreditNote `json:"encryptedCreditNotes"`
	TemplateHash           string                `json:"templateHash,omitempty"`
}

// CreditNoteCreatedResponse is the API response after credit note creation.
type CreditNoteCreatedResponse struct {
	CheqiCreditNoteID string     `json:"cheqiCreditNoteId,omitempty"`
	CreatedAt         *time.Time `json:"createdAt,omitempty"`
	TemplateHash      string     `json:"templateHash,omitempty"`
}

// CreditNoteInitiationRequest represents a parsed credit note from a customer.
type CreditNoteInitiationRequest struct {
	CheqiReceiptID string `json:"cheqiReceiptId,omitempty"`
	Reason         string `json:"reason,omitempty"`
	ReturnItems    []ReturnLineItem `json:"returnItems,omitempty"`
	RefundPreference *RefundPreference `json:"refundPreference,omitempty"`
}

// ReturnLineItem represents a returned item.
type ReturnLineItem struct {
	ProductIdentifier string  `json:"productIdentifier,omitempty"`
	Quantity          float64 `json:"quantity,omitempty"`
	Reason            string  `json:"reason,omitempty"`
	Condition         string  `json:"condition,omitempty"`
}

// RefundPreference represents refund method preference.
type RefundPreference struct {
	Method      string           `json:"method,omitempty"`
	BankAccount *RefundBankAccount `json:"bankAccount,omitempty"`
}

// RefundBankAccount represents a bank account for refund.
type RefundBankAccount struct {
	IBAN       string `json:"iban,omitempty"`
	BIC        string `json:"bic,omitempty"`
	HolderName string `json:"holderName,omitempty"`
}

// EncryptedCreditNoteInitiationRequest is an encrypted credit note request from a customer.
type EncryptedCreditNoteInitiationRequest struct {
	CheqiReceiptID                          string `json:"cheqiReceiptId,omitempty"`
	PublicKey                               string `json:"publicKey,omitempty"`
	EncryptedCreditNoteInitiationRequest    string `json:"encryptedCreditNoteInitiationRequest"`
	EncryptedSymmetricKey                   string `json:"encryptedSymmetricKey"`
}

// CreditNoteResult represents the result of credit note processing.
type CreditNoteResult struct {
	Success        bool                       `json:"success"`
	DeliveryStatus DeliveryStatus             `json:"deliveryStatus,omitempty"`
	Response       *CreditNoteCreatedResponse `json:"response,omitempty"`
	ErrorMessage   string                     `json:"errorMessage,omitempty"`
}
