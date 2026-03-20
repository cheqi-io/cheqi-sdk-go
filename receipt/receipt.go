package receipt

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/cheqi-io/cheqi-sdk-go/encryption"
	"github.com/cheqi-io/cheqi-sdk-go/httpclient"
	"github.com/cheqi-io/cheqi-sdk-go/matching"
	"github.com/cheqi-io/cheqi-sdk-go/models"
	"github.com/cheqi-io/cheqi-sdk-go/utils"
)

// Result represents the outcome of receipt processing.
type Result struct {
	Success        bool                          `json:"success"`
	DeliveryStatus models.DeliveryStatus         `json:"deliveryStatus"`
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
	log.Printf("[INFO] ReceiptService initialized")
	return &Service{
		apiClient:         apiClient,
		encryptionService: encSvc,
		matchingService:   matchSvc,
	}
}

// ProcessCompleteReceipt handles the complete receipt workflow with an access token:
// 1. Match customer using payment details
// 2. If not found and no email, return early
// 3. Generate receipt template
// 4. If found: encrypt and send to backend
// 5. If not found but email: send via email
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
func (s *Service) GenerateReceiptTemplate(ctx context.Context, request *models.ReceiptTemplateRequest, formats []models.ReceiptFormat, accessToken string) (*models.ReceiptTemplateResponse, error) {
	if request == nil {
		return nil, models.NewSDKError("Receipt template request cannot be null", models.ErrorCodeValidation, 400, nil)
	}
	if strings.TrimSpace(accessToken) == "" {
		return nil, models.NewSDKError("Access token is required", models.ErrorCodeAuthFailed, 401, nil)
	}

	genRequest := &models.ReceiptTemplateGenerationRequest{
		ReceiptTemplateRequest: request,
		ReceiptFormats:         formats,
		BuyerCountryCode:       request.BuyerCountryCode,
		RecipientEntityType:    request.RecipientEntityType,
		TaxesApplied:           request.TaxesApplied,
	}

	return s.apiClient.GenerateReceiptTemplate(ctx, genRequest, accessToken)
}

// GenerateReceiptTemplateWithAPIKey generates a receipt template using the API key.
func (s *Service) GenerateReceiptTemplateWithAPIKey(ctx context.Context, request *models.ReceiptTemplateRequest, formats []models.ReceiptFormat) (*models.ReceiptTemplateResponse, error) {
	if request == nil {
		return nil, models.NewSDKError("Receipt template request cannot be null", models.ErrorCodeValidation, 400, nil)
	}

	genRequest := &models.ReceiptTemplateGenerationRequest{
		ReceiptTemplateRequest: request,
		ReceiptFormats:         formats,
		BuyerCountryCode:       request.BuyerCountryCode,
		RecipientEntityType:    request.RecipientEntityType,
		TaxesApplied:           request.TaxesApplied,
	}

	return s.apiClient.GenerateReceiptTemplateWithAPIKey(ctx, genRequest)
}

// SendEncryptedReceipts sends encrypted receipts with an access token.
func (s *Service) SendEncryptedReceipts(ctx context.Context, encryptedReceipts []models.EncryptedReceiptRequestDto, templateHash string, matchResponse *models.RecipientResolutionResponse, accessToken string) (*models.ReceiptCreatedResponse, error) {
	if err := validateSendInputs(encryptedReceipts, templateHash, matchResponse); err != nil {
		return nil, err
	}
	if strings.TrimSpace(accessToken) == "" {
		return nil, models.NewSDKError("Access token cannot be null or empty", models.ErrorCodeAuthFailed, 401, nil)
	}
	return s.apiClient.SendEncryptedReceipts(ctx, matchResponse.MatchID, encryptedReceipts, templateHash, accessToken)
}

// SendEncryptedReceiptsWithAPIKey sends encrypted receipts using the API key.
func (s *Service) SendEncryptedReceiptsWithAPIKey(ctx context.Context, encryptedReceipts []models.EncryptedReceiptRequestDto, templateHash string, matchResponse *models.RecipientResolutionResponse) (*models.ReceiptCreatedResponse, error) {
	if err := validateSendInputs(encryptedReceipts, templateHash, matchResponse); err != nil {
		return nil, err
	}
	return s.apiClient.SendEncryptedReceiptsWithAPIKey(ctx, matchResponse.MatchID, encryptedReceipts, templateHash)
}

// SendReceiptViaEmail sends a receipt via email using the API key.
func (s *Service) SendReceiptViaEmail(ctx context.Context, email string, cheqiReceipt *models.CheqiReceipt) (*Result, error) {
	if err := validateEmail(email); err != nil {
		return nil, err
	}
	if cheqiReceipt == nil {
		return nil, models.NewSDKError("Purchase receipt cannot be null", models.ErrorCodeValidation, 400, nil)
	}

	if err := s.apiClient.SendReceiptViaEmail(ctx, email, cheqiReceipt); err != nil {
		return nil, models.NewSDKError("Failed to send receipt via email: "+err.Error(), "", 0, err)
	}

	return &Result{
		Success:        true,
		DeliveryStatus: models.DeliveryStatusDeliveredEmail,
		Email:          email,
	}, nil
}

// SendReceiptViaEmailWithToken sends a receipt via email using an access token.
func (s *Service) SendReceiptViaEmailWithToken(ctx context.Context, email string, cheqiReceipt *models.CheqiReceipt, accessToken string) (*Result, error) {
	if err := validateEmail(email); err != nil {
		return nil, err
	}
	if cheqiReceipt == nil {
		return nil, models.NewSDKError("Purchase receipt cannot be null", models.ErrorCodeValidation, 400, nil)
	}
	if strings.TrimSpace(accessToken) == "" {
		return nil, models.NewSDKError("Access token cannot be null or empty", models.ErrorCodeAuthFailed, 401, nil)
	}

	if err := s.apiClient.SendReceiptViaEmailWithToken(ctx, email, cheqiReceipt, accessToken); err != nil {
		return nil, models.NewSDKError("Failed to send receipt via email: "+err.Error(), "", 0, err)
	}

	return &Result{
		Success:        true,
		DeliveryStatus: models.DeliveryStatusDeliveredEmail,
		Email:          email,
	}, nil
}

// CreateEncryptedReceipt creates an encrypted receipt for a single recipient.
func (s *Service) CreateEncryptedReceipt(purchaseReceipt string, recipient *models.Recipient) (*models.EncryptedReceiptRequestDto, error) {
	if strings.TrimSpace(purchaseReceipt) == "" {
		return nil, models.NewSDKError("Purchase receipt cannot be null or empty", models.ErrorCodeValidation, 400, nil)
	}
	if recipient == nil {
		return nil, models.NewSDKError("Recipient cannot be nil", models.ErrorCodeValidation, 400, nil)
	}
	return s.encryptionService.EncryptReceiptForRecipient(purchaseReceipt, recipient)
}

func (s *Service) processInternal(ctx context.Context, details *models.IdentificationDetails, request *models.ReceiptTemplateRequest, notificationDisplayCode *models.NotificationDisplayCode, accessToken *string) (*Result, error) {
	withAccessToken := accessToken != nil
	authMode := "API key"
	if withAccessToken {
		authMode = "access token"
	}

	log.Printf("[DEBUG] Matching customer using payment details authMode=%s", authMode)

	var matchResponse *models.RecipientResolutionResponse
	var err error
	if withAccessToken {
		matchResponse, err = s.matchingService.MatchCustomer(ctx, details, *accessToken)
	} else {
		matchResponse, err = s.matchingService.MatchCustomerWithAPIKey(ctx, details)
	}
	if err != nil {
		return nil, fmt.Errorf("customer matching failed: %w", err)
	}

	if !matchResponse.CustomerFound && details.RecipientEmail == "" {
		log.Printf("[INFO] Customer not found and no email provided - skipping template generation")
		return &Result{
			Success:        false,
			DeliveryStatus: models.DeliveryStatusCustomerNotFound,
		}, nil
	}

	// Determine receipt formats from recipients
	formatSet := make(map[models.ReceiptFormat]struct{})
	for _, r := range matchResponse.Recipients {
		for _, f := range r.AcceptedFormats {
			formatSet[f] = struct{}{}
		}
	}
	formats := make([]models.ReceiptFormat, 0, len(formatSet))
	for f := range formatSet {
		formats = append(formats, f)
	}

	// Enrich request with VAT context from match response
	enrichedRequest := *request
	if enrichedRequest.BuyerCountryCode == "" {
		enrichedRequest.BuyerCountryCode = matchResponse.BuyerCountryCode
	}
	if enrichedRequest.RecipientEntityType == "" {
		enrichedRequest.RecipientEntityType = matchResponse.RecipientEntityType
	}

	log.Printf("[DEBUG] Generating receipt template authMode=%s", authMode)

	var templateResponse *models.ReceiptTemplateResponse
	if withAccessToken {
		templateResponse, err = s.GenerateReceiptTemplate(ctx, &enrichedRequest, formats, *accessToken)
	} else {
		templateResponse, err = s.GenerateReceiptTemplateWithAPIKey(ctx, &enrichedRequest, formats)
	}
	if err != nil {
		return nil, fmt.Errorf("template generation failed: %w", err)
	}

	if matchResponse.CustomerFound {
		log.Printf("[DEBUG] Creating encrypted receipts recipientCount=%d", len(matchResponse.Recipients))

		var encryptedReceipts []models.EncryptedReceiptRequestDto
		for _, recipient := range matchResponse.Recipients {
			envelope := buildEnvelopeForRecipient(&recipient, templateResponse)
			envelopeJSON, err := json.Marshal(envelope)
			if err != nil {
				return nil, fmt.Errorf("failed to serialize envelope: %w", err)
			}

			encDTO, err := s.encryptionService.EncryptReceiptForRecipient(string(envelopeJSON), &recipient)
			if err != nil {
				return nil, fmt.Errorf("failed to encrypt receipt for recipient %s: %w", recipient.ID, err)
			}

			// Enrich with accepted formats and notification
			encDTO.ReceiptFormats = recipient.AcceptedFormats
			encDTO.NotificationDisplayCode = notificationDisplayCode
			encryptedReceipts = append(encryptedReceipts, *encDTO)
		}

		// Calculate template hash
		var templateContent string
		if templateResponse.Cheqi != nil {
			cheqiBytes, _ := json.Marshal(templateResponse.Cheqi)
			templateContent = string(cheqiBytes)
		} else {
			templateContent = templateResponse.UBL
		}
		templateHash := utils.SHA256Hex(templateContent)

		log.Printf("[DEBUG] Sending encrypted receipts count=%d authMode=%s", len(encryptedReceipts), authMode)

		var response *models.ReceiptCreatedResponse
		if withAccessToken {
			response, err = s.SendEncryptedReceipts(ctx, encryptedReceipts, templateHash, matchResponse, *accessToken)
		} else {
			response, err = s.SendEncryptedReceiptsWithAPIKey(ctx, encryptedReceipts, templateHash, matchResponse)
		}
		if err != nil {
			return nil, fmt.Errorf("failed to send encrypted receipts: %w", err)
		}

		log.Printf("[INFO] Receipt processing completed successfully")
		return &Result{
			Success:        true,
			DeliveryStatus: models.DeliveryStatusDeliveredDigital,
			Response:       response,
			CanonicalJSON:  templateContent,
		}, nil
	}

	// Customer not found but email provided - send via email
	log.Printf("[INFO] Customer not found, sending receipt via email")
	emailReceipt := templateResponse.Cheqi

	if withAccessToken {
		return s.SendReceiptViaEmailWithToken(ctx, details.RecipientEmail, emailReceipt, *accessToken)
	}
	return s.SendReceiptViaEmail(ctx, details.RecipientEmail, emailReceipt)
}

func buildEnvelopeForRecipient(recipient *models.Recipient, response *models.ReceiptTemplateResponse) *models.ReceiptEnvelope {
	envelope := &models.ReceiptEnvelope{}

	for _, format := range recipient.AcceptedFormats {
		switch format {
		case models.ReceiptFormatCheqi:
			if response.Cheqi != nil {
				envelope.CheqiReceipt = response.Cheqi
			}
		case models.ReceiptFormatUBLXML:
			if response.UBL != "" {
				envelope.UblXml = response.UBL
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

func validateSendInputs(receipts []models.EncryptedReceiptRequestDto, hash string, match *models.RecipientResolutionResponse) error {
	if len(receipts) == 0 {
		return models.NewSDKError("Encrypted receipts cannot be null or empty", models.ErrorCodeValidation, 400, nil)
	}
	if strings.TrimSpace(hash) == "" {
		return models.NewSDKError("Template hash cannot be null or empty", models.ErrorCodeValidation, 400, nil)
	}
	if match == nil {
		return models.NewSDKError("Customer match response cannot be null", models.ErrorCodeValidation, 400, nil)
	}
	if !match.CustomerFound {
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
