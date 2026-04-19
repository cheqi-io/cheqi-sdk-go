package creditnote

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/cheqi-io/cheqi-sdk-go/encryption"
	"github.com/cheqi-io/cheqi-sdk-go/decryption"
	"github.com/cheqi-io/cheqi-sdk-go/httpclient"
	"github.com/cheqi-io/cheqi-sdk-go/internal/sdklog"
	"github.com/cheqi-io/cheqi-sdk-go/matching"
	"github.com/cheqi-io/cheqi-sdk-go/models"
	"github.com/cheqi-io/cheqi-sdk-go/utils"
)

// Service handles credit note operations.
type Service struct {
	apiClient         *httpclient.Client
	encryptionService *encryption.Service
	matchingService   *matching.Service
	decryptionService *decryption.Service
}

// NewService creates a new credit note service.
func NewService(apiClient *httpclient.Client, encSvc *encryption.Service, matchSvc *matching.Service) *Service {
	return &Service{
		apiClient:         apiClient,
		encryptionService: encSvc,
		matchingService:   matchSvc,
		decryptionService: decryption.NewService(),
	}
}

// ProcessCompleteCreditNote handles the complete credit note workflow with an access token.
func (s *Service) ProcessCompleteCreditNote(ctx context.Context, details *models.IdentificationDetails, request *models.CreditNoteTemplateRequest, accessToken string) (*models.CreditNoteResult, error) {
	if err := validateInputs(details, request); err != nil {
		return nil, err
	}
	if strings.TrimSpace(accessToken) == "" {
		return nil, models.NewSDKError("Access token cannot be null or empty", models.ErrorCodeAuthFailed, 401, nil)
	}
	return s.processInternal(ctx, details, request, &accessToken)
}

// ProcessCompleteCreditNoteWithAPIKey handles the complete credit note workflow using the API key.
func (s *Service) ProcessCompleteCreditNoteWithAPIKey(ctx context.Context, details *models.IdentificationDetails, request *models.CreditNoteTemplateRequest) (*models.CreditNoteResult, error) {
	if err := validateInputs(details, request); err != nil {
		return nil, err
	}
	return s.processInternal(ctx, details, request, nil)
}

// GenerateCreditNoteTemplate generates a credit note template with an access token.
func (s *Service) GenerateCreditNoteTemplate(ctx context.Context, request *models.CreditNoteTemplateRequest, formats []models.ReceiptFormat, accessToken string) (*models.CreditNoteTemplateResponse, error) {
	genRequest := &models.CreditNoteTemplateGenerationRequest{
		CreditNoteTemplateRequest: *request,
		Formats:                   formats,
	}
	return s.apiClient.GenerateCreditNoteTemplate(ctx, genRequest, accessToken)
}

// GenerateCreditNoteTemplateWithAPIKey generates a credit note template using the API key.
func (s *Service) GenerateCreditNoteTemplateWithAPIKey(ctx context.Context, request *models.CreditNoteTemplateRequest, formats []models.ReceiptFormat) (*models.CreditNoteTemplateResponse, error) {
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
		sdklog.Printf(s.apiClient.Config().Logger(), "cheqi sdk: starting credit note workflow auth=access token")
		matchResponse, err = s.matchingService.MatchCustomer(ctx, details, *accessToken)
	} else {
		sdklog.Printf(s.apiClient.Config().Logger(), "cheqi sdk: starting credit note workflow auth=API key")
		matchResponse, err = s.matchingService.MatchCustomerWithAPIKey(ctx, details)
	}
	if err != nil {
		return nil, models.NewSDKError("Customer matching failed", models.ErrorCodeInvalidRequest, 0, err)
	}

	if !models.Deref(matchResponse.CustomerFound) {
		return &models.CreditNoteResult{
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

	var templateResponse *models.CreditNoteTemplateResponse
	if withAccessToken {
		templateResponse, err = s.GenerateCreditNoteTemplate(ctx, request, formats, *accessToken)
	} else {
		templateResponse, err = s.GenerateCreditNoteTemplateWithAPIKey(ctx, request, formats)
	}
	if err != nil {
		return nil, models.NewSDKError("Credit note template generation failed", models.ErrorCodeInvalidRequest, 0, err)
	}

	var encryptedCreditNotes []models.EncryptedCreditNote
	for _, recipient := range models.Deref(matchResponse.Recipients) {
		envelope := buildCreditNoteEnvelopeForRecipient(&recipient, templateResponse)
		if err := validateRecipientDelivery(&recipient, envelope); err != nil {
			return nil, err
		}
		envelopeJSON, err := json.Marshal(envelope)
		if err != nil {
			return nil, models.NewSDKError("Failed to serialize credit note envelope", models.ErrorCodeUnknown, 0, err)
		}

		encCN, err := s.encryptionService.EncryptCreditNoteForRecipient(string(envelopeJSON), &recipient)
		if err != nil {
			return nil, models.NewSDKError("Failed to encrypt credit note for recipient", models.ErrorCodeEncryptionFailed, 0, err)
		}

		encryptedCreditNotes = append(encryptedCreditNotes, *encCN)
	}

	var templateContent string
	if templateResponse.Cheqi != nil {
		templateContent, err = utils.RFC8785CanonicalizeObject(templateResponse.Cheqi)
		if err != nil {
			return nil, models.NewSDKError("Failed to canonicalize credit note template", models.ErrorCodeUnknown, 0, err)
		}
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
		return nil, models.NewSDKError("Failed to send encrypted credit notes", models.ErrorCodeNetworkError, 0, err)
	}

	return &models.CreditNoteResult{
		Success:        true,
		DeliveryStatus: models.DeliveryStatusDeliveredDigital,
		Response:       response,
	}, nil
}

func buildCreditNoteEnvelopeForRecipient(recipient *models.MatchedRecipient, response *models.CreditNoteTemplateResponse) *models.CreditNoteEnvelope {
	envelope := &models.CreditNoteEnvelope{}
	for _, format := range models.Deref(recipient.AcceptedFormats) {
		switch format {
		case models.CHEQI:
			if response.Cheqi != nil {
				envelope.CheqiCreditNote = response.Cheqi
			}
		case models.UBLCREDITNOTE:
			if response.UblCreditNote != nil {
				envelope.UblCreditNote = response.UblCreditNote
			}
		}
	}
	return envelope
}

func validateInputs(details *models.IdentificationDetails, request *models.CreditNoteTemplateRequest) error {
	if details == nil {
		return models.NewSDKError("IdentificationDetails cannot be null", models.ErrorCodeValidation, 400, nil)
	}
	if request == nil {
		return models.NewSDKError("CreditNoteTemplateRequest cannot be null", models.ErrorCodeValidation, 400, nil)
	}
	if strings.TrimSpace(models.Deref(details.CheqiReceiptId)) == "" {
		return models.NewSDKError("CheqiReceiptId is required for credit note workflows", models.ErrorCodeValidation, 400, nil)
	}
	return nil
}

func validateRecipientDelivery(recipient *models.MatchedRecipient, envelope *models.CreditNoteEnvelope) error {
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
	if envelope == nil || (envelope.CheqiCreditNote == nil && (envelope.UblCreditNote == nil || strings.TrimSpace(*envelope.UblCreditNote) == "")) {
		return models.NewSDKError("Recipient delivery envelope is empty", models.ErrorCodeValidation, 400, nil)
	}
	return nil
}

func (s *Service) DecryptDeliveredCreditNote(encrypted *models.EncryptedCreditNote, privateKeyBase64 string) (*decryption.DecryptedDeliveredCreditNote, error) {
	decrypted, err := s.decryptionService.DecryptDeliveredCreditNote(encrypted, privateKeyBase64)
	if err != nil {
		return nil, err
	}
	return mergeCreditNoteContext(decrypted), nil
}

func mergeCreditNoteContext(decrypted *decryption.DecryptedDeliveredCreditNote) *decryption.DecryptedDeliveredCreditNote {
	if decrypted == nil || decrypted.CreditNoteContextEnvelope == nil || decrypted.CreditNoteEnvelope == nil {
		return decrypted
	}

	context := decrypted.CreditNoteContextEnvelope
	envelope := decrypted.CreditNoteEnvelope

	if context.ReceivingParty != nil && context.ReceivingParty.XmlReceivingParty != nil && envelope.UblCreditNote != nil {
		*envelope.UblCreditNote = strings.ReplaceAll(
			*envelope.UblCreditNote,
			"<cac:AccountingCustomerParty/>",
			models.Deref(context.ReceivingParty.XmlReceivingParty),
		)
	}

	if context.PaymentMeans != nil && context.PaymentMeans.XmlPaymentMeans != nil && envelope.UblCreditNote != nil {
		xml := *envelope.UblCreditNote
		xmlPaymentMeans := models.Deref(context.PaymentMeans.XmlPaymentMeans)
		switch {
		case strings.Contains(xml, "</cac:AccountingCustomerParty>"):
			xml = strings.Replace(xml, "</cac:AccountingCustomerParty>", "</cac:AccountingCustomerParty>"+xmlPaymentMeans, 1)
		case strings.Contains(xml, "<cac:AccountingCustomerParty/>"):
			xml = strings.Replace(xml, "<cac:AccountingCustomerParty/>", "<cac:AccountingCustomerParty/>"+xmlPaymentMeans, 1)
		}
		envelope.UblCreditNote = &xml
	}

	if context.ReceivingParty != nil && context.ReceivingParty.ReceivingParty != nil && envelope.CheqiCreditNote != nil {
		envelope.CheqiCreditNote.ReceivingParty = context.ReceivingParty.ReceivingParty
	}

	return decrypted
}
