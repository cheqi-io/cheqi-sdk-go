package receipt

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/cheqi-io/cheqi-sdk-go/encryption"
	"github.com/cheqi-io/cheqi-sdk-go/httpclient"
	"github.com/cheqi-io/cheqi-sdk-go/internal/sdklog"
	"github.com/cheqi-io/cheqi-sdk-go/matching"
	"github.com/cheqi-io/cheqi-sdk-go/models"
	"github.com/cheqi-io/cheqi-sdk-go/utils"
)

// Result represents the outcome of receipt processing.
type Result struct {
	Success        bool                           `json:"success"`
	DeliveryStatus models.DeliveryStatus          `json:"deliveryStatus"`
	Response       *models.ReceiptCreatedResponse `json:"response,omitempty"`
	CanonicalJSON  string                         `json:"canonicalJson,omitempty"`
	Email          string                         `json:"email,omitempty"`
	ErrorMessage   string                         `json:"errorMessage,omitempty"`
}

// Service handles receipt operations.
type Service struct {
	apiClient         *httpclient.Client
	encryptionService *encryption.Service
	matchingService   *matching.Service
}

// NewService creates a new receipt service.
func NewService(apiClient *httpclient.Client, encSvc *encryption.Service, matchSvc *matching.Service) *Service {
	return &Service{
		apiClient:         apiClient,
		encryptionService: encSvc,
		matchingService:   matchSvc,
	}
}

// ProcessCompleteReceipt handles the complete receipt workflow with an access token.
func (s *Service) ProcessCompleteReceipt(ctx context.Context, details *models.IdentificationDetails, request *models.ReceiptTemplateRequest, accessToken string) (*Result, error) {
	return s.ProcessCompleteReceiptWithNotification(ctx, details, request, accessToken, nil)
}

// ProcessCompleteReceiptWithNotification is like ProcessCompleteReceipt but with a notification display code.
func (s *Service) ProcessCompleteReceiptWithNotification(ctx context.Context, details *models.IdentificationDetails, request *models.ReceiptTemplateRequest, accessToken string, notificationDisplayCode *models.NotificationDisplayCode) (*Result, error) {
	if err := validateInputs(details, request); err != nil {
		return nil, err
	}
	if strings.TrimSpace(accessToken) == "" {
		return nil, models.NewSDKError("Access token cannot be null or empty", models.ErrorCodeAuthFailed, 401, nil)
	}
	return s.processInternal(ctx, details, request, notificationDisplayCode, &accessToken)
}

// ProcessCompleteReceiptWithAPIKey handles the complete receipt workflow using the configured API key.
func (s *Service) ProcessCompleteReceiptWithAPIKey(ctx context.Context, details *models.IdentificationDetails, request *models.ReceiptTemplateRequest) (*Result, error) {
	return s.ProcessCompleteReceiptWithAPIKeyAndNotification(ctx, details, request, nil)
}

// ProcessCompleteReceiptWithAPIKeyAndNotification is like ProcessCompleteReceiptWithAPIKey but with notification.
func (s *Service) ProcessCompleteReceiptWithAPIKeyAndNotification(ctx context.Context, details *models.IdentificationDetails, request *models.ReceiptTemplateRequest, notificationDisplayCode *models.NotificationDisplayCode) (*Result, error) {
	if err := validateInputs(details, request); err != nil {
		return nil, err
	}
	return s.processInternal(ctx, details, request, notificationDisplayCode, nil)
}

// GenerateReceiptTemplate generates a receipt template with an access token.
func (s *Service) GenerateReceiptTemplate(ctx context.Context, request *models.ReceiptTemplateRequest, formats []models.ReceiptFormat, buyerCountryCode string, recipientEntityType models.BuyerType, taxesApplied bool, accessToken string) (*models.ReceiptTemplateResponse, error) {
	if request == nil {
		return nil, models.NewSDKError("Receipt template request cannot be null", models.ErrorCodeValidation, 400, nil)
	}
	if strings.TrimSpace(accessToken) == "" {
		return nil, models.NewSDKError("Access token is required", models.ErrorCodeAuthFailed, 401, nil)
	}

	genRequest := &models.ReceiptTemplateGenerationRequest{
		ReceiptTemplateRequest: *request,
		Formats:                formats,
		BuyerCountryCode:       buyerCountryCode,
		BuyerType:              recipientEntityType,
		TaxesApplied:           taxesApplied,
	}

	return s.apiClient.GenerateReceiptTemplate(ctx, genRequest, accessToken)
}

// GenerateReceiptTemplateWithAPIKey generates a receipt template using the API key.
func (s *Service) GenerateReceiptTemplateWithAPIKey(ctx context.Context, request *models.ReceiptTemplateRequest, formats []models.ReceiptFormat, buyerCountryCode string, recipientEntityType models.BuyerType, taxesApplied bool) (*models.ReceiptTemplateResponse, error) {
	if request == nil {
		return nil, models.NewSDKError("Receipt template request cannot be null", models.ErrorCodeValidation, 400, nil)
	}

	genRequest := &models.ReceiptTemplateGenerationRequest{
		ReceiptTemplateRequest: *request,
		Formats:                formats,
		BuyerCountryCode:       buyerCountryCode,
		BuyerType:              recipientEntityType,
		TaxesApplied:           taxesApplied,
	}

	return s.apiClient.GenerateReceiptTemplateWithAPIKey(ctx, genRequest)
}

// SendEncryptedReceipts sends encrypted receipts with an access token.
func (s *Service) SendEncryptedReceipts(ctx context.Context, encryptedReceipts []models.EncryptedReceiptRequest, templateHash string, matchResponse *models.RecipientResolutionResponse, accessToken string) (*models.ReceiptCreatedResponse, error) {
	if err := validateSendInputs(encryptedReceipts, templateHash, matchResponse); err != nil {
		return nil, err
	}
	if strings.TrimSpace(accessToken) == "" {
		return nil, models.NewSDKError("Access token cannot be null or empty", models.ErrorCodeAuthFailed, 401, nil)
	}
	return s.apiClient.SendEncryptedReceipts(ctx, models.Deref(matchResponse.MatchId), encryptedReceipts, templateHash, accessToken)
}

// SendEncryptedReceiptsWithAPIKey sends encrypted receipts using the API key.
func (s *Service) SendEncryptedReceiptsWithAPIKey(ctx context.Context, encryptedReceipts []models.EncryptedReceiptRequest, templateHash string, matchResponse *models.RecipientResolutionResponse) (*models.ReceiptCreatedResponse, error) {
	if err := validateSendInputs(encryptedReceipts, templateHash, matchResponse); err != nil {
		return nil, err
	}
	return s.apiClient.SendEncryptedReceiptsWithAPIKey(ctx, models.Deref(matchResponse.MatchId), encryptedReceipts, templateHash)
}

// SendReceiptViaEmail sends a receipt via email using the API key.
func (s *Service) SendReceiptViaEmail(ctx context.Context, email string, cheqiReceipt models.CheqiReceipt) (*Result, error) {
	if err := validateEmail(email); err != nil {
		return nil, err
	}

	if err := s.apiClient.SendReceiptViaEmail(ctx, email, cheqiReceipt); err != nil {
		return nil, models.NewSDKError("Failed to send receipt via email", models.ErrorCodeNetworkError, 0, err)
	}

	return &Result{
		Success:        true,
		DeliveryStatus: models.DeliveryStatusDeliveredEmail,
		Email:          email,
	}, nil
}

// SendReceiptViaEmailWithToken sends a receipt via email using an access token.
func (s *Service) SendReceiptViaEmailWithToken(ctx context.Context, email string, cheqiReceipt models.CheqiReceipt, accessToken string) (*Result, error) {
	if err := validateEmail(email); err != nil {
		return nil, err
	}
	if strings.TrimSpace(accessToken) == "" {
		return nil, models.NewSDKError("Access token cannot be null or empty", models.ErrorCodeAuthFailed, 401, nil)
	}

	if err := s.apiClient.SendReceiptViaEmailWithToken(ctx, email, cheqiReceipt, accessToken); err != nil {
		return nil, models.NewSDKError("Failed to send receipt via email", models.ErrorCodeNetworkError, 0, err)
	}

	return &Result{
		Success:        true,
		DeliveryStatus: models.DeliveryStatusDeliveredEmail,
		Email:          email,
	}, nil
}

// CreateEncryptedReceipt creates an encrypted receipt for a single recipient.
func (s *Service) CreateEncryptedReceipt(purchaseReceipt string, recipient *models.MatchedRecipient) (*models.EncryptedReceiptRequest, error) {
	if strings.TrimSpace(purchaseReceipt) == "" {
		return nil, models.NewSDKError("Purchase receipt cannot be null or empty", models.ErrorCodeValidation, 400, nil)
	}
	if recipient == nil {
		return nil, models.NewSDKError("Recipient cannot be nil", models.ErrorCodeValidation, 400, nil)
	}
	if strings.TrimSpace(models.Deref(recipient.Id)) == "" {
		return nil, models.NewSDKError("Recipient ID cannot be empty", models.ErrorCodeValidation, 400, nil)
	}
	if strings.TrimSpace(models.Deref(recipient.PublicKey)) == "" {
		return nil, models.NewSDKError("Recipient public key cannot be empty", models.ErrorCodeValidation, 400, nil)
	}
	return s.encryptionService.EncryptReceiptForRecipient(purchaseReceipt, recipient)
}

func (s *Service) processInternal(ctx context.Context, details *models.IdentificationDetails, request *models.ReceiptTemplateRequest, notificationDisplayCode *models.NotificationDisplayCode, accessToken *string) (*Result, error) {
	withAccessToken := accessToken != nil
	authMode := "API key"
	if withAccessToken {
		authMode = "access token"
	}

	sdklog.Printf(s.apiClient.Config().Logger(), "cheqi sdk: starting receipt workflow auth=%s", authMode)

	var matchResponse *models.RecipientResolutionResponse
	var err error
	if withAccessToken {
		matchResponse, err = s.matchingService.MatchCustomer(ctx, details, *accessToken)
	} else {
		matchResponse, err = s.matchingService.MatchCustomerWithAPIKey(ctx, details)
	}
	if err != nil {
		return nil, models.NewSDKError("Customer matching failed", models.ErrorCodeInvalidRequest, 0, err)
	}

	if !models.Deref(matchResponse.CustomerFound) && !ptrNotEmpty(details.RecipientEmail) {
		sdklog.Printf(s.apiClient.Config().Logger(), "cheqi sdk: receipt workflow customer not found and email fallback unavailable")
		return &Result{
			Success:        false,
			DeliveryStatus: models.DeliveryStatusCustomerNotFound,
		}, nil
	}

	formatSet := make(map[models.ReceiptFormat]struct{})
	for _, r := range models.Deref(matchResponse.Recipients) {
		for _, f := range models.Deref(r.AcceptedFormats) {
			formatSet[models.ReceiptFormat(f)] = struct{}{}
		}
	}
	formats := make([]models.ReceiptFormat, 0, len(formatSet))
	for f := range formatSet {
		formats = append(formats, f)
	}

	buyerCountryCode := models.Deref(matchResponse.BuyerCountryCode)
	recipientEntityType := models.BuyerType(models.Deref(matchResponse.BuyerType))

	sdklog.Printf(s.apiClient.Config().Logger(), "cheqi sdk: generating receipt template auth=%s", authMode)

	var templateResponse *models.ReceiptTemplateResponse
	if withAccessToken {
		templateResponse, err = s.GenerateReceiptTemplate(ctx, request, formats, buyerCountryCode, recipientEntityType, true, *accessToken)
	} else {
		templateResponse, err = s.GenerateReceiptTemplateWithAPIKey(ctx, request, formats, buyerCountryCode, recipientEntityType, true)
	}
	if err != nil {
		return nil, models.NewSDKError("Template generation failed", models.ErrorCodeInvalidRequest, 0, err)
	}

	if models.Deref(matchResponse.CustomerFound) {
		recipients := models.Deref(matchResponse.Recipients)
		if len(recipients) == 0 {
			return nil, models.NewSDKError("Customer was matched but no recipients were returned", models.ErrorCodeInvalidRequest, 0, nil)
		}
		sdklog.Printf(s.apiClient.Config().Logger(), "cheqi sdk: creating encrypted receipts recipientCount=%d", len(recipients))

		var encryptedReceipts []models.EncryptedReceiptRequest
		for _, recipient := range recipients {
			envelope := buildEnvelopeForRecipient(&recipient, templateResponse)
			if err := validateRecipientDelivery(&recipient, envelope); err != nil {
				return nil, err
			}
			envelopeJSON, err := json.Marshal(envelope)
			if err != nil {
				return nil, models.NewSDKError("Failed to serialize receipt envelope", models.ErrorCodeUnknown, 0, err)
			}

			encDTO, err := s.encryptionService.EncryptReceiptForRecipient(string(envelopeJSON), &recipient)
			if err != nil {
				return nil, models.NewSDKError("Failed to encrypt receipt for recipient", models.ErrorCodeEncryptionFailed, 0, err)
			}

			encDTO.NotificationDisplayCode = notificationDisplayCode

			// Set receiptFormats from the recipient's accepted formats
			if recipient.AcceptedFormats != nil {
				rf := make([]models.ReceiptFormat, 0, len(*recipient.AcceptedFormats))
				for _, f := range *recipient.AcceptedFormats {
					rf = append(rf, models.ReceiptFormat(f))
				}
				encDTO.ReceiptFormats = &rf
			}

			encryptedReceipts = append(encryptedReceipts, *encDTO)
		}

		var templateContent string
		if templateResponse.Cheqi != nil {
			templateContent, err = utils.RFC8785CanonicalizeObject(templateResponse.Cheqi)
			if err != nil {
				return nil, models.NewSDKError("Failed to canonicalize receipt template", models.ErrorCodeUnknown, 0, err)
			}
		}
		templateHash := utils.SHA256Hex(templateContent)

		sdklog.Printf(s.apiClient.Config().Logger(), "cheqi sdk: sending encrypted receipts count=%d auth=%s", len(encryptedReceipts), authMode)

		var response *models.ReceiptCreatedResponse
		if withAccessToken {
			response, err = s.SendEncryptedReceipts(ctx, encryptedReceipts, templateHash, matchResponse, *accessToken)
		} else {
			response, err = s.SendEncryptedReceiptsWithAPIKey(ctx, encryptedReceipts, templateHash, matchResponse)
		}
		if err != nil {
			return nil, models.NewSDKError("Failed to send encrypted receipts", models.ErrorCodeNetworkError, 0, err)
		}

		sdklog.Printf(s.apiClient.Config().Logger(), "cheqi sdk: receipt workflow completed delivery=%s", models.DeliveryStatusDeliveredDigital)
		return &Result{
			Success:        true,
			DeliveryStatus: models.DeliveryStatusDeliveredDigital,
			Response:       response,
			CanonicalJSON:  templateContent,
		}, nil
	}

	sdklog.Printf(s.apiClient.Config().Logger(), "cheqi sdk: falling back to email delivery")
	if templateResponse.Cheqi != nil {
		if withAccessToken {
			return s.SendReceiptViaEmailWithToken(ctx, models.Deref(details.RecipientEmail), *templateResponse.Cheqi, *accessToken)
		}
		return s.SendReceiptViaEmail(ctx, models.Deref(details.RecipientEmail), *templateResponse.Cheqi)
	}
	return nil, models.NewSDKError("No Cheqi receipt available for email delivery", models.ErrorCodeInvalidRequest, 0, nil)
}

func buildEnvelopeForRecipient(recipient *models.MatchedRecipient, response *models.ReceiptTemplateResponse) *models.ReceiptEnvelope {
	envelope := &models.ReceiptEnvelope{}

	for _, format := range models.Deref(recipient.AcceptedFormats) {
		switch format {
		case models.CHEQI:
			if response.Cheqi != nil {
				envelope.CheqiReceipt = response.Cheqi
			}
		case models.UBLPURCHASERECEIPT:
			if response.UblPurchaseReceipt != nil {
				envelope.UblPurchaseReceipt = *response.UblPurchaseReceipt
			}
		}
	}

	if response.VatMetadata != nil {
		envelope.VatMetadata = response.VatMetadata
	}

	return envelope
}

func validateInputs(details *models.IdentificationDetails, request *models.ReceiptTemplateRequest) error {
	if details == nil {
		return models.NewSDKError("IdentificationDetails cannot be null", models.ErrorCodeValidation, 400, nil)
	}
	if request == nil {
		return models.NewSDKError("ReceiptTemplateRequest cannot be null", models.ErrorCodeValidation, 400, nil)
	}
	return nil
}

func validateRecipientDelivery(recipient *models.MatchedRecipient, envelope *models.ReceiptEnvelope) error {
	if recipient == nil {
		return models.NewSDKError("Recipient cannot be nil", models.ErrorCodeValidation, 400, nil)
	}
	if strings.TrimSpace(models.Deref(recipient.Id)) == "" {
		return models.NewSDKError("Recipient ID cannot be empty", models.ErrorCodeValidation, 400, nil)
	}
	if strings.TrimSpace(models.Deref(recipient.PublicKey)) == "" {
		return models.NewSDKError("Recipient public key cannot be empty", models.ErrorCodeValidation, 400, nil)
	}
	if recipient.AcceptedFormats == nil || len(*recipient.AcceptedFormats) == 0 {
		return models.NewSDKError("Recipient accepted formats cannot be empty", models.ErrorCodeValidation, 400, nil)
	}
	if envelope == nil || (envelope.CheqiReceipt == nil && envelope.UblPurchaseReceipt == "") {
		return models.NewSDKError("Recipient delivery envelope is empty", models.ErrorCodeValidation, 400, nil)
	}
	return nil
}

func validateSendInputs(receipts []models.EncryptedReceiptRequest, hash string, match *models.RecipientResolutionResponse) error {
	if len(receipts) == 0 {
		return models.NewSDKError("Encrypted receipts cannot be null or empty", models.ErrorCodeValidation, 400, nil)
	}
	if strings.TrimSpace(hash) == "" {
		return models.NewSDKError("Template hash cannot be null or empty", models.ErrorCodeValidation, 400, nil)
	}
	if match == nil {
		return models.NewSDKError("Customer match response cannot be null", models.ErrorCodeValidation, 400, nil)
	}
	if !models.Deref(match.CustomerFound) {
		return models.NewSDKError("Cannot send receipts: customer was not found", models.ErrorCodeCustomerNotFound, 400, nil)
	}
	return nil
}

func validateEmail(email string) error {
	email = strings.TrimSpace(email)
	if email == "" || !strings.Contains(email, "@") {
		return models.NewSDKError("Valid customer email is required", models.ErrorCodeValidation, 400, nil)
	}
	return nil
}

func ptrNotEmpty(s *string) bool {
	return s != nil && strings.TrimSpace(*s) != ""
}
