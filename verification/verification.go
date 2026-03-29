package verification

import (
	"encoding/json"

	"github.com/cheqi-io/cheqi-sdk-go/utils"
)

// Service provides receipt integrity verification through canonicalization and hashing.
type Service struct{}

// NewService creates a new verification service.
func NewService() *Service {
	return &Service{}
}

// CalculateCheqiReceiptHash computes the SHA-256 hash of a CheqiReceipt JSON string
// after RFC 8785 canonicalization.
func (s *Service) CalculateCheqiReceiptHash(cheqiReceiptJSON string) (string, error) {
	return utils.RFC8785Hash(cheqiReceiptJSON)
}

// CalculateCheqiReceiptHashFromObject computes the SHA-256 hash of a CheqiReceipt object.
func (s *Service) CalculateCheqiReceiptHashFromObject(cheqiReceipt interface{}) (string, error) {
	data, err := json.Marshal(cheqiReceipt)
	if err != nil {
		return "", err
	}
	return utils.RFC8785Hash(string(data))
}

// CalculateUblHash computes the SHA-256 hash of a UBL XML string
// after Exclusive C14N 1.0 canonicalization.
func (s *Service) CalculateUblHash(ublPurchaseReceipt string) (string, error) {
	return utils.XMLCanonicalHash(ublPurchaseReceipt)
}

// CanonicalizeCheqiReceipt canonicalizes a CheqiReceipt JSON string according to RFC 8785.
func (s *Service) CanonicalizeCheqiReceipt(cheqiReceiptJSON string) (string, error) {
	return utils.RFC8785Canonicalize(cheqiReceiptJSON)
}

// CanonicalizeCheqiReceiptFromObject canonicalizes a CheqiReceipt object according to RFC 8785.
func (s *Service) CanonicalizeCheqiReceiptFromObject(cheqiReceipt interface{}) (string, error) {
	return utils.RFC8785CanonicalizeObject(cheqiReceipt)
}

// CanonicalizeUbl canonicalizes a UBL XML string using Exclusive C14N 1.0.
func (s *Service) CanonicalizeUbl(ublPurchaseReceipt string) (string, error) {
	return utils.XMLCanonicalize(ublPurchaseReceipt)
}
