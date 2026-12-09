package models

import (
	"fmt"
	"strings"
	"unicode/utf16"
)

// Validate checks a decrypted customer return request before it is processed.
func (r *CreditNoteInitiationRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.CheqiReceiptId) == "" || strings.TrimSpace(r.ReceiptId) == "" {
		return fmt.Errorf("cheqiReceiptId and receiptId are required")
	}
	if textLength(Deref(r.CustomerNote)) > 1000 {
		return fmt.Errorf("customerNote exceeds 1000 characters")
	}
	if len(r.LineItems) == 0 {
		return fmt.Errorf("at least one return line item is required")
	}
	for i, item := range r.LineItems {
		if err := item.Validate(); err != nil {
			return fmt.Errorf("lineItems[%d]: %w", i, err)
		}
	}
	if !r.RefundPreference.Valid() {
		return fmt.Errorf("invalid refundPreference")
	}
	account := r.RefundBankAccount
	if r.RefundPreference == "BANK_TRANSFER" {
		if account == nil || strings.TrimSpace(account.Iban) == "" || strings.TrimSpace(account.AccountHolder) == "" {
			return fmt.Errorf("bank transfer requires IBAN and account holder")
		}
	} else if account != nil {
		return fmt.Errorf("refundBankAccount requires BANK_TRANSFER")
	}
	return nil
}
func (item ReturnLineItem) Validate() error {
	if strings.TrimSpace(item.ProductId) == "" || textLength(item.ProductId) > 255 {
		return fmt.Errorf("productId must contain 1 to 255 characters")
	}
	if !item.Quantity.positive() {
		return fmt.Errorf("quantity must be greater than zero")
	}
	if !item.ReasonCode.Valid() {
		return fmt.Errorf("invalid reasonCode")
	}
	if textLength(Deref(item.ReasonDescription)) > 1000 {
		return fmt.Errorf("reasonDescription exceeds 1000 characters")
	}
	return nil
}
func textLength(s string) int { return len(utf16.Encode([]rune(s))) }

func (r *EncryptedCreditNoteInitiationRequest) CreditNoteCiphertext() (string, string) {
	if r == nil {
		return "", ""
	}
	return r.EncryptedCreditNoteInitiationRequest, r.EncryptedSymmetricKey
}
func (r *EncryptedCreditNoteInitiationRequestResponse) CreditNoteCiphertext() (string, string) {
	if r == nil {
		return "", ""
	}
	return Deref(r.EncryptedCreditNoteInitiationRequest), Deref(r.EncryptedSymmetricKey)
}
func (r *WebhookCreditNoteInitiationRequest) CreditNoteCiphertext() (string, string) {
	if r == nil {
		return "", ""
	}
	return Deref(r.EncryptedCreditNoteInitiationRequest), Deref(r.EncryptedSymmetricKey)
}
