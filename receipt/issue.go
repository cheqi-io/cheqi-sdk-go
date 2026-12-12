package receipt

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/cheqi-io/cheqi-sdk-go/download"
	"github.com/cheqi-io/cheqi-sdk-go/internal/document"
	"github.com/cheqi-io/cheqi-sdk-go/models"
	"github.com/cheqi-io/cheqi-sdk-go/utils"
	"github.com/cheqi-io/cheqi-sdk-go/validation"
	"github.com/google/uuid"
)

type IssueState string

const (
	DigitalSubmitted IssueState = "DIGITAL_SUBMITTED"
	DigitalPending   IssueState = "DIGITAL_PENDING"
	DigitalExpired   IssueState = "DIGITAL_EXPIRED"
	DownloadFallback IssueState = "DOWNLOAD_FALLBACK"
	EmailFallback    IssueState = "EMAIL_FALLBACK"
)

type ReceiptResult struct {
	State                    IssueState                                          `json:"state"`
	DeliveryRouteType        models.RecipientResolutionResponseDeliveryRouteType `json:"deliveryRouteType"`
	CheqiReceiptID           string                                              `json:"cheqiReceiptId,omitempty"`
	MatchID                  string                                              `json:"matchId,omitempty"`
	Status                   *models.ReceiptSubmissionResponseStatus             `json:"status,omitempty"`
	CreatedAt                *time.Time                                          `json:"createdAt,omitempty"`
	ExpiresAt                *time.Time                                          `json:"expiresAt,omitempty"`
	Submission               *models.ReceiptSubmissionResponse                   `json:"submission,omitempty"`
	PreparedDownload         *download.PreparedReceiptDownload                   `json:"preparedDownload,omitempty"`
	DownloadURL              string                                              `json:"downloadUrl,omitempty"`
	Retryable                bool                                                `json:"retryable"`
	RetryAfterSeconds        *int32                                              `json:"retryAfterSeconds,omitempty"`
	DownloadEnvelopeRequired bool                                                `json:"downloadEnvelopeRequired"`
	EmailReceiptRequired     bool                                                `json:"emailReceiptRequired"`
}

func (r *ReceiptResult) IsAccepted() bool {
	return r != nil && strings.TrimSpace(r.CheqiReceiptID) != ""
}
func invalid(message string) error {
	return models.NewSDKError(message, models.ErrorCodeValidation, 400, nil)
}
func (s *Service) Validate(ctx context.Context, payload *models.ReceiptPayload) (*models.InvoiceValidationReport, error) {
	return validation.Validate(ctx, payload)
}
func (s *Service) GetMatch(ctx context.Context, id string) (*models.MatchStatusResponse, error) {
	return s.apiClient.GetMatch(ctx, id)
}
func (s *Service) SubmitEncryptedReceipt(ctx context.Context, envelope *models.EncryptedReceiptEnvelope) (*models.ReceiptSubmissionResponse, error) {
	return s.apiClient.SubmitEncryptedReceipt(ctx, envelope)
}

// IssueReceipt validates once, resolves the delivery route and encrypts the validated snapshot.
func (s *Service) IssueReceipt(ctx context.Context, details *models.IdentificationDetails, payload *models.ReceiptPayload, storeID *uuid.UUID) (*ReceiptResult, error) {
	if details == nil {
		return nil, invalid("identification details are required")
	}
	data, err := validation.RequireValidJSON(ctx, payload)
	if err != nil {
		return nil, err
	}
	match, err := s.matchingService.MatchCustomerWithAPIKey(ctx, details)
	if err != nil {
		if !recoverable(err) {
			return nil, err
		}
		return s.preparedResult(data, nil)
	}
	route, err := resolvedRoute(match)
	if err != nil {
		return nil, err
	}
	id := models.Deref(match.MatchId)
	switch route {
	case "EMAIL_FALLBACK":
		return &ReceiptResult{State: EmailFallback, DeliveryRouteType: route, MatchID: id, ExpiresAt: match.ExpiresAt, EmailReceiptRequired: true}, nil
	case "DOWNLOAD_FALLBACK":
		if details.PaymentType == nil {
			return &ReceiptResult{State: DownloadFallback, DeliveryRouteType: route, MatchID: id, ExpiresAt: match.ExpiresAt, DownloadEnvelopeRequired: true}, nil
		}
		return s.deliverDownload(ctx, id, data, details)
	}
	result, err := s.submitDigital(ctx, id, match.Recipients, match.SupplierParty, data, storeID)
	if err != nil {
		return s.digitalFailure(id, err, data)
	}
	return result, nil
}

func resolvedRoute(m *models.RecipientResolutionResponse) (models.RecipientResolutionResponseDeliveryRouteType, error) {
	if m == nil || !models.Deref(m.RouteFound) {
		return "", models.NewSDKError("no delivery route found", models.ErrorCodeCustomerNotFound, 404, nil)
	}
	if strings.TrimSpace(models.Deref(m.MatchId)) == "" {
		return "", invalid("missing match ID")
	}
	if m.DeliveryRouteType != nil && m.DeliveryRouteType.Valid() {
		return *m.DeliveryRouteType, nil
	}
	if m.DeliveryRouteType == nil && len(models.Deref(m.Recipients)) > 0 {
		return "DIGITAL", nil
	}
	return "", invalid("invalid delivery route")
}

func recoverable(err error) bool {
	var api *models.APIError
	return errors.As(err, &api) && (api.Retryable || (api.HTTPStatus == 0 && api.ErrorCode == models.ErrorCodeNetworkError))
}
func (s *Service) digitalFailure(id string, err error, data []byte) (*ReceiptResult, error) {
	var api *models.APIError
	if !errors.As(err, &api) {
		return nil, err
	}
	if api.HTTPStatus == 410 {
		return &ReceiptResult{State: DigitalExpired, DeliveryRouteType: "DIGITAL", MatchID: id}, nil
	}
	if !recoverable(err) && !(api.ErrorCode == "INVALID_RESPONSE" && (api.HTTPStatus == 0 || api.HTTPStatus/100 == 2)) {
		return nil, err
	}
	r := &ReceiptResult{State: DigitalPending, DeliveryRouteType: "DIGITAL", MatchID: id, Retryable: true, RetryAfterSeconds: api.RetryAfterSeconds}
	if data != nil {
		fallback, err := s.prepareDownload(data, nil)
		if err != nil {
			return nil, err
		}
		r.PreparedDownload = fallback
		r.DownloadURL = fallback.DownloadURL
	}
	return r, nil
}
func accepted(id string, r *models.ReceiptSubmissionResponse) (*ReceiptResult, error) {
	if r == nil || models.Deref(r.MatchId) != id || strings.TrimSpace(models.Deref(r.CheqiReceiptId)) == "" {
		return nil, invalid("invalid original submission")
	}
	return &ReceiptResult{State: DigitalSubmitted, DeliveryRouteType: "DIGITAL", CheqiReceiptID: *r.CheqiReceiptId, MatchID: id, Submission: r, Status: r.Status, CreatedAt: r.CreatedAt}, nil
}
func (s *Service) submitDigital(ctx context.Context, id string, recipients *[]models.MatchedRecipient, supplier *models.ReceiptSupplierParty, data []byte, storeID *uuid.UUID) (*ReceiptResult, error) {
	envelope, err := s.envelope(id, recipients, supplier, data, storeID)
	if err != nil {
		return nil, err
	}
	response, err := s.SubmitEncryptedReceipt(ctx, envelope)
	if err != nil {
		return nil, err
	}
	return accepted(id, response)
}
func (s *Service) envelope(id string, recipients *[]models.MatchedRecipient, supplier *models.ReceiptSupplierParty, data []byte, storeID *uuid.UUID) (*models.EncryptedReceiptEnvelope, error) {
	if strings.TrimSpace(id) == "" {
		return nil, invalid("match ID is required")
	}
	body, err := document.WithSupplierParty(data, supplier)
	if err != nil {
		return nil, err
	}
	deliveries, err := s.encryptionService.EncryptForDevices(string(body), models.Deref(recipients))
	if err != nil {
		return nil, err
	}
	return &models.EncryptedReceiptEnvelope{MatchId: id, StoreId: storeID, DeviceDeliveries: deliveries}, nil
}
func (s *Service) GenerateEncryptedReceiptEnvelope(ctx context.Context, m *models.RecipientResolutionResponse, p *models.ReceiptPayload, storeID *uuid.UUID) (*models.EncryptedReceiptEnvelope, error) {
	route, err := resolvedRoute(m)
	if err != nil {
		return nil, err
	}
	if route != "DIGITAL" {
		return nil, invalid("digital match is required")
	}
	data, err := validation.RequireValidJSON(ctx, p)
	if err != nil {
		return nil, err
	}
	return s.envelope(*m.MatchId, m.Recipients, m.SupplierParty, data, storeID)
}
func (s *Service) GenerateEncryptedReceiptEnvelopeFromMatch(ctx context.Context, m *models.MatchStatusResponse, p *models.ReceiptPayload, storeID *uuid.UUID) (*models.EncryptedReceiptEnvelope, error) {
	if m == nil || models.Deref(m.State) != "MATCHED" || models.Deref(m.Route) != "DIGITAL" {
		return nil, invalid("unsubmitted digital match is required")
	}
	data, err := validation.RequireValidJSON(ctx, p)
	if err != nil {
		return nil, err
	}
	return s.envelope(models.Deref(m.MatchId), m.Recipients, m.SupplierParty, data, storeID)
}

// ResumeReceipt recovers by opaque match ID without matching the customer again.
func (s *Service) ResumeReceipt(ctx context.Context, id string, p *models.ReceiptPayload, storeID *uuid.UUID) (*ReceiptResult, error) {
	if strings.TrimSpace(id) == "" {
		return nil, invalid("match ID is required")
	}
	data, err := validation.RequireValidJSON(ctx, p)
	if err != nil {
		return nil, err
	}
	m, err := s.GetMatch(ctx, id)
	if err != nil {
		return s.digitalFailure(id, err, nil)
	}
	if models.Deref(m.MatchId) != id {
		return nil, invalid("unexpected match ID")
	}
	switch models.Deref(m.State) {
	case "EXPIRED":
		return &ReceiptResult{State: DigitalExpired, DeliveryRouteType: "DIGITAL", MatchID: id}, nil
	case "IN_PROGRESS":
		return &ReceiptResult{State: DigitalPending, DeliveryRouteType: "DIGITAL", MatchID: id, Retryable: true, RetryAfterSeconds: m.RetryAfterSeconds}, nil
	case "SUBMITTED":
		return accepted(id, m.Submission)
	case "MATCHED":
		if models.Deref(m.Route) != "DIGITAL" {
			return nil, invalid("digital match is required")
		}
		result, err := s.submitDigital(ctx, id, m.Recipients, m.SupplierParty, data, storeID)
		if err != nil {
			return s.digitalFailure(id, err, nil)
		}
		return result, nil
	default:
		return nil, invalid("unknown match state")
	}
}
func (s *Service) IssueDownloadReceipt(ctx context.Context, details *models.IdentificationDetails, p *models.ReceiptPayload) (*ReceiptResult, error) {
	if details == nil || details.PaymentType == nil {
		return nil, invalid("payment type is required")
	}
	data, err := validation.RequireValidJSON(ctx, p)
	if err != nil {
		return nil, err
	}
	return s.deliverDownload(ctx, "", data, details)
}
func (s *Service) prepareDownload(data []byte, details *models.IdentificationDetails) (*download.PreparedReceiptDownload, error) {
	docs := map[string]models.ReceiptEnvelopeDocument{"RECEIPT_PAYLOAD": {MediaType: models.Applicationjson, Content: string(data)}}
	if details != nil {
		b, err := json.Marshal(details)
		if err != nil {
			return nil, err
		}
		docs["IDENTIFICATION_DETAILS"] = models.ReceiptEnvelopeDocument{MediaType: models.Applicationjson, Content: string(b)}
	}
	hash, err := utils.RFC8785Hash(string(data))
	if err != nil {
		return nil, err
	}
	return (download.Service{}).Prepare(s.apiClient.Config().ReceiptDownloadBaseURL(), "receipt-payload-v1", docs, &hash)
}
func (s *Service) preparedResult(data []byte, details *models.IdentificationDetails) (*ReceiptResult, error) {
	d, err := s.prepareDownload(data, details)
	if err != nil {
		return nil, err
	}
	return &ReceiptResult{State: DownloadFallback, DeliveryRouteType: "DOWNLOAD_FALLBACK", PreparedDownload: d, DownloadURL: d.DownloadURL, Retryable: true}, nil
}
func (s *Service) deliverDownload(ctx context.Context, id string, data []byte, details *models.IdentificationDetails) (*ReceiptResult, error) {
	result, err := s.preparedResult(data, details)
	if err != nil {
		return nil, err
	}
	response, err := s.UploadPreparedDownload(ctx, result.PreparedDownload)
	if recoverable(err) {
		return result, nil
	}
	if err != nil {
		return nil, err
	}
	return downloadAccepted(id, result.DownloadURL, response), nil
}
func downloadAccepted(id, url string, r *models.ClientReceiptDownloadResponse) *ReceiptResult {
	return &ReceiptResult{State: DownloadFallback, DeliveryRouteType: "DOWNLOAD_FALLBACK", MatchID: id, DownloadURL: url, CheqiReceiptID: models.Deref(r.CheqiReceiptId), CreatedAt: r.CreatedAt, ExpiresAt: r.ExpiresAt}
}
func (s *Service) UploadPreparedDownload(ctx context.Context, d *download.PreparedReceiptDownload) (*models.ClientReceiptDownloadResponse, error) {
	if d == nil {
		return nil, invalid("prepared download is required")
	}
	return s.apiClient.UploadEncryptedDownloadReceipt(ctx, &d.UploadRequest)
}
func (s *Service) CompleteDownloadFallback(ctx context.Context, result *ReceiptResult, envelope *models.ReceiptEnvelope, hash *string) (*ReceiptResult, error) {
	if result == nil || !result.DownloadEnvelopeRequired || result.DeliveryRouteType != "DOWNLOAD_FALLBACK" {
		return nil, invalid("result must require a download envelope")
	}
	downloads := download.Service{}
	link, err := downloads.GenerateDownloadLink(s.apiClient.Config().ReceiptDownloadBaseURL())
	if err != nil {
		return nil, err
	}
	ciphertext, err := downloads.EncryptDownloadEnvelope(envelope, link.ContentKey)
	if err != nil {
		return nil, err
	}
	response, err := s.apiClient.UploadEncryptedDownloadReceipt(ctx, &models.ClientReceiptDownloadRequest{DownloadId: link.DownloadID, Ciphertext: ciphertext, TemplateHash: hash})
	if err != nil {
		return nil, err
	}
	return downloadAccepted(result.MatchID, link.URL, response), nil
}
