package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/cheqi-io/cheqi-sdk-go/config"
	"github.com/cheqi-io/cheqi-sdk-go/internal/sdklog"
	"github.com/cheqi-io/cheqi-sdk-go/models"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

const userAgent = "CheqiSDK-Go/1.0"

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
	if strings.TrimSpace(accessToken) == "" {
		return nil, models.NewAPIError("Access token is required", 400, models.ErrorCodeInvalidRequest, nil)
	}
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
	if strings.TrimSpace(accessToken) == "" {
		return nil, models.NewAPIError("Access token is required", 400, models.ErrorCodeInvalidRequest, nil)
	}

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
	if strings.TrimSpace(accessToken) == "" {
		return nil, models.NewAPIError("Access token is required", 400, models.ErrorCodeInvalidRequest, nil)
	}

	var result models.StoreDTO
	if err := c.getJSON(ctx, companyStorePath(companyID, storeID), &result, accessToken); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateStore updates a store using an access token.
func (c *Client) UpdateStore(ctx context.Context, companyID, storeID openapi_types.UUID, request *models.UpdateStoreRequest, accessToken string) (*models.StoreDTO, error) {
	if strings.TrimSpace(accessToken) == "" {
		return nil, models.NewAPIError("Access token is required", 400, models.ErrorCodeInvalidRequest, nil)
	}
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
	if strings.TrimSpace(accessToken) == "" {
		return models.NewAPIError("Access token is required", 400, models.ErrorCodeInvalidRequest, nil)
	}
	return c.deleteJSON(ctx, companyStorePath(companyID, storeID), accessToken)
}

// ActivateStore activates a store using an access token.
func (c *Client) ActivateStore(ctx context.Context, companyID, storeID openapi_types.UUID, accessToken string) error {
	if strings.TrimSpace(accessToken) == "" {
		return models.NewAPIError("Access token is required", 400, models.ErrorCodeInvalidRequest, nil)
	}
	return c.patchJSON(ctx, companyStorePath(companyID, storeID)+"/activate", nil, nil, accessToken)
}

// DeactivateStore deactivates a store using an access token.
func (c *Client) DeactivateStore(ctx context.Context, companyID, storeID openapi_types.UUID, accessToken string) error {
	if strings.TrimSpace(accessToken) == "" {
		return models.NewAPIError("Access token is required", 400, models.ErrorCodeInvalidRequest, nil)
	}
	return c.patchJSON(ctx, companyStorePath(companyID, storeID)+"/deactivate", nil, nil, accessToken)
}

// postJSON sends a POST request with JSON body and deserializes the response.
func (c *Client) postJSON(ctx context.Context, path string, body, result interface{}, accessToken string) error {
	return c.doRequest(ctx, http.MethodPost, path, body, result, accessToken)
}

// postJSONWithAPIKey sends a POST request using the configured API key.
func (c *Client) postJSONWithAPIKey(ctx context.Context, path string, body, result interface{}) error {
	if c.config.APIKey() == "" {
		return &models.APIError{
			Message:   "API key is not configured",
			ErrorCode: models.ErrorCodeInvalidRequest,
		}
	}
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
	url := c.buildURL(path)

	var bodyReader io.Reader
	if body != nil {
		jsonBytes, err := json.Marshal(body)
		if err != nil {
			return models.NewAPIError("Failed to marshal request body: "+err.Error(), 0, models.ErrorCodeUnknown, err)
		}
		bodyReader = bytes.NewReader(jsonBytes)
	}

	var lastErr error
	for attempt := 0; attempt <= c.config.MaxRetries(); attempt++ {
		if attempt > 0 {
			backoff := c.calculateBackoff(attempt)
			sdklog.Printf(c.config.Logger(), "cheqi sdk: retrying request method=%s path=%s attempt=%d backoff=%s", method, path, attempt, backoff)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}

			if body != nil {
				jsonBytes, _ := json.Marshal(body)
				bodyReader = bytes.NewReader(jsonBytes)
			}
		}

		req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
		if err != nil {
			return models.NewAPIError("Failed to create request: "+err.Error(), 0, models.ErrorCodeNetworkError, err)
		}

		req.Header.Set("Authorization", "Bearer "+bearerToken)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", userAgent)

		sdklog.Printf(c.config.Logger(), "cheqi sdk: sending request method=%s path=%s attempt=%d", method, path, attempt)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = models.NewAPIError("Network error: "+err.Error(), 0, models.ErrorCodeNetworkError, err)
			sdklog.Printf(c.config.Logger(), "cheqi sdk: request failed method=%s path=%s attempt=%d category=network", method, path, attempt)
			continue
		}

		respBody, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			lastErr = models.NewAPIError("Failed to read response: "+readErr.Error(), resp.StatusCode, models.ErrorCodeNetworkError, readErr)
			continue
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			sdklog.Printf(c.config.Logger(), "cheqi sdk: request completed method=%s path=%s status=%d", method, path, resp.StatusCode)
			if result != nil && len(respBody) > 0 {
				if err := json.Unmarshal(respBody, result); err != nil {
					return models.NewAPIError("Failed to parse response: "+err.Error(), resp.StatusCode, models.ErrorCodeUnknown, err)
				}
			}
			return nil
		}

		sdklog.Printf(c.config.Logger(), "cheqi sdk: request completed method=%s path=%s status=%d", method, path, resp.StatusCode)

		if resp.StatusCode < 500 && resp.StatusCode != 429 {
			errMsg := string(respBody)
			return models.NewAPIError(
				fmt.Sprintf("API error (%d): %s", resp.StatusCode, errMsg),
				resp.StatusCode,
				models.ErrorCodeInvalidRequest,
				nil,
			)
		}

		lastErr = models.NewAPIError(
			fmt.Sprintf("API error (%d): %s", resp.StatusCode, string(respBody)),
			resp.StatusCode,
			models.ErrorCodeNetworkError,
			nil,
		)
	}

	return lastErr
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

func (c *Client) calculateBackoff(attempt int) time.Duration {
	base := time.Duration(math.Pow(2, float64(attempt))) * time.Second
	jitter := time.Duration(rand.Int63n(int64(time.Second)))
	return base + jitter
}

func companyStoresPath(companyID openapi_types.UUID) string {
	return "/company/" + url.PathEscape(companyID.String()) + "/stores"
}

func companyStorePath(companyID, storeID openapi_types.UUID) string {
	return companyStoresPath(companyID) + "/" + url.PathEscape(storeID.String())
}
