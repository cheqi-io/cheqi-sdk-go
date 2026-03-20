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
// The backend determines the best matching strategy based on available identifiers
// (tried in priority order): pairing code -> card details -> payment account -> email.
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

	if resp.CustomerFound {
		log.Printf("[INFO] Customer matched successfully recipientCount=%d", len(resp.Recipients))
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

	if resp.CustomerFound {
		log.Printf("[INFO] Customer matched successfully recipientCount=%d", len(resp.Recipients))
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
		isNotEmpty(details.RecipientEmail) ||
		isNotEmpty(details.PairingCode) ||
		isNotEmpty(details.CheqiReceiptID)
}

func hasCardDetails(details *models.IdentificationDetails) bool {
	if details.CardDetails == nil {
		return false
	}
	return isNotEmpty(details.CardDetails.PaymentAccountNumber) ||
		isNotEmpty(details.CardDetails.PaymentAccountReference)
}

func hasPaymentAccountDetails(details *models.IdentificationDetails) bool {
	if details.PaymentAccountDetails == nil {
		return false
	}
	return isNotEmpty(details.PaymentAccountDetails.Identifier)
}

func isNotEmpty(s string) bool {
	return strings.TrimSpace(s) != ""
}

func logAvailableIdentifiers(details *models.IdentificationDetails) {
	var identifiers []string
	if hasCardDetails(details) {
		identifiers = append(identifiers, "Card")
	}
	if hasPaymentAccountDetails(details) {
		identifiers = append(identifiers, "PaymentAccount")
	}
	if isNotEmpty(details.RecipientEmail) {
		identifiers = append(identifiers, "Email")
	}
	if isNotEmpty(details.CheqiReceiptID) {
		identifiers = append(identifiers, "CheqiReceiptId")
	}
	if isNotEmpty(details.PairingCode) {
		identifiers = append(identifiers, "PairingCode")
	}
	log.Printf("[DEBUG] Available identifiers identifiers=%v", identifiers)
}
