package creditnote

import (
	"context"
	"testing"

	"github.com/cheqi-io/cheqi-sdk-go/config"
	"github.com/cheqi-io/cheqi-sdk-go/encryption"
	"github.com/cheqi-io/cheqi-sdk-go/httpclient"
	"github.com/cheqi-io/cheqi-sdk-go/matching"
	"github.com/cheqi-io/cheqi-sdk-go/models"
)

func TestProcessCompleteCreditNoteRequiresParentReceiptID(t *testing.T) {
	cfg, err := config.NewBuilder().
		APIEndpoint(config.Sandbox).
		Build()
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}

	client := httpclient.NewClient(cfg)
	service := NewService(client, encryption.NewService(), matching.NewService(client))

	_, err = service.ProcessCompleteCreditNoteWithAPIKey(
		context.Background(),
		&models.IdentificationDetails{},
		&models.CreditNoteTemplateRequest{},
	)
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

func TestBuildCreditNoteEnvelopeForRecipient_UblCreditNote(t *testing.T) {
	ubl := "<CreditNote>test</CreditNote>"
	envelope := buildCreditNoteEnvelopeForRecipient(
		&models.MatchedRecipient{
			AcceptedFormats: &[]models.ReceiptFormat{models.UBLCREDITNOTE},
		},
		&models.CreditNoteTemplateResponse{
			UblCreditNote: models.Ptr(ubl),
		},
	)

	if envelope.UblPurchaseReceipt == nil || *envelope.UblPurchaseReceipt != ubl {
		t.Fatalf("UblPurchaseReceipt = %v, want %s", envelope.UblPurchaseReceipt, ubl)
	}
}
