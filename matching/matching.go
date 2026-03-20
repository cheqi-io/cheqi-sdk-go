package matching

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/cheqi-io/cheqi-sdk-go/httpclient"
	"github.com/cheqi-io/cheqi-sdk-go/models"
)

// Service handles customer matching using payment details.
type Service struct {
	apiClient *httpclient.Client
}

// NewService creates a new matching service.
func NewService(apiClient *httpclient.Client) *Service {
	return &Service{apiClient: apiClient}
}

// MatchCustomer matches a customer using the provided identification details (OAuth mode).
func (s *Service) MatchCustomer(ctx context.Context, details *models.IdentificationDetails, accessToken string) (*models.RecipientResolutionResponse, error) {
	log.Printf("[DEBUG] Starting customer matching")

	if !hasValidIdentifiers(details) {
		return nil, fmt.Errorf("IdentificationDetails must contain at least one identifier (card details, payment account details, pairing code, or email)")
	}

	logAvailableIdentifiers(details)

	resp, err := s.apiClient.MatchCustomer(ctx, details, accessToken)
	if err != nil {
		log.Printf("[ERROR] Customer matching failed error=%v", err)
		return nil, err
	}

	if models.Deref(resp.CustomerFound) {
		log.Printf("[INFO] Customer matched successfully recipientCount=%d", len(models.Deref(resp.Recipients)))
	} else {
		log.Printf("[INFO] No customer match found")
	}

	return resp, nil
}

// MatchCustomerWithAPIKey matches a customer using API key authentication.
func (s *Service) MatchCustomerWithAPIKey(ctx context.Context, details *models.IdentificationDetails) (*models.RecipientResolutionResponse, error) {
	log.Printf("[DEBUG] Starting customer matching with API key")

	if !hasValidIdentifiers(details) {
		return nil, fmt.Errorf("IdentificationDetails must contain at least one identifier (card details, payment account details, pairing code, or email)")
	}

	logAvailableIdentifiers(details)

	resp, err := s.apiClient.MatchCustomerWithAPIKey(ctx, details)
	if err != nil {
		log.Printf("[ERROR] Customer matching failed error=%v", err)
		return nil, err
	}

	if models.Deref(resp.CustomerFound) {
		log.Printf("[INFO] Customer matched successfully recipientCount=%d", len(models.Deref(resp.Recipients)))
	} else {
		log.Printf("[INFO] No customer match found")
	}

	return resp, nil
}

func hasValidIdentifiers(details *models.IdentificationDetails) bool {
	if details == nil {
		return false
	}
	return hasCardDetails(details) ||
		hasPaymentAccountDetails(details) ||
		ptrNotEmpty(details.RecipientEmail) ||
		ptrNotEmpty(details.PairingCode) ||
		ptrNotEmpty(details.CheqiReceiptId)
}

func hasCardDetails(details *models.IdentificationDetails) bool {
	if details.CardDetails == nil {
		return false
	}
	return ptrNotEmpty(details.CardDetails.PaymentAccountNumber) ||
		ptrNotEmpty(details.CardDetails.PaymentAccountReference)
}

func hasPaymentAccountDetails(details *models.IdentificationDetails) bool {
	if details.PaymentAccountDetails == nil {
		return false
	}
	return ptrNotEmpty(details.PaymentAccountDetails.Identifier)
}

func ptrNotEmpty(s *string) bool {
	return s != nil && strings.TrimSpace(*s) != ""
}

func logAvailableIdentifiers(details *models.IdentificationDetails) {
	var identifiers []string
	if hasCardDetails(details) {
		identifiers = append(identifiers, "Card")
	}
	if hasPaymentAccountDetails(details) {
		identifiers = append(identifiers, "PaymentAccount")
	}
	if ptrNotEmpty(details.RecipientEmail) {
		identifiers = append(identifiers, "Email")
	}
	if ptrNotEmpty(details.CheqiReceiptId) {
		identifiers = append(identifiers, "CheqiReceiptId")
	}
	if ptrNotEmpty(details.PairingCode) {
		identifiers = append(identifiers, "PairingCode")
	}
	log.Printf("[DEBUG] Available identifiers identifiers=%v", identifiers)
}
