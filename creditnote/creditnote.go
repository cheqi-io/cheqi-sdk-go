package creditnote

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

// Service handles credit note operations.
type Service struct {
	apiClient         *httpclient.Client
	encryptionService *encryption.Service
	matchingService   *matching.Service
}

// NewService creates a new credit note service.
func NewService(apiClient *httpclient.Client, encSvc *encryption.Service, matchSvc *matching.Service) *Service {
	log.Printf("[INFO] CreditNoteService initialized")
	return &Service{
		apiClient:         apiClient,
		encryptionService: encSvc,
		matchingService:   matchSvc,
	}
}

// ProcessCompleteCreditNote handles the complete credit note workflow with an access token.
func (s *Service) ProcessCompleteCreditNote(ctx context.Context, details *models.IdentificationDetails, request *models.CreditNoteTemplateRequest, accessToken string) (*models.CreditNoteResult, error) {
	if details == nil {
		return nil, models.NewSDKError("IdentificationDetails cannot be null", models.ErrorCodeValidation, 400, nil)
	}
	if request == nil {
		return nil, models.NewSDKError("CreditNoteTemplateRequest cannot be null", models.ErrorCodeValidation, 400, nil)
	}
	if strings.TrimSpace(accessToken) == "" {
		return nil, models.NewSDKError("Access token cannot be null or empty", models.ErrorCodeAuthFailed, 401, nil)
	}
	return s.processInternal(ctx, details, request, &accessToken)
}

// ProcessCompleteCreditNoteWithAPIKey handles the complete credit note workflow using the API key.
func (s *Service) ProcessCompleteCreditNoteWithAPIKey(ctx context.Context, details *models.IdentificationDetails, request *models.CreditNoteTemplateRequest) (*models.CreditNoteResult, error) {
	if details == nil {
		return nil, models.NewSDKError("IdentificationDetails cannot be null", models.ErrorCodeValidation, 400, nil)
	}
	if request == nil {
		return nil, models.NewSDKError("CreditNoteTemplateRequest cannot be null", models.ErrorCodeValidation, 400, nil)
	}
	return s.processInternal(ctx, details, request, nil)
}

// GenerateCreditNoteTemplate generates a credit note template with an access token.
func (s *Service) GenerateCreditNoteTemplate(ctx context.Context, request *models.CreditNoteTemplateRequest, formats []models.ReceiptFormat, accessToken string) (*models.CreditNoteTemplateResponse, error) {
	genRequest := &models.CreditNoteTemplateGenerationRequest{
		CreditNoteTemplateRequest: request,
		ReceiptFormats:            formats,
	}
	return s.apiClient.GenerateCreditNoteTemplate(ctx, genRequest, accessToken)
}

// GenerateCreditNoteTemplateWithAPIKey generates a credit note template using the API key.
func (s *Service) GenerateCreditNoteTemplateWithAPIKey(ctx context.Context, request *models.CreditNoteTemplateRequest, formats []models.ReceiptFormat) (*models.CreditNoteTemplateResponse, error) {
	genRequest := &models.CreditNoteTemplateGenerationRequest{
		CreditNoteTemplateRequest: request,
		ReceiptFormats:            formats,
	}
	return s.apiClient.GenerateCreditNoteTemplateWithAPIKey(ctx, genRequest)
}

func (s *Service) processInternal(ctx context.Context, details *models.IdentificationDetails, request *models.CreditNoteTemplateRequest, accessToken *string) (*models.CreditNoteResult, error) {
	withAccessToken := accessToken != nil

	// Match customer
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

	if !matchResponse.CustomerFound {
		return &models.CreditNoteResult{
			Success:        false,
			DeliveryStatus: models.DeliveryStatusCustomerNotFound,
		}, nil
	}

	// Determine formats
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

	// Generate template
	var templateResponse *models.CreditNoteTemplateResponse
	if withAccessToken {
		templateResponse, err = s.GenerateCreditNoteTemplate(ctx, request, formats, *accessToken)
	} else {
		templateResponse, err = s.GenerateCreditNoteTemplateWithAPIKey(ctx, request, formats)
	}
	if err != nil {
		return nil, fmt.Errorf("credit note template generation failed: %w", err)
	}

	// Encrypt for each recipient
	var encryptedCreditNotes []models.EncryptedCreditNote
	for _, recipient := range matchResponse.Recipients {
		envelope := buildCreditNoteEnvelopeForRecipient(&recipient, templateResponse)
		envelopeJSON, err := json.Marshal(envelope)
		if err != nil {
			return nil, fmt.Errorf("failed to serialize envelope: %w", err)
		}

		encCN, err := s.encryptionService.EncryptCreditNoteForRecipient(string(envelopeJSON), &recipient)
		if err != nil {
			return nil, fmt.Errorf("failed to encrypt credit note for recipient %s: %w", recipient.ID, err)
		}
		encryptedCreditNotes = append(encryptedCreditNotes, *encCN)
	}

	// Calculate hash
	var templateContent string
	if templateResponse.Cheqi != nil {
		cheqiBytes, _ := json.Marshal(templateResponse.Cheqi)
		templateContent = string(cheqiBytes)
	} else {
		templateContent = templateResponse.UBL
	}
	templateHash := utils.SHA256Hex(templateContent)

	// Send
	parentReceiptID := details.CheqiReceiptID
	var response *models.CreditNoteCreatedResponse
	if withAccessToken {
		response, err = s.apiClient.SendEncryptedCreditNotes(ctx, matchResponse.MatchID, parentReceiptID, encryptedCreditNotes, templateHash, *accessToken)
	} else {
		response, err = s.apiClient.SendEncryptedCreditNotesWithAPIKey(ctx, matchResponse.MatchID, parentReceiptID, encryptedCreditNotes, templateHash)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to send encrypted credit notes: %w", err)
	}

	return &models.CreditNoteResult{
		Success:        true,
		DeliveryStatus: models.DeliveryStatusDeliveredDigital,
		Response:       response,
	}, nil
}

func buildCreditNoteEnvelopeForRecipient(recipient *models.Recipient, response *models.CreditNoteTemplateResponse) *models.ReceiptEnvelope {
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
