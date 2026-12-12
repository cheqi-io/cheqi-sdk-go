package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/cheqi-io/cheqi-sdk-go/config"
	"github.com/cheqi-io/cheqi-sdk-go/internal/sdklog"
	"github.com/cheqi-io/cheqi-sdk-go/models"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

const userAgent = "CheqiSDK-Go/0.3.0"

// Endpoint paths for the Cheqi API.
const (
	TemplateEndpoint            = "/receipt/template"
	CustomerMatchEndpoint       = "/recipient/resolve"
	EncryptedReceiptEndpoint    = "/receipt/encrypted"
	EncryptedCreditNoteEndpoint = "/credit-note/encrypted"
	CreditNoteTemplateEndpoint  = "/credit-note/template"
	EmailReceiptEndpoint        = "/receipt/email"
)

// Client handles HTTP communication with the Cheqi API.
type Client struct {
	config     *config.Config
	httpClient *http.Client
}

func (c *Client) Config() *config.Config {
	return c.config
}

// NewClient creates a new API client.
func NewClient(cfg *config.Config) *Client {
	transport := &http.Transport{
		MaxIdleConns:       10,
		IdleConnTimeout:    5 * time.Minute,
		DisableCompression: false,
	}

	httpClient := &http.Client{
		Timeout:   time.Duration(cfg.TimeoutSeconds()) * time.Second,
		Transport: transport,
	}

	if cfg.HTTPClient() != nil {
		clientCopy := *cfg.HTTPClient()
		clientCopy.Timeout = httpClient.Timeout
		httpClient = &clientCopy
	}
	return &Client{
		config:     cfg,
		httpClient: httpClient,
	}
}

// GenerateReceiptTemplate generates a receipt template using an access token.
func (c *Client) GenerateReceiptTemplate(ctx context.Context, request *models.ReceiptTemplateGenerationRequest, accessToken string) (*models.ReceiptTemplateResponse, error) {
	if accessToken == "" {
		return nil, models.NewAPIError("Access token is required for template generation", 400, models.ErrorCodeInvalidRequest, nil)
	}

	var result models.ReceiptTemplateResponse
	if err := c.postJSON(ctx, TemplateEndpoint, request, &result, accessToken); err != nil {
		return nil, err
	}
	return &result, nil
}

// GenerateReceiptTemplateWithAPIKey generates a receipt template using the configured API key.
func (c *Client) GenerateReceiptTemplateWithAPIKey(ctx context.Context, request *models.ReceiptTemplateGenerationRequest) (*models.ReceiptTemplateResponse, error) {
	var result models.ReceiptTemplateResponse
	if err := c.postJSONWithAPIKey(ctx, TemplateEndpoint, request, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GenerateCreditNoteTemplate generates a credit note template.
func (c *Client) GenerateCreditNoteTemplate(ctx context.Context, request *models.CreditNoteTemplateGenerationRequest, accessToken string) (*models.CreditNoteTemplateResponse, error) {
	if accessToken == "" {
		return nil, models.NewAPIError("Access token is required", 400, models.ErrorCodeInvalidRequest, nil)
	}

	var result models.CreditNoteTemplateResponse
	if err := c.postJSON(ctx, CreditNoteTemplateEndpoint, request, &result, accessToken); err != nil {
		return nil, err
	}
	return &result, nil
}

// GenerateCreditNoteTemplateWithAPIKey generates a credit note template using the API key.
func (c *Client) GenerateCreditNoteTemplateWithAPIKey(ctx context.Context, request *models.CreditNoteTemplateGenerationRequest) (*models.CreditNoteTemplateResponse, error) {
	var result models.CreditNoteTemplateResponse
	if err := c.postJSONWithAPIKey(ctx, CreditNoteTemplateEndpoint, request, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// MatchCustomer matches a customer using payment identifiers with an access token.
func (c *Client) MatchCustomer(ctx context.Context, request *models.IdentificationDetails, accessToken string) (*models.RecipientResolutionResponse, error) {
	if accessToken == "" {
		return nil, models.NewAPIError("Access token is required for customer matching", 400, models.ErrorCodeInvalidRequest, nil)
	}
	if request == nil {
		return nil, models.NewAPIError("IdentificationDetails is required", 400, models.ErrorCodeInvalidRequest, nil)
	}

	var result models.RecipientResolutionResponse
	if err := c.postJSON(ctx, CustomerMatchEndpoint, request, &result, accessToken); err != nil {
		return nil, err
	}
	sdklog.Printf(c.config.Logger(), "cheqi sdk: customer match completed routeFound=%t", models.Deref(result.RouteFound))
	return &result, nil
}

// MatchCustomerWithAPIKey matches a customer using the configured API key.
func (c *Client) MatchCustomerWithAPIKey(ctx context.Context, request *models.IdentificationDetails) (*models.RecipientResolutionResponse, error) {
	if request == nil {
		return nil, models.NewAPIError("IdentificationDetails is required", 400, models.ErrorCodeInvalidRequest, nil)
	}

	var result models.RecipientResolutionResponse
	if err := c.postJSONWithAPIKey(ctx, CustomerMatchEndpoint, request, &result); err != nil {
		return nil, err
	}
	sdklog.Printf(c.config.Logger(), "cheqi sdk: customer match completed routeFound=%t", models.Deref(result.RouteFound))
	return &result, nil
}

// SendEncryptedReceipts sends encrypted receipts with an access token.
func (c *Client) SendEncryptedReceipts(ctx context.Context, matchID string, encryptedReceipts []models.EncryptedReceiptRequest, templateHash, accessToken string) (*models.ReceiptCreatedResponse, error) {
	if accessToken == "" {
		return nil, models.NewAPIError("Access token is required", 400, models.ErrorCodeInvalidRequest, nil)
	}
	if strings.TrimSpace(matchID) == "" {
		return nil, models.NewAPIError("Match ID is required", 400, models.ErrorCodeInvalidRequest, nil)
	}
	if len(encryptedReceipts) == 0 {
		return nil, models.NewAPIError("Encrypted receipts cannot be empty", 400, models.ErrorCodeInvalidRequest, nil)
	}
	if strings.TrimSpace(templateHash) == "" {
		return nil, models.NewAPIError("Template hash is required", 400, models.ErrorCodeInvalidRequest, nil)
	}

	request := &models.EncryptedReceiptsRequest{
		MatchId:                  matchID,
		EncryptedReceiptRequests: encryptedReceipts,
		TemplateHash:             templateHash,
	}

	var result models.ReceiptCreatedResponse
	if err := c.postJSON(ctx, EncryptedReceiptEndpoint, request, &result, accessToken); err != nil {
		return nil, err
	}
	return &result, nil
}

// SendEncryptedReceiptsWithAPIKey sends encrypted receipts using the API key.
func (c *Client) SendEncryptedReceiptsWithAPIKey(ctx context.Context, matchID string, encryptedReceipts []models.EncryptedReceiptRequest, templateHash string) (*models.ReceiptCreatedResponse, error) {
	if strings.TrimSpace(matchID) == "" {
		return nil, models.NewAPIError("Match ID is required", 400, models.ErrorCodeInvalidRequest, nil)
	}
	if len(encryptedReceipts) == 0 {
		return nil, models.NewAPIError("Encrypted receipts cannot be empty", 400, models.ErrorCodeInvalidRequest, nil)
	}
	if strings.TrimSpace(templateHash) == "" {
		return nil, models.NewAPIError("Template hash is required", 400, models.ErrorCodeInvalidRequest, nil)
	}

	request := &models.EncryptedReceiptsRequest{
		MatchId:                  matchID,
		EncryptedReceiptRequests: encryptedReceipts,
		TemplateHash:             templateHash,
	}

	var result models.ReceiptCreatedResponse
	if err := c.postJSONWithAPIKey(ctx, EncryptedReceiptEndpoint, request, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SendEncryptedCreditNotes sends encrypted credit notes with an access token.
func (c *Client) SendEncryptedCreditNotes(ctx context.Context, matchID, parentCheqiReceiptID string, encryptedCreditNotes []models.EncryptedCreditNote, templateHash, accessToken string) (*models.CreditNoteCreatedResponse, error) {
	if accessToken == "" {
		return nil, models.NewAPIError("Access token is required", 400, models.ErrorCodeInvalidRequest, nil)
	}
	if strings.TrimSpace(matchID) == "" {
		return nil, models.NewAPIError("Match ID is required", 400, models.ErrorCodeInvalidRequest, nil)
	}
	if strings.TrimSpace(parentCheqiReceiptID) == "" {
		return nil, models.NewAPIError("Parent Cheqi receipt ID is required", 400, models.ErrorCodeInvalidRequest, nil)
	}
	if len(encryptedCreditNotes) == 0 {
		return nil, models.NewAPIError("Encrypted credit notes cannot be empty", 400, models.ErrorCodeInvalidRequest, nil)
	}
	if strings.TrimSpace(templateHash) == "" {
		return nil, models.NewAPIError("Template hash is required", 400, models.ErrorCodeInvalidRequest, nil)
	}

	request := &models.EncryptedCreditNotesRequest{
		MatchId:              matchID,
		ParentCheqiReceiptId: parentCheqiReceiptID,
		EncryptedCreditNotes: encryptedCreditNotes,
		TemplateHash:         templateHash,
	}

	var result models.CreditNoteCreatedResponse
	if err := c.postJSON(ctx, EncryptedCreditNoteEndpoint, request, &result, accessToken); err != nil {
		return nil, err
	}
	return &result, nil
}

// SendEncryptedCreditNotesWithAPIKey sends encrypted credit notes using the API key.
func (c *Client) SendEncryptedCreditNotesWithAPIKey(ctx context.Context, matchID, parentCheqiReceiptID string, encryptedCreditNotes []models.EncryptedCreditNote, templateHash string) (*models.CreditNoteCreatedResponse, error) {
	if strings.TrimSpace(matchID) == "" {
		return nil, models.NewAPIError("Match ID is required", 400, models.ErrorCodeInvalidRequest, nil)
	}
	if strings.TrimSpace(parentCheqiReceiptID) == "" {
		return nil, models.NewAPIError("Parent Cheqi receipt ID is required", 400, models.ErrorCodeInvalidRequest, nil)
	}
	if len(encryptedCreditNotes) == 0 {
		return nil, models.NewAPIError("Encrypted credit notes cannot be empty", 400, models.ErrorCodeInvalidRequest, nil)
	}
	if strings.TrimSpace(templateHash) == "" {
		return nil, models.NewAPIError("Template hash is required", 400, models.ErrorCodeInvalidRequest, nil)
	}

	request := &models.EncryptedCreditNotesRequest{
		MatchId:              matchID,
		ParentCheqiReceiptId: parentCheqiReceiptID,
		EncryptedCreditNotes: encryptedCreditNotes,
		TemplateHash:         templateHash,
	}

	var result models.CreditNoteCreatedResponse
	if err := c.postJSONWithAPIKey(ctx, EncryptedCreditNoteEndpoint, request, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SendReceiptViaEmail sends a receipt via email using the API key.
func (c *Client) SendReceiptViaEmail(ctx context.Context, customerEmail string, cheqiReceipt models.CheqiReceipt) error {
	if strings.TrimSpace(customerEmail) == "" {
		return models.NewAPIError("Customer email is required", 400, models.ErrorCodeInvalidRequest, nil)
	}
	request := &models.EmailReceiptRequest{
		CustomerEmail: customerEmail,
		CheqiReceipt:  cheqiReceipt,
	}
	return c.postJSONWithAPIKey(ctx, EmailReceiptEndpoint, request, nil)
}

// SendReceiptViaEmailWithToken sends a receipt via email using an access token.
func (c *Client) SendReceiptViaEmailWithToken(ctx context.Context, customerEmail string, cheqiReceipt models.CheqiReceipt, accessToken string) error {
	if strings.TrimSpace(accessToken) == "" {
		return models.NewAPIError("Access token is required", 400, models.ErrorCodeInvalidRequest, nil)
	}
	if strings.TrimSpace(customerEmail) == "" {
		return models.NewAPIError("Customer email is required", 400, models.ErrorCodeInvalidRequest, nil)
	}
	request := &models.EmailReceiptRequest{
		CustomerEmail: customerEmail,
		CheqiReceipt:  cheqiReceipt,
	}
	return c.postJSON(ctx, EmailReceiptEndpoint, request, nil, accessToken)
}

// CreateStore creates a store for a company using an access token.
func (c *Client) CreateStore(ctx context.Context, companyID openapi_types.UUID, request *models.CreateStoreRequest, accessToken string) (*models.StoreDTO, error) {
	if request == nil {
		return nil, models.NewAPIError("Store request is required", 400, models.ErrorCodeInvalidRequest, nil)
	}

	var result models.StoreDTO
	if err := c.postJSON(ctx, companyStoresPath(companyID), request, &result, accessToken); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetStores lists stores for a company using an access token.
func (c *Client) GetStores(ctx context.Context, companyID openapi_types.UUID, activeOnly *bool, accessToken string) ([]models.StoreDTO, error) {
	path := companyStoresPath(companyID)
	if activeOnly != nil && *activeOnly {
		path += "?active=true"
	}

	var result []models.StoreDTO
	if err := c.getJSON(ctx, path, &result, accessToken); err != nil {
		return nil, err
	}
	return result, nil
}

// GetStore retrieves a single store using an access token.
func (c *Client) GetStore(ctx context.Context, companyID, storeID openapi_types.UUID, accessToken string) (*models.StoreDTO, error) {
	var result models.StoreDTO
	if err := c.getJSON(ctx, companyStorePath(companyID, storeID), &result, accessToken); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateStore updates a store using an access token.
func (c *Client) UpdateStore(ctx context.Context, companyID, storeID openapi_types.UUID, request *models.UpdateStoreRequest, accessToken string) (*models.StoreDTO, error) {
	if request == nil {
		return nil, models.NewAPIError("Store request is required", 400, models.ErrorCodeInvalidRequest, nil)
	}

	var result models.StoreDTO
	if err := c.putJSON(ctx, companyStorePath(companyID, storeID), request, &result, accessToken); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteStore deletes a store using an access token.
func (c *Client) DeleteStore(ctx context.Context, companyID, storeID openapi_types.UUID, accessToken string) error {
	return c.deleteJSON(ctx, companyStorePath(companyID, storeID), accessToken)
}

// ActivateStore activates a store using an access token.
func (c *Client) ActivateStore(ctx context.Context, companyID, storeID openapi_types.UUID, accessToken string) error {
	return c.patchJSON(ctx, companyStorePath(companyID, storeID)+"/activate", nil, nil, accessToken)
}

// DeactivateStore deactivates a store using an access token.
func (c *Client) DeactivateStore(ctx context.Context, companyID, storeID openapi_types.UUID, accessToken string) error {
	return c.patchJSON(ctx, companyStorePath(companyID, storeID)+"/deactivate", nil, nil, accessToken)
}

// postJSON sends a POST request with JSON body and deserializes the response.
func (c *Client) postJSON(ctx context.Context, path string, body, result interface{}, accessToken string) error {
	return c.doRequest(ctx, http.MethodPost, path, body, result, accessToken)
}

// postJSONWithAPIKey sends a POST request using the configured API key.
func (c *Client) postJSONWithAPIKey(ctx context.Context, path string, body, result interface{}) error {
	return c.doRequest(ctx, http.MethodPost, path, body, result, c.config.APIKey())
}

// getJSON sends a GET request and deserializes the response.
func (c *Client) getJSON(ctx context.Context, path string, result interface{}, accessToken string) error {
	return c.doRequest(ctx, http.MethodGet, path, nil, result, accessToken)
}

// putJSON sends a PUT request with JSON body.
func (c *Client) putJSON(ctx context.Context, path string, body, result interface{}, accessToken string) error {
	return c.doRequest(ctx, http.MethodPut, path, body, result, accessToken)
}

// patchJSON sends a PATCH request with an optional JSON body.
func (c *Client) patchJSON(ctx context.Context, path string, body, result interface{}, accessToken string) error {
	return c.doRequest(ctx, http.MethodPatch, path, body, result, accessToken)
}

// deleteJSON sends a DELETE request.
func (c *Client) deleteJSON(ctx context.Context, path string, accessToken string) error {
	return c.doRequest(ctx, http.MethodDelete, path, nil, nil, accessToken)
}

// doRequest performs the HTTP request with retry logic.
func (c *Client) doRequest(ctx context.Context, method, path string, body, result interface{}, bearerToken string) error {
	options, _ := ctx.Value(optionsKey{}).(RequestOptions)
	if options.Timeout < 0 || (options.MaxRetries != nil && *options.MaxRetries < 0) {
		return invalidRequest("timeout and retries must be nonnegative")
	}
	client := *c.httpClient
	if options.Timeout > 0 {
		client.Timeout = options.Timeout
	}
	if path != "/oauth2/token" {
		if options.AccessToken != "" {
			bearerToken = options.AccessToken
		}
		if bearerToken == "" {
			bearerToken = c.config.APIKey()
		}
		if strings.TrimSpace(bearerToken) == "" {
			return models.NewAPIError("a bearer credential is required", 0, models.ErrorCodeAuthFailed, nil)
		}
	}
	var data []byte
	var err error
	if body != nil {
		data, err = json.Marshal(body)
		if err != nil {
			return models.NewAPIError("invalid request body", 0, models.ErrorCodeInvalidRequest, err)
		}
	}
	retries := 0
	if path == CustomerMatchEndpoint || strings.HasPrefix(path, "/recipient/matches/") {
		retries = c.config.MaxRetries()
		if options.MaxRetries != nil {
			retries = *options.MaxRetries
		}
	}
	var delay time.Duration
	for attempt := 0; ; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
		}
		req, err := http.NewRequestWithContext(ctx, method, c.buildURL(path), bytes.NewReader(data))
		if err != nil {
			return models.NewAPIError("invalid request URL", 0, models.ErrorCodeInvalidRequest, err)
		}
		if path != "/oauth2/token" {
			req.Header.Set("Authorization", "Bearer "+bearerToken)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", userAgent)
		sdklog.Printf(c.config.Logger(), "cheqi sdk: sending request method=%s path=%s attempt=%d", method, path, attempt)
		resp, err := client.Do(req)
		delay = retryDelay(attempt, 0)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if attempt < retries {
				continue
			}
			return models.NewAPIError("Cheqi could not be reached", 0, models.ErrorCodeNetworkError, err)
		}
		response, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		correlation := resp.Header.Get("X-Correlation-ID")
		sdklog.Printf(c.config.Logger(), "cheqi sdk: request completed method=%s path=%s status=%d", method, path, resp.StatusCode)
		if readErr != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if attempt < retries {
				continue
			}
			return &models.APIError{Message: "incomplete response", HTTPStatus: resp.StatusCode, ErrorCode: models.ErrorCodeNetworkError, CorrelationID: correlation, Cause: readErr, Retryable: true}
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return decodeResponse(response, result, resp.StatusCode, correlation)
		}
		apiErr := responseError(resp.StatusCode, correlation, response)
		if !apiErr.Retryable || attempt >= retries {
			return apiErr
		}
		delay = retryDelay(attempt, resp.StatusCode)
		if sec, err := strconv.ParseInt(resp.Header.Get("Retry-After"), 10, 32); err == nil && sec >= 0 {
			delay = time.Duration(sec) * time.Second
		}
	}
}

func decodeResponse(response []byte, result any, status int, correlation string) error {
	if result == nil {
		return nil
	}
	if len(bytes.TrimSpace(response)) == 0 {
		switch result.(type) {
		case *[]models.StoreDTO, *[]models.DestinationResponse, *[]models.WebhookReceiptEnvelope:
			response = []byte("[]")
		}
	}
	if bytes.Equal(bytes.TrimSpace(response), []byte("null")) {
		return &models.APIError{Message: "null response", ErrorCode: "INVALID_RESPONSE", HTTPStatus: status, CorrelationID: correlation}
	}
	if err := json.Unmarshal(response, result); err != nil {
		return &models.APIError{Message: "invalid JSON response", ErrorCode: "INVALID_RESPONSE", HTTPStatus: status, CorrelationID: correlation, Cause: err}
	}
	return nil
}

func responseError(status int, correlation string, body []byte) *models.APIError {
	apiErr := models.NewAPIError(fmt.Sprintf("Cheqi returned HTTP %d", status), status, models.ErrorCodeInvalidRequest, nil)
	apiErr.CorrelationID = correlation
	switch status {
	case 401:
		apiErr.ErrorCode = models.ErrorCodeAuthFailed
	case 403:
		apiErr.ErrorCode = "AUTHORIZATION_FAILED"
	case 408:
		apiErr.ErrorCode = "TIMEOUT_ERROR"
	case 429:
		apiErr.ErrorCode = "RATE_LIMIT_EXCEEDED"
	case 500, 502, 503, 504:
		apiErr.ErrorCode = "SERVER_ERROR"
	case 400:
		apiErr.ErrorCode = models.ErrorCodeInvalidRequest
	default:
		apiErr.ErrorCode = models.ErrorCodeUnknown
	}
	if status != 401 && status != 403 {
		var detail struct {
			Message     string
			Error       string
			Description string `json:"error_description"`
		}
		if json.Unmarshal(body, &detail) == nil {
			for _, message := range []string{detail.Message, detail.Error, detail.Description} {
				if message != "" {
					apiErr.Message = message
					break
				}
			}
		}
	}
	return apiErr
}

func (c *Client) buildURL(path string) string {
	base := c.config.APIEndpoint()
	if strings.HasSuffix(base, "/") && strings.HasPrefix(path, "/") {
		return base + path[1:]
	}
	if !strings.HasSuffix(base, "/") && !strings.HasPrefix(path, "/") {
		return base + "/" + path
	}
	return base + path
}

func retryDelay(attempt, status int) time.Duration {
	base := time.Second
	if status == http.StatusTooManyRequests {
		base = 5 * time.Second
	}
	exponential := base << min(6, attempt)
	return min(30*time.Second, time.Duration(float64(exponential)*(0.75+0.5*rand.Float64())))
}

func companyStoresPath(companyID openapi_types.UUID) string {
	return "/company/" + url.PathEscape(companyID.String()) + "/stores"
}

func companyStorePath(companyID, storeID openapi_types.UUID) string {
	return companyStoresPath(companyID) + "/" + url.PathEscape(storeID.String())
}
