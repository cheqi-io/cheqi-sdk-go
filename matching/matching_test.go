package matching

import (
	"context"
	"testing"

	"github.com/cheqi-io/cheqi-sdk-go/config"
	"github.com/cheqi-io/cheqi-sdk-go/httpclient"
	"github.com/cheqi-io/cheqi-sdk-go/models"
)

func TestMatchCustomerRejectsMissingIdentifiers(t *testing.T) {
	cfg, err := config.NewBuilder().
		APIEndpoint(config.Sandbox).
		Build()
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}

	service := NewService(httpclient.NewClient(cfg))
	_, err = service.MatchCustomer(context.Background(), &models.IdentificationDetails{}, "token")
	if err == nil {
		t.Fatal("expected validation error")
	}

	sdkErr, ok := err.(*models.SDKError)
	if !ok {
		t.Fatalf("expected SDKError, got %T", err)
	}
	if sdkErr.ErrorCode != models.ErrorCodeValidation {
		t.Fatalf("unexpected error code: %s", sdkErr.ErrorCode)
	}
}
