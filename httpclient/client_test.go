package httpclient

import (
	"bytes"
	"context"
	"io"
	"log"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/cheqi-io/cheqi-sdk-go/config"
	"github.com/cheqi-io/cheqi-sdk-go/models"
	"github.com/google/uuid"
)

func TestSendReceiptViaEmailLogsSanitizedMetadata(t *testing.T) {
	t.Helper()

	var buf bytes.Buffer
	logger := log.New(&buf, "", 0)
	cfg, err := config.NewBuilder().
		CustomAPIEndpoint("https://example.test").
		APIKey("sk_test_123").
		Logger(logger).
		Build()
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}

	client := NewClient(cfg)
	client.httpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != EmailReceiptEndpoint {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer sk_test_123" {
			t.Fatalf("unexpected authorization header: %s", got)
		}
		_, _ = io.ReadAll(r.Body)
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader("")),
			Header:     make(http.Header),
		}, nil
	})

	err = client.SendReceiptViaEmail(context.Background(), "alice@example.com", models.CheqiReceipt{})
	if err != nil {
		t.Fatalf("SendReceiptViaEmail failed: %v", err)
	}

	logOutput := buf.String()
	if !strings.Contains(logOutput, "sending request method=POST path=/receipt/email attempt=0") {
		t.Fatalf("expected sanitized request log, got: %s", logOutput)
	}
	if !strings.Contains(logOutput, "request completed method=POST path=/receipt/email status=200") {
		t.Fatalf("expected completion log, got: %s", logOutput)
	}
	if strings.Contains(logOutput, "alice@example.com") {
		t.Fatalf("log output leaked email address: %s", logOutput)
	}
	if strings.Contains(logOutput, "customerEmail") {
		t.Fatalf("log output leaked request body: %s", logOutput)
	}
}

func TestSendEncryptedCreditNotesRejectsMissingParentReceiptID(t *testing.T) {
	cfg, err := config.NewBuilder().
		APIEndpoint(config.Sandbox).
		Build()
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}

	client := NewClient(cfg)
	_, err = client.SendEncryptedCreditNotes(context.Background(), "match-1", "", []models.EncryptedCreditNote{{}}, "hash", "token")
	if err == nil {
		t.Fatal("expected validation error")
	}

	apiErr, ok := err.(*models.APIError)
	if !ok {
		t.Fatalf("expected APIError, got %T", err)
	}
	if apiErr.ErrorCode != models.ErrorCodeInvalidRequest {
		t.Fatalf("unexpected error code: %s", apiErr.ErrorCode)
	}
}

func TestStoreEndpointsUseJavaCompatiblePaths(t *testing.T) {
	cfg, err := config.NewBuilder().
		CustomAPIEndpoint("https://example.test").
		Build()
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}

	companyID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	storeID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	expected := []struct {
		method string
		path   string
		query  string
	}{
		{method: http.MethodPost, path: "/company/11111111-1111-1111-1111-111111111111/stores"},
		{method: http.MethodGet, path: "/company/11111111-1111-1111-1111-111111111111/stores", query: "active=true"},
		{method: http.MethodGet, path: "/company/11111111-1111-1111-1111-111111111111/stores/22222222-2222-2222-2222-222222222222"},
		{method: http.MethodPut, path: "/company/11111111-1111-1111-1111-111111111111/stores/22222222-2222-2222-2222-222222222222"},
		{method: http.MethodPatch, path: "/company/11111111-1111-1111-1111-111111111111/stores/22222222-2222-2222-2222-222222222222/activate"},
		{method: http.MethodPatch, path: "/company/11111111-1111-1111-1111-111111111111/stores/22222222-2222-2222-2222-222222222222/deactivate"},
		{method: http.MethodDelete, path: "/company/11111111-1111-1111-1111-111111111111/stores/22222222-2222-2222-2222-222222222222"},
	}
	call := 0

	client := NewClient(cfg)
	client.httpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if call >= len(expected) {
			t.Fatalf("unexpected extra request: %s %s", r.Method, r.URL.String())
		}
		want := expected[call]
		call++
		if r.Method != want.method {
			t.Fatalf("request %d method = %s, want %s", call, r.Method, want.method)
		}
		if r.URL.Path != want.path {
			t.Fatalf("request %d path = %s, want %s", call, r.URL.Path, want.path)
		}
		if r.URL.RawQuery != want.query {
			t.Fatalf("request %d query = %s, want %s", call, r.URL.RawQuery, want.query)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer token" {
			t.Fatalf("unexpected authorization header: %s", got)
		}

		body := `{}`
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/stores") {
			body = `[]`
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(body)),
			Header:     make(http.Header),
		}, nil
	})

	storeRequest := &models.CreateStoreRequest{
		AddressDto: models.AddressDTO{
			StreetName:     "Main Street 1",
			CityName:       "Amsterdam",
			PostalZone:     "1000AA",
			CountryIsoCode: "NL",
		},
		StoreCode: "AMS-1",
		StoreName: "Amsterdam",
	}
	updateRequest := &models.UpdateStoreRequest{StoreName: models.Ptr("Amsterdam Central")}
	active := true

	if _, err := client.CreateStore(context.Background(), companyID, storeRequest, "token"); err != nil {
		t.Fatalf("CreateStore failed: %v", err)
	}
	if _, err := client.GetStores(context.Background(), companyID, &active, "token"); err != nil {
		t.Fatalf("GetStores failed: %v", err)
	}
	if _, err := client.GetStore(context.Background(), companyID, storeID, "token"); err != nil {
		t.Fatalf("GetStore failed: %v", err)
	}
	if _, err := client.UpdateStore(context.Background(), companyID, storeID, updateRequest, "token"); err != nil {
		t.Fatalf("UpdateStore failed: %v", err)
	}
	if err := client.ActivateStore(context.Background(), companyID, storeID, "token"); err != nil {
		t.Fatalf("ActivateStore failed: %v", err)
	}
	if err := client.DeactivateStore(context.Background(), companyID, storeID, "token"); err != nil {
		t.Fatalf("DeactivateStore failed: %v", err)
	}
	if err := client.DeleteStore(context.Background(), companyID, storeID, "token"); err != nil {
		t.Fatalf("DeleteStore failed: %v", err)
	}

	if call != len(expected) {
		t.Fatalf("handled %d requests, want %d", call, len(expected))
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestCompanyDestinationAndWebhookContract(t *testing.T) {
	id := uuid.New()
	base := "/company/receipt-destinations"
	dest := base + "/" + id.String()
	cases := []struct {
		method, path, body, response string
		run                          func(*Client, context.Context) error
	}{
		{"GET", base, "", "[]", func(c *Client, ctx context.Context) error { _, err := c.ListReceiptDestinations(ctx); return err }},
		{"POST", base, `{"keyAlgorithm":"RSA-OAEP-256","name":"inbox","publicKey":"public"}`, "{}", func(c *Client, ctx context.Context) error {
			_, err := c.RegisterReceiptDestination(ctx, &models.RegisterRequest{KeyAlgorithm: "RSA-OAEP-256", Name: "inbox", PublicKey: "public"})
			return err
		}},
		{"GET", dest + "/receipts/queue", "", "[]", func(c *Client, ctx context.Context) error { _, err := c.GetPendingReceipts(ctx, id); return err }},
		{"POST", dest + "/receipts/queue/acknowledge", `{"receiptIds":["a"]}`, "", func(c *Client, ctx context.Context) error { return c.AcknowledgeReceipts(ctx, id, []string{"a", "a"}) }},
		{"PUT", "/invoices/CHQ-1/payment", `{"paidAt":"2027-01-28"}`, "", func(c *Client, ctx context.Context) error {
			// Just after midnight in Amsterdam is still the previous day in UTC.
			return c.ConfirmInvoicePayment(ctx, "CHQ-1", time.Date(2027, 1, 28, 0, 30, 0, 0, time.FixedZone("CET", 3600)))
		}},
		{"DELETE", "/invoices/CHQ-1/payment", "", "", func(c *Client, ctx context.Context) error {
			return c.WithdrawInvoicePayment(ctx, "CHQ-1")
		}},
		{"DELETE", dest, "", "", func(c *Client, ctx context.Context) error { return c.DeactivateReceiptDestination(ctx, id) }},
		{"PATCH", "/webhook/subscription/" + id.String(), `{"notificationUrl":"https://example.test/events"}`, "{}", func(c *Client, ctx context.Context) error {
			_, err := c.UpdateWebhookSubscriptionURL(ctx, id, "https://example.test/events")
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			cfg, err := config.NewBuilder().APIEndpoint(config.Sandbox).Build()
			if err != nil {
				t.Fatal(err)
			}
			c := NewClient(cfg)
			called := false
			c.httpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				called = true
				if r.Header.Get("Authorization") != "Bearer company" || r.Method != tc.method || r.URL.Path != tc.path {
					t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				body, err := io.ReadAll(r.Body)
				if err != nil || string(body) != tc.body {
					t.Fatalf("body = %q, want %q", body, tc.body)
				}
				return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(tc.response))}, nil
			})
			if err := tc.run(c, WithRequestOptions(t.Context(), RequestOptions{AccessToken: "company"})); err != nil || !called {
				t.Fatalf("call failed: %v", err)
			}
		})
	}
}
