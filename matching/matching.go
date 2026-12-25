package matching

import (
	"context"
	"strings"

	"github.com/cheqi-io/cheqi-sdk-go/httpclient"
	"github.com/cheqi-io/cheqi-sdk-go/internal/sdklog"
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
	if !hasValidIdentifiers(details) {
		return nil, models.NewSDKError("IdentificationDetails must contain at least one identifier", models.ErrorCodeValidation, 400, nil)
	}

	sdklog.Printf(s.apiClient.Config().Logger(), "cheqi sdk: starting customer match auth=token")

	resp, err := s.apiClient.MatchCustomer(ctx, details, accessToken)
	if err != nil {
		return nil, err
	}

	sdklog.Printf(s.apiClient.Config().Logger(), "cheqi sdk: customer match decision routeFound=%t recipientCount=%d", models.Deref(resp.RouteFound), len(models.Deref(resp.Recipients)))

	return resp, nil
}

// MatchCustomerWithAPIKey matches a customer using API key authentication.
func (s *Service) MatchCustomerWithAPIKey(ctx context.Context, details *models.IdentificationDetails) (*models.RecipientResolutionResponse, error) {
	if !hasValidIdentifiers(details) {
		return nil, models.NewSDKError("IdentificationDetails must contain at least one identifier", models.ErrorCodeValidation, 400, nil)
	}

	sdklog.Printf(s.apiClient.Config().Logger(), "cheqi sdk: starting customer match auth=api_key")

	resp, err := s.apiClient.MatchCustomerWithAPIKey(ctx, details)
	if err != nil {
		return nil, err
	}

	sdklog.Printf(s.apiClient.Config().Logger(), "cheqi sdk: customer match decision routeFound=%t recipientCount=%d", models.Deref(resp.RouteFound), len(models.Deref(resp.Recipients)))

	return resp, nil
}

func hasValidIdentifiers(details *models.IdentificationDetails) bool {
	if details == nil {
		return false
	}
	return details.PaymentType != nil || hasCardDetails(details) ||
		hasPaymentAccountDetails(details) ||
		ptrNotEmpty(details.RecipientEmail) ||
		ptrNotEmpty(details.PairingCode) ||
		details.InvoiceGrantId != nil ||
		ptrNotEmpty(details.CheqiReceiptId)
}

func hasCardDetails(details *models.IdentificationDetails) bool {
	if details.CardDetails == nil {
		return false
	}
	return strNotEmpty(details.CardDetails.PaymentAccountReference)
}

func hasPaymentAccountDetails(details *models.IdentificationDetails) bool {
	if details.PaymentAccountDetails == nil {
		return false
	}
	return strNotEmpty(details.PaymentAccountDetails.Identifier)
}

func ptrNotEmpty(s *string) bool {
	return s != nil && strings.TrimSpace(*s) != ""
}

func strNotEmpty(s string) bool {
	return strings.TrimSpace(s) != ""
}
