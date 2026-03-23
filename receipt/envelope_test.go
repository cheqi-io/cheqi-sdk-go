package receipt

import (
	"testing"

	"github.com/cheqi-io/cheqi-sdk-go/models"
)

func TestBuildEnvelopeForRecipient_CheqiOnly(t *testing.T) {
	cheqiFormat := models.CHEQI
	formats := []models.ReceiptFormat{cheqiFormat}
	recipient := &models.MatchedRecipient{
		AcceptedFormats: &formats,
	}

	cheqiReceipt := &models.CheqiReceipt{}
	response := &models.ReceiptTemplateResponse{
		Cheqi: cheqiReceipt,
		Ubl:   models.Ptr("<xml>test</xml>"),
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.CheqiReceipt == nil {
		t.Error("expected CheqiReceipt to be set")
	}
	if envelope.UblXml != "" {
		t.Error("expected UblXml to be empty for CHEQI-only recipient")
	}
}

func TestBuildEnvelopeForRecipient_UblOnly(t *testing.T) {
	ublFormat := models.UBLXML
	formats := []models.ReceiptFormat{ublFormat}
	recipient := &models.MatchedRecipient{
		AcceptedFormats: &formats,
	}

	ublContent := "<PurchaseReceipt>test</PurchaseReceipt>"
	response := &models.ReceiptTemplateResponse{
		Cheqi: &models.CheqiReceipt{},
		Ubl:   &ublContent,
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.CheqiReceipt != nil {
		t.Error("expected CheqiReceipt to be nil for UBL-only recipient")
	}
	if envelope.UblXml != ublContent {
		t.Errorf("UblXml = %s, want %s", envelope.UblXml, ublContent)
	}
}

func TestBuildEnvelopeForRecipient_BothFormats(t *testing.T) {
	formats := []models.ReceiptFormat{
		models.CHEQI,
		models.UBLXML,
	}
	recipient := &models.MatchedRecipient{
		AcceptedFormats: &formats,
	}

	ublContent := "<PurchaseReceipt>test</PurchaseReceipt>"
	response := &models.ReceiptTemplateResponse{
		Cheqi: &models.CheqiReceipt{},
		Ubl:   &ublContent,
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.CheqiReceipt == nil {
		t.Error("expected CheqiReceipt to be set")
	}
	if envelope.UblXml != ublContent {
		t.Errorf("UblXml = %s, want %s", envelope.UblXml, ublContent)
	}
}

func TestBuildEnvelopeForRecipient_NilFormats(t *testing.T) {
	recipient := &models.MatchedRecipient{
		AcceptedFormats: nil,
	}

	response := &models.ReceiptTemplateResponse{
		Cheqi: &models.CheqiReceipt{},
		Ubl:   models.Ptr("<xml/>"),
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.CheqiReceipt != nil {
		t.Error("expected CheqiReceipt to be nil when no formats accepted")
	}
	if envelope.UblXml != "" {
		t.Error("expected UblXml to be empty when no formats accepted")
	}
}

func TestBuildEnvelopeForRecipient_VatMetadata(t *testing.T) {
	formats := []models.ReceiptFormat{models.CHEQI}
	recipient := &models.MatchedRecipient{
		AcceptedFormats: &formats,
	}

	vatMeta := &models.VatMetadata{}
	response := &models.ReceiptTemplateResponse{
		Cheqi:       &models.CheqiReceipt{},
		VatMetadata: vatMeta,
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.VatMetadata == nil {
		t.Error("expected VatMetadata to be set")
	}
}

func TestBuildEnvelopeForRecipient_NilUblResponse(t *testing.T) {
	formats := []models.ReceiptFormat{models.UBLXML}
	recipient := &models.MatchedRecipient{
		AcceptedFormats: &formats,
	}

	response := &models.ReceiptTemplateResponse{
		Cheqi: &models.CheqiReceipt{},
		Ubl:   nil,
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.UblXml != "" {
		t.Error("expected UblXml to be empty when response.Ubl is nil")
	}
}
