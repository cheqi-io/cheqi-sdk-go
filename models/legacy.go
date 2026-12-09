// Compatibility types for integrations using the earlier template API.
package models

import (
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"
)

type CheqiCreditNote struct {
	// Charges The list of charges applied to the credit note on total credit note level.
	Charges *[]Charge `json:"charges,omitempty"`

	// CheqiCreditNoteId The unique identifier of the Cheqi credit note
	CheqiCreditNoteId *string `json:"cheqiCreditNoteId,omitempty"`

	// CreditNoteSubtotal The subtotal of the credit note, calculated as the sum of all line items before any overall credit note-level adjustments or taxes.
	CreditNoteSubtotal *float32 `json:"creditNoteSubtotal,omitempty"`

	// Currency The currency of the credit note
	Currency *string `json:"currency,omitempty"`

	// Discounts The list of discounts applied to the credit note on total credit note level.
	Discounts *[]Discount `json:"discounts,omitempty"`

	// DocumentNumber The document number of the credit note, given by the seller.
	DocumentNumber *string `json:"documentNumber,omitempty"`

	// Identifiers The identifiers for the credit note, given by the seller, for example order reference, transaction number
	Identifiers *[]Identifier `json:"identifiers,omitempty"`

	// IssueDate The issue date of the credit note
	IssueDate *time.Time `json:"issueDate,omitempty"`

	// Note A note included on the credit note.
	Note *string `json:"note,omitempty"`

	// OriginatorDocumentReference The document number of the original purchase receipt this credit note refers to.
	OriginatorDocumentReference *string `json:"originatorDocumentReference,omitempty"`

	// Period The billing or service period covered by this receipt. Use this when the purchase covers a specific time range rather than a single point in time.
	Period *Period `json:"period,omitempty"`

	// Products The list of products included in the credit note. Must contain at least one product.
	Products *[]Product `json:"products,omitempty"`

	// ReceiptUuid The verification nonce of the credit note
	ReceiptUuid *string `json:"receiptUuid,omitempty"`

	// ReceivingParty Cheqi JSON receiving-party object for the matched customer or customer company. Include this when the recipient accepts the CHEQI JSON receipt format.
	ReceivingParty *ReceivingParty `json:"receivingParty,omitempty"`

	// SellingParty The selling party of the receipt.
	SellingParty *SellingParty `json:"sellingParty,omitempty"`

	// Taxes The list of taxes applied to the credit note
	Taxes *[]Tax `json:"taxes,omitempty"`

	// TotalAmount The total amount of the credit note
	TotalAmount *float32 `json:"totalAmount,omitempty"`

	// TotalBeforeTax The total before tax of the credit note, including any overall discounts or charges.
	TotalBeforeTax *float32 `json:"totalBeforeTax,omitempty"`

	// TotalTaxAmount The total tax amount of the credit note
	TotalTaxAmount *float32 `json:"totalTaxAmount,omitempty"`
}

type CreditNoteCreatedResponse struct {
	// CheqiReceiptId The Cheqi receipt ID of the credit note
	CheqiReceiptId *string `json:"cheqiReceiptId,omitempty"`

	// CreatedAt The timestamp of the credit note creation
	CreatedAt *time.Time `json:"createdAt,omitempty"`

	// ParentCheqiReceiptId The Cheqi receipt ID of the parent receipt
	ParentCheqiReceiptId *string `json:"parentCheqiReceiptId,omitempty"`

	// TemplateHash The hash of the credit note template
	TemplateHash *string `json:"templateHash,omitempty"`
}

type CreditNoteTemplateGenerationRequest struct {
	// BuyerCountryCode ISO country code of the buyer, used for tax metadata enrichment
	BuyerCountryCode string `json:"buyerCountryCode"`

	// BuyerType Type of recipient entity
	BuyerType BuyerType `json:"buyerType"`

	// CreditNoteTemplateRequest Receipt template request with transaction details
	CreditNoteTemplateRequest CreditNoteTemplateRequest `json:"creditNoteTemplateRequest"`

	// Formats List of formats for the receipt template
	Formats []ReceiptFormat `json:"formats"`

	// TaxesApplied Whether taxes were applied to this transaction. Set to false when no taxes apply (e.g. US sales tax not charged, non-VAT jurisdiction). When false, the taxes list can be empty.
	TaxesApplied bool `json:"taxesApplied"`
}

type CreditNoteTemplateRequest struct {
	// Charges Overall charges applied at the credit note level (not product-specific). Examples: "Delivery fee", "Administration free", "Services charge"
	Charges *[]Charge `json:"charges,omitempty"`

	// ChildCompanyId The UUID of the child company (franchisee location or branch store) issuing this credit note. Required for franchise organizations managing multiple locations. If not provided, the receipt will be issued under the parent company.
	ChildCompanyId *openapi_types.UUID `json:"childCompanyId,omitempty"`

	// CreditNoteSubtotal The subtotal of the credit note, calculated as the sum of all line items before any overall credit note-level adjustments or taxes. This amount represents the total value of goods or services listed on the credit note.
	CreditNoteSubtotal float32 `json:"creditNoteSubtotal"`

	// Currency The currency in which the credit note is issued.
	Currency string `json:"currency"`

	// Discounts Overall discounts applied at the credit note level (not product-specific). Examples: "Loyalty discount", "Coupon code", "Volume discount"
	Discounts *[]Discount `json:"discounts,omitempty"`

	// DocumentNumber This document number is a unique identifier provided by the seller, you use this number to uniquely identify this value in your system.
	DocumentNumber string `json:"documentNumber"`

	// Identifiers A list of identifiers for the credit note. For example order number, purchase order number, etc.
	Identifiers *[]Identifier `json:"identifiers,omitempty"`

	// IssueDate The date when the credit note was issued.
	IssueDate time.Time `json:"issueDate"`

	// Note A note that the seller wants to include on the credit note
	Note *string `json:"note,omitempty"`

	// OriginatorDocumentReference This is the document number of the original purchase receipt this credit note refers to.
	OriginatorDocumentReference string `json:"originatorDocumentReference"`

	// Period The billing or service period covered by this receipt. Use this when the purchase covers a specific time range rather than a single point in time.
	Period *Period `json:"period,omitempty"`

	// Products The list of products included in the credit note. Must contain at least one product.
	Products []Product `json:"products"`

	// Taxes Tax breakdown for the credit note. Each Tax entry represents a tax category applied to the credit note (e.g., VAT 21%, VAT 9%). The total tax amount is the sum of all tax amounts in this list.
	Taxes []Tax `json:"taxes"`

	// TotalAmount The total amount charged to the customer. Should equal totalBeforeTax + totalTaxAmount.
	TotalAmount float32 `json:"totalAmount"`

	// TotalBeforeTax The total amount of the credit note excluding taxes, but including any overall discounts or charges. This amount may differ from the creditNoteSubtotal if there are invoice-level adjustments.
	TotalBeforeTax float32 `json:"totalBeforeTax"`

	// TotalTaxAmount The total tax amount for the credit note. This should equal the sum of all tax amounts in the taxes list.
	TotalTaxAmount float32 `json:"totalTaxAmount"`
}

type CreditNoteTemplateResponse struct {
	// Cheqi Cheqi JSON credit note template object. This contains a complete CheqiCreditNote structure with products, taxes, parties, and all credit note details.
	Cheqi *CheqiCreditNote `json:"cheqi,omitempty"`

	// UblCreditNote UBL XML credit note template as a serialized XML string following the CreditNote schema. See [UBL XML Credit Note Format](https://docs.cheqi.io/creditNote/ubl-format) for the full structure and field reference.
	UblCreditNote *string `json:"ublCreditNote,omitempty"`
}

type EncryptedCreditNote struct {
	// CreditNoteId The credit note ID
	CreditNoteId *string `json:"creditNoteId,omitempty"`

	// EncryptedCreditNote The encrypted credit note
	EncryptedCreditNote string `json:"encryptedCreditNote"`

	// EncryptedCustomerAesKey Base64-encoded encrypted customer details AES key
	EncryptedCustomerAesKey string `json:"encryptedCustomerAesKey"`

	// EncryptedCustomerDetails Base64-encoded encrypted customer details.
	EncryptedCustomerDetails string `json:"encryptedCustomerDetails"`

	// EncryptedSymmetricKey Base64-encoded device-specific encrypted symmetric key
	EncryptedSymmetricKey string  `json:"encryptedSymmetricKey"`
	FinalHash             *string `json:"finalHash,omitempty"`

	// OriginalReceiptId The original receipt ID
	OriginalReceiptId *string `json:"originalReceiptId,omitempty"`

	// PublicKey Base64-encoded public key used to encrypt the request
	PublicKey string `json:"publicKey"`

	// RecipientId The recipient ID of the credit note
	RecipientId *string `json:"recipientId,omitempty"`

	// SupplierPartyId Supplier party ID for storage
	SupplierPartyId openapi_types.UUID `json:"supplierPartyId"`
}

type EncryptedCreditNotesRequest struct {
	// EncryptedCreditNotes Recipient-specific encrypted credit-note payloads. Each item contains ciphertext for one locally assembled recipient envelope plus the wrapped symmetric key and verification metadata.
	EncryptedCreditNotes []EncryptedCreditNote `json:"encryptedCreditNotes"`

	// MatchId The match id that you received during customer matching
	MatchId string `json:"matchId"`

	// ParentCheqiReceiptId The parent Cheqi this credit note refers to
	ParentCheqiReceiptId string `json:"parentCheqiReceiptId"`

	// TemplateHash Hash of the credit-note template basis used when building and encrypting the recipient envelopes.
	TemplateHash string `json:"templateHash"`
}

type EncryptedReceiptRequest struct {
	// EncryptedReceipt Base64 ciphertext of the receipt envelope.
	EncryptedReceipt string `json:"encryptedReceipt"`

	// EncryptedSymmetricKey Wrapped symmetric content-encryption key for this recipient. Encrypt the content key with the recipient public key and submit the wrapped value here.
	EncryptedSymmetricKey string `json:"encryptedSymmetricKey"`

	// FinalHash Final hash of the canonicalized CHEQI JSON receipt contained in the plaintext envelope. Used for downstream verification and integrity checks.
	FinalHash               *string                  `json:"finalHash,omitempty"`
	NotificationDisplayCode *NotificationDisplayCode `json:"notificationDisplayCode,omitempty"`

	// PublicKey Recipient public key that was used to encrypt the symmetric content key and ciphertext payload.
	PublicKey string `json:"publicKey"`

	// RecipientId Temporary recipient identifier returned by recipient resolution for a single matched recipient. This is not the final device or client-application id.
	RecipientId string `json:"recipientId"`

	// SupplierPartyId The id of the selling party
	SupplierPartyId *openapi_types.UUID `json:"supplierPartyId,omitempty"`
}

type EncryptedReceiptsRequest struct {
	// EncryptedReceiptRequests Recipient-specific encrypted receipt payloads. Each item contains ciphertext for one recipient envelope plus the wrapped symmetric key and verification metadata.
	EncryptedReceiptRequests []EncryptedReceiptRequest `json:"encryptedReceiptRequests"`

	// MatchId Match identifier returned by the recipient resolution step. Every recipientId in encryptedReceiptRequests must belong to this match.
	MatchId string `json:"matchId"`

	// TemplateHash Hash of the receipt template basis used when building and encrypting the recipient envelopes. Submit the same hash that was produced during local envelope construction.
	TemplateHash string `json:"templateHash"`
}

type NotificationDisplayCode struct {
	Data string `json:"data"`

	// Type The type of barcode or scannable code
	Type BarcodeType `json:"type"`
}

type ReceiptCreatedResponse struct {
	// CheqiReceiptId Stable Cheqi receipt identifier assigned to the submitted receipt.
	CheqiReceiptId *string `json:"cheqiReceiptId,omitempty"`

	// CreatedAt Timestamp when Cheqi accepted and queued the encrypted receipt submission.
	CreatedAt *time.Time `json:"createdAt,omitempty"`

	// TemplateHash Template hash associated with the locally built recipient envelopes. This should match the templateHash submitted in the request and can be stored for audit and verification.
	TemplateHash *string `json:"templateHash,omitempty"`
}

type ReceiptTemplateGenerationRequest struct {
	// BuyerCountryCode ISO country code of the buyer, used for tax metadata enrichment
	BuyerCountryCode string `json:"buyerCountryCode"`

	// BuyerType Type of recipient entity
	BuyerType BuyerType `json:"buyerType"`

	// Formats List of formats for the receipt template
	Formats []ReceiptFormat `json:"formats"`

	// ReceiptTemplateRequest Receipt template request with transaction details
	ReceiptTemplateRequest ReceiptTemplateRequest `json:"receiptTemplateRequest"`

	// TaxesApplied Whether taxes were applied to this transaction. Set to false when no taxes apply (e.g. US sales tax not charged, non-VAT jurisdiction). When false, the taxes list can be empty in the ReceiptTemplateRequest.
	TaxesApplied bool `json:"taxesApplied"`
}

type ReceiptTemplateRequest struct {
	// Barcodes Optional list of barcodes or QR codes to embed in the receipt. These can be used for returns, loyalty programs, tickets, or any other scannable codes.
	Barcodes *[]Barcode `json:"barcodes,omitempty"`

	// Charges Overall charges applied at the purchase receipt level (not product-specific). Examples: "Delivery fee", "Administration free", "Services charge"
	Charges *[]Charge `json:"charges,omitempty"`

	// ChildCompanyId The UUID of the child company (franchisee location or branch store) issuing this receipt. Required for franchise organizations managing multiple locations. If not provided, the receipt will be issued under the parent company.
	ChildCompanyId *openapi_types.UUID `json:"childCompanyId,omitempty"`

	// Currency The currency in which the purchase receipt is issued.
	Currency string `json:"currency"`

	// Discounts Overall discounts applied at the purchase receipt level (not product-specific). Examples: "Loyalty discount", "Coupon code", "Volume discount"
	Discounts *[]Discount `json:"discounts,omitempty"`

	// DocumentNumber This document number is a unique identifier provided by the seller, you use this number to uniquely identify this value in your system.
	DocumentNumber string `json:"documentNumber"`

	// Identifiers A list of identifiers for the receipt. For example order number, purchase order number, etc.
	Identifiers *[]Identifier `json:"identifiers,omitempty"`

	// IssueDate The date when the purchase receipt was issued.
	IssueDate time.Time `json:"issueDate"`

	// Note A note that the seller wants to include on the credit note
	Note *string `json:"note,omitempty"`

	// Period The billing or service period covered by this receipt. Use this when the purchase covers a specific time range rather than a single point in time.
	Period *Period `json:"period,omitempty"`

	// Products The list of products included in the purchase receipt. Must contain at least one product.
	Products []Product `json:"products"`

	// PurchaseDate The date when the purchase was made. Only needed when different from the issue date.
	PurchaseDate *time.Time `json:"purchaseDate,omitempty"`

	// ReceiptSubtotal The subtotal of the purchase receipt, calculated as the sum of all line items before any overall purchase receipt-level adjustments or taxes. This amount represents the total value of goods or services listed on the invoice.
	ReceiptSubtotal float32 `json:"receiptSubtotal"`

	// Taxes Tax breakdown for the purchase receipt. Each Tax entry represents a tax category applied to the purchase receipt (e.g., VAT 21%, VAT 9%). The total tax amount is the sum of all tax amounts in this list.
	Taxes *[]Tax `json:"taxes,omitempty"`

	// TotalAmount The total amount charged to the customer. Should equal totalBeforeTax + totalTaxAmount.
	TotalAmount float32 `json:"totalAmount"`

	// TotalBeforeTax The total amount of the purchase receipt excluding taxes, but including any overall discounts or charges. This amount may differ from the purchase receipt subtotal if there are purchase receipt-level adjustments.
	TotalBeforeTax float32 `json:"totalBeforeTax"`

	// TotalTaxAmount The total tax amount for the purchase receipt. This should equal the sum of all tax amounts in the taxes list.
	TotalTaxAmount float32 `json:"totalTaxAmount"`

	// TransactionDate The date when the purchase transaction was initiated. Only needed when different from the issue date.
	TransactionDate *time.Time `json:"transactionDate,omitempty"`
}

type ReceiptTemplateResponse struct {
	// Cheqi Cheqi JSON receipt payload. Include this when the recipient accepts the CHEQI format.
	Cheqi *CheqiReceipt `json:"cheqi,omitempty"`

	// UblInvoice UBL 2.4 XML Invoice template as a serialized XML string following the Invoice schema. Widely supported by accounting systems.
	UblInvoice *string `json:"ublInvoice,omitempty"`

	// UblPurchaseReceipt UBL 2.4 XML receipt template as a serialized XML string following the PurchaseReceipt schema. See [UBL XML Receipt Format](https://docs.cheqi.io/receipts/ubl-format) for the full structure and field reference.
	UblPurchaseReceipt *string `json:"ublPurchaseReceipt,omitempty"`

	// VatMetadata VAT metadata that accompanies the receipt formats and supports verification and tax handling.
	VatMetadata *VatMetadata `json:"vatMetadata,omitempty"`
}

type VatMetadata struct {
	BuyerCountry *string `json:"buyerCountry,omitempty"`

	// BuyerType Type of recipient entity
	BuyerType       *BuyerType `json:"buyerType,omitempty"`
	CrossBorder     *bool      `json:"crossBorder,omitempty"`
	SupplierCountry *string    `json:"supplierCountry,omitempty"`
	TaxesApplied    *bool      `json:"taxesApplied,omitempty"`
	VatOnReceipt    *bool      `json:"vatOnReceipt,omitempty"`

	// VatRegime The VAT regime compute for given selling party and recipient
	VatRegime *VatRegime `json:"vatRegime,omitempty"`
}

type VatRegime string

const (
	DOMESTIC           VatRegime = "DOMESTIC"
	DOMESTICNOVAT      VatRegime = "DOMESTIC_NO_VAT"
	EXPORT             VatRegime = "EXPORT"
	FOREIGNVAT         VatRegime = "FOREIGN_VAT"
	INTRAEUVATCHARGED  VatRegime = "INTRA_EU_VAT_CHARGED"
	REVERSECHARGEEU    VatRegime = "REVERSE_CHARGE_EU"
	REVERSECHARGENONEU VatRegime = "REVERSE_CHARGE_NON_EU"
	TAXEXEMPT          VatRegime = "TAX_EXEMPT"
)

type LegacyReceiptEnvelope struct {
	// Cheqi Cheqi JSON receipt payload. Include this when the recipient accepts the CHEQI format.
	Cheqi *CheqiReceipt `json:"cheqi,omitempty"`

	// UblInvoice Serialized UBL Invoice XML payload. Include this when the recipient accepts UBL_INVOICE.
	UblInvoice *string `json:"ublInvoice,omitempty"`

	// UblPurchaseReceipt Serialized UBL PurchaseReceipt XML payload. Include this when the recipient accepts UBL_PURCHASE_RECEIPT.
	UblPurchaseReceipt *string `json:"ublPurchaseReceipt,omitempty"`

	// VatMetaData VAT metadata that accompanies the receipt formats and supports verification and tax handling.
	VatMetaData *VatMetadata `json:"vatMetaData,omitempty"`
}

type PaymentMeansEnvelope struct {
	// AccountIdentifier Matched bank-account identifier when the payment means is account-based, for example an IBAN.
	AccountIdentifier *string `json:"accountIdentifier,omitempty"`

	// AccountIdentifierType Type of account identifier, for example IBAN.
	AccountIdentifierType *string `json:"accountIdentifierType,omitempty"`

	// CardLastFour Last four digits of the matched card when available.
	CardLastFour *string `json:"cardLastFour,omitempty"`

	// CardProvider Card network or provider when the match resolved to a card payment.
	CardProvider *string `json:"cardProvider,omitempty"`

	// Description Human-readable description of the matched payment method.
	Description *string `json:"description,omitempty"`

	// PaymentMeansCode UBL payment means code describing the matched payment method.
	PaymentMeansCode *string `json:"paymentMeansCode,omitempty"`

	// XmlPaymentMeans Serialized UBL XML payment means fragment that corresponds to this payment method. Include it when the final encrypted envelope contains a UBL receipt format.
	XmlPaymentMeans *string `json:"xmlPaymentMeans,omitempty"`
}

type LegacyCreditNoteContextEnvelope struct {
	// PaymentMeans Payment means data derived from the customer match. This metadata is generated by Cheqi and combined into the customer context envelope before encryption.
	PaymentMeans *PaymentMeansEnvelope `json:"paymentMeans,omitempty"`

	// ReceivingParty Receiving-party context in XML and Cheqi JSON forms for the resolved recipient.
	ReceivingParty *ReceivingPartyEnvelope `json:"receivingParty,omitempty"`
}
