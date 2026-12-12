package creditnote

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/cheqi-io/cheqi-sdk-go/download"
	"github.com/cheqi-io/cheqi-sdk-go/internal/document"
	"github.com/cheqi-io/cheqi-sdk-go/models"
	"github.com/google/uuid"
)

type IssueResult struct {
	models.ReceiptSubmissionResponse
	ParentCheqiReceiptID string `json:"parentCheqiReceiptId"`
}

func (r *IssueResult) IsAccepted() bool {
	return r != nil && strings.TrimSpace(models.Deref(r.CheqiReceiptId)) != ""
}

func payloadJSON(payload any) ([]byte, error) {
	switch v := payload.(type) {
	case string:
		return []byte(v), nil
	case json.RawMessage:
		return v, nil
	case []byte:
		return v, nil
	default:
		return json.Marshal(v)
	}
}
func (s *Service) IssueCreditNote(ctx context.Context, details *models.IdentificationDetails, parentID string, payload any, storeID *uuid.UUID) (*IssueResult, error) {
	if details == nil || strings.TrimSpace(parentID) == "" || payload == nil {
		return nil, models.NewSDKError("identification details, parent receipt ID and credit note are required", models.ErrorCodeValidation, 400, nil)
	}
	data, err := payloadJSON(payload)
	if err != nil {
		return nil, err
	}
	if !json.Valid(data) || strings.TrimSpace(string(data)) == "null" {
		return nil, models.NewSDKError("invalid credit-note JSON", models.ErrorCodeValidation, 400, nil)
	}
	m, err := s.matchingService.MatchCustomerWithAPIKey(ctx, details)
	if err != nil {
		return nil, err
	}
	if !models.Deref(m.RouteFound) {
		return nil, models.NewSDKError("no owner-device route found", models.ErrorCodeCustomerNotFound, 404, nil)
	}
	if strings.TrimSpace(models.Deref(m.MatchId)) == "" {
		return nil, models.NewSDKError("missing match ID", models.ErrorCodeValidation, 400, nil)
	}
	body, err := document.WithSupplierParty(data, m.SupplierParty)
	if err != nil {
		return nil, err
	}
	deliveries, err := s.encryptionService.EncryptForDevices(string(body), models.Deref(m.Recipients))
	if err != nil {
		return nil, err
	}
	response, err := s.apiClient.SubmitEncryptedCreditNote(ctx, &models.EncryptedCreditNoteEnvelope{MatchId: *m.MatchId, ParentCheqiReceiptId: parentID, StoreId: storeID, DeviceDeliveries: deliveries})
	if err != nil {
		return nil, err
	}
	return &IssueResult{*response, parentID}, nil
}

// PrepareDownload encrypts the merchant references inside the credit-note document.
func (s *Service) PrepareDownload(payload any, baseURL string) (*download.PreparedReceiptDownload, error) {
	data, err := payloadJSON(payload)
	if err != nil {
		return nil, err
	}
	var root map[string]json.RawMessage
	if err = json.Unmarshal(data, &root); err != nil {
		return nil, err
	}
	body := root
	if nested, ok := root["creditNoteTemplateRequest"]; ok {
		body = nil
		if err = json.Unmarshal(nested, &body); err != nil {
			return nil, err
		}
	}
	for _, key := range []string{"documentNumber", "originatorDocumentReference"} {
		var id string
		if json.Unmarshal(body[key], &id) != nil || strings.TrimSpace(id) == "" {
			return nil, models.NewSDKError(key+" is required", models.ErrorCodeValidation, 400, nil)
		}
	}
	var taxes *bool
	if json.Unmarshal(root["taxesApplied"], &taxes) != nil || taxes == nil {
		return nil, models.NewSDKError("taxesApplied must be a boolean", models.ErrorCodeValidation, 400, nil)
	}
	body["taxesApplied"] = root["taxesApplied"]
	data, err = json.Marshal(body)
	if err != nil {
		return nil, err
	}
	if baseURL == "" {
		baseURL = s.apiClient.Config().ReceiptDownloadBaseURL()
	}
	docs := map[string]models.ReceiptEnvelopeDocument{"CREDIT_NOTE_PAYLOAD": {MediaType: models.Applicationjson, Content: string(data)}}
	return (download.Service{}).Prepare(baseURL, "credit-note-payload-v1", docs, nil)
}
