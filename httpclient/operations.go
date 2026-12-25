package httpclient

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/cheqi-io/cheqi-sdk-go/models"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

type RequestOptions struct {
	AccessToken string
	Timeout     time.Duration
	MaxRetries  *int
}

// String omits credentials when options are included in operational logs.
func (o RequestOptions) String() string {
	return fmt.Sprintf("RequestOptions{timeout=%v, hasAccessToken=%t}", o.Timeout, o.AccessToken != "")
}

type optionsKey struct{}

// WithRequestOptions scopes credentials and transport overrides to calls using ctx.
func WithRequestOptions(ctx context.Context, opts RequestOptions) context.Context {
	if opts.MaxRetries != nil {
		opts.MaxRetries = models.Ptr(*opts.MaxRetries)
	}
	return context.WithValue(ctx, optionsKey{}, opts)
}

func invalidRequest(message string) *models.APIError {
	return models.NewAPIError(message, 400, models.ErrorCodeInvalidRequest, nil)
}

func request[T any](ctx context.Context, c *Client, method, path string, body any) (*T, error) {
	var result T
	if err := c.doRequest(ctx, method, path, body, &result, ""); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetMatch(ctx context.Context, id string) (*models.MatchStatusResponse, error) {
	if strings.TrimSpace(id) == "" {
		return nil, invalidRequest("match ID is required")
	}
	return request[models.MatchStatusResponse](ctx, c, "GET", "/recipient/matches/"+url.PathEscape(id), nil)
}

func (c *Client) SubmitEncryptedReceipt(ctx context.Context, envelope *models.EncryptedReceiptEnvelope) (*models.ReceiptSubmissionResponse, error) {
	if envelope == nil || strings.TrimSpace(envelope.MatchId) == "" || len(envelope.DeviceDeliveries) == 0 {
		return nil, invalidRequest("match ID and device deliveries are required")
	}
	return c.submit(ctx, EncryptedReceiptEndpoint, envelope, envelope.MatchId)
}

func (c *Client) SubmitEncryptedCreditNote(ctx context.Context, envelope *models.EncryptedCreditNoteEnvelope) (*models.ReceiptSubmissionResponse, error) {
	if envelope == nil || strings.TrimSpace(envelope.MatchId) == "" || strings.TrimSpace(envelope.ParentCheqiReceiptId) == "" || len(envelope.DeviceDeliveries) == 0 {
		return nil, invalidRequest("match ID, parent receipt ID and device deliveries are required")
	}
	return c.submit(ctx, EncryptedCreditNoteEndpoint, envelope, envelope.MatchId)
}

func (c *Client) submit(ctx context.Context, path string, body any, id string) (*models.ReceiptSubmissionResponse, error) {
	var result struct {
		models.ReceiptSubmissionResponse
		State             string
		RetryAfterSeconds *int32
	}
	if err := c.doRequest(ctx, "POST", path, body, &result, ""); err != nil {
		return nil, err
	}
	if result.State == "IN_PROGRESS" {
		wait := int32(2)
		if result.RetryAfterSeconds != nil {
			wait = max(1, *result.RetryAfterSeconds)
		}
		return nil, &models.APIError{Message: "submission is in progress", ErrorCode: "SUBMISSION_IN_PROGRESS", HTTPStatus: 202, Retryable: true, RetryAfterSeconds: &wait}
	}
	if models.Deref(result.MatchId) != id || strings.TrimSpace(models.Deref(result.CheqiReceiptId)) == "" {
		return nil, models.NewAPIError("invalid receipt submission response", 0, "INVALID_RESPONSE", nil)
	}
	return &result.ReceiptSubmissionResponse, nil
}

var downloadID = regexp.MustCompile("^[A-Za-z0-9_-]{22,64}$")

func (c *Client) UploadEncryptedDownloadReceipt(ctx context.Context, r *models.ClientReceiptDownloadRequest) (*models.ClientReceiptDownloadResponse, error) {
	if r == nil || !downloadID.MatchString(r.DownloadId) || strings.TrimSpace(r.Ciphertext) == "" {
		return nil, invalidRequest("valid download ID and ciphertext are required")
	}
	return request[models.ClientReceiptDownloadResponse](ctx, c, "POST", "/receipt/download", r)
}

func (c *Client) RequestAccessToken(ctx context.Context, r *models.ClientCredentialsTokenRequest) (*models.OAuthTokenExchangeResponse, error) {
	if r == nil || strings.TrimSpace(models.Deref(r.ClientId)) == "" || strings.TrimSpace(models.Deref(r.ClientSecret)) == "" || r.GrantId == nil {
		return nil, invalidRequest("client ID, client secret and grant ID are required")
	}
	body := *r
	if body.GrantType == nil {
		body.GrantType = models.Ptr(models.ClientCredentialsTokenRequestGrantType("client_credentials"))
	}
	token, err := request[models.OAuthTokenExchangeResponse](ctx, c, "POST", "/oauth2/token", body)
	if err == nil && strings.TrimSpace(models.Deref(token.AccessToken)) == "" {
		return nil, models.NewAPIError("missing access token", 0, "INVALID_RESPONSE", nil)
	}
	return token, err
}

// ConfirmInvoicePayment records that the issuer received the full payment on the calendar date of paidAt.
func (c *Client) ConfirmInvoicePayment(ctx context.Context, cheqiReceiptID string, paidAt time.Time) error {
	if paidAt.IsZero() {
		return invalidRequest("payment date is required")
	}
	path, err := invoicePaymentPath(cheqiReceiptID)
	if err != nil {
		return err
	}
	return c.doRequest(ctx, "PUT", path, models.ConfirmInvoicePaymentRequest{PaidAt: openapi_types.Date{Time: paidAt}}, nil, "")
}

// WithdrawInvoicePayment removes an earlier payment confirmation.
func (c *Client) WithdrawInvoicePayment(ctx context.Context, cheqiReceiptID string) error {
	path, err := invoicePaymentPath(cheqiReceiptID)
	if err != nil {
		return err
	}
	return c.doRequest(ctx, "DELETE", path, nil, nil, "")
}

func invoicePaymentPath(cheqiReceiptID string) (string, error) {
	if strings.TrimSpace(cheqiReceiptID) == "" {
		return "", invalidRequest("Cheqi receipt ID is required")
	}
	return "/invoices/" + url.PathEscape(cheqiReceiptID) + "/payment", nil
}

const destinations = "/company/receipt-destinations"

func (c *Client) InviteUsers(ctx context.Context, id uuid.UUID, emails []string, resend *bool) (*models.InviteEmployeesResponse, error) {
	if id == uuid.Nil || len(emails) == 0 {
		return nil, invalidRequest("company ID and at least one email are required")
	}
	return request[models.InviteEmployeesResponse](ctx, c, "POST", "/company/"+id.String()+"/invite/employees", models.InviteEmployeeRequest{Emails: unique(emails), ResendPending: resend})
}
func unique(items []string) []string {
	seen := make(map[string]bool, len(items))
	result := make([]string, 0, len(items))
	for _, v := range items {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}
func (c *Client) ListReceiptDestinations(ctx context.Context) ([]models.DestinationResponse, error) {
	var result []models.DestinationResponse
	err := c.doRequest(ctx, "GET", destinations, nil, &result, "")
	return result, err
}
func (c *Client) RegisterReceiptDestination(ctx context.Context, r *models.RegisterRequest) (*models.RegisterResponse, error) {
	if r == nil {
		return nil, invalidRequest("registration is required")
	}
	return request[models.RegisterResponse](ctx, c, "POST", destinations, r)
}
func (c *Client) GetPendingReceipts(ctx context.Context, id uuid.UUID) ([]models.WebhookReceiptEnvelope, error) {
	var result []models.WebhookReceiptEnvelope
	err := c.doRequest(ctx, "GET", destinations+"/"+id.String()+"/receipts/queue", nil, &result, "")
	return result, err
}
func (c *Client) AcknowledgeReceipts(ctx context.Context, id uuid.UUID, receipts []string) error {
	return c.doRequest(ctx, "POST", destinations+"/"+id.String()+"/receipts/queue/acknowledge", models.AcknowledgeRequest{ReceiptIds: models.Ptr(unique(receipts))}, nil, "")
}
func (c *Client) DeactivateReceiptDestination(ctx context.Context, id uuid.UUID) error {
	return c.doRequest(ctx, "DELETE", destinations+"/"+id.String(), nil, nil, "")
}
func (c *Client) UpdateWebhookSubscriptionURL(ctx context.Context, id uuid.UUID, notificationURL string) (*models.WebhookDTO, error) {
	if strings.TrimSpace(notificationURL) == "" {
		return nil, invalidRequest("notification URL is required")
	}
	return request[models.WebhookDTO](ctx, c, "PATCH", "/webhook/subscription/"+id.String(), models.UpdateSubscriptionRequest{NotificationUrl: &notificationURL})
}
