package httpclient

import (
	"bytes"
	"context"
	"io"
	"log"
	"net/http"
	"strings"
	"testing"

	"github.com/cheqi-io/cheqi-sdk-go/config"
	"github.com/cheqi-io/cheqi-sdk-go/models"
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

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}
