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
func (s *Service) GenerateCreditNoteTemplate(ctx context.Context, request *models.CreditNoteTemplateRequest, formats []models.CreditNoteTemplateGenerationRequestFormats, accessToken string) (*models.CreditNoteTemplateResponse, error) {
	genRequest := &models.CreditNoteTemplateGenerationRequest{
		CreditNoteTemplateRequest: *request,
		Formats:                   formats,
	}
	return s.apiClient.GenerateCreditNoteTemplate(ctx, genRequest, accessToken)
}

// GenerateCreditNoteTemplateWithAPIKey generates a credit note template using the API key.
func (s *Service) GenerateCreditNoteTemplateWithAPIKey(ctx context.Context, request *models.CreditNoteTemplateRequest, formats []models.CreditNoteTemplateGenerationRequestFormats) (*models.CreditNoteTemplateResponse, error) {
	genRequest := &models.CreditNoteTemplateGenerationRequest{
		CreditNoteTemplateRequest: *request,
		Formats:                   formats,
	}
	return s.apiClient.GenerateCreditNoteTemplateWithAPIKey(ctx, genRequest)
}

func (s *Service) processInternal(ctx context.Context, details *models.IdentificationDetails, request *models.CreditNoteTemplateRequest, accessToken *string) (*models.CreditNoteResult, error) {
	withAccessToken := accessToken != nil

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

	if !models.Deref(matchResponse.CustomerFound) {
		return &models.CreditNoteResult{
			Success:        false,
			DeliveryStatus: models.DeliveryStatusCustomerNotFound,
		}, nil
	}

	formatSet := make(map[models.CreditNoteTemplateGenerationRequestFormats]struct{})
	for _, r := range models.Deref(matchResponse.Recipients) {
		for _, f := range models.Deref(r.AcceptedFormats) {
			formatSet[models.CreditNoteTemplateGenerationRequestFormats(f)] = struct{}{}
		}
	}
	formats := make([]models.CreditNoteTemplateGenerationRequestFormats, 0, len(formatSet))
	for f := range formatSet {
		formats = append(formats, f)
	}

	var templateResponse *models.CreditNoteTemplateResponse
	if withAccessToken {
		templateResponse, err = s.GenerateCreditNoteTemplate(ctx, request, formats, *accessToken)
	} else {
		templateResponse, err = s.GenerateCreditNoteTemplateWithAPIKey(ctx, request, formats)
	}
	if err != nil {
		return nil, fmt.Errorf("credit note template generation failed: %w", err)
	}

	var encryptedCreditNotes []models.EncryptedCreditNoteRequestDto
	for _, recipient := range models.Deref(matchResponse.Recipients) {
		envelope := buildCreditNoteEnvelopeForRecipient(&recipient, templateResponse)
		envelopeJSON, err := json.Marshal(envelope)
		if err != nil {
			return nil, fmt.Errorf("failed to serialize envelope: %w", err)
		}

		encCN, err := s.encryptionService.EncryptCreditNoteForRecipient(string(envelopeJSON), &recipient)
		if err != nil {
			return nil, fmt.Errorf("failed to encrypt credit note for recipient %s: %w", models.Deref(recipient.Id), err)
		}

		// Set receiptFormats from the recipient's accepted formats
		if recipient.AcceptedFormats != nil {
			rf := make([]models.EncryptedCreditNoteRequestDtoReceiptFormats, 0, len(*recipient.AcceptedFormats))
			for _, f := range *recipient.AcceptedFormats {
				rf = append(rf, models.EncryptedCreditNoteRequestDtoReceiptFormats(f))
			}
			encCN.ReceiptFormats = &rf
		}

		encryptedCreditNotes = append(encryptedCreditNotes, *encCN)
	}

	var templateContent string
	if templateResponse.Cheqi != nil {
		cheqiBytes, _ := json.Marshal(templateResponse.Cheqi)
		templateContent = string(cheqiBytes)
	}
	templateHash := utils.SHA256Hex(templateContent)

	parentReceiptID := models.Deref(details.CheqiReceiptId)
	var response *models.CreditNoteCreatedResponse
	if withAccessToken {
		response, err = s.apiClient.SendEncryptedCreditNotes(ctx, models.Deref(matchResponse.MatchId), parentReceiptID, encryptedCreditNotes, templateHash, *accessToken)
	} else {
		response, err = s.apiClient.SendEncryptedCreditNotesWithAPIKey(ctx, models.Deref(matchResponse.MatchId), parentReceiptID, encryptedCreditNotes, templateHash)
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

func buildCreditNoteEnvelopeForRecipient(recipient *models.RecipientDto, response *models.CreditNoteTemplateResponse) *models.ReceiptEnvelope {
	envelope := &models.ReceiptEnvelope{}
	for _, format := range models.Deref(recipient.AcceptedFormats) {
		switch format {
		case models.RecipientDtoAcceptedFormatsCHEQI:
			if response.Cheqi != nil {
				cheqiBytes, _ := json.Marshal(response.Cheqi)
				var cheqiReceipt models.CheqiReceipt
				_ = json.Unmarshal(cheqiBytes, &cheqiReceipt)
				envelope.CheqiReceipt = &cheqiReceipt
			}
		case models.RecipientDtoAcceptedFormatsUBLXML:
			if response.Ubl != nil {
				envelope.UblXml = *response.Ubl
			}
		}
	}
	return envelope
}
